package es

import (
	"math"
	"strconv"

	"github.com/asphaltbuffet/ohm/pkg/resistor"
)

// series values are between 1 and 10, so times this they are whole numbers of MaxFigures figures.
// each decade is this many times the one below it.
const decade = 10

// Nearest returns the value of the series, in any decade, that is nearest to ohms: ohms itself if
// it is in the series, and both neighbors, lower first, if it is halfway between them. It returns
// nil if ohms is not positive or has more than resistor.MaxFigures figures.
func Nearest(series func(int) float64, ohms float64) []float64 {
	want, power, ok := figures(ohms)
	if !ok {
		return nil
	}

	var members []int

	for i := 1; series(i) > 0; i++ {
		member, _, found := figures(series(i))
		if !found {
			return nil
		}

		members = append(members, member)
	}

	// the first of the next decade, which may be nearer than the last of this one. None of the
	// decade below can be nearer, since every series starts its decade at 1.
	members = append(members, members[0]*decade)

	var nearest []int

	best := math.MaxInt

	for _, m := range members {
		distance := max(m-want, want-m)

		switch {
		case distance < best:
			best, nearest = distance, []int{m}
		case distance == best:
			nearest = append(nearest, m)
		}
	}

	values := make([]float64, 0, len(nearest))

	for _, m := range nearest {
		// parsing the exponent with the number, rather than multiplying, keeps the value exact
		value, parseErr := strconv.ParseFloat(strconv.Itoa(m)+"e"+strconv.Itoa(power), 64)
		if parseErr != nil {
			return nil
		}

		values = append(values, value)
	}

	return values
}

// figures is value as a whole number of resistor.MaxFigures figures, times a power of ten.
func figures(value float64) (int, int, bool) {
	digits, power, ok := resistor.Split(value, resistor.MaxFigures)
	if !ok {
		return 0, 0, false
	}

	number, err := strconv.Atoi(digits)

	return number, power, err == nil
}
