// Package cmd contains all CLI commands used by the application.
package cmd

import (
	"github.com/asphaltbuffet/sealeye"
	"github.com/asphaltbuffet/sealeye/charmui"

	"github.com/asphaltbuffet/ohm/cmd/decode"
	"github.com/asphaltbuffet/ohm/cmd/encode"
)

// NewApp returns the ohm command-line program.
func NewApp() *sealeye.App {
	builtins := sealeye.DefaultBuiltins()
	builtins.Plain = sealeye.FlagName{Long: "no-color"}

	return &sealeye.App{
		UI:       charmui.New(),
		Builtins: &builtins,

		Name:  "ohm",
		Short: "ohm decodes and encodes resistor markings",
		// sealeye has no examples for an app, only for its commands
		Long: `ohm decodes and encodes resistor markings

Examples:
  ohm decode yellow violet red
  ohm encode 4.7k`,
		Commands: sealeye.Commands{decode.NewCommand(), encode.NewCommand()},
	}
}
