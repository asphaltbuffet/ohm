// Package main is the entry point for the CLI
package main

import (
	"github.com/asphaltbuffet/sealeye"

	"github.com/asphaltbuffet/ohm/cmd"
)

func main() {
	sealeye.Main(cmd.NewApp())
}
