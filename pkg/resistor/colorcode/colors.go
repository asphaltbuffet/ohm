package colorcode

import (
	"fmt"
	"slices"
	"strings"
)

// noDigit marks a color that cannot be a significant figure. Black's digit is 0.
const noDigit = -1

// color is what one color states in each role it can have. A zero tolerance or tcr means the
// color cannot have that role; every color can be a multiplier.
type color struct {
	names      []string // full names
	codes      []string // two-letter codes, the usual one first
	digit      int
	multiplier float64
	tolerance  float64 // ±%
	tcr        int     // ppm/K
}

//nolint:gochecknoglobals // reference table
var colors = []color{
	{[]string{"black"}, []string{"bk"}, 0, 1, 0, 250},
	{[]string{"brown"}, []string{"bn"}, 1, 10, 1, 100},
	{[]string{"red"}, []string{"rd"}, 2, 100, 2, 50},
	{[]string{"orange"}, []string{"og"}, 3, 1_000, 3, 15},
	{[]string{"yellow"}, []string{"ye"}, 4, 10_000, 4, 25},
	{[]string{"green"}, []string{"gn"}, 5, 100_000, 0.5, 20},
	{[]string{"blue"}, []string{"bu"}, 6, 1_000_000, 0.25, 10},
	{[]string{"violet", "purple"}, []string{"vt", "pu"}, 7, 10_000_000, 0.1, 5},
	{[]string{"grey", "slate"}, []string{"gy"}, 8, 100_000_000, 0.05, 1},
	{[]string{"white"}, []string{"wh"}, 9, 1_000_000_000, 0, 0},
	{[]string{"gold"}, []string{"gd"}, noDigit, 0.1, 5, 0},
	{[]string{"silver"}, []string{"sv"}, noDigit, 0.01, 10, 0},
	{[]string{"pink"}, []string{"pk"}, noDigit, 0.001, 0, 0},
}

// lookup returns the color with the given code or name, in any case.
func lookup(s string) (color, bool) {
	s = strings.ToLower(s)

	for _, c := range colors {
		if slices.Contains(c.codes, s) || slices.Contains(c.names, s) {
			return c, true
		}
	}

	return color{}, false
}

// acceptedColors tells the user what lookup reads.
func acceptedColors() string {
	spellings := make([]string, 0, len(colors))
	for _, c := range colors {
		spellings = append(spellings,
			fmt.Sprintf("%s (%s)", strings.Join(c.names, " or "), strings.Join(c.codes, ", ")))
	}

	return "use a name or its code: " + strings.Join(spellings, ", ")
}
