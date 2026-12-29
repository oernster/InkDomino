package paint

import (
	"image"
	"strconv"
	"strings"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/theme"

	"inkdomino/internal/application"
)

// Sizes on the pages beside a board that no longer changes.
const (
	saysPx, saysStep = 34, 45
	namePx           = 48
	footRow          = 1890 // upright: of the buttons over the foot
)

// count is how a deal that is over is counted (FR-046).
func (p *Painter) count(g *page, v application.CountView) {
	const (
		air, few, manyH, fewH                 = 14, 3, 158, 210
		px, step, sumPx, sumDown, scoredDown  = 40, 50, 84, 60, 122
		after, wideButton, button, buttonFrom = 50, 1350, 660, 480
	)
	g.Titled(v.Title, v.Info, p.Mark)
	board, x, y, w := rect(margin, top, 1000, 1180), 1080, top, 1040
	if !g.Wide {
		board, x, y, w = rect(margin, top, gameroom.Upright, 680), margin, 850, gameroom.Upright
	}
	p.small(g, board, asLarge, v.Line, false)
	h := gameroom.Pick(len(v.Of) > few, manyH, fewH)
	for _, one := range v.Of {
		p.left(g, rect(x, y, w, h), one)
		y += h + air
	}
	y = g.Tell(v.Says, x, y+after, w, px, step, 3, canvas.Sans, canvas.Start)
	m := x + w/2
	if v.Sum != "" {
		g.Fit(v.Sum, m, y+sumDown, w, sumPx, gamepage.Said, canvas.SansBold, theme.Black, canvas.Middle)
	}
	g.Fit(v.Scored, m, y+scoredDown, w, px, gamepage.Said, canvas.Sans, theme.Black, canvas.Middle)
	next := rect(x, wideButton, w, buttonH)
	if !g.Wide {
		next = rect(buttonFrom, footRow, button, buttonH)
	}
	g.Button(next, v.Next.Label, v.Next.Strong, 50, v.Next.Act, v.Next.At)
	g.Along(p.Along(v.Tools...)...)
}

// left is what a player had left with their points.
func (p *Painter) left(g *page, r image.Rectangle, v application.Left) {
	const in, tiles, pips, pipsPx, air, broad = 30, 420, 190, 76, 15, 90
	g.Box(r, float64(gameroom.Pick(v.Won, strong, edge)))
	x, line := r.Min.X+in, func(hundredths int) int { return r.Min.Y + r.Dy()*hundredths/100 }
	from := gameroom.Pick(g.Wide, tiles, tiles+tiles/3)
	g.Names([]ink.Words{v.Name}, x, line(40), from-in-air, namePx, gamepage.Said, canvas.SansBold, theme.Black, canvas.Start)
	plain(g, v.Points, x, line(69), from-in-air, saysPx, canvas.Start)
	p.packed(g, image.Rect(r.Min.X+from, r.Min.Y+air, r.Max.X-pips, r.Max.Y-air), faces(v.Tiles), broad)
	g.Say(strconv.Itoa(v.Pips), r.Max.X-in, line(54), pips-in, pipsPx, canvas.SansBold, canvas.End)
	g.Say("pips left", r.Max.X-in, line(80), pips, saysPx, canvas.Sans, canvas.End)
}

// result is a match that is over.
func (p *Painter) result(g *page, v application.ResultView) {
	const (
		scorePx, score, table, says     = 110, 110, 190, 60
		tall, step, least, low, between = 1300, 116, 34, 1880, 170
	)
	g.Titled(v.Title, v.Info, p.Mark)
	all := strings.Join(v.Says, " ")
	board, x, y, w := rect(margin, top, 1240, tall), 1320, top, 800
	if len(v.Heads) > twoSides {
		board, x, w = rect(margin, top, 950, tall), 1030, 1090
	}
	if !g.Wide {
		w = gameroom.Upright
		lines := len(g.Wrapped(all, w, 5, saysPx, canvas.Sans))
		// What is under the board is as high as it is; the board has the rest.
		under := between + table - score + headTall(v) + rowTall*len(v.Deals) + says + lines*saysStep
		h := min(900, low-top-under)
		board, x, y = rect(margin, top, w, h), margin, top+h+20
	}
	p.small(g, board, asLarge, v.Line, true)
	g.Fit(v.Score, x+w/2, y+score, w, scorePx, least, canvas.SerifBold, theme.Black, canvas.Middle)
	y = p.deals(g, v, x, y+table, w)
	y = g.Tell(all, x, y+says, w, saysPx, saysStep, 5, canvas.Sans, canvas.Start)
	for i, b := range v.Buttons {
		at := rect(x, y-20+i*step, w, buttonH)
		if !g.Wide {
			at = gamepage.Across(rect(margin, footRow, gameroom.Upright, buttonH), len(v.Buttons), i, inRow)
		}
		g.Button(at, b.Label, b.Strong, buttonPx, b.Act, b.At)
	}
	g.Along(p.Along(v.Tools...)...)
}

// A table of deals has rows of a height. With more than two sides a name too long for its column is in two lines.
const (
	rowTall  = 64
	twoSides = 2
	second   = 40 // from one line of a name to the other
)

func headTall(v application.ResultView) int {
	if len(v.Heads) > twoSides {
		return rowTall + second
	}
	return rowTall
}

// parted is a name in two lines: its last word goes into the second.
func parted(w ink.Words) [2]ink.Words {
	at := max(0, strings.LastIndex(w.Typed, " "))
	return [2]ink.Words{{Typed: w.Typed[:at]}, {Typed: strings.TrimSpace(w.Typed[at:])}}
}

// deals is what each deal brought each side. It answers the table's lower edge.
func (p *Painter) deals(g *page, v application.ResultView, x, y, w int) int {
	const titlePx, headPx, namePx, px, apart, close, right, less, in = 42, 34, 36, 38, 215, 190, 30, 10, 20
	each, head := gameroom.Pick(len(v.Heads) > twoSides && g.Wide, close, apart), headTall(v)
	g.Say("Deal by deal", x, y, w, titlePx, canvas.SansBold, canvas.Start)
	box := rect(x, y+20, w, head+rowTall*len(v.Deals))
	g.Panel(box, 0, edge, theme.White, theme.Black)
	at := func(i int) int { return x + w - right - each*(len(v.Heads)-1-i) }
	for i, h := range v.Heads {
		says := func(w ink.Words, y int) {
			g.Names([]ink.Words{w}, at(i), y, each-less, headPx, gamepage.Label, canvas.SansBold, theme.Black, canvas.End)
		}
		if len(v.Heads) <= twoSides {
			says(h, y+rowTall)
			continue
		}
		if g.StyledWidth(h.Typed, headPx, canvas.SansBold) > each-less {
			both := parted(h)
			says(both[0], y+rowTall)
			h = both[1]
		}
		says(h, y+head)
	}
	for i, r := range v.Deals {
		line := y + head + rowTall + i*rowTall
		g.Rule(x, x+w, line-44, 2, theme.Line)
		plain(g, r.Name, x+in, line, at(0)-each-x+less, namePx, canvas.Start)
		for j, n := range r.Of {
			g.Say(strconv.Itoa(n), at(j), line, each-less, px, canvas.Sans, canvas.End)
		}
	}
	return box.Max.Y
}

// leaving is the question whether to give a match up (FR-033).
func (p *Painter) leaving(g *page, v application.LeavingView) {
	const firstPx, px, more, step, tall, buttonSize = 48, 40, 20, 130, 112, 46
	g.Titled(v.Title, v.Info, p.Mark)
	board, x, y, w := rect(margin, top+10, 1000, 1290), 1100, 420, 1000
	if !g.Wide {
		board, x, y, w = rect(margin, top, gameroom.Upright, 900), 160, 1200, 1300
	}
	p.small(g, board, asLarge, v.Line, false)
	for i, s := range v.Says {
		size, st := px, canvas.Sans
		if i == 0 {
			size, st = firstPx, canvas.SansBold
		}
		y = g.Tell(s, x, y, w, size, size+saidMore, 3, st, canvas.Start) + more
	}
	for i, b := range v.Buttons {
		g.Button(rect(x, y+10+i*step, w, tall), b.Label, b.Strong, buttonSize, b.Act, b.At)
	}
	g.Along(p.Along(v.Tools...)...)
}

// replay is a match that is over, played through (FR-145).
func (p *Painter) replay(g *page, v application.ReplayView) {
	const said, saidSize, note = 60, 46, 116
	g.Titled(v.Title, v.Info, p.Mark)
	board, x, y, w := rect(margin, top, 1240, 1300), 1320, top, 800
	hands, steps, lay, deals := image.Rect(1320, 330, 2120, 930), 1110, 950, 1350
	if !g.Wide {
		board, x, y, w = rect(margin, top, gameroom.Upright, 1060), margin, 1212, gameroom.Upright
		hands, steps, lay, deals = image.Rect(margin, 1350, margin+gameroom.Upright, 1684), 1700, 1850, 1850
	}
	p.small(g, board, asLarge, v.Line, true)
	g.Fit(v.Said, x, y+said, w, saidSize, gamepage.Label, canvas.SansBold, theme.Black, canvas.Start)
	plain(g, v.Note, x, y+note, w, saysPx, canvas.Start)
	p.open(g, hands, v)
	const arrows = 96
	gameroom.Steps(g, gamedesk.Table{Step: v.Step, Steps: v.Steps}, rect(x, steps, w, arrows))
	first, rest := v.Buttons[:1], v.Buttons[1:]
	if !g.Wide {
		first, rest = v.Buttons, nil
	}
	for i, b := range first {
		g.Button(gamepage.Across(rect(x, lay, w, buttonH), len(first), i, inRow), b.Label, b.Strong, buttonPx, b.Act, b.At)
	}
	for i, b := range rest {
		px := buttonPx
		if len(rest) > 1 {
			px = 40
		}
		g.Button(gamepage.Across(rect(x, deals, w, buttonH), len(rest), i, inRow), b.Label, b.Strong, px, b.Act, b.At)
	}
	g.Along(p.Along(v.Tools...)...)
}

// open are the hands of a match played through: two under each other on a page on its side, else two to a row.
func (p *Painter) open(g *page, r image.Rectangle, v application.ReplayView) {
	const apart, nameDown, nameSize, down, most = 40, 40, 38, 58, 110
	columns := gameroom.Pick(g.Wide && len(v.Hands) == 2, 1, 2)
	rows := (len(v.Hands) + columns - 1) / columns
	h := r.Dy() / rows
	for i, one := range v.Hands {
		box := gamepage.Across(rect(r.Min.X, r.Min.Y+i/columns*h, r.Dx(), h), columns, i%columns, apart)
		g.Names([]ink.Words{one.Name, gamedesk.Said("'s tiles")}, box.Min.X, box.Min.Y+nameDown, box.Dx(), nameSize, gamepage.Label, canvas.SansBold, theme.Black, canvas.Start)
		of := faces(one.Tiles)
		if len(of) == 0 {
			of = backs(v.Backs[i])
		}
		p.packed(g, image.Rect(box.Min.X, box.Min.Y+down, box.Max.X, box.Max.Y-inRow), of, most)
	}
}
