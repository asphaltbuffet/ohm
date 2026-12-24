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
	// E96 values are between 1 and 10, and EIA-96 indexes stand for them times 100.
	eia96Scale = 100
)

var _ resistor.Resistor = new(Resistor)

type Resistor struct {
	Digits    float64          `json:"digits"`
	MultPower int              `json:"multiplier"`
	RType     resistor.Marking `json:"type"`
}

// New reads a 3-digit, 4-digit, EIA-96, R decimal or zero-ohm SMD code.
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

	case eia96Code.MatchString(s):
		t = resistor.SMDEIA96
		code := eia96Code.FindStringSubmatch(s)

		var index int

		index, err = strconv.Atoi(code[1])
		d = math.Round(es.E96(index) * eia96Scale)
		// S and H are other letters for X and B
		letter := strings.NewReplacer("S", "X", "H", "B").Replace(code[2])
		m = strings.Index(eia96Letters, letter) + eia96MinPower

	default:
		err = ErrInvalidInput
	}

	if err != nil {
		return nil, fmt.Errorf("smd code %q: %w", s, err)
	}

	return &Resistor{Digits: d, MultPower: m, RType: t}, nil
}

func (r Resistor) Value() (float64, error) {
	// dividing keeps fractions exact: 102 / 1000 is 0.102, but 102 * 0.001 may not be
	if r.MultPower < 0 {
		return r.Digits / math.Pow10(-r.MultPower), nil
	}

	return r.Digits * math.Pow10(r.MultPower), nil
}

func (r Resistor) Tolerance() float64 {
	// EIA-96 is defined for 1% parts; the other SMD codes state no tolerance
	if r.RType == resistor.SMDEIA96 {
		return 1
	}

	return 0
}

func (r Resistor) TCR() int {
	// TODO: not implemented yet
	return 0
}

func (r Resistor) Type() resistor.Marking {
	return r.RType
}
