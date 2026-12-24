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
	ColorBands []colorcode.Marking `json:"color_bands,omitempty"`
	SMD        []smd.Code          `json:"smd,omitempty"`
	// NonStandard is set when the value is in neither E24 nor E96.
	NonStandard *NonStandard `json:"non_standard,omitempty"`
}

// NonStandard is a value that is not standard, and the standard values nearest to it. There are two
// of a series when the value is halfway between them.
type NonStandard struct {
	Ohms       float64   `json:"ohms"`
	NearestE24 []float64 `json:"nearest_e24"`
	NearestE96 []float64 `json:"nearest_e96"`
}

// nonStandard returns nil for a standard value, and for 0 Ω, which is not part of any series.
func nonStandard(ohms float64) *NonStandard {
	e24, e96 := es.Nearest(es.E24, ohms), es.Nearest(es.E96, ohms)
	if ohms == 0 || slices.Contains(e24, ohms) || slices.Contains(e96, ohms) {
		return nil
	}

	return &NonStandard{Ohms: ohms, NearestE24: e24, NearestE96: e96}
}

func (n NonStandard) lines() []string {
	return []string{
		resistor.FormatOhms(n.Ohms) + " is not a standard value (E24 or E96)",
		"nearest E24: " + formatAlternatives(n.NearestE24),
		"nearest E96: " + formatAlternatives(n.NearestE96),
	}
}

func formatAlternatives(values []float64) string {
	texts := make([]string, 0, len(values))
	for _, v := range values {
		texts = append(texts, resistor.FormatOhms(v))
	}

	return strings.Join(texts, " or ")
}

// WriteText prints a line for each marking: its bands, or its SMD code and form, then the tolerance it
// states, if any. Then, for a value that is not standard, it says so and prints the nearest ones.
func (r Result) WriteText(w io.Writer) error {
	lines := make([]string, 0, len(r.ColorBands)+len(r.SMD))

	for _, m := range r.ColorBands {
		line := strings.Join(m.Bands, " ")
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

A value in neither the E24 nor the E96 series is still encoded as typed, and
is followed by a note and the nearest value of each series.`,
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

	return Result{ColorBands: markings, SMD: codes, NonStandard: nonStandard(ohms)}, nil
}

var errValue = errors.New("not a resistance: type ohms as 4700, 4.7k or 4k7")

var (
	// a number, then an optional prefix: 4700, 4.7k.
	suffixed = regexp.MustCompile(`^(\d+(?:\.\d+)?|\.\d+)([RkKMG]?)$`)
	// a prefix as the decimal point: 4k7, R47.
	infixed = regexp.MustCompile(`^(\d*)([RkKMG])(\d+)$`)
)

var errFigures = errors.New("more significant figures than a marking can state")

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
