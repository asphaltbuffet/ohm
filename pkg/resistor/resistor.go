// Package resistor holds what the ways of marking a resistor have in common.
package resistor

// Reading is what a marking states when taken from one end. A zero Tolerance or TCR means the
// marking states none.
type Reading struct {
	Ohms      float64 `json:"ohms"`
	Tolerance float64 `json:"tolerance,omitempty"` // ±%
	TCR       int     `json:"tcr,omitempty"`       // ppm/K
	// Reversed means the color bands were read in the opposite order to the one typed.
	Reversed bool `json:"reversed,omitempty"`
}
