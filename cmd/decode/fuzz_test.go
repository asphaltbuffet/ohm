package decode_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/asphaltbuffet/sealeye/sealeyetest"
	"github.com/stretchr/testify/assert"

	"github.com/asphaltbuffet/ohm/cmd"
)

func FuzzDecode(f *testing.F) {
	for _, seed := range []string{
		"", "472", "4701", "000", "4R7", "R", "01C", "96F", "99999999999R",
		"black", "yellow violet red", "yevtrdgd", "gd rd vt ye", "ye vt bk bn bn rd",
		"bn bn bn bn bn bn bn", "-H 1", "--", "K\u212a",
	} {
		f.Add(seed)
	}

	// each space in the marking starts another argument
	f.Fuzz(func(t *testing.T, marking string) {
		args := strings.Split(marking, " ")
		for i := range args {
			args[i] = sealeyetest.Quote(args[i])
		}

		got := sealeyetest.Run(t, cmd.NewApp(), "decode --json "+strings.Join(args, " "))

		assert.Contains(t, []int{0, 1, 2}, got.Code, got.Stderr)

		// an argument may be a flag, such as --help, that prints text instead
		if got.Code == 0 && !strings.Contains(marking, "-") {
			assert.True(t, json.Valid([]byte(got.Stdout)), got.Stdout)
		}
	})
}
