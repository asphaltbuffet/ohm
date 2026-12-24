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

func TestDecode(t *testing.T) {
	t.Parallel()

	// R is the decimal point, not the EIA-96 multiplier that some tables give it: see 01R and 96R
	tests := map[string]float64{
		"0":    0,
		"00":   0,
		"000":  0,
		"0000": 0,
		"042":  400,
		"100":  10,
		"105":  1000000,
		"220":  22,
		"222":  2200,
		"334":  330000,
		"473":  47000,
		"4701": 4700,
		"4R7":  4.7,
		"R300": 0.3,
		"0R22": 0.22,
		"0R01": 0.01,
		"01R":  1,
		"96R":  96,
	}

	for code, want := range tests {
		got, err := smd.Decode(code)

		require.NoError(t, err, code)
		assert.Equal(t, resistor.Reading{Ohms: want}, got, code)
	}
}

func TestDecodeRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		s    string
	}{
		{"empty", ""},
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

			got, err := smd.Decode(tt.s)

			require.ErrorIs(t, err, smd.ErrInvalidInput)
			require.ErrorContains(t, err, strconv.Quote(tt.s))
			assert.Zero(t, got)
		})
	}
}

func TestDecodeEIA96(t *testing.T) {
	t.Parallel()

	got, err := smd.Decode("01C")

	require.NoError(t, err)
	assert.Equal(t, resistor.Reading{Ohms: 10_000, Tolerance: 1}, got)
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

func TestDecodeEIA96Indexes(t *testing.T) {
	t.Parallel()

	values := eia96Values()
	require.Len(t, values, 96)

	for i, want := range values {
		code := fmt.Sprintf("%02dA", i+1)

		got, err := smd.Decode(code)
		require.NoError(t, err, code)
		assert.InDelta(t, want, got.Ohms, 0, code)
	}
}

func TestDecodeEIA96Multipliers(t *testing.T) {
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

			got, err := smd.Decode(tt.code)
			require.NoError(t, err)
			assert.InDelta(t, tt.want, got.Ohms, 0)
		})
	}
}
