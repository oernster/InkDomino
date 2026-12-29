package paint

import (
	"image"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/theme"

	"inkdomino/internal/application"
	"inkdomino/internal/domain/line"
	"inkdomino/internal/ui/look"
)

// What is said on the page of a match and how small it may become to fit.
const (
	saidPx, saidLeast, saidMore = 42, gamepage.Said, 10 // the last is added for the step from line to line
	keyPx, endsPx               = 30, 32
)

// table is the page of a match that goes on: the board with the hand under it and all else beside, else over it.
func (p *Painter) table(g *page, v application.Table) {
	shown := look.Shown{Line: v.Line, Chosen: v.Chosen, Places: v.Places, Placed: v.Placed, Tried: v.Tried, Last: v.Tried == 0}
	if g.Wide {
		p.board(g, rect(margin, 26, 1530, 1130), shown)
		p.under(g, v, margin, 1194, 1530)
		p.hand(g, rect(margin, 1208, 1530, 392), v.Hand)
		p.column(g, v)
		return
	}
	const plates, plateH, apart, said, saidTwo, board, words, buttons, hand = 144, 148, 14, 370, 344, 414, 1478, 1500, 1610
	g.Titled(v.Title, v.Info, p.Mark)
	for i, one := range v.Plates {
		p.plate(g, gamepage.Across(rect(margin, plates, gameroom.Upright, plateH), len(v.Plates), i, apart), one)
	}
	if px, lines := fitted(g, v.Said, gameroom.Upright, 1); lines == 1 && px == saidPx {
		g.Say(v.Said, g.W/2, said, gameroom.Upright, px, canvas.SansBold, canvas.Middle)
	} else {
		px, _ = fitted(g, v.Said, gameroom.Upright, 2)
		g.Tell(v.Said, g.W/2, saidTwo, gameroom.Upright, px, px+saidMore-2, 2, canvas.SansBold, canvas.Middle)
	}
	p.board(g, rect(margin, board, gameroom.Upright, 1024), shown)
	p.under(g, v, margin, words, gameroom.Upright)
	for i, b := range v.Buttons {
		g.Button(gamepage.Across(rect(margin, buttons, gameroom.Upright, buttonH-2), len(v.Buttons), i, inRow), b.Label, b.Strong, buttonPx, b.Act, b.At)
	}
	p.hand(g, rect(margin, hand, gameroom.Upright, 392), v.Hand)
	g.Along(p.Along(v.Tools...)...)
}

// fitted is the size at which a text has so many lines at most, with how many it then has.
func fitted(g *page, s string, room, most int) (px, lines int) {
	for px = saidPx; ; px-- {
		if lines = len(g.Wrapped(s, room, most+1, px, canvas.SansBold)); lines <= most || px == saidLeast {
			return px, lines
		}
	}
}

// column is what stands beside the board.
func (p *Painter) column(g *page, v application.Table) {
	const (
		head, mark, beside, titleY, titlePx, infoY, infoPx = 26, 96, 20, 74, 50, 116, 32
		plates, down, buttonStep, foot, barsRight, bars    = 142, 48, 112, 1590, 40, 1550
	)
	x := g.Mark(p.Mark, panelX, head, mark) + beside
	right := panelX + panelW
	g.Say(v.Title, x, titleY, right-x, titlePx, canvas.SerifBold, canvas.Start)
	plain(g, v.Info, x, infoY, right-x, infoPx, canvas.Start)
	h, step := 136, 148
	switch len(v.Plates) {
	case 3:
		h, step = 112, 122
	case 4:
		h, step = 106, 114
	}
	for i, one := range v.Plates {
		p.plate(g, rect(panelX, plates+i*step, panelW, h), one)
	}
	tools := foot - gamepage.ToolStep*(len(v.Tools)+1)
	y := plates + len(v.Plates)*step + down
	room := tools - y - len(v.Buttons)*buttonStep
	px, most := saidPx, 0
	for ; ; px-- {
		most = 1 + room/(px+saidMore)
		if px == saidLeast || len(g.Wrapped(v.Said, panelW, most+1, px, canvas.SansBold)) <= most {
			break
		}
	}
	y = g.Tell(v.Said, panelX, y, panelW, px, px+saidMore, most, canvas.SansBold, canvas.Start) - inRow
	for i, b := range v.Buttons {
		g.Button(rect(panelX, y+i*buttonStep, panelW, buttonH), b.Label, b.Strong, buttonPx, b.Act, b.At)
	}
	g.Down(panelX, tools, panelW, p.Along(v.Tools...)...)
	g.Bars(right-barsRight, bars)
}

// under is what stands between the board and the hand: what each frame means and the open ends in figures.
func (p *Painter) under(g *page, v application.Table, x, y, w int) {
	const apart = 40
	ends := 0
	if v.Ends != "" {
		ends = g.StyledWidth(v.Ends, endsPx, canvas.SansBold) + apart
		g.Say(v.Ends, x+w, y, w, endsPx, canvas.SansBold, canvas.End)
	}
	g.Say(v.Key, x, y, w-ends, keyPx, canvas.Sans, canvas.Start)
}

// board draws a table at its full size, each place on it answering a tap round it (FR-077).
func (p *Painter) board(g *page, r image.Rectangle, v look.Shown) {
	spots, _ := p.art.Board(g.Canvas, r, asLarge, p.style, v)
	for _, s := range spots {
		g.Spot(s.Box, application.TapPlace, int(s.End))
	}
}

// small draws a table as a picture of itself.
func (p *Painter) small(g *page, r image.Rectangle, less float64, l line.Line, last bool) {
	p.art.Board(g.Canvas, r, less, p.style, look.Shown{Line: l, Last: last})
}

// plate is a player: the name, the points and how many tiles they hold.
func (p *Painter) plate(g *page, r image.Rectangle, v application.Plate) {
	const (
		slim, broad, less, in, up   = 400, 600, 34, 18, 17
		beside, right               = 36, 16
		namePx, nameLow, low, under = 44, 40, 120, 46
		tag, tagIn, tagPx           = 136, 14, 30
		clockPx, clockIn, clockRoom = 50, 22, 180
	)
	width := float64(edge)
	if v.Turn {
		width = strong
	}
	g.Box(r, width)
	k := r.Dy() - less
	x := r.Min.X + k/2 + beside
	narrow, small, timed := r.Dx() < slim, r.Dy() <= low, v.Clock != ""
	marked := v.Tag != "" || v.Plus != ""
	if timed && (narrow || r.Dx() < broad && marked) { // the clock takes the room of the sign
		x = r.Min.X + in
	} else {
		p.art.Back(g.Canvas, rect(x-beside+in-k/2, r.Min.Y+up, k/2, k/2*2), p.style)
	}
	room := r.Max.X - x - right
	if narrow {
		nameRoom := room
		if timed {
			nameRoom -= clockRoom
		}
		g.Names([]ink.Words{v.Name}, x, r.Min.Y+48, nameRoom, nameLow, gamepage.Said, canvas.SansBold, theme.Black, canvas.Start)
		plain(g, v.Short, x, r.Min.Y+92, room, 32, canvas.Start)
		if marked {
			room -= 132
		}
		plain(g, v.Lines[1], x, r.Min.Y+130, room, 32, canvas.Start)
	} else {
		px := namePx
		if small {
			px = nameLow
		}
		nameRoom, y := room, r.Min.Y+r.Dy()*43/100
		switch {
		case timed:
			nameRoom -= clockRoom
		case marked:
			nameRoom -= tag + tagIn
		}
		g.Names([]ink.Words{v.Name}, x, y, nameRoom, px, gamepage.Said, canvas.SansBold, theme.Black, canvas.Start)
		if marked && timed {
			room -= tag + tagIn
		}
		first := v.Lines[0]
		if timed && small {
			first = v.Short
		}
		plain(g, first+", "+v.Lines[1], x, y+under, room, gamepage.Said, canvas.Start)
	}
	if timed {
		px, y := clockPx, r.Min.Y+r.Dy()*46/100
		if narrow || small {
			px, y = nameLow, r.Min.Y+48
		}
		g.Say(v.Clock, r.Max.X-clockIn, y, clockRoom, px, canvas.SansBold, canvas.End)
	}
	says, ground, col := v.Tag, theme.Black, theme.White
	if says == "" {
		says, ground, col = v.Plus, theme.Yellow, theme.Black
	}
	if says == "" {
		return
	}
	w := max(gameroom.Pick(narrow, 126, tag), g.StyledWidth(says, tagPx, canvas.SansBold)+20)
	h, y := 46, r.Min.Y+tagIn
	switch {
	case narrow, timed && small:
		h, y = 40, r.Max.Y-50
	case timed:
		y = r.Max.Y - 60
	}
	box := rect(r.Max.X-w-tagIn, y, w, h)
	g.Panel(box, 8, edge, ground, theme.Black)
	g.StyledText(says, (box.Min.X+box.Max.X)/2, y+h-10, tagPx, canvas.SansBold, col, canvas.Middle)
}

// Sizes of a hand. Its tiles become smaller until they fit side by side, then lie in rows.
const (
	apartHand          = 12
	handRow            = 96 // the short side of a tile in rows
	handStep, handHigh = 104, 198
)

// places are the size of a tile's short side and where each of n goes in r (FR-080).
func places(n int, r image.Rectangle) (k int, out []image.Point) {
	const air = 14
	for _, k := range []int{180, 160, 140, 120} {
		if w := n*(k+apartHand) - apartHand; w <= r.Dx() && 2*k <= r.Dy()-air {
			for i := range n {
				out = append(out, image.Pt(r.Min.X+(r.Dx()-w)/2+i*(k+apartHand), r.Min.Y+(r.Dy()-2*k)/2+6))
			}
			return k, out
		}
	}
	most := (r.Dx() + handStep - handRow) / handStep
	rows := (n + most - 1) / most
	each := (n + rows - 1) / rows
	for i := range n {
		in := min(each, n-i/each*each)
		w := in*handStep - handStep + handRow
		out = append(out, image.Pt(r.Min.X+(r.Dx()-w)/2+i%each*handStep, r.Min.Y+(r.Dy()-rows*handHigh+6)/2+i/each*handHigh))
	}
	return handRow, out
}

// hand is what lies under the board: the faces of the hand on show, else backs with what is said over them.
func (p *Painter) hand(g *page, r image.Rectangle, v application.Hand) {
	const raised = 12
	of := faces(v.Tiles)
	if len(of) == 0 {
		of = backs(v.Backs)
	}
	k, at := places(len(of), r)
	for i, f := range of {
		box := image.Rectangle{Min: at[i], Max: at[i].Add(image.Pt(k, 2*k))}
		if f.Back {
			p.tile(g, box, f)
			continue
		}
		t, spot := v.Tiles[i], box
		if v.Up.Has(t) {
			box = box.Sub(image.Pt(0, raised))
		}
		p.tile(g, box, f)
		if v.Up.Has(t) || v.New.Has(t) {
			look.Marked(g.Canvas, box, p.style.Look, v.New.Has(t))
		}
		if v.Live {
			g.Spot(spot, application.TapTile, application.Index(t))
		}
	}
	m, y := (r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2
	if v.Title != "" {
		const boxW, boxH, up, titleUp, buttonW, tall, px, line, buttonUp = 760, 240, 116, 56, 720, 124, 52, 5, 24
		g.Panel(rect(m-boxW/2, y-up, boxW, boxH), 14, line, theme.White, theme.Black)
		bold(g, v.Title, m, y-titleUp, buttonW, saidPx, canvas.Middle)
		g.Button(rect(m-buttonW/2, y-buttonUp, buttonW, tall), application.Show, true, px, application.ShowTiles, 0)
	}
	if len(v.Note) > 0 {
		const in, tall, step, px, first = 120, 152, 54, 38, 14
		g.Panel(rect(r.Min.X+in, y-tall/2, r.Dx()-2*in, tall), 14, 5, theme.White, theme.Black)
		at := y - first
		if len(v.Note) == 1 {
			at = y + first
		}
		for i, s := range v.Note {
			plain(g, s, m, at+i*step, r.Dx()-2*in-40, px, canvas.Middle)
		}
	}
}

// thumb is a match in the list at the left of its row.
func (p *Painter) thumb(d *application.Desk) func(*page, image.Rectangle, gamedesk.Row[application.Set]) int {
	return func(g *page, r image.Rectangle, of gamedesk.Row[application.Set]) int {
		const shape = 3 // times its height for two of its width
		w := r.Dy() * shape / 2
		p.small(g, rect(r.Min.X, r.Min.Y, w, r.Dy()), inList, d.Shown(of.Game), false)
		return r.Min.X + w
	}
}
