package resistor

type Marking int

// The axial markings equal their number of bands.
const (
	UnknownMarking Marking = iota
	AxialStd1Band
	_ // there is no 2-band marking
	AxialStd3Band
	AxialStd4Band
	AxialStd5Band
	AxialStd6Band
	AxialStd7Band
	SMDStandard
	SMDPrecision
	SMDEIA96
	SMDIndustrial
	SMDMilR11
	SMDMilR39008
)

type Format int

const (
	UnknownFormat Format = iota
	Axial
	SMD
)

type Resistor interface {
	Value() (float64, error)
	Tolerance() float64
	TCR() int
	Type() Marking
}
