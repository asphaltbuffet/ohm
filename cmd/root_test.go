package cmd_test

import (
	"testing"

	"github.com/asphaltbuffet/sealeye/sealeyetest"

	"github.com/asphaltbuffet/ohm/cmd"
)

func TestApp(t *testing.T) {
	t.Parallel()

	sealeyetest.Check(t, cmd.NewApp)
}
