package colorcode

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

var (
	ErrInexpressible = errors.New("marking states this value exactly")
	ErrTolerance     = errors.New("no color bands state this tolerance")
)

// MaxFigures is the most significant figures that color bands state.
const MaxFigures = 3

// Marking is the color bands that state a value, in order, by their full names. A zero Tolerance
// means the bands state none.
type Marking struct {
	Bands     []string `json:"bands"`
	Tolerance float64  `json:"tolerance,omitempty"` // ±%
}

// The tolerances, as ±%, that bands are encoded with when none is asked for.
const (
	fourBandTolerance = 5
	fiveBandTolerance = 1
)

// Encode returns the markings that state the value exactly. With a zero tolerance, those are the
// 4-band marking at ±5% and the 5-band marking at ±1%. Otherwise they are the 4- and 5-band
// markings at that tolerance, except that ±20% is stated by 3 bands. A 0 Ω resistor has a single
// band, whatever the tolerance.
func Encode(ohms, tolerance float64) ([]Marking, error) {
	type shape struct {
		bands     int
		tolerance float64
	}

	shapes := []shape{{4, fourBandTolerance}, {5, fiveBandTolerance}}

	switch {
	case tolerance == noToleranceBand:
		shapes = []shape{{3, noToleranceBand}}
	case tolerance != 0:
		if _, ok := toleranceColor(tolerance); !ok {
			return nil, ErrTolerance
		}

		shapes = []shape{{4, tolerance}, {5, tolerance}}
	}

	if ohms == 0 {
		return []Marking{{Bands: []string{colors[0].name()}}}, nil
	}

	var markings []Marking

	for _, s := range shapes {
		if bands, ok := write(ohms, s.bands, s.tolerance); ok {
			markings = append(markings, Marking{Bands: bands, Tolerance: s.tolerance})
		}
	}

	if len(markings) == 0 {
		counts := "4- or 5-band"
		if tolerance == noToleranceBand {
			counts = "3-band"
		}

		return nil, fmt.Errorf("no %s %w", counts, ErrInexpressible)
	}

	return markings, nil
}

// write returns the bands of the given number that state the value and tolerance, or false if
// they cannot state the value exactly.
func write(ohms float64, count int, tol float64) ([]string, bool) {
	roles, ok := layout(count)
	if !ok || !(ohms > 0) || math.IsInf(ohms, 1) {
		return nil, false
	}

	figures := 0

	for _, r := range roles {
		if r == digit {
			figures++
		}
	}

	// the shortest decimal form of the value, as 4.7e+03, gives its digits without rounding
	mantissa, exponent, _ := strings.Cut(strconv.FormatFloat(ohms, 'e', -1, 64), "e")
	digits := strings.Replace(mantissa, ".", "", 1)

	power, err := strconv.Atoi(exponent)
	if err != nil || len(digits) > figures {
		return nil, false
	}

	digits += strings.Repeat("0", figures-len(digits))
	power -= figures - 1

	multiplierBand, ok := multiplierColor(math.Pow10(power))
	if !ok {
		return nil, false
	}

	bands := make([]string, 0, count)
	for _, d := range digits {
		bands = append(bands, colors[d-'0'].name())
	}

	bands = append(bands, multiplierBand.name())

	if band, found := toleranceColor(tol); found {
		bands = append(bands, band.name())
	}

	return bands, true
}
