package encode_test

import (
	"testing"

	"github.com/asphaltbuffet/sealeye/sealeyetest"
	"github.com/stretchr/testify/assert"

	"github.com/asphaltbuffet/ohm/cmd"
)

func TestEncode(t *testing.T) {
	t.Parallel()

	const both = "yellow violet red gold (±5%)\nyellow violet black brown brown (±1%)\n"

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
		{"R as decimal point", "encode 4R7 -t 20", 0, "yellow violet gold (±20%)\n", ""},
		{"leading R", "encode R47 -t 20", 0, "yellow violet silver (±20%)\n", ""},
		{"mega", "encode 1M -t 20", 0, "brown black green (±20%)\n", ""},
		{"giga", "encode 1G -t 20", 0, "brown black grey (±20%)\n", ""},
		{"tolerance", "encode 4700 --tolerance 20", 0, "yellow violet red (±20%)\n", ""},
		{"zero ohm", "encode 0", 0, "black\n", ""},
		{"only 5 bands can", "encode 4k75", 0, "yellow violet green brown brown (±1%)\n", ""},
		{
			"json",
			"encode --json 4k7 --tolerance 20",
			0,
			"{\n  \"markings\": [\n    {\n      \"bands\": [\n        \"yellow\",\n        \"violet\",\n        \"red\"\n      ],\n      \"tolerance\": 20\n    }\n  ]\n}\n",
			"",
		},
		{
			"zero ohm json",
			"encode --json 0",
			0,
			"{\n  \"markings\": [\n    {\n      \"bands\": [\n        \"black\"\n      ]\n    }\n  ]\n}\n",
			"",
		},
		{"unsupported tolerance", "encode 4700 -t 7", 2, "", "0.05, 0.1, 0.25, 0.5, 1, 2, 3, 4, 5, 10, 20"},
		{"not a value", "encode red", 1, "", `value "red": not a resistance`},
		{"milli is not mega", "encode 4m7", 1, "", "not a resistance"},
		{"two prefixes", "encode 4k7k", 1, "", "not a resistance"},
		{"negative", "encode -- -1", 1, "", "not a resistance"},
		{"not a number", "encode NaN", 1, "", "not a resistance"},
		{
			"inexpressible",
			"encode 4751.5",
			1,
			"",
			`value "4751.5": more significant figures than color bands can state`,
		},
		{"inexpressible in 3 bands", "encode 4750 -t 20", 1, "", "no 3-band marking states this value exactly"},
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
