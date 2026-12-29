// Package theme holds the colours of the painted tiles and tables. Every mark of the app is in the pure hues of the
// shared theme; these belong to pictures.
package theme

import (
	"image/color"

	"remarkablepro-common/ui/theme"
)

// What the tiles and their backs are painted with.
var (
	IvoryPip  = Of(28, 20, 16)
	IvoryRim  = Of(150, 116, 74)
	Shine     = Of(84, 74, 68)
	WalnutRim = Of(214, 176, 116)
	WalnutPip = Of(240, 222, 178)
	WalnutCut = Of(30, 12, 6)
	Gold      = Of(196, 152, 70)
	// Brass is a pin from its edge to its light.
	Brass = [3]color.RGBA{Of(120, 82, 24), Of(216, 170, 76), Of(255, 236, 176)}
)

// Hues are the pips of the plain look, a colour for each number.
var Hues = [7]color.RGBA{1: theme.Red, 2: theme.Blue, 3: theme.Green, 4: theme.Purple, 5: theme.Orange, 6: theme.Cyan}

// The shadows of a table along its frame.
var (
	FeltShadow = Of(6, 48, 32)
	WoodShadow = Of(20, 8, 4)
)

// Of is a colour that nothing shows through.
func Of(r, g, b uint8) color.RGBA { return color.RGBA{r, g, b, 255} }

// Through is one that lets what is under it through; r, g and b are already weighed with a.
func Through(r, g, b, a uint8) color.RGBA { return color.RGBA{r, g, b, a} }
