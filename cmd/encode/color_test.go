package encode_test

import (
	"testing"

	"github.com/asphaltbuffet/sealeye/sealeyetest"
	"github.com/stretchr/testify/assert"

	"github.com/asphaltbuffet/ohm/cmd"
)

// chip is a band name as a color block, in 256-palette colors.
func chip(fg, bg, name string) string {
	return "\x1b[38;5;" + fg + ";48;5;" + bg + "m " + name + " \x1b[0m"
}

func TestEncodeColor(t *testing.T) {
	t.Parallel()

	const codes = "472 (3-digit)\n4701 (4-digit)\n"

	colored := chip("16", "226", "yellow") + " " + chip("231", "91", "violet") + " " +
		chip("231", "160", "red") + " (±20%)\n" + codes
	plain := "yellow violet red (±20%)\n" + codes

	tests := []struct {
		name string
		line string
		opts []sealeyetest.Option
		want string
	}{
		{"terminal", "encode 4700 -t 20", []sealeyetest.Option{sealeyetest.Marked()}, colored},
		{"--no-color", "encode 4700 -t 20 --no-color", []sealeyetest.Option{sealeyetest.Marked()}, plain},
		{
			"NO_COLOR",
			"encode 4700 -t 20",
			[]sealeyetest.Option{sealeyetest.Marked(), sealeyetest.Env("NO_COLOR", "1")},
			plain,
		},
		{"not a terminal", "encode 4700 -t 20", nil, plain},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := sealeyetest.Run(t, cmd.NewApp(), tt.line, tt.opts...)

			assert.Zero(t, got.Code, got.Stderr)
			assert.Equal(t, tt.want, got.Stdout)
		})
	}
}
