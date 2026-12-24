package colorcode

// role is what the color at one position states.
type role int

const (
	zeroOhm role = iota // the lone black band of a 0 Ω resistor
	digit
	multiplier
	tolerance
	tcr
)

// noToleranceBand is the tolerance, as ±%, that the standard gives bands that state none.
const noToleranceBand = 20

// layout returns the role of each position, or false if there is no such number of bands.
// The 7-band layout, with a failure rate, is not implemented yet.
func layout(bands int) ([]role, bool) {
	roles, ok := map[int][]role{
		1: {zeroOhm},
		3: {digit, digit, multiplier},
		4: {digit, digit, multiplier, tolerance},
		5: {digit, digit, digit, multiplier, tolerance},
		6: {digit, digit, digit, multiplier, tolerance, tcr},
	}[bands]

	return roles, ok
}

// allows reports whether the color can have the role.
func (r role) allows(c color) bool {
	switch r {
	case zeroOhm:
		return c.digit == 0
	case digit:
		return c.digit != noDigit
	case multiplier:
		return true
	case tolerance:
		return c.tolerance != 0
	case tcr:
		return c.tcr != 0
	default:
		return false
	}
}

// colorNames returns the names of the colors that can have the role.
func (r role) colorNames() []string {
	var names []string

	for _, c := range colors {
		if r.allows(c) {
			names = append(names, c.name())
		}
	}

	return names
}

func (r role) String() string {
	return [...]string{"zero ohm", "digit", "multiplier", "tolerance", "TCR"}[r]
}
