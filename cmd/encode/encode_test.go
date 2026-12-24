package encode_test

import (
	"strings"
	"testing"

	"github.com/asphaltbuffet/sealeye/sealeyetest"
	"github.com/stretchr/testify/assert"

	"github.com/asphaltbuffet/ohm/cmd"
)

func TestEncode(t *testing.T) {
	t.Parallel()

	const (
		codes = "472 (3-digit)\n4701 (4-digit)\n"
		both  = "yellow violet red gold (±5%)\nyellow violet black brown brown (±1%)\n" + codes
	)

	tests := []struct {
		name       string
		line       string
		wantCode   int
		wantStdout string
		wantStderr string // a part of it
	}{
		{"plain number", "encode 4700", 0, both, ""},
		{"si prefix", "encode 4.7k", 0, both, ""},
		{"prefix as decimal point", "encode 4k7", 0, both, ""},
		{"capital k", "encode 4K7", 0, both, ""},
		{"R as decimal point", "encode 4R7 -t 20", 0, "yellow violet gold (±20%)\n4R7 (3-digit)\n4R70 (4-digit)\n", ""},
		{"leading R", "encode R47 -t 20", 0, "yellow violet silver (±20%)\nR47 (3-digit)\nR470 (4-digit)\n", ""},
		{"mega", "encode 1M -t 20", 0, "brown black green (±20%)\n105 (3-digit)\n1004 (4-digit)\n", ""},
		{"giga", "encode 1G -t 20", 0, "brown black grey (±20%)\n108 (3-digit)\n1007 (4-digit)\n", ""},
		{"tolerance", "encode 4700 --tolerance 20", 0, "yellow violet red (±20%)\n" + codes, ""},
		{"zero ohm", "encode 0", 0, "black\n000 (3-digit)\n0000 (4-digit)\n", ""},
		{
			"only 5 bands can",
			"encode 4k75",
			0,
			"yellow violet green brown brown (±1%)\n4751 (4-digit)\n66B (EIA-96, ±1%)\n",
			"",
		},
		{
			"json",
			"encode --json 4k7 --tolerance 20",
			0,
			"{\n  \"ohms\": 4700,\n  \"color_bands\": [\n    {\n      \"bands\": [\n        \"yellow\",\n        \"violet\",\n        \"red\"\n      ],\n      \"tolerance\": 20\n    }\n  ],\n  \"smd\": [\n    {\n      \"code\": \"472\",\n      \"form\": \"3-digit\"\n    },\n    {\n      \"code\": \"4701\",\n      \"form\": \"4-digit\"\n    }\n  ]\n}\n",
			"",
		},
		{
			"zero ohm json",
			"encode --json 0",
			0,
			"{\n  \"ohms\": 0,\n  \"color_bands\": [\n    {\n      \"bands\": [\n        \"black\"\n      ]\n    }\n  ],\n  \"smd\": [\n    {\n      \"code\": \"000\",\n      \"form\": \"3-digit\"\n    },\n    {\n      \"code\": \"0000\",\n      \"form\": \"4-digit\"\n    }\n  ]\n}\n",
			"",
		},
		{"unsupported tolerance", "encode 4700 -t 7", 2, "", "0.01, 0.02, 0.05, 0.1, 0.25, 0.5, 1, 2, 5, 10, 20"},
		{
			"grey tolerance",
			"encode 4700 -t 0.01",
			0,
			"yellow violet red grey (±0.01%)\nyellow violet black brown grey (±0.01%)\n" + codes,
			"",
		},
		{
			"yellow tolerance",
			"encode 4700 -t 0.02",
			0,
			"yellow violet red yellow (±0.02%)\nyellow violet black brown yellow (±0.02%)\n" + codes,
			"",
		},
		{
			"orange tolerance",
			"encode 4700 -t 0.05",
			0,
			"yellow violet red orange (±0.05%)\nyellow violet black brown orange (±0.05%)\n" + codes,
			"",
		},
		{"legacy 3% is rejected", "encode 4700 -t 3", 2, "", "0.01, 0.02, 0.05"},
		{"legacy 4% is rejected", "encode 4700 -t 4", 2, "", "0.01, 0.02, 0.05"},
		{"not a value", "encode red", 1, "", `value "red": not a resistance`},
		{"milli is not mega", "encode 4m7", 1, "", "not a resistance"},
		{"two prefixes", "encode 4k7k", 1, "", "not a resistance"},
		{"negative", "encode -- -1", 1, "", "not a resistance"},
		{"not a number", "encode NaN", 1, "", "not a resistance"},
		{
			"bad value says what is accepted",
			"encode 4,7k",
			1,
			"",
			`value "4,7k": not a resistance: type ohms as 4700, with a prefix k, M or G (4.7k), ` +
				"or with the prefix or R as the decimal point (4k7, 4R7)",
		},
		{
			"inexpressible",
			"encode 4751.5",
			1,
			"",
			`value "4751.5": more significant figures than a marking can state`,
		},
		{
			"EIA-96",
			"encode 10k -t 1",
			0,
			"brown black orange brown (±1%)\nbrown black black red brown (±1%)\n103 (3-digit)\n1002 (4-digit)\n01C (EIA-96, ±1%)\n",
			"",
		},
		{"only a code can", "encode 4750 -t 20", 0, "4751 (4-digit)\n", ""},
		{
			"only a code can json",
			"encode --json 4750 -t 20",
			0,
			"{\n  \"ohms\": 4750,\n  \"smd\": [\n    {\n      \"code\": \"4751\",\n      \"form\": \"4-digit\"\n    }\n  ]\n}\n",
			"",
		},
		{
			"not a standard value",
			"encode 5k",
			0,
			"green black red gold (±5%)\ngreen black black brown brown (±1%)\n502 (3-digit)\n5001 (4-digit)\n" +
				"5 kΩ is not a standard value (E24 or E192)\nnearest E24: 5.1 kΩ\nnearest E96: 4.99 kΩ\nnearest E192: 4.99 kΩ\n",
			"",
		},
		{
			"not a standard value json",
			"encode --json 5k -t 20",
			0,
			"{\n  \"ohms\": 5000,\n  \"color_bands\": [\n    {\n      \"bands\": [\n        \"green\",\n        \"black\",\n        \"red\"\n      ],\n      \"tolerance\": 20\n    }\n  ],\n  \"smd\": [\n    {\n      \"code\": \"502\",\n      \"form\": \"3-digit\"\n    },\n    {\n      \"code\": \"5001\",\n      \"form\": \"4-digit\"\n    }\n  ],\n  \"non_standard\": {\n    \"ohms\": 5000,\n    \"nearest_e24\": [\n      5100\n    ],\n    \"nearest_e96\": [\n      4990\n    ],\n    \"nearest_e192\": [\n      4990\n    ]\n  }\n}\n",
			"",
		},
		{
			"halfway between two standard values",
			"encode 4R5 -t 20",
			0,
			"yellow green gold (±20%)\n4R5 (3-digit)\n4R50 (4-digit)\n" +
				"4.5 Ω is not a standard value (E24 or E192)\nnearest E24: 4.3 Ω or 4.7 Ω\nnearest E96: 4.53 Ω\nnearest E192: 4.48 Ω\n",
			"",
		},
		{
			"E192-only value is noted",
			"encode 1.01",
			0,
			"brown black brown silver brown (±1%)\n1R01 (4-digit)\n" +
				"1.01 Ω is an E192 value, usually sold only at ±0.5% or tighter\n",
			"",
		},
		{
			"E192-only value is noted at a tight tolerance",
			"encode 1.01 -t 0.5",
			0,
			"brown black brown silver green (±0.5%)\n1R01 (4-digit)\n1.01 Ω is an E192 value, usually sold only at ±0.5% or tighter\n",
			"",
		},
		{
			"E192-only value json",
			"encode --json 1.01",
			0,
			"{\n  \"ohms\": 1.01,\n  \"color_bands\": [\n    {\n      \"bands\": [\n        \"brown\",\n        \"black\",\n        \"brown\",\n        \"silver\",\n        \"brown\"\n      ],\n      \"tolerance\": 1\n    }\n  ],\n  \"smd\": [\n    {\n      \"code\": \"1R01\",\n      \"form\": \"4-digit\"\n    }\n  ],\n  \"e192_only\": true\n}\n",
			"",
		},
		{
			"halfway between two E192 values",
			"encode 1.03",
			0,
			"brown black orange silver brown (±1%)\n1R03 (4-digit)\n1.03 Ω is not a standard value (E24 or E192)\nnearest E24: 1 Ω\nnearest E96: 1.02 Ω\nnearest E192: 1.02 Ω or 1.04 Ω\n",
			"",
		},
		{
			"E24 value that is not in E192 is standard",
			"encode 4.3 -t 20",
			0,
			"yellow orange gold (±20%)\n4R3 (3-digit)\n4R30 (4-digit)\n",
			"",
		},
		{"too small to tell from zero", "encode 0." + strings.Repeat("0", 349) + "1", 1, "", "not a resistance"},
		{"nothing can", "encode 1000G", 1, "", "no 4- or 5-band marking states this value exactly"},
		{
			"out of range says what bands state",
			"encode 0.0001",
			1,
			"",
			"no 4- or 5-band marking states this value exactly: " +
				"they state 0, 2 figures from 10 mΩ to 99 GΩ, or 3 figures from 100 mΩ to 999 GΩ",
		},
		{
			"out of range for 3 bands",
			"encode 1000G -t 20",
			1,
			"",
			"no 3-band marking states this value exactly: it states 0, or 2 figures from 10 mΩ to 99 GΩ",
		},
		{"too many figures says how many are accepted", "encode 1234", 1, "", "use at most 3, as in 4750 or 4.75k"},
		{"not rounded to fit", "encode 4700.0000000000001", 1, "", "more significant figures"},
		{"not rounded to fit with a prefix", "encode 4k7000000000000000001", 1, "", "more significant figures"},
		{"trailing zeros are not figures", "encode 4700.000000000000000", 0, both, ""},
		{"leading zeros are not figures", "encode 004.700k", 0, both, ""},
		{"no value", "encode", 2, "", "<value>"},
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
