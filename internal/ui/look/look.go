// Package look is what the tiles and the table look like. The ivory and the walnut tiles, the felt and the dark wood
// are cut from pictures made by tools/looks.py; the rest is drawn here, in the hues the panel shows as they are.
package look

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg"
	"io/fs"

	"remarkablepro-common/ui/canvas"

	"inkdomino/internal/application"
)

//go:embed art
var art embed.FS

// The pictures, by what they are of.
const (
	ivory  = "ivory"
	walnut = "walnut"
	ebony  = "ebony"
	rim    = "rim"
	felt   = "felt"
	wood   = "wood"
)

var names = []string{ivory, walnut, ebony, rim, felt, wood}

// Style is how tiles are drawn and on what.
type Style struct {
	Look    application.Look
	Cloth   application.Cloth
	Figures bool // numbers instead of pips
}

// face is a tile as it is kept once it is drawn: its two numbers, first above or on the left, else its back.
type face struct {
	look          application.Look
	figures, back bool
	first, second int
	size          image.Point
}

type ground struct {
	cloth application.Cloth
	size  image.Point
	scale float64
}

// Art draws tiles and tables, keeping each it has made: one goroutine uses it.
type Art struct {
	fonts   *canvas.Fonts
	sheets  map[string]*image.RGBA
	faces   map[face]*image.RGBA
	grounds map[ground]*image.RGBA
	bare    bool // a picture is missing
}

// New reads the pictures. Where one cannot be read the error names it and the high contrast tiles on white, which
// need none, stand in for all of them.
func New(f *canvas.Fonts) (*Art, error) { return from(f, art) }

func from(f *canvas.Fonts, files fs.FS) (*Art, error) {
	a := &Art{fonts: f, sheets: map[string]*image.RGBA{}, faces: map[face]*image.RGBA{}, grounds: map[ground]*image.RGBA{}}
	var bad error
	for _, name := range names {
		data, err := fs.ReadFile(files, "art/"+name+".jpg")
		if err == nil {
			var img image.Image
			if img, _, err = image.Decode(bytes.NewReader(data)); err == nil {
				a.sheets[name] = image.NewRGBA(img.Bounds())
				draw.Draw(a.sheets[name], img.Bounds(), img, img.Bounds().Min, draw.Src)
			}
		}
		if err != nil {
			bad = errors.Join(bad, fmt.Errorf("the picture %s: %w", name, err))
		}
	}
	a.bare = bad != nil
	return a, bad
}

// can is the style asked for, else the one that needs no picture. High contrast is always on white.
func (a *Art) can(s Style) Style {
	if a.bare {
		s.Look = application.HighContrast
	}
	if s.Look == application.HighContrast {
		s.Cloth = application.White
	}
	return s
}

// Tile draws a tile face up in r, which is twice as long one way as the other: first above or on the left.
func (a *Art) Tile(c canvas.Canvas, r image.Rectangle, s Style, first, second int) {
	a.put(c, r, face{look: a.can(s).Look, figures: s.Figures, first: first, second: second, size: r.Size()})
}

// Back draws one face down.
func (a *Art) Back(c canvas.Canvas, r image.Rectangle, s Style) {
	a.put(c, r, face{look: a.can(s).Look, back: true, size: r.Size()})
}

func (a *Art) put(c canvas.Canvas, r image.Rectangle, f face) {
	img := a.faces[f]
	if img == nil {
		if img = image.NewRGBA(image.Rectangle{Max: f.size}); f.back {
			a.backed(img, f.look)
		} else {
			a.faced(img, f)
		}
		a.faces[f] = img
	}
	c.Picture(img, r)
}
