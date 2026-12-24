// Package cmd contains all CLI commands used by the application.
package cmd

import (
	"github.com/asphaltbuffet/sealeye"

	"github.com/asphaltbuffet/ohm/cmd/calc"
)

// NewApp returns the ohm command-line program.
func NewApp() *sealeye.App {
	return &sealeye.App{
		Name:     "ohm",
		Short:    "ohm calculates the values of resistors",
		Commands: sealeye.Commands{calc.NewCommand()},
	}
}
