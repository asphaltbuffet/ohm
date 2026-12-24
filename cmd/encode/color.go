package encode

import "fmt"

// chip is how a band is shown on a terminal that may have color: its name on its own color.
type chip struct{ fg, bg int }

// The colors are from the 256-color palette, from 16 up, which terminal themes leave alone. Each
// chip sets its own foreground and background, so it reads the same on a light or a dark terminal.
const (
	ink   = 16  // black text
	paper = 231 // white text
)

//nolint:gochecknoglobals // reference table
var chips = map[string]chip{
	"black":  {paper, ink},
	"brown":  {paper, 94},
	"red":    {paper, 160},
	"orange": {ink, 208},
	"yellow": {ink, 226},
	"green":  {paper, 28},
	"blue":   {paper, 26},
	"violet": {paper, 91},
	"grey":   {ink, 244},
	"white":  {ink, paper},
	"gold":   {ink, 178},
	"silver": {ink, 250},
	"pink":   {ink, 218},
}

// paintBand returns the band's name as a chip, or as it is if it has no color.
func paintBand(name string) string {
	c, ok := chips[name]
	if !ok {
		return name
	}

	return fmt.Sprintf("\x1b[38;5;%d;48;5;%dm %s \x1b[0m", c.fg, c.bg, name)
}
