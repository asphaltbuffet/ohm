// Package encode is the command that turns a value into the markings that state it.
package encode

import (
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/asphaltbuffet/sealeye"
	"github.com/dustin/go-humanize"

	es "github.com/asphaltbuffet/ohm/pkg/eseries"
	"github.com/asphaltbuffet/ohm/pkg/resistor"
	"github.com/asphaltbuffet/ohm/pkg/resistor/colorcode"
	"github.com/asphaltbuffet/ohm/pkg/resistor/smd"
)

type input struct {
	Value     string
	Tolerance *float64
}

// Result is the markings that state a value.
type Result struct {
	Ohms float64 `json:"ohms"` // the value encoded

	ColorBands []colorcode.Marking `json:"color_bands,omitempty"`
	SMD        []smd.Code          `json:"smd,omitempty"`
	// E192Only is set when the value is in E192, but in neither E24 nor E96.
	E192Only bool `json:"e192_only,omitempty"`
	// NonStandard is set when the value is in neither E24 nor E192.
	NonStandard *NonStandard `json:"non_standard,omitempty"`
}

// NonStandard is a value that is not standard, and the standard values nearest to it. There are two
// of a series when the value is halfway between them.
type NonStandard struct {
	Ohms        float64   `json:"ohms"`
	NearestE24  []float64 `json:"nearest_e24"`
	NearestE96  []float64 `json:"nearest_e96"`
	NearestE192 []float64 `json:"nearest_e192"`
}

// classify reports whether the value is in E192 but in neither E24 nor E96, and returns the
// nearest standard values if it is not standard. 0 Ω, which is not part of any series, is neither.
func classify(ohms float64) (bool, *NonStandard) {
	e24, e96 := es.Nearest(es.E24, ohms), es.Nearest(es.E96, ohms)
	if ohms == 0 || slices.Contains(e24, ohms) || slices.Contains(e96, ohms) {
		return false, nil
	}

	e192 := es.Nearest(es.E192, ohms)
	if slices.Contains(e192, ohms) {
		return true, nil
	}

	return false, &NonStandard{Ohms: ohms, NearestE24: e24, NearestE96: e96, NearestE192: e192}
}

func (n NonStandard) lines() []string {
	return []string{
		resistor.FormatOhms(n.Ohms) + " is not a standard value (E24 or E192)",
		"nearest E24: " + formatAlternatives(n.NearestE24),
		"nearest E96: " + formatAlternatives(n.NearestE96),
		"nearest E192: " + formatAlternatives(n.NearestE192),
	}
}

func formatAlternatives(values []float64) string {
	texts := make([]string, 0, len(values))
	for _, v := range values {
		texts = append(texts, resistor.FormatOhms(v))
	}

	return strings.Join(texts, " or ")
}

// WriteText prints a line for each marking: its bands, in their colors if w allows color, or its SMD
// code and form, then the tolerance it states, if any. Then it notes a value found only in E192, or says that a value is not standard and
// prints the nearest ones.
func (r Result) WriteText(w io.Writer) error {
	lines := make([]string, 0, len(r.ColorBands)+len(r.SMD))

	for _, m := range r.ColorBands {
		line := bandsText(m.Bands, sealeye.ColorAllowed(w))
		if m.Tolerance != 0 {
			line += " (" + percent(m.Tolerance) + ")"
		}

		lines = append(lines, line)
	}

	for _, c := range r.SMD {
		note := string(c.Form)
		if c.Tolerance != 0 {
			note += ", " + percent(c.Tolerance)
		}

		lines = append(lines, c.Text+" ("+note+")")
	}

	if r.E192Only {
		lines = append(lines, resistor.FormatOhms(r.Ohms)+" is an E192 value, usually sold only at ±0.5% or tighter")
	}

	if r.NonStandard != nil {
		lines = append(lines, r.NonStandard.lines()...)
	}

	for _, line := range lines {
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}

	return nil
}

func bandsText(bands []string, color bool) string {
	if !color {
		return strings.Join(bands, " ")
	}

	painted := make([]string, 0, len(bands))
	for _, band := range bands {
		painted = append(painted, paintBand(band))
	}

	return strings.Join(painted, " ")
}

func percent(tolerance float64) string {
	return "±" + humanize.Ftoa(tolerance) + "%"
}

// NewCommand returns the encode command.
func NewCommand() sealeye.CommandOrGroup {
	return &sealeye.Command[input, Result]{
		Name:  "encode",
		Short: "encode a value as color bands and SMD codes",
		Long: `encode a value as color bands and SMD codes

Type the value in ohms (4700), with a prefix (4.7k) or with the prefix as the
decimal point (4k7). The prefixes are k, M and G, and R marks ohms (4R7).

Shows the 4-band marking at ±5% and the 5-band marking at ±1%, leaving out one
that cannot state the value exactly. With --tolerance, both are at that
tolerance, except ±20%, which is stated by 3 bands. A 0 Ω resistor is a single
black band, which states no tolerance.

Also shows the 3-digit, 4-digit and EIA-96 SMD codes, leaving out one that
cannot state the value exactly. EIA-96 states ±1%, so it is left out with any
other --tolerance. The 3- and 4-digit codes state no tolerance.

A value in neither the E24 nor the E192 series is still encoded as typed, and
is followed by a note and the nearest E24, E96 and E192 values. A value in E192
but in neither E24 nor E96 is standard, and is noted as usually sold only at
±0.5% or tighter.

On a terminal, each band is shown in its own color. --no-color and NO_COLOR turn
that off.`,
		Examples: []string{
			"encode 4700",
			"encode 4.7k",
			"encode 4k7 --tolerance 20",
			"encode 5k",
			"encode 0",
		},
		Input: func(b *sealeye.Binder, in *input) {
			b.Form(sealeye.Arg(&in.Value, "value"))
			b.Flag(&in.Tolerance, "tolerance", "t", "show the markings for this tolerance, as ±%",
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

	codes := smd.Encode(ohms, tolerance)

	// a value that no color bands state may still have an SMD code
	markings, err := colorcode.Encode(ohms, tolerance)
	if err != nil && (len(codes) == 0 || !errors.Is(err, colorcode.ErrInexpressible)) {
		return Result{}, fmt.Errorf("value %q: %w", in.Value, err)
	}

	e192Only, nonStandard := classify(ohms)

	return Result{ColorBands: markings, SMD: codes, E192Only: e192Only, NonStandard: nonStandard, Ohms: ohms}, nil
}

var errValue = errors.New("not a resistance: type ohms as 4700, with a prefix k, M or G (4.7k), " +
	"or with the prefix or R as the decimal point (4k7, 4R7)")

var (
	// a number, then an optional prefix: 4700, 4.7k.
	suffixed = regexp.MustCompile(`^(\d+(?:\.\d+)?|\.\d+)([RkKMG]?)$`)
	// a prefix as the decimal point: 4k7, R47.
	infixed = regexp.MustCompile(`^(\d*)([RkKMG])(\d+)$`)
)

var errFigures = fmt.Errorf(
	"more significant figures than a marking can state: use at most %d, as in 4750 or 4.75k", resistor.MaxFigures)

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
	if len(strings.Trim(strings.Replace(number, ".", "", 1), "0")) > resistor.MaxFigures {
		return 0, errFigures
	}

	exponents := map[string]string{"": "0", "R": "0", "k": "3", "K": "3", "M": "6", "G": "9"}

	// parsing the exponent with the number, rather than multiplying, keeps the value exact
	ohms, err := strconv.ParseFloat(number+"e"+exponents[prefix], 64)
	// a value too small for a float parses as zero, which would be a different value
	if err != nil || (ohms == 0 && strings.Trim(number, "0.") != "") {
		return 0, errValue
	}

	return ohms, nil
}
