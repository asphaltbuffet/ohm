package decode_test

import (
	"strings"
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
		{"color bands", "decode yellow violet red", 0, "4.7 kΩ ±20%\n270 kΩ ±20% (bands reversed)\n", ""},
		{"4-digit smd code", "decode 4701", 0, "4.7 kΩ\n", ""},
		{"smd code in parts", "decode 47 2", 2, "", "one argument"},
		{"color bands in one argument", "decode yevtrdgd", 0, "4.7 kΩ ±5%\n", ""},
		{"zero ohm color name", "decode black", 0, "0 Ω\n", ""},
		{"zero ohm color code", "decode bk", 0, "0 Ω\n", ""},
		{"color bands as two-letter codes", "decode ye vt rd", 0, "4.7 kΩ ±20%\n270 kΩ ±20% (bands reversed)\n", ""},
		{"color bands in any case", "decode Yellow VT Red", 0, "4.7 kΩ ±20%\n270 kΩ ±20% (bands reversed)\n", ""},
		{
			"orange tolerance",
			"decode brown black black brown orange",
			0,
			"1 kΩ ±0.05%\n310 Ω ±1% (bands reversed)\n",
			"",
		},
		{"color bands with tolerance", "decode yellow violet red gold", 0, "4.7 kΩ ±5%\n", ""},
		{
			"5-band states no tcr",
			"decode yellow violet black brown brown",
			0,
			"4.7 kΩ ±1%\n1.1 GΩ ±0.02% (bands reversed)\n",
			"",
		},
		{
			"6-band",
			"decode yellow violet black brown brown red",
			0,
			"4.7 kΩ ±1% 50 ppm/K\n211 Ω ±0.1% 25 ppm/K (bands reversed)\n",
			"",
		},
		{
			"fractional tolerance",
			"decode yellow violet black brown green",
			0,
			"4.7 kΩ ±0.5%\n5.1 GΩ ±0.02% (bands reversed)\n",
			"",
		},
		{
			"6-band json",
			"decode --json yellow violet black brown brown red",
			0,
			"{\n  \"ohms\": 4700,\n  \"tolerance\": 1,\n  \"tcr\": 50,\n  \"reversed_reading\": {\n    \"ohms\": 211,\n    \"tolerance\": 0.1,\n    \"tcr\": 25,\n    \"reversed\": true\n  }\n}\n",
			"",
		},
		{
			"valid from either end",
			"decode brown black red brown",
			0,
			"1 kΩ ±1%\n12 Ω ±1% (bands reversed)\n",
			"",
		},
		{"only valid reversed", "decode gold red violet yellow", 0, "4.7 kΩ ±5% (bands reversed)\n", ""},
		{
			"only valid reversed json",
			"decode --json gold red violet yellow",
			0,
			"{\n  \"ohms\": 4700,\n  \"tolerance\": 5,\n  \"reversed\": true\n}\n",
			"",
		},
		{"same both ways", "decode brown black brown", 0, "100 Ω ±20%\n", ""},
		{"same both ways with tolerance", "decode red red red red", 0, "2.2 kΩ ±2%\n", ""},
		{"zero ohm smd code", "decode 000", 0, "0 Ω\n", ""},
		{"smd code with R", "decode 4R7", 0, "4.7 Ω\n", ""},
		{"eia-96 code", "decode 01C", 0, "10 kΩ ±1%\n", ""},
		{"eia-96 json", "decode --json 01C", 0, "{\n  \"ohms\": 10000,\n  \"tolerance\": 1\n}\n", ""},
		{"invalid eia-96 code", "decode 97C", 1, "", `smd code "97C": invalid input`},
		{"no humanize", "decode -H 472", 0, "4700 Ω\n", ""},
		{
			"no humanize color bands",
			"decode --no-humanize yellow violet red",
			0,
			"4700 Ω ±20%\n270000 Ω ±20% (bands reversed)\n",
			"",
		},
		{"json", "decode --json 472", 0, "{\n  \"ohms\": 4700\n}\n", ""},
		{
			"json ignores humanize",
			"decode -H --json yellow violet red",
			0,
			"{\n  \"ohms\": 4700,\n  \"tolerance\": 20,\n  \"reversed_reading\": {\n    \"ohms\": 270000,\n    \"tolerance\": 20,\n    \"reversed\": true\n  }\n}\n",
			"",
		},
		{"invalid smd code", "decode 4k7", 1, "", `smd code "4k7": invalid input`},
		{"two-digit smd code", "decode 10", 1, "", `smd code "10": invalid input`},
		{"one letter", "decode x", 1, "", `unknown color "x"`},
		{"unknown single name", "decode teal", 1, "", `unknown color "teal"`},
		{"mistyped single name", "decode purpel", 1, "", `unknown color "purpel"`},
		{"separators in one argument", "decode ye-vt-rd", 1, "", `unknown color "ye-vt-rd"`},
		{"separators say how to type bands", "decode ye-vt-rd", 1, "", "put a space between bands, without quotes"},
		{
			"quoted bands say how to type them",
			`decode "yellow violet red"`,
			1,
			"",
			"put a space between bands, without quotes",
		},
		{"unknown joined code", "decode yevtzz", 1, "", `unknown color "zz"`},
		{"error lists accepted colors", "decode teal", 1, "", "blue (bu)"},
		{
			"one color that is not black",
			"decode gold",
			1,
			"",
			"got 1, use 3 to 6 bands, or a single black band for 0 Ω",
		},
		{
			"empty marking",
			`decode ""`,
			1,
			"",
			`color bands "": invalid length: got 0, use 3 to 6 bands, or a single black band for 0 Ω`,
		},
		{"unknown color", "decode yellow violet teal", 1, "", "unknown color"},
		{
			"bad smd code says what is accepted",
			"decode 01c",
			1,
			"",
			`smd code "01c": invalid input: use 3 or 4 digits (472), R as the decimal point (4R7), ` +
				`or EIA-96, 01 to 96 then one of Z Y X S A B H C D E F in capitals (01C)`,
		},
		{"smd value too large", "decode " + strings.Repeat("9", 400) + "R", 1, "", "invalid input: use 3 or 4 digits"},
		{"mistyped color with a digit", "decode ye11ow", 1, "", "color names and codes have no digits"},
		{"digit in one of several bands", "decode yellow violet rd2", 2, "", `"rd2" has a digit`},
		{
			"color that no end accepts",
			"decode gold red red pink",
			1,
			"",
			`band 1 "gold" cannot be a digit: use black, brown, red, orange, yellow, green, blue, violet, grey, white`,
		},
		{
			"wrong band count says what is accepted",
			"decode red red",
			1,
			"",
			`color bands "red red": invalid length: got 2, use 3 to 6 bands, or a single black band for 0 Ω`,
		},
		{
			"neither end valid reports the typed tolerance",
			"decode rd rd og PK",
			1,
			"",
			`band 4 "pink" cannot be a tolerance: use brown, red, orange, yellow, green, blue, violet, grey, ` +
				`gold, silver`,
		},
		{
			"neither end valid reports the typed first band",
			"decode pink red red gold",
			1,
			"",
			`band 1 "pink" cannot be a digit: use black, brown, red, orange, yellow, green, blue, violet, ` +
				`grey, white`,
		},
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

func TestDecodeHelpMentionsEIA96(t *testing.T) {
	t.Parallel()

	got := sealeyetest.Run(t, cmd.NewApp(), "decode --help")

	assert.Equal(t, 0, got.Code, got.Stderr)
	assert.Contains(t, got.Stdout, "EIA-96")
}
