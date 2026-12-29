package laying

import (
	"math"
	"slices"

	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/tiles"
)

type point struct{ x, y int }

func (p point) add(d point, n int) point { return point{p.x + d.x*n, p.y + d.y*n} }
func (p point) back() point              { return point{-p.x, -p.y} }

// Lengths, in halves of a cell.
const (
	half   = 1 // of a cell
	short  = 2 // a tile's short side
	long   = 4
	across = 6 // what has to be left for a double to lie across: itself and then a tile that can turn
	gap    = 1 // between the first run of an arm and what comes back to it
)

// anchor is the tile that a line is laid from: its place in the line and where its middle lies.
type anchor struct {
	piece int
	at    point
}

// limits are how far an arm may go each way.
type limits struct{ x0, y0, x1, y1 int }

// arm is one way out of a tile. at is the middle of the edge where the next tile goes, run the way it goes
// and turn the way it takes at an edge.
type arm struct {
	at, run, turn point
	within        limits
	turned        bool // the last tile lies along the turn
}

// left is how much room there is before the edge.
func (a *arm) left() int {
	switch {
	case a.run.x > 0:
		return a.within.x1 - a.at.x
	case a.run.x < 0:
		return a.at.x - a.within.x0
	case a.run.y > 0:
		return a.within.y1 - a.at.y
	}
	return a.at.y - a.within.y0
}

// strip is a box that begins with the middle of its near edge at p and goes the way d.
func strip(p, d point, length, wide int) Box {
	q := p.add(d, length)
	x, y := d.y*wide/2, d.x*wide/2
	x, y = max(x, -x), max(y, -y)
	return Box{min(p.x, q.x) - x, min(p.y, q.y) - y, max(p.x, q.x) + x, max(p.y, q.y) + y}
}

// step is where the next tile goes and which way it runs; the arm then ends behind it. A double lies across
// where there is room and the tile before it did not turn (FR-071).
func (a *arm) step(double bool) (Box, point) {
	if a.turned { // this one begins the next run, back the other way
		a.turned, a.run = false, a.run.back()
		from := a.at.add(a.turn, half).add(a.run, -half)
		a.at = from.add(a.run, long)
		return strip(from, a.run, long, short), a.run
	}
	from := a.at
	switch room := a.left(); {
	case double && room >= across:
		a.at = from.add(a.run, short)
		return strip(from, a.run, short, long), a.run
	case room >= long:
		a.at = from.add(a.run, long)
		return strip(from, a.run, long, short), a.run
	}
	from = from.add(a.run, -half).add(a.turn, half)
	a.at, a.turned = from.add(a.turn, long), true
	return strip(from, a.turn, long, short), a.turn
}

// placed is a line laid, in halves of a cell.
type placed struct {
	tiles []Tile
	nexts [line.Ends]next
	bent  [tiles.Count]bool // the tile turned the line, so it lies along it
	askew bool              // its spinner does not lie across
	spare []Box             // room kept for the tiles after the next
}

// around is the box round every tile and every place for the next.
func (p *placed) around() Box {
	all := Box{math.MaxInt, math.MaxInt, math.MinInt, math.MinInt}
	for _, b := range p.boxes() {
		all = all.round(b)
	}
	return all
}

func (p *placed) boxes() []Box {
	out := slices.Clone(p.spare)
	for _, t := range p.tiles {
		out = append(out, t.Box)
	}
	for _, n := range p.nexts {
		if n.open {
			// A double and another tile never both go there, so the two may lie over each other.
			out = append(out, n.single.round(n.twice))
		}
	}
	return out
}

// place lays a line from an anchor with room for the next tile and for so many more behind it on every way
// out. Whether it all fits is for sound to say.
func place(l *line.Line, from anchor, room point, spare int) placed {
	board := limits{0, 0, room.x, room.y}
	if l.Len() == 0 {
		n := next{open: true, single: strip(from.at.add(right, -long/2), right, long, short), twice: strip(from.at.add(right, -short/2), right, short, long)}
		p := placed{}
		p.nexts[line.Left] = n
		return p
	}
	pieces := l.Pieces()
	p := placed{tiles: make([]Tile, len(pieces))}
	spinner, spun := l.Spinner()
	hub := pieces[from.piece]
	thick := long
	if hub.Near == hub.Far {
		thick = short
		p.tiles[from.piece] = Tile{strip(from.at.add(right, -short/2), right, short, long), int(hub.Near), int(hub.Far)}
	} else {
		p.tiles[from.piece] = Tile{strip(from.at.add(right, -long/2), right, long, short), int(hub.Near), int(hub.Far)}
	}
	arms := [line.Ends]*arm{
		line.Left:  {at: from.at.add(right, -thick/2), run: left, turn: up, within: board},
		line.Right: {at: from.at.add(right, thick/2), run: right, turn: down, within: board},
	}
	quarters := spun && from.piece == spinner
	if quarters {
		arms[line.Left].within = quarter(line.Left, from.at, room)
		arms[line.Right].within = quarter(line.Right, from.at, room)
	}
	for _, way := range outwards(pieces, from.piece) {
		p.lay(pieces, way, arms[way.end])
	}
	if spun {
		s := p.tiles[spinner]
		// A spinner has to lie across; else its own ends would have nowhere to go.
		p.askew = !s.Upright() || p.bent[spinner]
		middle := point{(s.X0 + s.X1) / 2, (s.Y0 + s.Y1) / 2}
		arms[line.Up] = &arm{at: middle.add(up, long/2), run: up, turn: right, within: quarter(line.Up, middle, room)}
		arms[line.Down] = &arm{at: middle.add(down, long/2), run: down, turn: left, within: quarter(line.Down, middle, room)}
		for _, e := range []line.End{line.Up, line.Down} {
			p.lay(pieces, way{e, on(pieces, e, 0), false}, arms[e])
		}
	}
	for e := range line.Ends {
		if l.Open(e) {
			p.nexts[e] = arms[e].next(l.Number(e))
		}
		if a := arms[e]; a != nil && spare > 0 {
			for i := range spare + 1 {
				if b, _ := a.step(false); i > 0 || !l.Open(e) {
					p.spare = append(p.spare, b)
				}
			}
		}
	}
	return p
}

var (
	left  = point{x: -1}
	right = point{x: 1}
	up    = point{y: -1}
	down  = point{y: 1}
)

// quarter is what an arm of a spinner has of the board (FR-075): to the right and down, down and to the
// left, to the left and up, up and to the right.
func quarter(e line.End, middle, room point) limits {
	const clear = long/2 + gap
	switch e {
	case line.Right:
		return limits{middle.x + clear, 0, room.x, room.y}
	case line.Left:
		return limits{0, 0, middle.x - clear, room.y}
	case line.Down:
		return limits{0, middle.y + clear, room.x, room.y}
	}
	return limits{0, 0, room.x, middle.y - clear}
}

// way is the pieces of an arm from the anchor outwards. inwards is whether each was joined by its other
// side: those between the anchor and the first tile of the line.
type way struct {
	end     line.End
	pieces  []int
	inwards bool
}

// on are the pieces played at an end after a piece, by their place in the line; the first tile was played at
// none.
func on(pieces []line.Piece, e line.End, after int) (out []int) {
	for i, p := range pieces {
		if i > after && p.On == e {
			out = append(out, i)
		}
	}
	return out
}

// outwards are the ways out of the anchor along the line. Where the anchor was played at one end, the way to
// the other goes back over what lies between it and the first tile.
func outwards(pieces []line.Piece, from int) (out []way) {
	for _, e := range []line.End{line.Left, line.Right} {
		if from == 0 || pieces[from].On == e {
			out = append(out, way{e, on(pieces, e, from), false})
			continue
		}
		var back []int
		for _, i := range on(pieces, pieces[from].On, 0) {
			if i < from {
				back = append([]int{i}, back...)
			}
		}
		out = append(out, way{e, append(back, 0), true}, way{e, on(pieces, e, 0), false})
	}
	return out
}

// lay puts the pieces of a way at the end of an arm.
func (p *placed) lay(pieces []line.Piece, w way, a *arm) {
	for _, i := range w.pieces {
		near, far := int(pieces[i].Near), int(pieces[i].Far)
		// The first tile has its near half on the left; the others between it and the anchor lead back to it.
		if i == 0 && w.end == line.Left || i > 0 && w.inwards {
			near, far = far, near
		}
		b, run := a.step(near == far)
		p.bent[i] = a.turned
		if run.x+run.y < 0 {
			near, far = far, near
		}
		p.tiles[i] = Tile{b, near, far}
	}
}

// next is the room for a tile behind an arm.
func (a *arm) next(number int) next {
	one, two := *a, *a
	single, run := one.step(false)
	twice, _ := two.step(true)
	return next{open: true, number: number, back: run.x+run.y < 0, single: single, twice: twice}
}

// sound reports whether everything, moved down so far, lies on the board and nothing over anything else.
func (p *placed) sound(room point, down int) bool {
	all := p.boxes()
	for i, b := range all {
		if b.X0 < 0 || b.Y0+down < 0 || b.X1 > room.x || b.Y1+down > room.y {
			return false
		}
		if slices.ContainsFunc(all[i+1:], b.hits) {
			return false
		}
	}
	return !p.askew
}
