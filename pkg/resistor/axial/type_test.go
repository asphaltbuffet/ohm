package axial_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/ohm/pkg/resistor"
	"github.com/asphaltbuffet/ohm/pkg/resistor/axial"
)

func TestResistor_Type(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		bands []string
		want  resistor.Marking
	}{
		{"1 band", []string{"bk"}, resistor.AxialStd1Band},
		{"3 band", []string{"ye", "vt", "rd"}, resistor.AxialStd3Band},
		{"4 band", []string{"ye", "vt", "rd", "gd"}, resistor.AxialStd4Band},
		{"5 band", []string{"ye", "vt", "bk", "bn", "bn"}, resistor.AxialStd5Band},
		{"6 band", []string{"ye", "vt", "bk", "bn", "bn", "rd"}, resistor.AxialStd6Band},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r, err := axial.New(tt.bands...)
			require.NoError(t, err)

			assert.Equal(t, tt.want, r.Type())
		})
	}
}
