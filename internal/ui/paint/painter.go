// Package paint draws InkDomino's pages in each layout. Every place, size and word is that of the approved drawings;
// what is the same in every board game's app is drawn by the shared gameroom.
package paint

import (
	"image"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gameloop"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
	"remarkablepro-common/ui/writing"

	"inkdomino/internal/application"
	"inkdomino/internal/domain/opponent"
	"inkdomino/internal/domain/tiles"
	"inkdomino/internal/ui/look"
)

type page = gameroom.Page

// Painter draws in one layout. One goroutine uses it, as it does the art and the fonts.
type Painter struct {
	*gameroom.Painter
	art   *look.Art
	style look.Style // of the page being drawn
}

// Painters are those of both layouts.
type Painters struct{ gameroom.Both[*Painter] }

// All that is beside a board on its side.
const panelX, panelW = 1610, 510

// Sizes that several pages share.
const (
	margin   = gamepage.Margin
	top      = 150 // of what is under a page's title
	buttonH  = 100
	buttonPx = 44
	edge     = 3 // of a box
	strong   = 9 // of one that is meant
	inRow    = 16
)

// New is the painters of an app that calls itself so.
func New(f *canvas.Fonts, art *look.Art, about screens.About) Painters {
	kit := gameroom.Kit{Name: application.Name, Motto: application.Motto, Mark: about.Mark, Left: panelX, Room: panelW,
		Tools: map[gamedesk.Act]gameroom.Tool{
			gamedesk.Resign:    {Sign: gamepage.Resign, Label: "Give up"},
			application.GoBack: {Sign: gamepage.TakeBack, Label: "Go back"},
		}}
	return Painters{gameroom.Pair(func(l surface.Layout) *Painter { return &Painter{Painter: gameroom.New(f, l, kit), art: art} })}
}

// App is what the run loop runs: the desk as it is drawn, with what thinks for the computer. A page whose layout has
// changed has its hand covered before it is drawn (FR-096).
func (p Painters) App(d *application.Desk, t *application.Thinker) gameloop.App[application.Job, opponent.Answer] {
	return gameloop.App[application.Job, opponent.Answer]{
		Desk: d, Job: d.Job, Think: t.Think, Took: d.Took,
		Page: func(l surface.Layout) gameroom.Drawn {
			d.Held(l)
			return p.For(l).Page(d)
		},
		Room: func(l surface.Layout) *gameroom.Painter { return p.For(l).Painter },
	}
}

// Page draws the page that is showing.
func (p *Painter) Page(d *application.Desk) gameroom.Drawn {
	const ratings = "A rating holds on this tablet only and says how the players here compare. Each game has its own. Only a rated match of two named people changes it."
	const figure = 160 // from one column of a player's tables to the next
	g := p.Begin()
	p.style = look.Style{Look: d.Look(), Cloth: d.Cloth(), Figures: d.Figures()}
	note := d.Note()
	var box *writing.Box
	switch d.Page() {
	case gamedesk.Front:
		p.front(g, d)
	case gamedesk.New:
		p.five(g, d.Five())
	case application.Seating:
		p.seats(g, d.Setup())
	case gamedesk.Play, gamedesk.Trying:
		p.match(g, d)
	case gamedesk.Replay:
		p.replay(g, d.Replay())
	case gamedesk.Games:
		gameroom.Games(p.Painter, g, d.Games(gameroom.GamesEach), p.thumb(d))
	case gamedesk.Players:
		p.Players(g, d.Everyone(gameroom.PlayersEach(g.Wide)), ratings)
	case gamedesk.Player:
		p.Player(g, d.Player(), figure)
	case gamedesk.Naming:
		box = p.Naming(g, d.Naming(), "0 points, 7 tiles", p.token(g))
	case gamedesk.Looks:
		p.looks(g, d)
	case gamedesk.How:
		p.lesson(g, d)
	}
	return p.Ends(g, note, box)
}

// match is one of the pages of a match.
func (p *Painter) match(g *page, d *application.Desk) {
	switch d.Kind() {
	case application.Standing:
		v := d.Paused()
		p.Paused(g, v, func(g *page, r image.Rectangle, i int) { g.Seat(r, gameroom.Plate(v.Plates[i]), p.token(g)) })
	case application.Leaving:
		p.leaving(g, d.Leaving())
	case application.Counting:
		p.count(g, d.Count())
	case application.Ending:
		p.result(g, d.Result())
	default:
		p.table(g, d.Table())
	}
}

// token is a player's sign: a tile standing on its edge, its back to everyone.
func (p *Painter) token(g *page) func(image.Rectangle) {
	return func(r image.Rectangle) {
		p.art.Back(g.Canvas, rect(r.Min.X+r.Dx()/4, r.Min.Y, r.Dx()/2, r.Dx()/2*2), p.style)
	}
}

// tile is a tile in a place of its own; what is told of it is its face, where there is one.
func (p *Painter) tile(g *page, r image.Rectangle, f application.Face) {
	if f.Back {
		p.art.Back(g.Canvas, r, p.style)
		return
	}
	p.art.Tile(g.Canvas, r, p.style, f.First, f.Second)
}

// faces are tiles as they stand in a hand; backs so many face down.
func faces(of []tiles.Tile) (out []application.Face) {
	for _, t := range of {
		out = append(out, application.Face{First: int(t.Low), Second: int(t.High)})
	}
	return out
}

func backs(n int) []application.Face {
	out := make([]application.Face, n)
	for i := range out {
		out[i].Back = true
	}
	return out
}

// few puts some tiles side by side in the middle of r, as large as they go, lying or upright.
func (p *Painter) few(g *page, r image.Rectangle, of []application.Face, upright bool) {
	const apart = 12
	long, tall := 2, 1
	if upright {
		long, tall = 1, 2
	}
	n := len(of)
	k := min((r.Dx()-apart*(n-1))/n/long, r.Dy()/tall)
	x := r.Min.X + (r.Dx()-n*k*long-apart*(n-1))/2
	for i, f := range of {
		p.tile(g, rect(x+i*(k*long+apart), r.Min.Y+(r.Dy()-k*tall)/2, k*long, k*tall), f)
	}
}

// packed puts upright tiles into r from its left, in as many rows as let them be largest and none wider than most.
func (p *Painter) packed(g *page, r image.Rectangle, of []application.Face, most int) {
	const apart = 8
	if len(of) == 0 {
		return
	}
	best, row := 0, 0
	for rows := 1; rows <= 4; rows++ {
		each := (len(of) + rows - 1) / rows
		if k := min(most, (r.Dx()+apart)/each-apart, ((r.Dy()+apart)/rows-apart)/2); k > best {
			best, row = k, each
		}
	}
	for i, f := range of {
		p.tile(g, rect(r.Min.X+i%row*(best+apart), r.Min.Y+i/row*(2*best+apart), best, 2*best), f)
	}
}

// How many times smaller than on a game's page a table is drawn.
const (
	asLarge         = 1.0
	onFront         = 1.35
	inList          = 4.5
	onTile          = 3.2
	inLesson        = .96
	inLessonUpright = .79
)

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }

// bold and plain say a line in black.
func bold(g *page, s string, x, y, room, px int, a canvas.Anchor) {
	g.Fit(s, x, y, room, px, gamepage.Label, canvas.SansBold, theme.Black, a)
}

func plain(g *page, s string, x, y, room, px int, a canvas.Anchor) {
	g.Fit(s, x, y, room, px, gamepage.Label, canvas.Sans, theme.Black, a)
}
