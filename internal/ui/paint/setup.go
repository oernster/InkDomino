package paint

import (
	"image"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/gameroom"

	"inkdomino/internal/application"
)

// front is the first page: the match to go on with, else a new one, beside the ways to the others.
func (p *Painter) front(g *page, d *application.Desk) {
	v := d.Front()
	act := gamedesk.GoNew
	if v.Open != nil {
		act = gamedesk.GoOn
	}
	line, lying := p.sampleLine(), []application.Face{{First: 1, Second: 4}, {First: 4, Second: 4}, {First: 4, Second: 3}, {First: 3, Second: 6}, {First: 6, Second: 6}}
	fresh := func(g *page, r image.Rectangle) { p.few(g, r, lying, false) }
	games := func(g *page, r image.Rectangle) {
		w := min(r.Dx(), r.Dy()*8/5)
		p.small(g, rect(r.Min.X+(r.Dx()-w)/2, r.Min.Y, w, r.Dy()), onTile, line, false)
	}
	players := func(g *page, r image.Rectangle) {
		gameroom.PlayersMark(g, r, func(_ int, at image.Rectangle) { p.token(g)(at) })
	}
	r := p.Front(g, act, gameroom.Tiles(v,
		gameroom.Tile{Under: "five games, two to four players", Mark: fresh}, gameroom.Tile{Mark: games}, gameroom.Tile{Mark: players},
		gameroom.Tile{Name: "Looks", Under: "four sets of tiles, three tables", Mark: p.looksMark}, gameroom.Tile{Under: "the rules of all five", Mark: howMark}))
	if v.Open == nil {
		gameroom.Panel(g, r, "New game", func(r image.Rectangle) { p.small(g, r, onFront, line, false) },
			[]ink.Words{gamedesk.Said("Two to four people or the computer")}, []ink.Words{gamedesk.Said("Block, Draw, All Fives,")}, []ink.Words{gamedesk.Said("All Threes and Partnership")})
		return
	}
	lines := [][]ink.Words{v.Open.Who}
	if v.More != "" { // it takes the place of the last line, there being room for so many
		v.Turn[len(v.Turn)-1] = v.More
	}
	for _, s := range v.Turn {
		lines = append(lines, []ink.Words{gamedesk.Said(s)})
	}
	gameroom.Panel(g, r, "Continue", func(r image.Rectangle) { p.small(g, r, onFront, d.Shown(v.Open.Game), false) }, lines...)
}

// looksMark is a tile of each look.
func (p *Painter) looksMark(g *page, r image.Rectangle) {
	const apart = 12
	n := int(application.Looks)
	k := min(r.Dy()/2, (r.Dx()-apart*(n-1))/n)
	s := p.style
	for i := range n {
		s.Look = application.Look(i)
		p.art.Tile(g.Canvas, rect(r.Min.X+(r.Dx()-n*k-apart*(n-1))/2+i*(k+apart), r.Min.Y+(r.Dy()-2*k)/2, k, 2*k), s, 3, 5)
	}
}

func howMark(g *page, r image.Rectangle) {
	const px, drop = 170, 58
	g.Say("?", (r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2+drop, r.Dx(), px, canvas.SerifBold, canvas.Middle)
}

// five are the games to choose from (FR-015).
func (p *Painter) five(g *page, of []application.GameView) {
	const space, apart, in, above, titlePx, whoPx, beside, right = 174, 16, 24, 20, 56, 38, 40, 30
	g.Titled("New game", "Which game?", p.Mark)
	h := (g.H - top - space) / len(of)
	picture := gameroom.Pick(g.Wide, 700, 480)
	for i, one := range of {
		r := rect(margin, top+i*h, g.W-2*margin, h-apart)
		g.Box(r, 4)
		g.Spot(r, application.ChooseGame, i)
		p.few(g, image.Rect(r.Min.X+in, r.Min.Y+above, r.Min.X+in+picture, r.Max.Y-above), one.Tiles, false)
		x := r.Min.X + in + picture + beside
		room := r.Max.X - right - x
		line := func(hundredths int) int { return r.Min.Y + h*hundredths/100 }
		g.Say(one.Name, x, line(33), room, titlePx, canvas.SerifBold, canvas.Start)
		if g.Wide {
			g.Say(one.Who, r.Max.X-right, line(33), room, whoPx, canvas.Sans, canvas.End)
			plain(g, one.What, x, line(58), room, 40, canvas.Start)
			g.Say("Played "+one.Target+".", x, line(80), room, whoPx, canvas.Sans, canvas.Start)
			continue
		}
		g.Say(one.Who, r.Max.X-right, line(27), room, whoPx, canvas.Sans, canvas.End)
		y := g.Tell(one.What, x, line(48), room, whoPx, 46, 2, canvas.Sans, canvas.Start)
		plain(g, "Played "+one.Target+".", x, y+8, room, whoPx, canvas.Start)
	}
	g.Along(p.Along(gamedesk.GoHome)...)
}

// Sizes on the page of who plays.
const (
	rowDown, rowH       = 56, 92 // from a row's top to its choices with how tall those are
	rowStep, levelStep  = 178, 106
	noteH               = 46
	choicePx, levelPx   = 36, 34
	seatsTop, notePx    = 156, 36
	besideStep, besideX = 106, 320 // of a row with its name at its left
)

// seats is the page of who plays and what for (FR-016 to FR-020).
func (p *Painter) seats(g *page, v application.SetupView) {
	g.Titled(v.Name, "Who plays?", p.Mark)
	w := gameroom.Pick(g.Wide, 1010, gameroom.Upright)
	last, machines := -1, 0
	for i, s := range v.Seats {
		if s.Levels != nil {
			last, machines = i, machines+1
		}
	}
	// Upright there is no room for the levels of several computers unless the names go to the left.
	short := !g.Wide && machines > 1
	y := seatsTop
	for i, s := range v.Seats {
		y = p.seat(g, rect(margin, y, w, 0), s, i, short, i == last)
	}
	x := margin
	if g.Wide {
		x, y = 1110, seatsTop
	}
	y = p.options(g, v, x, y, w)
	y = p.toggles(g, v.Toggles, x, y, w)
	y = g.Tell(v.Note, x, y+30, w, notePx, 45, 6, canvas.Sans, canvas.Start)
	const rulesW, up = 620, 20
	g.Button(rect(x, y-up, rulesW, 96), "The rules of "+v.Name, false, gamepage.Said+6, application.GoRules, 0)
	if full := g.H - gamepage.Foot - 136; y-up+96 > full {
		g.Cut = append(g.Cut, "the page of the seats is too full")
	}
	if v.Stands != "" {
		gameroom.Stands(g, v.Stands)
	} else {
		gameroom.Start(g, "Deal the tiles", gamedesk.Start)
	}
	g.Along(p.Along(gamedesk.GoHome)...)
}

// seat is a row of who may have a seat, with the computer's levels under it. It answers where the next begins.
func (p *Painter) seat(g *page, r image.Rectangle, s gamedesk.SeatView, i int, short, says bool) int {
	const apart = 14
	x, y, w := r.Min.X, r.Min.Y, r.Dx()
	if short {
		bold(g, s.Side, x, y+58, besideX-apart, 38, canvas.Start)
		x, w = x+besideX, w-besideX
	} else {
		gameroom.Label(g, x, y, w, s.Side)
		y += rowDown
	}
	for j, c := range s.Who {
		g.Push(gamepage.Across(rect(x, y, w, rowH), len(s.Who), j, apart), gamepage.Choice(c), choicePx, canvas.Sans, s.Acts[j], i)
	}
	if s.Levels != nil {
		y += levelStep
		gameroom.Pushes(g, rect(x, y, w, rowH), s.Levels, levelPx, gamedesk.SeatLevel, i*len(s.Levels))
		if says {
			y += noteH
			g.Say(gameroom.Strength+" It sees only what a player may see.", x, y+rowH-14, w, gamepage.Label, canvas.Sans, canvas.Start)
		}
	}
	if short {
		return y + besideStep
	}
	return y + rowStep - rowDown
}

// options are the rows of what a match is played for. Upright the short ones share a row.
func (p *Painter) options(g *page, v application.SetupView, x, y, w int) int {
	row := func(o application.Option, x, y, w int) {
		gameroom.Choose(g, rect(x, y, w, rowH), o.Name, o.Of, choicePx, o.Act, 0)
	}
	if g.Wide {
		for _, o := range v.Options {
			row(o, x, y, w)
			y += rowStep
		}
		return y
	}
	const apart = 40
	each := w
	if len(v.Options) > 2 {
		each = (w - apart) / 2
		row(v.Options[2], x+each+apart, y, each)
	}
	row(v.Options[0], x, y, each)
	row(v.Options[1], x, y+rowStep, w)
	return y + 2*rowStep
}

// toggles are what may be had or not, upright two to a row.
func (p *Painter) toggles(g *page, of []application.Toggle, x, y, w int) int {
	const step = 92
	columns := gameroom.Pick(g.Wide, 1, 2)
	for i, t := range of {
		gameroom.Tick(g, gamepage.Across(rect(x, y+i/columns*step, w, step), columns, i%columns, inRow), t.Says, t.On, t.Act, 0)
	}
	return y + (len(of)+columns-1)/columns*step
}

// looks is the page of tiles and tables (FR-150 to FR-157).
func (p *Painter) looks(g *page, d *application.Desk) {
	const apart, between, in, up, spare, namePx, whatPx, used = 20, 14, 24, 22, 130, 44, 34, 10
	what := [application.Looks]string{"Aged ivory on dark wood, a brass pin", "Dark walnut with light pips", "White tiles, a colour for each number", "Black on white, no pictures"}
	names := [application.Looks]string{"Ivory", "Walnut", "Plain", "High contrast"}
	const apartFrom = "The last tile and the places to play are told apart by frame, dashes and number, so no look needs its colours."
	g.Titled("Looks", "Tiles and table", p.Mark)
	columns, h := gameroom.Pick(g.Wide, 2, 1), gameroom.Pick(g.Wide, 424, 328)
	all := g.W - 2*margin
	line, s := p.sampleLine(), p.style
	for i := range int(application.Looks) {
		r := gamepage.Across(rect(margin, top+i/columns*(h+between), all, h), columns, i%columns, apart)
		width, name := edge, names[i]
		if application.Look(i) == d.Look() {
			width, name = used, name+", in use"
		}
		g.Box(r, float64(width))
		g.Spot(r, gamedesk.SetLook, i)
		p.style.Look = application.Look(i)
		p.small(g, rect(r.Min.X+in, r.Min.Y+up, r.Dx()-2*in, h-spare), gameroom.Pick(g.Wide, 2.0, 1.6), line, false)
		bold(g, name, r.Min.X+30, r.Max.Y-58, r.Dx()-200, namePx, canvas.Start)
		plain(g, what[i], r.Min.X+30, r.Max.Y-18, r.Dx()-200, whatPx, canvas.Start)
		p.tile(g, rect(r.Max.X-150, r.Max.Y-94, 126, 63), application.Face{Back: true})
	}
	p.style = s
	y := top + int(application.Looks)/columns*(h+between) + 20
	w := (all - apart) / 2
	if !g.Wide {
		w = all
	}
	x := margin
	if d.Look() != application.HighContrast { // that one is always on white
		on := [application.Cloths]string{"Green felt", "Dark wood", "White"}
		gameroom.Choose(g, rect(x, y, w, rowH), "Table", gamedesk.Choices(int(d.Cloth()), on[:]...), choicePx, application.SetCloth, 0)
		if x += w + apart; !g.Wide {
			x, y = margin, y+rowStep
		}
	}
	figures := 0
	if d.Figures() {
		figures = 1
	}
	gameroom.Choose(g, rect(x, y, w, rowH), "On each half of a tile", gamedesk.Choices(figures, "Pips", "Numbers"), choicePx, application.SetFigures, 0)
	g.Tell(apartFrom, margin, y+rowStep+gameroom.Pick(g.Wide, 60, 30), all, whatPx, saysStep, 2, canvas.Sans, canvas.Start)
	g.Along(p.Along(gamedesk.GoHome)...)
}
