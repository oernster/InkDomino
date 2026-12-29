package paint

import (
	"image"
	"strconv"
	"strings"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/theme"

	"inkdomino/internal/application"
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/tiles"
	"inkdomino/internal/ui/look"
)

// lesson is a page of how to play. Its picture takes what the words leave.
func (p *Painter) lesson(g *page, d *application.Desk) {
	const (
		titlePx, titleLeast, px, step, underPx, underStep = 56, 40, 40, 50, 36, 46
		beside, tall, least, narrower, low                = 60, 1290, 700, 20, 1320
		most, title, says, arrows                         = 24, 220, 300, 1340
		uprightSays, uprightArrows, air                   = 292, 1890, 30
	)
	l, at, back := d.Lesson()
	p.LessonHead(g, at, application.Lessons)
	if back {
		g.Spots = nil // the way home is drawn again beside the way back
		g.Along(p.Along(gamedesk.GoHome, application.GoBack)...)
	}
	lines := func(room int) (says, under int) {
		return len(g.Wrapped(l.Says, room, most, px, canvas.Sans)), len(g.Wrapped(l.Under, room, most, underPx, canvas.Sans))
	}
	shape := gameroom.Pick(l.Whole, 100, 76) // hundredths of its width that a picture is high
	if g.Wide {
		w := gameroom.Pick(l.Whole, tall, 1330)
		room := func() int { return g.W - 2*margin - w - beside }
		for ; w > least; w -= narrower {
			if a, b := lines(room()); says+a*step+26+b*underStep < low {
				break
			}
		}
		h := w * shape / 100
		p.drawn(g, rect(margin, top+(tall-h)/2, w, h), l)
		x := margin + w + beside
		g.Fit(l.Title, x, title, room(), titlePx, titleLeast, canvas.SerifBold, theme.Black, canvas.Start)
		y := g.Tell(l.Says, x, says, room(), px, step, most, canvas.Sans, canvas.Start)
		if y = g.Tell(l.Under, x, y+26, room(), underPx, underStep, most, canvas.Sans, canvas.Start); y > low+underStep {
			g.Cut = append(g.Cut, l.Title)
		}
		gameroom.Arrows(g, x, arrows, room(), at, application.Lessons)
		return
	}
	room := gameroom.Upright
	g.Say(l.Title, margin, title, room, titlePx, canvas.SerifBold, canvas.Start)
	y := g.Tell(l.Says, margin, uprightSays, room, px, step, most, canvas.Sans, canvas.Start) - 14
	_, under := lines(room)
	h := uprightArrows - air - under*underStep - air - y
	w := min(room, h*100/shape)
	h = w * shape / 100
	p.drawn(g, rect(margin+(room-w)/2, y, w, h), l)
	g.Tell(l.Under, margin, y+h+air+underPx/2, room, underPx, underStep, most, canvas.Sans, canvas.Start)
	gameroom.Arrows(g, margin, uprightArrows, room, at, application.Lessons)
}

// drawn is the picture of a page: the whole set, else a line with what lies under it.
func (p *Painter) drawn(g *page, r image.Rectangle, l application.Lesson) {
	const under, apart, most = 23, 20, 110 // hundredths of the height that a hand takes
	if l.Whole {
		p.set(g, r)
		return
	}
	of := faces(l.Hand)
	if l.Backs > 0 {
		of = backs(l.Backs)
	}
	board := r
	if len(of) > 0 {
		board.Max.Y -= r.Dy()*under/100 + apart
		row := image.Rect(r.Min.X, board.Max.Y+apart, r.Max.X, r.Max.Y)
		k := min(most, row.Dy()/2)
		w := min(row.Dx(), len(of)*(k+apart))
		row.Min.X += (row.Dx() - w) / 2
		row.Max.X = row.Min.X + w
		p.few(g, row, of, true)
		if l.Curtain {
			const wide, high, px = 600, 110, 52
			box := rect((r.Min.X+r.Max.X-wide)/2, (row.Min.Y+row.Max.Y-high)/2, wide, high)
			g.Panel(box, 12, 6, theme.Black, theme.White)
			g.StyledText(application.Show, (box.Min.X+box.Max.X)/2, box.Max.Y-high/2+18, px, canvas.SansBold, theme.White, canvas.Middle)
		}
	}
	p.art.Board(g.Canvas, board, gameroom.Pick(g.Wide, inLesson, inLessonUpright), p.style, look.Shown{Line: l.Line, Chosen: l.Chosen, Places: l.Places, Last: len(l.Places) == 0})
}

// set is all the tiles, those with the same lower number in a row.
func (p *Painter) set(g *page, r image.Rectangle) {
	const across, broad, high, px, gap = 154, 12, 22, 40, 52 // the first three in tenths of a tile's short side
	c := r.Dx() * 10 / across
	rows := int(tiles.Six) + 1
	var sum []string
	for a := range rows {
		y := r.Min.Y + a*c*high/10
		for b := a; b < rows; b++ {
			p.art.Tile(g.Canvas, rect(r.Min.X+(b-a)*c*broad/10+c*high/10, y, c, 2*c), p.style, a, b)
		}
		sum = append(sum, strconv.Itoa(rows-a))
		bold(g, sum[a], r.Min.X+c*14/10, y+c*12/10, c, px, canvas.End)
	}
	x, y := r.Min.X+c*109/10, r.Min.Y+c*13
	bold(g, strings.Join(sum[:4], " + ")+" +", x, y, r.Max.X-x, px, canvas.Start)
	bold(g, strings.Join(sum[4:], " + ")+" = "+strconv.Itoa(tiles.Count), x, y+gap, r.Max.X-x, px, canvas.Start)
}

// sampleLine is a line of nine tiles with two doubles, to show a look with.
func (p *Painter) sampleLine() (l line.Line) {
	for _, one := range []struct {
		low, high int
		at        line.End
	}{{1, 4, line.Right}, {4, 5, line.Right}, {1, 1, line.Left}, {5, 5, line.Right}, {0, 5, line.Right}, {0, 2, line.Right}, {2, 6, line.Right}, {3, 6, line.Right}, {0, 3, line.Right}} {
		l = l.Put(tiles.Of(one.low, one.high), one.at)
	}
	return l
}
