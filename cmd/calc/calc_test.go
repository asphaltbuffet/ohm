package calc_test

import (
	"testing"

	"github.com/asphaltbuffet/sealeye/sealeyetest"
	"github.com/stretchr/testify/assert"

	"github.com/asphaltbuffet/ohm/cmd"
)

func TestCalc(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		line       string
		wantCode   int
		wantStdout string
		wantStderr string // a part of it
	}{
		{"smd", "calc --smd 472", 0, "4.7 kΩ\n", ""},
		{"axial one code", "calc --axial yevtrdgd", 0, "4.7 kΩ\n", ""},
		{"axial color list", "calc -a yellow violet red gold", 0, "4.7 kΩ\n", ""},
		{"alias c", "c -s 472", 0, "4.7 kΩ\n", ""},
		{"alias calculate", "calculate -s 472", 0, "4.7 kΩ\n", ""},
		{"no humanize", "calc -s -H 472", 0, "4700 Ω\n", ""},
		{"json", "calc -s --json 472", 0, "{\n  \"ohms\": 4700\n}\n", ""},
		{"json ignores humanize", "calc -s -H --json 472", 0, "{\n  \"ohms\": 4700\n}\n", ""},
		{"invalid code", "calc -s 4k7", 1, "", "invalid syntax"},
		{"no code", "calc -s", 2, "", "<code>"},
		{"no type", "calc 472", 2, "", "--axial"},
		{"both types", "calc -a -s 472", 2, "", "--smd"},
		{"type turned off", "calc --smd=false 472", 2, "", "--axial or --smd"},
		{"removed flag", "calc -s --verbose 472", 2, "", "unknown flag --verbose"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := sealeyetest.Run(t, cmd.NewApp(), tt.line)

			assert.Equal(t, tt.wantCode, got.Code, got.Stderr)
			assert.Equal(t, tt.wantStdout, got.Stdout)

			if tt.wantStderr == "" {
				assert.Empty(t, got.Stderr)
			} else {
				assert.Contains(t, got.Stderr, tt.wantStderr)
			}
		})
	}
}
