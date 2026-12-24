package smd_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/ohm/pkg/resistor/smd"
)

func TestEncode(t *testing.T) {
	t.Parallel()

	three := func(code string) smd.Code { return smd.Code{Code: code, Form: smd.ThreeDigit} }
	four := func(code string) smd.Code { return smd.Code{Code: code, Form: smd.FourDigit} }
	eia := func(code string) smd.Code { return smd.Code{Code: code, Form: smd.EIA96, Tolerance: 1} }

	tests := []struct {
		name      string
		ohms      float64
		tolerance float64
		want      []smd.Code
	}{
		{"all forms", 10000, 0, []smd.Code{three("103"), four("1002"), eia("01C")}},
		{"not an E96 value", 4700, 0, []smd.Code{three("472"), four("4701")}},
		{"mega", 2200000, 0, []smd.Code{three("225"), four("2204")}},
		{"three figures", 4750, 0, []smd.Code{four("4751"), eia("66B")}},
		{"no multiplier", 100, 0, []smd.Code{three("101"), four("1000"), eia("01A")}},
		{"R in the 4-digit code", 47, 0, []smd.Code{three("470"), four("47R0")}},
		{"R in both", 4.7, 0, []smd.Code{three("4R7"), four("4R70")}},
		{"leading R", 0.47, 0, []smd.Code{three("R47"), four("R470")}},
		{"too small for 3 digits", 0.005, 0, []smd.Code{four("R005")}},
		{"zero ohm", 0, 0, []smd.Code{three("000"), four("0000")}},
		{"1% keeps EIA-96", 10000, 1, []smd.Code{three("103"), four("1002"), eia("01C")}},
		{"other tolerances drop EIA-96", 10000, 5, []smd.Code{three("103"), four("1002")}},
		{"largest", 999e9, 0, []smd.Code{four("9999")}},
		{"too large", 1e12, 0, nil},
		{"too many figures", 4751.5, 0, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := smd.Encode(tt.ohms, tt.tolerance)
			assert.Equal(t, tt.want, got)

			for _, c := range got {
				reading, err := smd.Decode(c.Code)

				require.NoError(t, err)
				assert.InDelta(t, tt.ohms, reading.Ohms, 0, "code %s", c.Code)
			}
		})
	}
}
