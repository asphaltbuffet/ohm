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
	"github.com/asphaltbuffet/ohm/pkg/resistor/colorcode"
	"github.com/asphaltbuffet/ohm/pkg/resistor/smd"
)

type input struct {
	Marking    []string
	NoHumanize bool
}

// Result is what a marking states. Color bands that are valid read from either end also have a
// reversed reading, since nothing in the marking says which end comes first.
type Result struct {
	resistor.Reading

	ReversedReading *resistor.Reading `json:"reversed_reading,omitempty"`

	noHumanize bool
}

// WriteText prints a line for each reading, the one as typed first.
func (r Result) WriteText(w io.Writer) error {
	text := readingText(r.Reading, r.noHumanize)
	if r.ReversedReading != nil {
		text += "\n" + readingText(*r.ReversedReading, r.noHumanize)
	}

	_, err := fmt.Fprintln(w, text)

	return err
}

// readingText is the value, with an SI prefix unless the user turned that off, followed by the
// tolerance and TCR if there are any, and a note if the bands were reversed.
func readingText(r resistor.Reading, noHumanize bool) string {
	text := resistor.FormatOhms(r.Ohms)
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
vt violet (or pu), gy grey (or slate), wh white, gd gold, sr silver (or sv),
pk pink.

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
	if i := slices.IndexFunc(in.Marking, hasDigit); i >= 0 && len(in.Marking) > 1 {
		return sealeye.Usagef(
			"%q has a digit, so the marking is read as an SMD code, which is one argument",
			in.Marking[i],
		)
	}

	return nil
}

func run(_ context.Context, _ *sealeye.IO, in input) (Result, error) {
	readings, err := decode(in.Marking)
	if err != nil {
		return Result{}, err
	}

	result := Result{Reading: readings[0], noHumanize: in.NoHumanize}
	if len(readings) > 1 {
		result.ReversedReading = &readings[1]
	}

	return result, nil
}

// decode reads a marking as an SMD code or as color bands.
func decode(marking []string) ([]resistor.Reading, error) {
	if isSMD(marking) {
		reading, err := smd.Decode(marking[0])
		if err != nil {
			// the digit may be a typo in a color
			return nil, fmt.Errorf("%w; color names and codes have no digits", err)
		}

		return []resistor.Reading{reading}, nil
	}

	readings, err := colorcode.Decode(marking...)
	if err != nil {
		return nil, fmt.Errorf("color bands %q: %w", strings.Join(marking, " "), err)
	}

	return readings, nil
}

// isSMD reports whether the marking has a digit, which SMD codes do and color names do not.
func isSMD(marking []string) bool {
	return slices.ContainsFunc(marking, hasDigit)
}

func hasDigit(s string) bool {
	return strings.ContainsAny(s, "0123456789")
}
