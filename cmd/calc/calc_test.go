package calc_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/ohm/cmd/calc"
)

func TestNewCommand(t *testing.T) {
	t.Parallel()

	a := calc.NewCommand()
	require.NotNil(t, a)

	b := calc.NewCommand()
	require.NotNil(t, b)

	assert.NotSame(t, a, b)
}
