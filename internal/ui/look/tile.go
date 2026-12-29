package look

import (
	"image"
	"image/color"
	"math"
	"strconv"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"

	"inkdomino/internal/application"
	painted "inkdomino/internal/ui/theme"
)

// Parts of a tile, each a part of the side of half a tile.
const (
	air, corner  = 0.018, 0.13 // round a tile, of its corners
	inner        = 0.85        // the corner of a face to that of its tile
	lineIn       = 0.13        // from the edge to the middle line
	pin          = 0.062
	half         = 0.485 // from the middle of a tile to the middle of a half
	step         = 0.262 // from one pip to the next
	soft, bright = 0.025, 0.24
	digit        = 0.78 // how large a number is
)

// made is what the tiles of a look are made of. What is not of a picture is of one colour.
type made struct {
	sheet, under   string
	edge           color.RGBA
	near, far      float64 // the edge above and on the left, below and on the right
	line, pip, rim float64
	ground         color.RGBA // of a face with no sheet
	ink, rimmed    color.RGBA
	shine          color.RGBA // on a pip; none without colour
	pinned         bool
}

var looks = [application.Looks]made{
	application.Ivory: {sheet: ivory, under: ebony, near: .02, far: .075, line: .022, pip: .098, rim: .1, pinned: true,
		ink: painted.IvoryPip, rimmed: painted.IvoryRim, shine: painted.Shine},
	application.Walnut: {sheet: walnut, edge: painted.WalnutRim, near: .035, far: .035, line: .022, pip: .098, rim: .1, pinned: true,
		ink: painted.WalnutPip, rimmed: painted.WalnutCut},
	application.Plain:  {edge: theme.Black, near: .045, far: .045, line: .04, pip: .105, rim: .21, ground: theme.White, ink: theme.Black, rimmed: theme.Black},
	application.Colour: {edge: theme.Black, near: .06, far: .06, line: .04, pip: .105, rim: 0, ground: theme.Yellow, ink: theme.Blue, rimmed: theme.Blue},
}

// pips are where those of a half lie on an upright tile, in steps from its middle.
var pips = [7][][2]float64{
	1: {{0, 0}}, 2: {{-1, -1}, {1, 1}}, 3: {{-1, -1}, {0, 0}, {1, 1}}, 4: {{-1, -1}, {1, -1}, {-1, 1}, {1, 1}},
	5: {{-1, -1}, {1, -1}, {0, 0}, {-1, 1}, {1, 1}}, 6: {{-1, -1}, {-1, 0}, {-1, 1}, {1, -1}, {1, 0}, {1, 1}},
}

// box is a rectangle with round corners.
type box struct{ x0, y0, x1, y1, r float64 }

// away is how far a point is outside a box, below 0 inside.
func (b box) away(x, y float64) float64 {
	dx := math.Abs(x-(b.x0+b.x1)/2) - (b.x1-b.x0)/2 + b.r
	dy := math.Abs(y-(b.y0+b.y1)/2) - (b.y1-b.y0)/2 + b.r
	return math.Hypot(max(dx, 0), max(dy, 0)) + min(max(dx, dy), 0) - b.r
}

// covers is how much of a pixel something covers whose edge is so far away from its middle.
func covers(away float64) float64 { return min(1, max(0, .5-away)) }

// over lays a colour on another, covering so much of it.
func over(under *[4]float64, c color.RGBA, much float64) {
	for i, v := range [3]uint8{c.R, c.G, c.B} {
		under[i] += (float64(v) - under[i]) * much
	}
	under[3] += (1 - under[3]) * much
}

func set(img *image.RGBA, x, y int, p [4]float64) {
	of := func(v float64) uint8 { return uint8(math.Round(min(255, max(0, v)) * p[3])) }
	img.SetRGBA(x, y, painted.Through(of(p[0]), of(p[1]), of(p[2]), uint8(math.Round(p[3]*255))))
}

// cut is the colour of a sheet at a pixel of a tile. Two pixels of a sheet make one of a tile, so that its grain is
// fine, unless the tile is so large that the sheet has to be stretched.
func cut(sheet *image.RGBA, x, y, from int, size image.Point) color.RGBA {
	n := min(sheet.Rect.Dx(), sheet.Rect.Dy())
	long := max(size.X, size.Y)
	if 2*long > n {
		return sheet.RGBAAt(x*n/long, y*n/long)
	}
	from %= n - 2*long + 1
	var sum [3]int
	for i := range 4 {
		c := sheet.RGBAAt(from+2*x+i%2, from+2*y+i/2)
		sum[0], sum[1], sum[2] = sum[0]+int(c.R), sum[1]+int(c.G), sum[2]+int(c.B)
	}
	return painted.Of(uint8(sum[0]/4), uint8(sum[1]/4), uint8(sum[2]/4))
}

// faced draws a tile face up.
func (a *Art) faced(img *image.RGBA, f face) {
	size, m := img.Rect.Size(), looks[f.look]
	w, h, c := float64(size.X), float64(size.Y), float64(min(size.X, size.Y))
	e := max(1, air*c)
	whole := box{e, e, w - e, h - e, corner * c}
	top := box{e + m.near*c, e + m.near*c, w - e - m.far*c, h - e - m.far*c, corner * inner * c}
	mx, my := (top.x0+top.x1)/2, (top.y0+top.y1)/2
	line := box{lineIn * c, my - m.line*c/2, 2*mx - lineIn*c, my + m.line*c/2, 0}
	upright := size.Y > size.X
	if !upright {
		line = box{mx - m.line*c/2, lineIn * c, mx + m.line*c/2, 2*my - lineIn*c, 0}
	}
	var dots [][2]float64
	var inks []color.RGBA
	for i, n := range [2]int{f.first, f.second} {
		if f.figures {
			break
		}
		for _, d := range pips[n] {
			x, y, by := d[0], d[1], float64(2*i-1)*half*c
			if upright {
				dots = append(dots, [2]float64{mx + x*step*c, my + by + y*step*c})
			} else {
				dots = append(dots, [2]float64{mx + by + y*step*c, my - x*step*c})
			}
			ink := m.ink
			if f.look == application.Plain {
				ink = painted.Hues[n]
			}
			inks = append(inks, ink)
		}
	}
	const apart, most = 53, 300 // from where on a sheet one tile is cut and the next
	from := (f.first*apart + f.second*31) % most
	for py := range size.Y {
		for px := range size.X {
			x, y := float64(px)+.5, float64(py)+.5
			var p [4]float64
			under := m.edge
			if m.under != "" {
				under = cut(a.sheets[m.under], px, py, 0, size)
			}
			over(&p, under, covers(whole.away(x, y)))
			if d := top.away(x, y); d < .5 {
				ground := m.ground
				if m.sheet != "" {
					ground = lit(cut(a.sheets[m.sheet], px, py, from, size), top, x, y, d, c)
				}
				over(&p, ground, covers(d))
			}
			over(&p, m.ink, covers(line.away(x, y)))
			if m.pinned {
				pinned(&p, (x-mx)/c, (y-my)/c, c)
			}
			for i, at := range dots {
				d := math.Hypot(x-at[0], y-at[1])
				if d > m.pip*c+1 {
					continue
				}
				over(&p, m.rimmed, covers(d-m.pip*c))
				k := m.pip * (1 - m.rim) * c
				over(&p, inks[i], covers(d-k))
				if m.shine.A > 0 {
					over(&p, m.shine, covers(math.Hypot(x-at[0]-k*.33, y-at[1]-k*.33)-k*.28))
				}
			}
			set(img, px, py, p)
		}
	}
	if f.figures {
		a.figures(img, f, m.ink, mx, my, c)
	}
}

// lit is a face where it falls away to its edge: lighter above and on the left, darker below and on the right.
func lit(col color.RGBA, top box, x, y, d, c float64) color.RGBA {
	const small = .01
	if d < -3*soft*c {
		return col
	}
	slope := (top.away(x+small, y) + top.away(x, y+small) - 2*d) / small
	by := 1 - slope*bright*math.Exp(-d*d/(2*soft*soft*c*c))
	of := func(v uint8) uint8 { return uint8(min(255, float64(v)*by)) }
	return painted.Of(of(col.R), of(col.G), of(col.B))
}

// pinned is the brass pin in the middle, x and y being parts of the side of half a tile from there.
func pinned(p *[4]float64, x, y, c float64) {
	for i, d := range [3][3]float64{{0, 0, 1}, {-.12, -.2, .62}, {-.25, -.35, .25}} {
		over(p, painted.Brass[i], covers((math.Hypot(x-d[0]*pin, y-d[1]*pin)-d[2]*pin)*c))
	}
}

// figures writes the number of each half instead of its pips.
func (a *Art) figures(img *image.RGBA, f face, ink color.RGBA, mx, my, c float64) {
	g := canvas.Over(a.fonts, img)
	px := max(1, int(math.Round(digit*c)))
	for i, n := range [2]int{f.first, f.second} {
		s, x, y := strconv.Itoa(n), mx, my
		if by := float64(2*i-1) * half * c; img.Rect.Dy() > img.Rect.Dx() {
			y += by
		} else {
			x += by
		}
		above, _ := g.StyledInk(s, px, canvas.SansBold)
		g.StyledText(s, int(math.Round(x)), int(math.Round(y))+above/2, px, canvas.SansBold, ink, canvas.Middle)
	}
}

// backed draws a tile face down: all of a look's are the same.
func (a *Art) backed(img *image.RGBA, l application.Look) {
	const in, inWhite, line, lineWhite, round = .12, .16, .025, .03, .7
	size := img.Rect.Size()
	w, h, c := float64(size.X), float64(size.Y), float64(min(size.X, size.Y))
	e := max(1, air*c)
	whole := box{e, e, w - e, h - e, corner * c}
	at, wide, gold := in*c, max(1, line*c), painted.Gold
	flat := theme.Grey
	if l == application.Colour {
		flat = theme.Blue
	}
	rich := l == application.Ivory || l == application.Walnut
	if !rich {
		at, wide, gold = inWhite*c, max(1, lineWhite*c), theme.White
	}
	frame := box{at, at, w - at, h - at, corner * round * c}
	for py := range size.Y {
		for px := range size.X {
			x, y := float64(px)+.5, float64(py)+.5
			var p [4]float64
			d := whole.away(x, y)
			if rich {
				over(&p, cut(a.sheets[ebony], px, py, 0, size), covers(d))
			} else {
				over(&p, theme.Black, covers(d))
				over(&p, flat, covers(d+looks[application.Plain].near*c))
			}
			// The line lies inside its box.
			if d := frame.away(x, y); d > -wide-1 {
				over(&p, gold, covers(d)*covers(-d-wide))
			}
			set(img, px, py, p)
		}
	}
}
