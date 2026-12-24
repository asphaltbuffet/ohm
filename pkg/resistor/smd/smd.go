// Package smd reads and writes the codes printed on surface-mount resistors.
package smd

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	es "github.com/asphaltbuffet/ohm/pkg/eseries"
	"github.com/asphaltbuffet/ohm/pkg/resistor"
)

var ErrInvalidInput = errors.New("invalid input")

// acceptedCodes tells the user what Decode reads.
const acceptedCodes = "use 3 or 4 digits (472), R as the decimal point (4R7), " +
	"or EIA-96, 01 to 96 then one of Z Y X S A B H C D E F in capitals (01C)"

var (
	decimalCode = regexp.MustCompile(`^([0-9]+R[0-9]*|R[0-9]+)$`)
	digitCode   = regexp.MustCompile(`^[0-9]{3,4}$`)
	// an E96 value index from 01 to 96, then a multiplier letter. R is not one of the letters here:
	// though some tables list it as another Y, a code ending in R is a decimal.
	eia96Code = regexp.MustCompile(`^(0[1-9]|[1-8][0-9]|9[0-6])([ZYXSABHCDEF])$`)
)

const (
	// the EIA-96 multiplier letters, each ten times the one before it, starting from 0.001.
	eia96Letters  = "ZYXABCDEF"
	eia96MinPower = -3
	// EIA-96 indexes run from 1 to the number of E96 values.
	eia96Count = 96
	// E96 values are between 1 and 10, and EIA-96 indexes stand for them times 100.
	eia96Scale = 100
	// EIA-96 is defined for 1% parts; the other SMD codes state no tolerance.
	eia96Tolerance = 1
)

// Decode returns the reading a 3-digit, 4-digit, EIA-96, R decimal or zero-ohm SMD code states.
func Decode(s string) (resistor.Reading, error) {
	var digits, tolerance float64
	var power int
	var err error

	switch {
	case s == "0", s == "00":
		// zero ohm, like 000 and 0000, which are read as digit codes

	case decimalCode.MatchString(s):
		digits, err = strconv.ParseFloat(strings.Replace(s, "R", ".", 1), 64)

	case digitCode.MatchString(s):
		// the last digit is the power of ten, the ones before it are significant
		last := len(s) - 1

		digits, err = strconv.ParseFloat(s[:last], 64)
		if err == nil {
			power, err = strconv.Atoi(s[last:])
		}

	case eia96Code.MatchString(s):
		tolerance = eia96Tolerance
		code := eia96Code.FindStringSubmatch(s)

		var index int

		index, err = strconv.Atoi(code[1])
		digits = math.Round(es.E96(index) * eia96Scale)
		// S and H are other letters for X and B
		letter := strings.NewReplacer("S", "X", "H", "B").Replace(code[2])
		power = strings.Index(eia96Letters, letter) + eia96MinPower

	default:
		err = ErrInvalidInput
	}

	if err != nil {
		// whatever went wrong, such as a value too large for a float, the code is not one to read
		return resistor.Reading{}, fmt.Errorf("smd code %q: %w: %s", s, ErrInvalidInput, acceptedCodes)
	}

	return resistor.Reading{Ohms: scale(digits, power), Tolerance: tolerance}, nil
}

// scale is digits times ten to the power. Dividing keeps fractions exact: 102 / 1000 is 0.102, but
// 102 * 0.001 may not be.
func scale(digits float64, power int) float64 {
	if power < 0 {
		return digits / math.Pow10(-power)
	}

	return digits * math.Pow10(power)
}
