package look

import (
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"

	"inkdomino/internal/application"
	"inkdomino/internal/domain/laying"
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/tiles"
	painted "inkdomino/internal/ui/theme"
)

// Pad is the free edge of a table round the room the line has.
const Pad = 30

// Shown is a line as it is to be drawn. Chosen goes to one of Places; Placed says that it lies on the only one, not
// played yet. Tried are tiles that were only tried. Last marks the last tile played.
type Shown struct {
	line.Line
	Chosen       tiles.Tile
	Places       []application.Place
	Placed, Last bool
	Tried        tiles.Hand
}

// Spot is where a tap on the table means a place.
type Spot struct {
	End line.End
	Box image.Rectangle
}

// Board draws a table with its line in r. A picture of a table is drawn smaller: less is how many times. It answers
// where the places are and how large half a tile is.
func (a *Art) Board(c canvas.Canvas, r image.Rectangle, less float64, s Style, v Shown) (spots []Spot, cell float64) {
	const wider = 1.2
	s = a.can(s)
	laid := laying.Laid{}
	var w, h int
	for ; !laid.Fits; less *= wider {
		w, h = int(float64(r.Dx())*less), int(float64(r.Dy())*less)
		laid = laying.Lay(laying.Board{Width: w - 2*Pad, Height: h - 2*Pad}, v.Line)
	}
	k := float64(r.Dx()) / float64(w)
	img := a.ground(ground{s.Cloth, r.Size(), k})
	c.Picture(img, r)
	at := func(b laying.Box) image.Rectangle {
		of := func(from, v int) int { return from + int(math.Round(float64(v+Pad)*k)) }
		return image.Rect(of(r.Min.X, b.X0), of(r.Min.Y, b.Y0), of(r.Min.X, b.X1), of(r.Min.Y, b.Y1))
	}
	m := marks{c, k, s.Look}
	last := len(laid.Tiles) - 1
	for i, t := range laid.Tiles {
		a.Tile(c, at(t.Box), s, t.First, t.Second)
		if i == last && v.Last {
			defer m.last(at(t.Box))
		}
		if v.Tried.Has(tiles.Of(t.First, t.Second)) {
			defer m.dashed(at(t.Box))
		}
	}
	for _, p := range v.Places {
		o, _ := laid.Outline(v.Chosen, p.End)
		if v.Placed {
			a.Tile(c, at(o.Box), s, o.First, o.Second)
			defer m.dashed(at(o.Box))
			continue
		}
		m.place(at(o.Box), p.Number)
		spots = append(spots, Spot{p.End, at(laid.Touch(v.Chosen, p.End)).Intersect(r)})
	}
	return spots, float64(laid.Cell) * k
}

// ground is a table without a tile, made once for each size.
func (a *Art) ground(g ground) *image.RGBA {
	const edge, shade, round, inRound, border = 14, 4, 14, 12, 8
	const whiteLine, whiteIn, whiteRound = 4, 1.5, 12
	if img := a.grounds[g]; img != nil {
		return img
	}
	img := image.NewRGBA(image.Rectangle{Max: g.size})
	w, h := float64(g.size.X)/g.scale, float64(g.size.Y)/g.scale
	deep, dark := painted.FeltShadow, painted.WoodShadow
	bed := box{edge, edge, w - edge, h - edge, round}
	cloth := box{edge + shade, edge + shade + 1, w - edge, h - edge, inRound}
	frame := box{whiteIn, whiteIn, w - whiteIn, h - whiteIn, whiteRound}
	for py := range g.size.Y {
		for px := range g.size.X {
			x, y := (float64(px)+.5)/g.scale, (float64(py)+.5)/g.scale
			p := [4]float64{255, 255, 255, 1}
			switch g.cloth {
			case application.Felt:
				if d := bed.away(x, y) * g.scale; d > -.5 {
					over(&p, at(a.sheets[rim], x, y), 1)
					over(&p, deep, covers(d))
				} else {
					over(&p, deep, 1)
				}
				if d := cloth.away(x, y) * g.scale; d < .5 {
					over(&p, at(a.sheets[felt], x, y), covers(d))
				}
			case application.Wood:
				over(&p, at(a.sheets[wood], x, y), 1)
				over(&p, dark, covers((min(x, y, w-x, h-y)-border)*g.scale))
			default:
				d := frame.away(x, y)
				over(&p, theme.Black, covers(d*g.scale)*covers((-d-whiteLine)*g.scale))
			}
			set(img, px, py, p)
		}
	}
	a.grounds[g] = img
	return img
}

// at is the colour of a sheet at a point of a table; on a table larger than the sheet it goes on mirrored, so that no
// seam shows.
func at(sheet *image.RGBA, x, y float64) color.RGBA {
	back := func(v, size int) int {
		if v %= 2 * size; v >= size {
			return 2*size - 1 - v
		}
		return v
	}
	return sheet.RGBAAt(back(int(x), sheet.Rect.Dx()), back(int(y), sheet.Rect.Dy()))
}

// marks are drawn over the tiles, k times as large as on a game's page.
type marks struct {
	canvas.Canvas
	k    float64
	look application.Look
}

// Marked draws the marks of a tile that lies in no line: one in a hand.
func Marked(c canvas.Canvas, r image.Rectangle, l application.Look, fresh bool) {
	m := marks{c, 1, l}
	if fresh {
		m.last(r)
		return
	}
	const out, wide, round = 7, 9, 18
	m.frame(r, out, wide, round, theme.Black)
}

// frame is a line of a width round a tile, its outer edge so far outside.
func (m marks) frame(r image.Rectangle, out, wide, round float64, col color.Color) {
	ring := func(by, round float64) [][2]float64 {
		x0, y0, x1, y1 := float64(r.Min.X)-by, float64(r.Min.Y)-by, float64(r.Max.X)+by, float64(r.Max.Y)+by
		return rounded(x0, y0, x1, y1, max(0, round))
	}
	outer, hole := ring(out*m.k, round*m.k), ring((out-wide)*m.k, (round-wide)*m.k)
	slices.Reverse(hole)
	m.Shape(col, canvas.Bounds(outer), func(p canvas.Pen) {
		canvas.PolygonPath(p, outer)
		canvas.PolygonPath(p, hole)
	})
}

// rounded walks a rectangle with round corners.
func rounded(x0, y0, x1, y1, r float64) (out [][2]float64) {
	const steps = 6
	for i, c := range [4][2]float64{{x1 - r, y0 + r}, {x1 - r, y1 - r}, {x0 + r, y1 - r}, {x0 + r, y0 + r}} {
		for j := range steps + 1 {
			t := (float64(i) - 1 + float64(j)/steps) * math.Pi / 2
			out = append(out, [2]float64{c[0] + r*math.Cos(t), c[1] + r*math.Sin(t)})
		}
	}
	return out
}

// last goes round the last tile: yellow in black, so that it shows on any ground, white where there are no colours.
func (m marks) last(r image.Rectangle) {
	const out, wide, round, brightOut, brightWide, brightRound = 7, 12, 17, 4.5, 6.5, 15
	col := theme.Yellow
	if m.look == application.HighContrast {
		col = theme.White
	}
	m.frame(r, out, wide, round, theme.Black)
	m.frame(r, brightOut, brightWide, brightRound, col)
}

// dashed goes round a tile that is not played.
func (m marks) dashed(r image.Rectangle) { m.dashes(r.Inset(-int(math.Round(4 * m.k)))) }

// dashes are white ones in a black line along the inside of r.
func (m marks) dashes(r image.Rectangle) {
	const wide, dash, thin = 6, 34, 2
	n := func(v float64) int { return max(1, int(math.Round(v*m.k))) }
	b := n(wide)
	for _, side := range []image.Rectangle{
		{Min: r.Min, Max: image.Pt(r.Max.X, r.Min.Y+b)}, {Min: image.Pt(r.Min.X, r.Max.Y-b), Max: r.Max},
		{Min: r.Min, Max: image.Pt(r.Min.X+b, r.Max.Y)}, {Min: image.Pt(r.Max.X-b, r.Min.Y), Max: r.Max},
	} {
		m.Fill(side, theme.Black)
		flat, long := side.Dx() > side.Dy(), max(side.Dx(), side.Dy())
		many := max(2, int(math.Round(float64(long)/(dash*m.k))))
		line := (b - n(thin)) / 2
		for i := range many {
			from, to := (4*i+1)*long/(4*many), (4*i+3)*long/(4*many)
			if flat {
				m.Fill(image.Rect(side.Min.X+from, side.Min.Y+line, side.Min.X+to, side.Max.Y-line), theme.White)
			} else {
				m.Fill(image.Rect(side.Min.X+line, side.Min.Y+from, side.Max.X-line, side.Min.Y+to), theme.White)
			}
		}
	}
}

// place is where the chosen tile may go, with its number.
func (m marks) place(r image.Rectangle, number int) {
	const in, round, dashIn, px = 3, 10, 2, 62
	by := func(v float64) int { return int(math.Round(v * m.k)) }
	m.Panel(r.Inset(by(in)), round*m.k, 1, theme.White, theme.White)
	m.dashes(r.Inset(by(dashIn)))
	s, size := strconv.Itoa(number), max(1, by(px))
	above, _ := m.StyledInk(s, size, canvas.SansBold)
	m.StyledText(s, (r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y+above)/2, size, canvas.SansBold, theme.Black, canvas.Middle)
}
