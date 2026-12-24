package smd_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/ohm/pkg/resistor"
	"github.com/asphaltbuffet/ohm/pkg/resistor/smd"
)

func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		s       string
		want    *smd.Resistor
		wantErr error
	}{
		{"empty", "", nil, smd.ErrInvalidInput},

		{"zero2", "00", &smd.Resistor{Digits: 0, MultPower: 0, RType: resistor.SMDStandard}, nil},
		{"zero", "0", &smd.Resistor{Digits: 0, MultPower: 0, RType: resistor.SMDStandard}, nil},
		{"zero3", "000", &smd.Resistor{Digits: 0, MultPower: 0, RType: resistor.SMDStandard}, nil},
		{"zero4", "0000", &smd.Resistor{Digits: 0, MultPower: 0, RType: resistor.SMDPrecision}, nil},
		{"leading zero", "042", &smd.Resistor{Digits: 4, MultPower: 2, RType: resistor.SMDStandard}, nil},

		// standard smd resistors (3-digit)
		{"334", "334", &smd.Resistor{Digits: 33, MultPower: 4, RType: resistor.SMDStandard}, nil},
		{"222", "222", &smd.Resistor{Digits: 22, MultPower: 2, RType: resistor.SMDStandard}, nil},
		{"473", "473", &smd.Resistor{Digits: 47, MultPower: 3, RType: resistor.SMDStandard}, nil},
		{"105", "105", &smd.Resistor{Digits: 10, MultPower: 5, RType: resistor.SMDStandard}, nil},
		// precision smd resistors (4-digit)
		{"4701", "4701", &smd.Resistor{Digits: 470, MultPower: 1, RType: resistor.SMDPrecision}, nil},
		// less than 100, but greater than 10
		{"100", "100", &smd.Resistor{Digits: 10, MultPower: 0, RType: resistor.SMDStandard}, nil},
		{"220", "220", &smd.Resistor{Digits: 22, MultPower: 0, RType: resistor.SMDStandard}, nil},
		// less than 10 (with radix)
		{"4R7", "4R7", &smd.Resistor{Digits: 4.7, MultPower: 0, RType: resistor.SMDStandard}, nil},
		{"R300", "R300", &smd.Resistor{Digits: 0.3, MultPower: 0, RType: resistor.SMDStandard}, nil},
		{"0R22", "0R22", &smd.Resistor{Digits: 0.22, MultPower: 0, RType: resistor.SMDStandard}, nil},
		{"0R01", "0R01", &smd.Resistor{Digits: 0.01, MultPower: 0, RType: resistor.SMDStandard}, nil},
		// R is the decimal point, not the EIA-96 multiplier that some tables give it
		{"01R", "01R", &smd.Resistor{Digits: 1, MultPower: 0, RType: resistor.SMDStandard}, nil},
		{"96R", "96R", &smd.Resistor{Digits: 96, MultPower: 0, RType: resistor.SMDStandard}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := smd.New(tt.s)

			require.ErrorIs(t, err, tt.wantErr)
			assert.EqualExportedValues(t, tt.want, got)
		})
	}
}

func TestNewRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		s    string
	}{
		{"one letter", "x"},
		{"letters", "abc"},
		{"one digit", "5"},
		{"two digits", "10"},
		{"five digits", "12345"},
		{"letter in 3 characters", "4k7"},
		{"letter as multiplier", "47x"},
		{"letter as 4th character", "470x"},
		{"sign", "-10"},
		{"decimal point", "4.7"},
		{"space", "47 "},
		{"R alone", "R"},
		{"two Rs", "4R7R"},
		{"exponent after R", "1R5e3"},
		{"EIA-96 index 00", "00C"},
		{"EIA-96 index 97", "97C"},
		{"EIA-96 index of one digit", "1C"},
		{"EIA-96 index of three digits", "001C"},
		{"EIA-96 unknown multiplier", "01G"},
		{"EIA-96 lowercase multiplier", "01c"},
		{"EIA-96 two multipliers", "01CC"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := smd.New(tt.s)

			require.ErrorIs(t, err, smd.ErrInvalidInput)
			require.ErrorContains(t, err, strconv.Quote(tt.s))
			assert.Nil(t, got)
		})
	}
}

func TestValue(t *testing.T) {
	t.Parallel()

	type args struct {
		digits float64
		mult   int
		t      resistor.Marking
	}

	tests := []struct {
		name    string
		args    args
		want    float64
		wantErr error
	}{
		// standard smd resistors (3-digit)
		{"334", args{digits: 33, mult: 4, t: resistor.SMDStandard}, 330_000, nil},
		{"222", args{digits: 22, mult: 2, t: resistor.SMDStandard}, 2_200, nil},
		{"473", args{digits: 47, mult: 3, t: resistor.SMDStandard}, 47_000, nil},
		{"105", args{digits: 10, mult: 5, t: resistor.SMDStandard}, 1_000_000, nil},
		// less than 100, but greater than 10
		{"100", args{digits: 10, mult: 0, t: resistor.SMDStandard}, 10, nil},
		{"220", args{digits: 22, mult: 0, t: resistor.SMDStandard}, 22, nil},
		// less than 10 (with radix)
		{"4R7", args{digits: 4.7, mult: 0, t: resistor.SMDStandard}, 4.7, nil},
		{"R300", args{digits: 0.3, mult: 0, t: resistor.SMDStandard}, 0.3, nil},
		{"0R22", args{digits: 0.22, mult: 0, t: resistor.SMDStandard}, 0.22, nil},
		{"0R01", args{digits: 0.01, mult: 0, t: resistor.SMDStandard}, 0.01, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := smd.Resistor{Digits: tt.args.digits, MultPower: tt.args.mult, RType: tt.args.t}
			got, err := r.Value()

			require.ErrorIs(t, err, tt.wantErr)
			assert.InEpsilon(t, tt.want, got, 0.00001)
		})
	}
}

func TestNewEIA96(t *testing.T) {
	t.Parallel()

	got, err := smd.New("01C")
	require.NoError(t, err)
	assert.Equal(t, resistor.SMDEIA96, got.Type())
	assert.InDelta(t, 1.0, got.Tolerance(), 0)

	v, err := got.Value()
	require.NoError(t, err)
	assert.InDelta(t, 10_000.0, v, 0)
}

// eia96Values are the values for indexes 01 to 96, ten to a row, as published at
// https://xdevs.com/guide/rescode/
func eia96Values() []float64 {
	return []float64{
		100, 102, 105, 107, 110, 113, 115, 118, 121, 124,
		127, 130, 133, 137, 140, 143, 147, 150, 154, 158,
		162, 165, 169, 174, 178, 182, 187, 191, 196, 200,
		205, 210, 215, 221, 226, 232, 237, 243, 249, 255,
		261, 267, 274, 280, 287, 294, 301, 309, 316, 324,
		332, 340, 348, 357, 365, 374, 383, 392, 402, 412,
		422, 432, 442, 453, 464, 475, 487, 499, 511, 523,
		536, 549, 562, 576, 590, 604, 619, 634, 649, 665,
		681, 698, 715, 732, 750, 768, 787, 806, 825, 845,
		866, 887, 909, 931, 953, 976,
	}
}

func TestNewEIA96Indexes(t *testing.T) {
	t.Parallel()

	values := eia96Values()
	require.Len(t, values, 96)

	for i, want := range values {
		code := fmt.Sprintf("%02dA", i+1)

		got, err := smd.New(code)
		require.NoError(t, err, code)

		v, err := got.Value()
		require.NoError(t, err, code)
		assert.InDelta(t, want, v, 0, code)
	}
}

func TestNewEIA96Multipliers(t *testing.T) {
	t.Parallel()

	// index 02 is 102, so these show that fractions come out exact
	tests := []struct {
		code string
		want float64
	}{
		{"02Z", 0.102},
		{"02Y", 1.02},
		{"02X", 10.2},
		{"02S", 10.2},
		{"02A", 102},
		{"02B", 1_020},
		{"02H", 1_020},
		{"02C", 10_200},
		{"02D", 102_000},
		{"02E", 1_020_000},
		{"02F", 10_200_000},
	}

	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			t.Parallel()

			got, err := smd.New(tt.code)
			require.NoError(t, err)

			v, err := got.Value()
			require.NoError(t, err)
			assert.InDelta(t, tt.want, v, 0)
		})
	}
}
