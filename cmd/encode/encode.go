// Package encode is the command that turns a value into the color bands that state it.
package encode

import (
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/asphaltbuffet/sealeye"
	"github.com/dustin/go-humanize"

	"github.com/asphaltbuffet/ohm/pkg/resistor/colorcode"
)

type input struct {
	Value     string
	Tolerance *float64
}

// Result is the markings that state a value.
type Result struct {
	Markings []colorcode.Marking `json:"markings"`
}

// WriteText prints a line for each marking: its bands, then the tolerance they state, if any.
func (r Result) WriteText(w io.Writer) error {
	for _, m := range r.Markings {
		line := strings.Join(m.Bands, " ")
		if m.Tolerance != 0 {
			line += " (±" + humanize.Ftoa(m.Tolerance) + "%)"
		}

		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}

	return nil
}

// NewCommand returns the encode command.
func NewCommand() sealeye.CommandOrGroup {
	return &sealeye.Command[input, Result]{
		Name:  "encode",
		Short: "encode a value as color bands",
		Long: `encode a value as color bands

Type the value in ohms (4700), with a prefix (4.7k) or with the prefix as the
decimal point (4k7). The prefixes are k, M and G, and R marks ohms (4R7).

Shows the 4-band marking at ±5% and the 5-band marking at ±1%, leaving out one
that cannot state the value exactly. With --tolerance, both are at that
tolerance, except ±20%, which is stated by 3 bands. A 0 Ω resistor is a single
black band, which states no tolerance.`,
		Examples: []string{
			"encode 4700",
			"encode 4.7k",
			"encode 4k7 --tolerance 20",
			"encode 0",
		},
		Input: func(b *sealeye.Binder, in *input) {
			b.Form(sealeye.Arg(&in.Value, "value"))
			b.Flag(&in.Tolerance, "tolerance", "t", "show the bands for this tolerance, as ±%",
				sealeye.IfSet(sealeye.OneOf(colorcode.Tolerances()...)))
		},
		Run: run,
	}
}

func run(_ context.Context, _ *sealeye.IO, in input) (Result, error) {
	var tolerance float64 // zero asks for the default markings
	if in.Tolerance != nil {
		tolerance = *in.Tolerance
	}

	ohms, err := parse(in.Value)
	if err != nil {
		return Result{}, fmt.Errorf("value %q: %w", in.Value, err)
	}

	markings, err := colorcode.Encode(ohms, tolerance)
	if err != nil {
		return Result{}, fmt.Errorf("value %q: %w", in.Value, err)
	}

	return Result{Markings: markings}, nil
}

var errValue = errors.New("not a resistance: type ohms as 4700, 4.7k or 4k7")

var (
	// a number, then an optional prefix: 4700, 4.7k.
	suffixed = regexp.MustCompile(`^(\d+(?:\.\d+)?|\.\d+)([RkKMG]?)$`)
	// a prefix as the decimal point: 4k7, R47.
	infixed = regexp.MustCompile(`^(\d*)([RkKMG])(\d+)$`)
)

var errFigures = errors.New("more significant figures than color bands can state")

// parse reads a value in ohms.
func parse(value string) (float64, error) {
	var number, prefix string

	if m := suffixed.FindStringSubmatch(value); m != nil {
		number, prefix = m[1], m[2]
	} else if i := infixed.FindStringSubmatch(value); i != nil {
		number, prefix = i[1]+"."+i[3], i[2]
	} else {
		return 0, errValue
	}

	// checked on the text, since converting to a float can round extra figures away
	if len(strings.Trim(strings.Replace(number, ".", "", 1), "0")) > colorcode.MaxFigures {
		return 0, errFigures
	}

	exponents := map[string]string{"": "0", "R": "0", "k": "3", "K": "3", "M": "6", "G": "9"}

	// parsing the exponent with the number, rather than multiplying, keeps the value exact
	ohms, err := strconv.ParseFloat(number+"e"+exponents[prefix], 64)
	if err != nil {
		return 0, errValue
	}

	return ohms, nil
}
