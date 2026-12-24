package colorcode_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/ohm/pkg/resistor/colorcode"
)

func TestEncodeDefaultTolerances(t *testing.T) {
	t.Parallel()

	got, err := colorcode.Encode(4700, 0)

	require.NoError(t, err)
	assert.Equal(t, []colorcode.Marking{
		{Bands: []string{"yellow", "violet", "red", "gold"}, Tolerance: 5},
		{Bands: []string{"yellow", "violet", "black", "brown", "brown"}, Tolerance: 1},
	}, got)
}

func TestEncode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		ohms      float64
		tolerance float64
		want      []string // the bands of each marking
		wantErr   error
	}{
		{"3 bands at 20%", 4700, 20, []string{"yellow violet red"}, nil},
		{"chosen tolerance", 4700, 2, []string{"yellow violet red red", "yellow violet black brown red"}, nil},
		{"three figures need 5 bands", 4750, 0, []string{"yellow violet green brown brown"}, nil},
		{"zero ohm", 0, 0, []string{"black"}, nil},
		{"zero ohm with tolerance", 0, 1, []string{"black"}, nil},
		{"gold multiplier", 4.7, 20, []string{"yellow violet gold"}, nil},
		{"smallest with 2 figures", 0.01, 20, []string{"brown black pink"}, nil},
		{"smallest with 3 figures", 0.1, 0, []string{"brown black silver gold", "brown black black pink brown"}, nil},
		{"largest", 99e9, 20, []string{"white white white"}, nil},
		{"too small", 0.001, 0, nil, colorcode.ErrInexpressible},
		{"too large", 100e9, 20, nil, colorcode.ErrInexpressible},
		{"too many figures", 4751.5, 0, nil, colorcode.ErrInexpressible},
		{"too many figures for 3 bands", 4750, 20, nil, colorcode.ErrInexpressible},
		{"negative", -4700, 0, nil, colorcode.ErrInexpressible},
		{"unsupported tolerance", 4700, 7, nil, colorcode.ErrTolerance},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			markings, err := colorcode.Encode(tt.ohms, tt.tolerance)
			require.ErrorIs(t, err, tt.wantErr)

			var got []string

			for _, m := range markings {
				got = append(got, strings.Join(m.Bands, " "))

				readings, decodeErr := colorcode.Decode(m.Bands...)
				require.NoError(t, decodeErr)
				assert.InDelta(t, tt.ohms, readings[0].Ohms, tt.ohms*1e-9)
				assert.InDelta(t, m.Tolerance, readings[0].Tolerance, 0)
			}

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestTolerances(t *testing.T) {
	t.Parallel()

	assert.Equal(t, []float64{0.01, 0.02, 0.05, 0.1, 0.25, 0.5, 1, 2, 5, 10, 20}, colorcode.Tolerances())
}
