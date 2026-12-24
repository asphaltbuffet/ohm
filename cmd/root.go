// Package cmd contains all CLI commands used by the application.
package cmd

import (
	"github.com/asphaltbuffet/sealeye"

	"github.com/asphaltbuffet/ohm/cmd/decode"
	"github.com/asphaltbuffet/ohm/cmd/encode"
)

// NewApp returns the ohm command-line program.
func NewApp() *sealeye.App {
	return &sealeye.App{
		Name:     "ohm",
		Short:    "ohm decodes and encodes resistor markings",
		Commands: sealeye.Commands{decode.NewCommand(), encode.NewCommand()},
	}
}
