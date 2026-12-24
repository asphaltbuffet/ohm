package colorcode_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/ohm/pkg/resistor"
	"github.com/asphaltbuffet/ohm/pkg/resistor/colorcode"
)

func TestDecode(t *testing.T) {
	t.Parallel()

	type readings = []resistor.Reading

	tests := []struct {
		name   string
		bands  string // split on spaces into the arguments
		want   readings
		wantIs error
	}{
		{"zero ohm", "BK", readings{{}}, nil},
		{"3 bands", "rd rd og", readings{
			{Ohms: 22_000, Tolerance: 20},
			{Ohms: 3_200, Tolerance: 20, Reversed: true},
		}, nil},
		{"3 bands, gold multiplier", "rd rd gd", readings{{Ohms: 2.2, Tolerance: 20}}, nil},
		{"3 bands, black first", "bk rd rd", readings{
			{Ohms: 200, Tolerance: 20},
			{Ohms: 22, Tolerance: 20, Reversed: true},
		}, nil},
		{"4 bands", "rd rd og gd", readings{{Ohms: 22_000, Tolerance: 5}}, nil},
		{"4 bands, gold multiplier", "rd rd gd gd", readings{{Ohms: 2.2, Tolerance: 5}}, nil},
		{"5 bands", "rd rd og og gd", readings{{Ohms: 223_000, Tolerance: 5}}, nil},
		{"6 bands", "ye vt bk bn bn rd", readings{
			{Ohms: 4_700, Tolerance: 1, TCR: 50},
			{Ohms: 211, Tolerance: 0.1, TCR: 25, Reversed: true},
		}, nil},
		{"same both ways", "bn bk bn", readings{{Ohms: 100, Tolerance: 20}}, nil},
		{"joined codes", "BKBUBKSVSV", readings{{Ohms: 0.6, Tolerance: 10}}, nil},
		{"only valid reversed", "SVSVBKBUBK", readings{{Ohms: 0.6, Tolerance: 10, Reversed: true}}, nil},
		{"separate codes", "BK BU BK SV SV", readings{{Ohms: 0.6, Tolerance: 10}}, nil},
		{"joined SR codes", "bkbubkSrsR", readings{{Ohms: 0.6, Tolerance: 10}}, nil},
		{"separate SR codes", "bk bu bk sr SR", readings{{Ohms: 0.6, Tolerance: 10}}, nil},

		{"no bands", "", nil, colorcode.ErrBandCodeLength},
		{"one band that is not black", "gd", nil, colorcode.ErrBandCodeLength},
		{"two bands", "bn bk", nil, colorcode.ErrBandCodeLength},
		{"seven bands", "bn bn bn bn bn bn bn", nil, colorcode.ErrBandCodeLength},
		{"one character", "B", nil, colorcode.ErrBandColor},
		{"odd length", "BKB", nil, colorcode.ErrBandColor},
		{"unknown code", "ZZ", nil, colorcode.ErrBandColor},
		{"bad first digit", "gd rd gd", nil, colorcode.ErrBandPosition},
		{"bad second digit", "rd gd rd", nil, colorcode.ErrBandPosition},
		{"bad first digit of 4", "gd rd og gd", nil, colorcode.ErrBandPosition},
		{"bad third digit", "rd rd pk og gd", nil, colorcode.ErrBandPosition},
		{"bad 4-band tolerance", "rd rd og pk", nil, colorcode.ErrBandPosition},
		{"bad 5-band tolerance", "rd rd og og pk", nil, colorcode.ErrBandPosition},
		{"bad tcr", "rd rd og og gd pk", nil, colorcode.ErrBandPosition},
		{"joined codes, bad position", "BKBUPKSVSV", nil, colorcode.ErrBandPosition},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := colorcode.Decode(strings.Split(tt.bands, " ")...)

			require.ErrorIs(t, err, tt.wantIs)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestDecodeNoArguments(t *testing.T) {
	t.Parallel()

	_, err := colorcode.Decode()

	require.ErrorIs(t, err, colorcode.ErrBandCodeLength)
}

// Every color's spellings and multiplier, shown after the digits 1 and 0.
func TestDecodeColorNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		names []string
		want  float64
	}{
		{[]string{"black", "bk"}, 10},
		{[]string{"brown", "bn"}, 100},
		{[]string{"red", "rd"}, 1_000},
		{[]string{"orange", "og"}, 10_000},
		{[]string{"yellow", "ye"}, 100_000},
		{[]string{"green", "gn"}, 1_000_000},
		{[]string{"blue", "bu"}, 10_000_000},
		{[]string{"violet", "vt", "purple", "pu"}, 100_000_000},
		{[]string{"grey", "gy", "slate"}, 1_000_000_000},
		{[]string{"white", "wh"}, 10_000_000_000},
		{[]string{"gold", "gd"}, 1},
		{[]string{"silver", "sr", "sv"}, 0.1},
		{[]string{"pink", "pk"}, 0.01},
	}

	for _, tt := range tests {
		for _, name := range tt.names {
			for _, typed := range []string{name, strings.ToUpper(name)} {
				got, err := colorcode.Decode("brown", "black", typed)

				require.NoError(t, err, typed)
				assert.InEpsilon(t, tt.want, got[0].Ohms, 1e-9, typed)
			}
		}
	}
}

func TestDecodeTolerances(t *testing.T) {
	t.Parallel()

	tests := map[string]float64{
		"bn": 1,
		"rd": 2,
		"og": 0.05,
		"ye": 0.02,
		"gn": 0.5,
		"bu": 0.25,
		"vt": 0.1,
		"gy": 0.01,
		"gd": 5,
		"sr": 10,
		"sv": 10,
	}

	for color, want := range tests {
		got, err := colorcode.Decode("bn", "bk", "bk", color)

		require.NoError(t, err, color)
		assert.InDelta(t, want, got[0].Tolerance, 0, color)
	}
}

func TestDecodeTCRs(t *testing.T) {
	t.Parallel()

	tests := map[string]int{
		"bk": 250, "bn": 100, "rd": 50, "og": 15, "ye": 25, "gn": 20, "bu": 10, "vt": 5, "gy": 1,
	}

	for color, want := range tests {
		got, err := colorcode.Decode("bn", "bk", "bk", "bk", "bn", color)

		require.NoError(t, err, color)
		assert.Equal(t, want, got[0].TCR, color)
	}
}

func TestDecodeErrorListsAcceptedColors(t *testing.T) {
	t.Parallel()

	_, err := colorcode.Decode("teal")

	require.ErrorContains(t, err, `"teal"`)
	require.ErrorContains(t, err, "violet or purple (vt, pu)")
	require.ErrorContains(t, err, "grey or slate (gy)")
	require.ErrorContains(t, err, "silver (sr, sv)")
}
