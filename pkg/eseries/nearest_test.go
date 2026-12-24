package es_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	es "github.com/asphaltbuffet/ohm/pkg/eseries"
)

func TestNearest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		series func(int) float64
		ohms   float64
		want   []float64
	}{
		{"E24", es.E24, 5000, []float64{5100}},
		{"E96", es.E96, 5000, []float64{4990}},
		{"a member is its own nearest", es.E24, 4700, []float64{4700}},
		{"a fraction", es.E24, 0.5, []float64{0.51}},
		{"a fraction that is a member", es.E96, 0.475, []float64{0.475}},
		{"up to the next decade", es.E24, 9900, []float64{10000}},
		{"up to the next decade below one", es.E96, 0.99, []float64{1}},
		{"down to the last of a decade", es.E24, 9200, []float64{9100}},
		{"just over a decade", es.E24, 101e3, []float64{100e3}},
		{"halfway is both", es.E24, 4500, []float64{4300, 4700}},
		{"halfway across a decade is both", es.E3, 735, []float64{470, 1000}},
		{"zero has none", es.E24, 0, nil},
		{"too many figures has none", es.E24, 4751.5, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, es.Nearest(tt.series, tt.ohms))
		})
	}
}
