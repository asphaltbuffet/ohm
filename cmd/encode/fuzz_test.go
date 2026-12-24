package encode_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/asphaltbuffet/sealeye/sealeyetest"
	"github.com/stretchr/testify/assert"

	"github.com/asphaltbuffet/ohm/cmd"
)

func FuzzEncode(f *testing.F) {
	for _, seed := range []string{
		"", "0", "4700", "4.7k", "4k7", "R47", ".5", "1.01", "5k", "999G", "1000G", "0.0001",
		"-1", "--help", "NaN", "1e3",
	} {
		f.Add(seed, "")
		f.Add(seed, "20")
		f.Add(seed, "0.5")
	}

	f.Add("0", "-h")

	// an empty tolerance leaves the flag off
	f.Fuzz(func(t *testing.T, value, tolerance string) {
		line := "encode --json " + sealeyetest.Quote(value)
		if tolerance != "" {
			line += " --tolerance " + sealeyetest.Quote(tolerance)
		}

		got := sealeyetest.Run(t, cmd.NewApp(), line)

		assert.Contains(t, []int{0, 1, 2}, got.Code, got.Stderr)

		// either may be a flag, such as --help, that prints text instead
		if got.Code == 0 && !strings.HasPrefix(value, "-") && !strings.HasPrefix(tolerance, "-") {
			assert.True(t, json.Valid([]byte(got.Stdout)), got.Stdout)
		}
	})
}
