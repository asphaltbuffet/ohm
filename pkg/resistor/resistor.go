// Package resistor holds what the ways of marking a resistor have in common.
package resistor

import (
	"math"
	"strconv"
	"strings"

	"github.com/dustin/go-humanize"
)

// MaxFigures is the most significant figures that any marking states.
const MaxFigures = 3

// FormatOhms writes ohms with an SI prefix: 4.99 kΩ.
func FormatOhms(ohms float64) string {
	return humanize.SI(ohms, "Ω")
}

// Split writes ohms as that many significant figures times a power of ten: 4700 in 3 figures is
// "470" and 1. It reports false if that cannot be done exactly, or ohms is not a positive number.
func Split(ohms float64, figures int) (string, int, bool) {
	if !(ohms > 0) || math.IsInf(ohms, 1) {
		return "", 0, false
	}

	// the shortest decimal form of the value, as 4.7e+03, gives its digits without rounding
	mantissa, exponent, _ := strings.Cut(strconv.FormatFloat(ohms, 'e', -1, 64), "e")
	digits := strings.Replace(mantissa, ".", "", 1)

	power, err := strconv.Atoi(exponent)
	if err != nil || len(digits) > figures {
		return "", 0, false
	}

	return digits + strings.Repeat("0", figures-len(digits)), power - (figures - 1), true
}

// Reading is what a marking states when taken from one end. A zero Tolerance or TCR means the
// marking states none.
type Reading struct {
	Ohms      float64 `json:"ohms"`
	Tolerance float64 `json:"tolerance,omitempty"` // ±%
	TCR       int     `json:"tcr,omitempty"`       // ppm/K
	// Reversed means the color bands were read in the opposite order to the one typed.
	Reversed bool `json:"reversed,omitempty"`
}
