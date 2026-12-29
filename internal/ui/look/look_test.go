package look

import (
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"remarkablepro-common/ui/canvas"

	"inkdomino/internal/application"
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/tiles"
)

func fonts(t *testing.T) *canvas.Fonts {
	t.Helper()
	f, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func whole(t *testing.T) *Art {
	t.Helper()
	a, err := New(fonts(t))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// sides are how long the short side of a tile is on the pages, from the smallest on a table to the largest in a hand.
var sides = []int{50, 60, 70, 80, 90, 96, 100, 110, 120, 140, 160, 180}

// alone is one tile on a page of its own size.
func alone(a *Art, s Style, first, second int, size image.Point) *image.RGBA {
	c := canvas.NewWhite(a.fonts, size.X, size.Y)
	a.Tile(c, c.Img.Rect, s, first, second)
	return c.Img
}

// marked tells the pixels of a pip from its ground, in each look.
func marked(l application.Look, c color.RGBA) bool {
	grey := int(color.GrayModel.Convert(c).(color.Gray).Y)
	switch l {
	case application.Ivory:
		return grey < 90
	case application.Walnut:
		return grey > 180
	case application.Colour:
		return grey < 128
	}
	return min(c.R, c.G, c.B) < 128
}

// spots counts the separate marks in a part of a picture, whatever is smaller than least left out.
func spots(img *image.RGBA, r image.Rectangle, l application.Look, least int) (n int) {
	seen := map[image.Point]bool{}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			todo, size := []image.Point{{X: x, Y: y}}, 0
			for len(todo) > 0 {
				p := todo[len(todo)-1]
				todo = todo[:len(todo)-1]
				if !p.In(r) || seen[p] || !marked(l, img.RGBAAt(p.X, p.Y)) {
					continue
				}
				seen[p] = true
				size++
				for _, d := range []image.Point{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
					todo = append(todo, p.Add(d))
				}
			}
			if size >= least {
				n++
			}
		}
	}
	return n
}

// FR-150 and FR-151: every tile of every look, both ways round and at every size, has as many pips as its number.
func TestCountingThePips(t *testing.T) {
	t.Parallel()
	const room, small = .40, .004 // of the side of half a tile: how far round its middle pips lie; the least of one
	for l := range application.Looks {
		t.Run(fmt.Sprint(l), func(t *testing.T) {
			t.Parallel()
			a := whole(t)
			for _, k := range sides {
				for _, size := range []image.Point{{X: k, Y: 2 * k}, {X: 2 * k, Y: k}} {
					for _, tile := range tiles.All.Tiles() {
						img := alone(a, Style{Look: l}, int(tile.Low), int(tile.High), size)
						for i, want := range []int{int(tile.Low), int(tile.High)} {
							mid := image.Pt(k/2, k/2+i*k)
							if size.X > size.Y {
								mid = image.Pt(k/2+i*k, k/2)
							}
							d := int(room * float64(k))
							if got := spots(img, image.Rect(mid.X-d, mid.Y-d, mid.X+d, mid.Y+d), l, max(3, int(small*float64(k*k)))); got != want {
								t.Errorf("look %d, %v at %v: %d pips, want %d", l, tile, size, got, want)
							}
						}
					}
				}
			}
		})
	}
}

// FR-152: the back of a tile is the same whatever its face.
func TestOneBack(t *testing.T) {
	t.Parallel()
	a := whole(t)
	size := image.Pt(96, 192)
	for l := range application.Looks {
		var first *image.RGBA
		for _, tile := range tiles.All.Tiles() {
			alone(a, Style{Look: l}, int(tile.Low), int(tile.High), size) // whatever was drawn before leaves no trace
			c := canvas.NewWhite(a.fonts, size.X, size.Y)
			a.Back(c, c.Img.Rect, Style{Look: l})
			if first == nil {
				first = c.Img
			}
			if !slices.Equal(c.Img.Pix, first.Pix) {
				t.Errorf("look %d: the back of %v differs", l, tile)
			}
		}
	}
}

// FR-154: numbers take the place of pips, each inside its half with room round it.
func TestNumbers(t *testing.T) {
	t.Parallel()
	a := whole(t)
	for _, k := range sides {
		with := alone(a, Style{Look: application.Colour, Figures: true}, 6, 3, image.Pt(k, 2*k))
		bare := alone(a, Style{Look: application.Colour}, 0, 0, image.Pt(k, 2*k))
		var box image.Rectangle
		for y := range k * 2 {
			for x := range k {
				if with.RGBAAt(x, y) != bare.RGBAAt(x, y) && y < k {
					box = box.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		if in := image.Rect(0, 0, k, k).Inset(k / 12); box.Dy() < k/2 || !box.In(in) {
			t.Errorf("at %d px a number is at %v", k, box)
		}
	}
}

// some is a short line on a table.
func some(a *Art, s Style) *image.RGBA {
	l := line.New(false)
	for _, t := range []tiles.Tile{tiles.Of(1, 4), tiles.Of(4, 4), tiles.Of(4, 6)} {
		l = l.Put(t, line.Right)
	}
	c := canvas.NewWhite(a.fonts, 1530, 1130)
	a.Board(c, c.Img.Rect, 1, s, Shown{Line: l, Last: true})
	return c.Img
}

// FR-155: a tile stands out from every table it can lie on, by grey alone.
func TestATileStandsOut(t *testing.T) {
	t.Parallel()
	const apart = 60
	a := whole(t)
	for l := range application.Looks {
		for cloth := range application.Cloths {
			s := a.can(Style{Look: l, Cloth: cloth})
			ground := a.ground(ground{s.Cloth, image.Pt(400, 400), 1})
			under := int(color.GrayModel.Convert(ground.RGBAAt(200, 200)).(color.Gray).Y)
			img := alone(a, s, 0, 0, image.Pt(100, 200))
			lightest, darkest := 0, 255
			for x := range 50 { // from the edge to the face, clear of the middle line
				g := int(color.GrayModel.Convert(img.RGBAAt(x, 60)).(color.Gray).Y)
				lightest, darkest = max(lightest, g), min(darkest, g)
			}
			if max(lightest-under, under-darkest) < apart {
				t.Errorf("look %d on table %d: %d to %d on %d", l, cloth, darkest, lightest, under)
			}
		}
	}
}

// FR-156: a picture that is missing or damaged leaves a look that needs none.
func TestAPictureThatIsMissing(t *testing.T) {
	t.Parallel()
	f := fonts(t)
	want := some(whole(t), Style{Look: application.Colour})
	good := fstest.MapFS{}
	files, err := fs.Glob(art, "art/*")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		data, err := art.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		good[name] = &fstest.MapFile{Data: data}
	}
	for name, harm := range map[string]func(fstest.MapFS){
		felt:  func(m fstest.MapFS) { delete(m, "art/felt.jpg") },
		ivory: func(m fstest.MapFS) { m["art/ivory.jpg"] = &fstest.MapFile{Data: []byte("no picture")} },
	} {
		harmed := fstest.MapFS{}
		for k, v := range good {
			harmed[k] = v
		}
		harm(harmed)
		a, err := from(f, harmed)
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: %v does not name it", name, err)
		}
		if got := some(a, Style{Look: application.Walnut, Cloth: application.Wood}); !slices.Equal(got.Pix, want.Pix) {
			t.Errorf("without %s the table is not the colour one", name)
		}
	}
}

// SOURCES.md has every picture with its checksum.
func TestEveryPictureHasItsMaker(t *testing.T) {
	t.Parallel()
	told, err := os.ReadFile(filepath.Join("..", "..", "..", "SOURCES.md"))
	if err != nil {
		t.Fatal(err)
	}
	files, err := art.ReadDir("art")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		data, err := art.ReadFile("art/" + f.Name())
		if err != nil {
			t.Fatal(err)
		}
		if row := fmt.Sprintf("| `%s` | `%x` |", f.Name(), sha256.Sum256(data)); !strings.Contains(string(told), row) {
			t.Errorf("SOURCES.md lacks %s", row)
		}
	}
}
