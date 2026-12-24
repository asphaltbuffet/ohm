package decode_test

import (
	"testing"

	"github.com/asphaltbuffet/sealeye/sealeyetest"
	"github.com/stretchr/testify/assert"

	"github.com/asphaltbuffet/ohm/cmd"
)

func TestDecode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		line       string
		wantCode   int
		wantStdout string
		wantStderr string // a part of it
	}{
		{"smd code", "decode 472", 0, "4.7 kΩ\n", ""},
		{"color bands", "decode yellow violet red", 0, "4.7 kΩ ±20%\n", ""},
		{"4-digit smd code", "decode 4701", 0, "4.7 kΩ\n", ""},
		{"smd code in parts", "decode 47 2", 2, "", "one argument"},
		{"color bands in one argument", "decode yevtrdgd", 0, "4.7 kΩ ±5%\n", ""},
		{"zero ohm color name", "decode black", 0, "0 Ω\n", ""},
		{"zero ohm color code", "decode bk", 0, "0 Ω\n", ""},
		{"color bands as two-letter codes", "decode ye vt rd", 0, "4.7 kΩ ±20%\n", ""},
		{"color bands in any case", "decode Yellow VT Red", 0, "4.7 kΩ ±20%\n", ""},
		{"color bands with tolerance", "decode yellow violet red gold", 0, "4.7 kΩ ±5%\n", ""},
		{"5-band states no tcr", "decode yellow violet black brown brown", 0, "4.7 kΩ ±1%\n", ""},
		{"6-band", "decode yellow violet black brown brown red", 0, "4.7 kΩ ±1% 50 ppm/K\n", ""},
		{"fractional tolerance", "decode yellow violet black brown green", 0, "4.7 kΩ ±0.5%\n", ""},
		{
			"6-band json",
			"decode --json yellow violet black brown brown red",
			0,
			"{\n  \"ohms\": 4700,\n  \"tolerance\": 1,\n  \"tcr\": 50\n}\n",
			"",
		},
		{"zero ohm smd code", "decode 000", 0, "0 Ω\n", ""},
		{"smd code with R", "decode 4R7", 0, "4.7 Ω\n", ""},
		{"no humanize", "decode -H 472", 0, "4700 Ω\n", ""},
		{"no humanize color bands", "decode --no-humanize yellow violet red", 0, "4700 Ω ±20%\n", ""},
		{"json", "decode --json 472", 0, "{\n  \"ohms\": 4700\n}\n", ""},
		{
			"json ignores humanize",
			"decode -H --json yellow violet red",
			0,
			"{\n  \"ohms\": 4700,\n  \"tolerance\": 20\n}\n",
			"",
		},
		{"invalid smd code", "decode 4k7", 1, "", `smd code "4k7": invalid input`},
		{"two-digit smd code", "decode 10", 1, "", `smd code "10": invalid input`},
		{"one letter", "decode x", 1, "", `unknown color "x"`},
		{"unknown single name", "decode teal", 1, "", `unknown color "teal"`},
		{"mistyped single name", "decode purpel", 1, "", `unknown color "purpel"`},
		{"separators in one argument", "decode ye-vt-rd", 1, "", `unknown color "ye-vt-rd"`},
		{"unknown joined code", "decode yevtzz", 1, "", `unknown color "zz"`},
		{"error lists accepted colors", "decode teal", 1, "", "blue (bu)"},
		{"one color that is not black", "decode gold", 1, "", "invalid length"},
		{"empty marking", `decode ""`, 1, "", `color bands "": invalid length`},
		{"unknown color", "decode yellow violet teal", 1, "", "unknown color"},
		{"no marking", "decode", 2, "", "<marking>"},
		{"removed axial flag", "decode --axial yellow violet red", 2, "", "unknown flag --axial"},
		{"removed smd flag", "decode --smd 472", 2, "", "unknown flag --smd"},
		{"removed calc command", "calc 472", 2, "", `unknown command "calc"`},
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
