// Package decode is the command that turns a resistor marking into its value.
package decode

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/asphaltbuffet/sealeye"
	"github.com/dustin/go-humanize"

	"github.com/asphaltbuffet/ohm/pkg/resistor"
	"github.com/asphaltbuffet/ohm/pkg/resistor/axial"
	"github.com/asphaltbuffet/ohm/pkg/resistor/smd"
)

type input struct {
	Marking    []string
	NoHumanize bool
}

// Reading is what a marking states when read from one end. A zero Tolerance or TCR means the
// marking states none.
type Reading struct {
	Ohms      float64 `json:"ohms"`
	Tolerance float64 `json:"tolerance,omitempty"` // ±%
	TCR       int     `json:"tcr,omitempty"`       // ppm/K
	// Reversed means the color bands were read in the opposite order to the one typed.
	Reversed bool `json:"reversed,omitempty"`
}

// Result is what a marking states. Color bands that are valid read from either end also have a
// reversed reading, since nothing in the marking says which end comes first.
type Result struct {
	Reading

	ReversedReading *Reading `json:"reversed_reading,omitempty"`

	noHumanize bool
}

// WriteText prints a line for each reading, the one as typed first.
func (r Result) WriteText(w io.Writer) error {
	text := r.Reading.text(r.noHumanize)
	if r.ReversedReading != nil {
		text += "\n" + r.ReversedReading.text(r.noHumanize)
	}

	_, err := fmt.Fprintln(w, text)

	return err
}

// text is the value, with an SI prefix unless the user turned that off, followed by the
// tolerance and TCR if there are any, and a note if the bands were reversed.
func (r Reading) text(noHumanize bool) string {
	text := humanize.SI(r.Ohms, "Ω")
	if noHumanize {
		text = humanize.Ftoa(r.Ohms) + " Ω"
	}

	if r.Tolerance != 0 {
		text += " ±" + humanize.Ftoa(r.Tolerance) + "%"
	}

	if r.TCR != 0 {
		text += fmt.Sprintf(" %d ppm/K", r.TCR)
	}

	if r.Reversed {
		text += " (bands reversed)"
	}

	return text
}

// NewCommand returns the decode command.
func NewCommand() sealeye.CommandOrGroup {
	return &sealeye.Command[input, Result]{
		Name:  "decode",
		Short: "decode a resistor marking",
		Long: `decode a resistor marking

Type color bands in order, as full names (yellow violet red), two-letter codes
(ye vt rd) or joined codes (yevtrd). Case does not matter. The codes are:
bk black, bn brown, rd red, og orange, ye yellow, gn green, bu blue,
vt violet (or pu), gy grey (or slate), wh white, gd gold, sv silver, pk pink.

Bands that are valid read from either end are shown both ways, as typed first.
Bands that are only valid backwards are decoded that way and marked as reversed.

SMD codes are 3 or 4 digits (472), have R as the decimal point (4R7), or are
EIA-96: two digits from 01 to 96, then a multiplier letter (01C), always ±1%.
The letters are Z, Y, X or S, A, B or H, C, D, E and F, in capitals.`,
		Examples: []string{
			"decode 472",
			"decode 01C",
			"decode yellow violet red",
			"decode yevtrd",
			"decode brown black red brown",
			"decode black",
		},
		Input: func(b *sealeye.Binder, in *input) {
			b.Form(sealeye.Args(&in.Marking, "marking"))
			b.Flag(&in.NoHumanize, "no-humanize", "H", "do not use SI units (e.g. 4700 instead of 4.7k)")
		},
		Validate: validate,
		Run:      run,
	}
}

// validate rejects an SMD code split into several arguments, rather than decoding only the first.
func validate(in *input) error {
	if isSMD(in.Marking) && len(in.Marking) > 1 {
		return sealeye.Usagef("a marking with digits is read as an SMD code, which is one argument")
	}

	return nil
}

func run(_ context.Context, _ *sealeye.IO, in input) (Result, error) {
	r, err := parse(in.Marking)
	if err != nil {
		return Result{}, err
	}

	first, err := read(r)
	if err != nil {
		return Result{}, err
	}

	result := Result{Reading: first, noHumanize: in.NoHumanize}

	bands, ok := r.(*axial.Resistor)
	if !ok {
		return result, nil
	}

	other, ok := bands.Reverse()
	if !ok {
		return result, nil
	}

	second, err := read(other)
	if err != nil {
		return Result{}, err
	}

	result.ReversedReading = &second

	return result, nil
}

// read returns what the resistor states.
func read(r resistor.Resistor) (Reading, error) {
	v, err := r.Value()
	if err != nil {
		return Reading{}, err
	}

	bands, ok := r.(*axial.Resistor)
	reversed := ok && bands.IsReversed

	return Reading{Ohms: v, Tolerance: r.Tolerance(), TCR: r.TCR(), Reversed: reversed}, nil
}

// parse reads a marking as an SMD code or as color bands.
func parse(marking []string) (resistor.Resistor, error) {
	if isSMD(marking) {
		return smd.New(marking[0])
	}

	r, err := axial.New(marking...)
	if err != nil {
		return nil, fmt.Errorf("color bands %q: %w", strings.Join(marking, " "), err)
	}

	return r, nil
}

// isSMD reports whether the marking has a digit, which SMD codes do and color names do not.
func isSMD(marking []string) bool {
	return slices.ContainsFunc(marking, func(s string) bool {
		return strings.ContainsAny(s, "0123456789")
	})
}
