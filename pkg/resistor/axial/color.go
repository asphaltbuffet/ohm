package axial

import (
	"strings"
)

// acceptedColors tells the user what GetColor reads.
const acceptedColors = "use a name or its code: black (bk), brown (bn), red (rd), orange (og), " +
	"yellow (ye), green (gn), blue (bu), violet or purple (vt, pu), grey or slate (gy), " +
	"white (wh), gold (gd), silver (sv), pink (pk)"

func GetColor(s string) BandColor {
	return map[string]BandColor{
		"bk":     Black,
		"black":  Black,
		"bn":     Brown,
		"brown":  Brown,
		"rd":     Red,
		"red":    Red,
		"og":     Orange,
		"orange": Orange,
		"ye":     Yellow,
		"yellow": Yellow,
		"gn":     Green,
		"green":  Green,
		"bu":     Blue,
		"blue":   Blue,
		"vt":     Violet,
		"violet": Violet,
		"pu":     Violet,
		"purple": Violet,
		"gy":     Grey,
		"grey":   Grey,
		"slate":  Grey,
		"wh":     White,
		"white":  White,
		"gd":     Gold,
		"gold":   Gold,
		"sv":     Silver,
		"silver": Silver,
		"pk":     Pink,
		"pink":   Pink,
	}[strings.ToLower(s)]
}
