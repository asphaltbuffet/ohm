package encode

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// luminance is the WCAG relative luminance of a color in the 256-color palette, from 16 up. The
// colors below 16 are left to the terminal's theme, so they have no fixed luminance.
func luminance(t *testing.T, index int) float64 {
	t.Helper()
	require.GreaterOrEqual(t, index, 16)

	linear := func(v int) float64 {
		c := float64(v) / 255
		if c <= 0.04045 {
			return c / 12.92
		}

		return math.Pow((c+0.055)/1.055, 2.4)
	}

	var r, g, b int
	if index >= 232 { // the grey ramp
		r = 8 + 10*(index-232)
		g, b = r, r
	} else { // the 6×6×6 cube
		levels := []int{0, 95, 135, 175, 215, 255}
		n := index - 16
		r, g, b = levels[n/36], levels[n/6%6], levels[n%6]
	}

	return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
}

func TestChipsAreReadable(t *testing.T) {
	t.Parallel()

	names := []string{
		"black", "brown", "red", "orange", "yellow", "green", "blue",
		"violet", "grey", "white", "gold", "silver", "pink",
	}

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, ok := chips[name]
			require.True(t, ok, "no chip")

			a, b := luminance(t, c.fg), luminance(t, c.bg)
			assert.GreaterOrEqual(t, (max(a, b)+0.05)/(min(a, b)+0.05), 4.5)
		})
	}
}
