package cmd_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	cli "github.com/asphaltbuffet/ohm/cmd"
)

func TestNewCommand(t *testing.T) {
	t.Parallel()

	a := cli.RootCommand()
	require.NotNil(t, a)

	b := cli.RootCommand()
	require.NotNil(t, b)

	assert.NotSame(t, a, b)
}
