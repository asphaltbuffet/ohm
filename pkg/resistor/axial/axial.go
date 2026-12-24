package axial

import (
	"errors"
	"fmt"
	"slices"

	"github.com/asphaltbuffet/ohm/pkg/resistor"
)

const (
	Axial1Band int = iota + 1 // 0 Ω resistors are single black band
	Axial3Band int = iota + 2
	Axial4Band
	Axial5Band
	Axial6Band
	// Axial7Band (6-band with failure rate) is not implemented yet.
)

// Resistor is an axial resistor with color bands to represent its value.
type Resistor struct {
	// IsReversed from input order.
	IsReversed bool `json:"reversed"`
	// Bands is the color bands on the resistor.
	Bands []Band `json:"bands"`
}

var (
	ErrBandCodeLength = errors.New("invalid length")
	ErrBandColor      = errors.New("unknown color")
	ErrBandPosition   = errors.New("invalid color at position")
)

var _ resistor.Resistor = new(Resistor)

func New(ss ...string) (*Resistor, error) {
	var (
		tokens []string
		err    error
	)

	if len(ss) == 1 {
		tokens = bandTokens(ss[0])
	} else {
		tokens = ss
	}

	if tokens == nil {
		return nil, ErrBandCodeLength
	}

	bands, err := convertToBands(tokens) // this only validates inputs are colors
	if err != nil {
		return nil, err
	}

	rev := false

	// if order is invalid, reverse the order and try again
	if v := validateBandOrder(bands); v != nil {
		rev = !rev
		slices.Reverse(bands)

		revErr := validateBandOrder(bands)
		if revErr != nil {
			return nil, errors.Join(revErr)
		}
	}

	return &Resistor{IsReversed: rev, Bands: bands}, nil
}

// Reverse returns the resistor read from its other end. It reports false when that end gives no
// second reading: the bands are invalid that way, or read the same both ways.
func (r Resistor) Reverse() (*Resistor, bool) {
	bands := slices.Clone(r.Bands)
	slices.Reverse(bands)

	if slices.Equal(bands, r.Bands) || validateBandOrder(bands) != nil {
		return nil, false
	}

	return &Resistor{IsReversed: !r.IsReversed, Bands: bands}, true
}

// bandTokens reads a lone argument as one color name, or else as joined two-letter codes. Text
// that is mostly not codes is a mistyped name: it stays whole, so the error can name it.
func bandTokens(s string) []string {
	if s == "" {
		return nil
	}

	if GetColor(s) != None {
		return []string{s}
	}

	tokens := Tokenize(s)
	colors := 0

	for _, t := range tokens {
		if GetColor(t) != None {
			colors++
		}
	}

	if colors*2 <= len(tokens) {
		return []string{s}
	}

	return tokens
}

func convertToBands(tokens []string) ([]Band, error) {
	var bands []Band
	for _, token := range tokens {
		c := GetColor(token)
		if c == None {
			return nil, fmt.Errorf("%w %q: %s", ErrBandColor, token, acceptedColors)
		}

		bands = append(bands, ColorToBand(c))
	}

	return bands, nil
}

func Tokenize(s string) []string {
	var tokens []string

	// string must have an even number of characters
	if len(s)%2 != 0 {
		return nil
	}

	// We assume that the colors are 2-character codes or full color names.
	for i := 0; i < len(s); i += 2 {
		tokens = append(tokens, s[i:i+2])
	}

	return tokens
}

// Validate checks if the band code is valid.
func (r Resistor) Validate() error {
	return validateBandOrder(r.Bands)
}

// Value calculates the resistance of the band code in ohms.
func (r Resistor) Value() (float64, error) {
	if err := r.Validate(); err != nil {
		return 0, err
	}

	switch len(r.Bands) {
	case Axial1Band:
		return 0, nil

	case Axial3Band, Axial4Band:
		return (r.Bands[0].SigFig*10 + r.Bands[1].SigFig) * r.Bands[2].Multiplier, nil

	case Axial5Band, Axial6Band:
		return (r.Bands[0].SigFig*100 + r.Bands[1].SigFig*10 + r.Bands[2].SigFig) * r.Bands[3].Multiplier,
			nil

	default:
		// we've already validated the band count; this should never happen
		panic("invalid band code")
	}
}

// TCR returns the temperature coefficient of resistance in ppm/K, or 0 if the bands state none.
func (r Resistor) TCR() int {
	// only the 6th band states a TCR
	if len(r.Bands) != Axial6Band {
		return 0
	}

	return r.Bands[5].TCR
}

func (r Resistor) Type() resistor.Marking {
	return resistor.Marking(len(r.Bands))
}

// Tolerance of the resistor value as ±%, or 0 if the bands state none.
func (r Resistor) Tolerance() float64 {
	switch len(r.Bands) {
	case Axial3Band:
		// no tolerance band means ±20% by the standard
		return DefaultTolerance
	case Axial4Band:
		return r.Bands[3].Tolerance
	case Axial5Band, Axial6Band:
		return r.Bands[4].Tolerance
	default:
		return 0
	}
}

func validateBandOrder(b []Band) error {
	l := len(b)

	switch {
	case l == 1 && b[0].Code == "BK": // 0 Ω resistors are single black band
		// this is a valid 0 Ω resistor
		return nil
	case l < Axial3Band, l > Axial6Band:
		return fmt.Errorf("validate %v: %w", b, ErrBandCodeLength)

	case b[0].SigFig == Invalid:
		return fmt.Errorf("%q as digit: %w", b[0].Code, ErrBandPosition)

	case b[1].SigFig == Invalid:
		return fmt.Errorf("%q as digit: %w", b[1].Code, ErrBandPosition)

	// any color can be used for band 3 if it's a multiplier, but
	// 5/6 band resistors have a 3rd significant figure band
	case l >= Axial5Band && b[2].SigFig == Invalid:
		return fmt.Errorf("%q as digit: %w", b[2].Code, ErrBandPosition)

	case l == Axial4Band && b[3].Tolerance == Invalid:
		return fmt.Errorf("%q as tolerance: %w", b[3].Code, ErrBandPosition)

	case l >= Axial5Band && b[4].Tolerance == Invalid:
		return fmt.Errorf("%q as tolerance: %w", b[4].Code, ErrBandPosition)

	case l >= Axial6Band && b[5].TCR == Invalid:
		return fmt.Errorf("%q as TCR: %w", b[5].Code, ErrBandPosition)

	default:
		return nil
	}
}
