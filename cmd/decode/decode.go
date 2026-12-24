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

// Result is what a marking states. A zero Tolerance or TCR means the marking states none.
type Result struct {
	Ohms      float64 `json:"ohms"`
	Tolerance float64 `json:"tolerance,omitempty"` // ±%
	TCR       int     `json:"tcr,omitempty"`       // ppm/K

	noHumanize bool
}

// WriteText prints the value, with an SI prefix unless the user turned that off, followed by
// the tolerance and TCR if there are any.
func (r Result) WriteText(w io.Writer) error {
	text := humanize.SI(r.Ohms, "Ω")
	if r.noHumanize {
		text = humanize.Ftoa(r.Ohms) + " Ω"
	}

	if r.Tolerance != 0 {
		text += " ±" + humanize.Ftoa(r.Tolerance) + "%"
	}

	if r.TCR != 0 {
		text += fmt.Sprintf(" %d ppm/K", r.TCR)
	}

	_, err := fmt.Fprintln(w, text)

	return err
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
vt violet (or pu), gy grey (or slate), wh white, gd gold, sv silver, pk pink.`,
		Examples: []string{"decode 472", "decode yellow violet red", "decode yevtrd", "decode black"},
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

	v, err := r.Value()
	if err != nil {
		return Result{}, err
	}

	return Result{Ohms: v, Tolerance: r.Tolerance(), TCR: r.TCR(), noHumanize: in.NoHumanize}, nil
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
