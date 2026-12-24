package cmd_test

import (
	"testing"

	"github.com/asphaltbuffet/sealeye/sealeyetest"
	"github.com/stretchr/testify/assert"

	"github.com/asphaltbuffet/ohm/cmd"
)

func TestApp(t *testing.T) {
	t.Parallel()

	sealeyetest.Check(t, cmd.NewApp)
}

func TestHelpShowsExamples(t *testing.T) {
	t.Parallel()

	got := sealeyetest.Run(t, cmd.NewApp(), "--help")

	assert.Contains(t, got.Stdout, "Examples:\n  ohm decode yellow violet red\n  ohm encode 4.7k\n")
}
