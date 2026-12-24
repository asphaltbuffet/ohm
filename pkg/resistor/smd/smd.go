package smd

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/asphaltbuffet/ohm/pkg/resistor"
)

var ErrInvalidInput = errors.New("invalid input")

var (
	decimalCode = regexp.MustCompile(`^([0-9]+R[0-9]*|R[0-9]+)$`)
	digitCode   = regexp.MustCompile(`^[0-9]{3,4}$`)
)

var _ resistor.Resistor = new(Resistor)

type Resistor struct {
	Digits    float64          `json:"digits"`
	MultPower int              `json:"multiplier"`
	RType     resistor.Marking `json:"type"`
}

// New reads a 3-digit, 4-digit, R decimal or zero-ohm SMD code.
func New(s string) (*Resistor, error) {
	const precisionLength = 4

	var d float64
	var m int
	var err error

	t := resistor.SMDStandard

	switch {
	case s == "0", s == "00":
		// zero ohm, like 000 and 0000, which are read as digit codes

	case decimalCode.MatchString(s):
		d, err = strconv.ParseFloat(strings.Replace(s, "R", ".", 1), 64)

	case digitCode.MatchString(s):
		// the last digit is the power of ten, the ones before it are significant
		last := len(s) - 1

		if len(s) == precisionLength {
			t = resistor.SMDPrecision
		}

		d, err = strconv.ParseFloat(s[:last], 64)
		if err == nil {
			m, err = strconv.Atoi(s[last:])
		}

	default:
		err = ErrInvalidInput
	}

	if err != nil {
		return nil, fmt.Errorf("smd code %q: %w", s, err)
	}

	return &Resistor{Digits: d, MultPower: m, RType: t}, nil
}

func (r Resistor) Value() (float64, error) {
	return r.Digits * math.Pow10(r.MultPower), nil
}

func (r Resistor) Tolerance() float64 {
	// TODO: not implemented yet
	return 0
}

func (r Resistor) TCR() int {
	// TODO: not implemented yet
	return 0
}

func (r Resistor) Type() resistor.Marking {
	return r.RType
}
