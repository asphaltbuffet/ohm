package colorcode

import (
	"errors"
	"fmt"
	"math"

	"github.com/asphaltbuffet/ohm/pkg/resistor"
)

var (
	ErrInexpressible = errors.New("marking states this value exactly")
	ErrTolerance     = errors.New("no color bands state this tolerance")
)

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
		counts, accepted := "4- or 5-band",
			"they state 0, 2 figures from 10 mΩ to 99 GΩ, or 3 figures from 100 mΩ to 999 GΩ"
		if tolerance == noToleranceBand {
			counts, accepted = "3-band", "it states 0, or 2 figures from 10 mΩ to 99 GΩ"
		}

		return nil, fmt.Errorf("no %s %w: %s", counts, ErrInexpressible, accepted)
	}

	return markings, nil
}

// write returns the bands of the given number that state the value and tolerance, or false if
// they cannot state the value exactly.
func write(ohms float64, count int, tol float64) ([]string, bool) {
	roles, ok := layout(count)
	if !ok {
		return nil, false
	}

	figures := 0

	for _, r := range roles {
		if r == digit {
			figures++
		}
	}

	digits, power, ok := resistor.Split(ohms, figures)
	if !ok {
		return nil, false
	}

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
