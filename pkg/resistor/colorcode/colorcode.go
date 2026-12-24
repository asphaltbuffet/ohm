// Package colorcode knows what each color states at each position among a resistor's color bands.
package colorcode

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/asphaltbuffet/ohm/pkg/resistor"
)

var (
	ErrBandCodeLength = errors.New("invalid length")
	ErrBandColor      = errors.New("unknown color")
	ErrBandPosition   = errors.New("invalid color at position")
)

// Decode returns the readings the bands state. Bands are typed in order, as names or two-letter
// codes, or as one argument of joined codes. Case does not matter.
//
// The typed order comes first. Bands that are also valid from the other end, and differ that way, have a
// second, reversed reading; bands that are only valid from the other end have just that one.
func Decode(bands ...string) ([]resistor.Reading, error) {
	if len(bands) == 1 {
		bands = split(bands[0])
	}

	typed, err := parse(bands)
	if err != nil {
		return nil, err
	}

	reversed := slices.Clone(typed)
	slices.Reverse(reversed)

	var readings []resistor.Reading

	first, typedErr := read(typed)
	if typedErr == nil {
		readings = append(readings, first)

		if sameColors(typed, reversed) {
			return readings, nil
		}
	}

	second, reversedErr := read(reversed)
	if reversedErr == nil {
		second.Reversed = true
		readings = append(readings, second)
	}

	// report the typed order, so that the band numbers are the user's
	if len(readings) == 0 {
		return nil, typedErr
	}

	return readings, nil
}

// split reads a lone argument as one color name, or else as joined two-letter codes. Text that is
// mostly not codes is a mistyped name: it stays whole, so the error can name it.
func split(s string) []string {
	const codeLength = 2

	if s == "" {
		return nil
	}

	if _, ok := lookup(s); ok || len(s)%codeLength != 0 {
		return []string{s}
	}

	var tokens []string

	known := 0

	for i := 0; i < len(s); i += codeLength {
		token := s[i : i+codeLength]
		tokens = append(tokens, token)

		if _, ok := lookup(token); ok {
			known++
		}
	}

	if known*codeLength <= len(tokens) {
		return []string{s}
	}

	return tokens
}

func parse(tokens []string) ([]color, error) {
	bands := make([]color, 0, len(tokens))

	for _, token := range tokens {
		c, ok := lookup(token)
		if !ok {
			accepted := acceptedColors()
			if strings.ContainsAny(token, " -,_/") {
				accepted = "put a space between bands, without quotes, or join their codes (yevtrd); " + accepted
			}

			return nil, fmt.Errorf("%w %q: %s", ErrBandColor, token, accepted)
		}

		bands = append(bands, c)
	}

	return bands, nil
}

// base is what each significant figure is multiplied by to make room for the next.
const base = 10

// read reads the bands in the order given.
func read(bands []color) (resistor.Reading, error) {
	roles, ok := layout(len(bands))
	if !ok {
		return resistor.Reading{}, lengthError(len(bands))
	}

	var reading resistor.Reading

	for i, c := range bands {
		if !roles[i].allows(c) {
			// a lone band that is not black is too few bands, not a color out of place
			if roles[i] == zeroOhm {
				return resistor.Reading{}, lengthError(len(bands))
			}

			return resistor.Reading{}, fmt.Errorf("%w: band %d %q cannot be a %s: use %s",
				ErrBandPosition, i+1, c.name(), roles[i], strings.Join(roles[i].colorNames(), ", "))
		}

		switch roles[i] {
		case zeroOhm:
		case digit:
			reading.Ohms = reading.Ohms*base + float64(c.digit)
		case multiplier:
			reading.Ohms *= c.multiplier
		case tolerance:
			reading.Tolerance = c.tolerance
		case tcr:
			reading.TCR = c.tcr
		}
	}

	if len(roles) > 1 && !slices.Contains(roles, tolerance) {
		reading.Tolerance = noToleranceBand
	}

	return reading, nil
}

func lengthError(count int) error {
	return fmt.Errorf("%w: got %d, use 3 to 6 bands, or a single black band for 0 Ω", ErrBandCodeLength, count)
}

func sameColors(a, b []color) bool {
	return slices.EqualFunc(a, b, func(x, y color) bool { return x.codes[0] == y.codes[0] })
}
