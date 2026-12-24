// Package calc is the command that calculates a resistor's value.
package calc

import (
	"context"
	"fmt"
	"io"

	"github.com/asphaltbuffet/sealeye"
	"github.com/dustin/go-humanize"

	"github.com/asphaltbuffet/ohm/pkg/resistor"
	"github.com/asphaltbuffet/ohm/pkg/resistor/axial"
	"github.com/asphaltbuffet/ohm/pkg/resistor/smd"
)

type input struct {
	Codes      []string
	Axial      bool
	SMD        bool
	NoHumanize bool
}

// Result is the value of a resistor.
type Result struct {
	Ohms float64 `json:"ohms"`

	noHumanize bool
}

// WriteText prints the value, with an SI prefix unless the user turned that off.
func (r Result) WriteText(w io.Writer) error {
	text := humanize.SI(r.Ohms, "Ω")
	if r.noHumanize {
		text = humanize.Ftoa(r.Ohms) + " Ω"
	}

	_, err := fmt.Fprintln(w, text)

	return err
}

// NewCommand returns the calc command.
func NewCommand() sealeye.CommandOrGroup {
	return &sealeye.Command[input, Result]{
		Name:     "calc",
		Aliases:  []string{"c", "calculate"},
		Short:    "calculate resistance value",
		Examples: []string{"calc --smd 472", "calc --axial yellow violet red gold"},
		Input: func(b *sealeye.Binder, in *input) {
			b.Form(sealeye.Args(&in.Codes, "code"))
			b.Flag(&in.Axial, "axial", "a", "axial resistors")
			b.Flag(&in.SMD, "smd", "s", "SMD resistors")
			b.Flag(&in.NoHumanize, "no-humanize", "H", "do not use SI units (e.g. 4700 instead of 4.7k)")
			b.Exclusive("axial", "smd")
			b.AtLeastOne("axial", "smd")
		},
		Validate: validate,
		Run:      run,
	}
}

// validate catches --smd=false, which names a type without choosing it.
func validate(in *input) error {
	if !in.Axial && !in.SMD {
		return sealeye.Usagef("one of --axial or --smd must be on")
	}

	return nil
}

func run(_ context.Context, _ *sealeye.IO, in input) (Result, error) {
	var (
		r   resistor.Resistor
		err error
	)

	if in.SMD {
		r, err = smd.New(in.Codes[0])
	} else {
		r, err = axial.New(in.Codes...)
	}

	if err != nil {
		return Result{}, err
	}

	v, err := r.Value()
	if err != nil {
		return Result{}, err
	}

	return Result{Ohms: v, noHumanize: in.NoHumanize}, nil
}
