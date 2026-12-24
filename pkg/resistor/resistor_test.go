package resistor_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/asphaltbuffet/ohm/pkg/resistor"
)

func TestSplit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		ohms       float64
		figures    int
		wantDigits string
		wantPower  int
		wantOK     bool
	}{
		{"padded", 4700, 3, "470", 1, true},
		{"exact", 4700, 2, "47", 2, true},
		{"fraction", 0.47, 2, "47", -2, true},
		{"one figure", 5, 3, "500", -2, true},
		{"too many figures", 4750, 2, "", 0, false},
		{"zero", 0, 2, "", 0, false},
		{"negative", -1, 2, "", 0, false},
		{"infinite", math.Inf(1), 2, "", 0, false},
		{"not a number", math.NaN(), 2, "", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			digits, power, ok := resistor.Split(tt.ohms, tt.figures)

			assert.Equal(t, tt.wantDigits, digits)
			assert.Equal(t, tt.wantPower, power)
			assert.Equal(t, tt.wantOK, ok)
		})
	}
}

func TestFormatOhms(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "4.99 kΩ", resistor.FormatOhms(4990))
	assert.Equal(t, "4.5 Ω", resistor.FormatOhms(4.5))
	assert.Equal(t, "470 mΩ", resistor.FormatOhms(0.47))
}
