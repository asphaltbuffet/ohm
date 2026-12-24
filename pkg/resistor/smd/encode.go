package smd

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Form is a way of writing an SMD code.
type Form string

// The forms Encode writes.
const (
	ThreeDigit Form = "3-digit"
	FourDigit  Form = "4-digit"
	EIA96      Form = "EIA-96"
)

// Code is an SMD code. A zero tolerance means the code states none.
type Code struct {
	Code      string  `json:"code"`
	Form      Form    `json:"form"`
	Tolerance float64 `json:"tolerance,omitempty"`
}

const (
	// the significant figures of the two digit codes.
	threeDigitFigures = 2
	fourDigitFigures  = 3
	// the largest power of ten a digit code can state, being a single digit.
	maxDigitPower = 9
)

// Encode returns the codes that state ohms exactly: 3-digit, 4-digit, then EIA-96. EIA-96 is
// left out unless tolerance is zero, for any, or the 1% that it states.
func Encode(ohms, tolerance float64) []Code {
	var codes []Code

	if code, ok := writeDigits(ohms, threeDigitFigures); ok {
		codes = append(codes, Code{Code: code, Form: ThreeDigit})
	}

	if code, ok := writeDigits(ohms, fourDigitFigures); ok {
		codes = append(codes, Code{Code: code, Form: FourDigit})
	}

	if tolerance == 0 || tolerance == eia96Tolerance {
		if code, ok := writeEIA96(ohms); ok {
			codes = append(codes, Code{Code: code, Form: EIA96, Tolerance: eia96Tolerance})
		}
	}

	return codes
}

// states reports whether code decodes to exactly ohms.
func states(code string, ohms float64) bool {
	reading, err := Decode(code)

	return err == nil && reading.Ohms == ohms
}

// writeDigits writes the code with the given number of significant figures: either those figures
// and a power of ten, or for a smaller value, the figures with R as the decimal point.
func writeDigits(ohms float64, figures int) (string, bool) {
	length := figures + 1

	if ohms == 0 {
		return strings.Repeat("0", length), true
	}

	lowest := math.Pow10(figures - 1)

	for power := range maxDigitPower + 1 {
		digits := math.Round(ohms / math.Pow10(power))
		if digits < lowest || digits >= lowest*10 {
			continue
		}

		if code := strconv.Itoa(int(digits)) + strconv.Itoa(power); states(code, ohms) {
			return code, true
		}
	}

	for places := 1; places <= figures; places++ {
		number := strings.TrimPrefix(strconv.FormatFloat(ohms, 'f', places, 64), "0")

		if code := strings.Replace(number, ".", "R", 1); len(code) == length && states(code, ohms) {
			return code, true
		}
	}

	return "", false
}

func writeEIA96(ohms float64) (string, bool) {
	for _, letter := range eia96Letters {
		for index := 1; index <= eia96Count; index++ {
			code := fmt.Sprintf("%02d%c", index, letter)
			if states(code, ohms) {
				return code, true
			}
		}
	}

	return "", false
}
