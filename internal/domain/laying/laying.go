// Package laying is where each tile of a line goes on the table and where the next may go (FR-070 to FR-077).
//
// The page asks Lay for the board it has and the line there is. The answer follows from these two alone:
// the line is laid tile by tile as it was played, each keeping its place while the next one fits, so that
// the same line always lies the same way.
//
// Inside the package lengths are in halves of a cell, a cell being the side of half a tile. So a tile is 4
// by 2 and the middle of an edge is a whole number.
package laying

import (
	"slices"

	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/tiles"
)

// Board is the room there is, in pixels.
type Board struct{ Width, Height int }

// Cells are the sizes a line is laid at, the largest first (FR-072).
var Cells = []int{110, 100, 90, 80, 70, 60, 50}

// Box is a rectangle; X1 and Y1 are just outside it.
type Box struct{ X0, Y0, X1, Y1 int }

func (b Box) hits(o Box) bool { return b.X0 < o.X1 && o.X0 < b.X1 && b.Y0 < o.Y1 && o.Y0 < b.Y1 }

// round is the box that holds both.
func (b Box) round(o Box) Box {
	return Box{min(b.X0, o.X0), min(b.Y0, o.Y0), max(b.X1, o.X1), max(b.Y1, o.Y1)}
}

func (b Box) moved(x, y int) Box { return Box{b.X0 + x, b.Y0 + y, b.X1 + x, b.Y1 + y} }

// Tile is a tile as it is drawn: First is the number above or on the left, Second the other.
type Tile struct {
	Box
	First, Second int
}

// Upright reports whether its halves stand one above the other.
func (t Tile) Upright() bool { return t.Y1-t.Y0 > t.X1-t.X0 }

// Laid is a line on the table, in pixels from the corner of the board.
type Laid struct {
	Cell int
	// Tiles are those of the line in the order they were played, so the last one played is the last.
	Tiles []Tile
	// Again is how many times the line had to be laid anew (FR-074).
	Again int
	// Fits is whether there was room at any of the Cells; where there is none nothing is laid.
	Fits  bool
	nexts [line.Ends]next
	bare  bool // no tile has been played
}

// next is the room for a tile at an open end: for one that is no double and for a double.
type next struct {
	open          bool
	number        int
	back          bool // the way out runs to the left or up
	single, twice Box
}

// Lay lays a line on a board.
func Lay(b Board, l line.Line) Laid {
	var at anchor
	var put placed
	size, again := 0, 0
	for n := 0; n <= l.Len(); n++ {
		sofar := l.First(n)
		if n > 0 {
			if put = place(&sofar, at, rooms(b, Cells[size]), 0); put.sound(rooms(b, Cells[size]), 0) {
				continue
			}
			again++
		}
		for fits := false; !fits; {
			if at, fits = anew(&sofar, rooms(b, Cells[size])); fits {
				put = place(&sofar, at, rooms(b, Cells[size]), 0)
			} else if size++; size == len(Cells) {
				return Laid{}
			}
		}
	}
	return put.pixels(b, Cells[size], again)
}

// rooms is how many halves of a cell a board has each way.
func rooms(b Board, cell int) point { return point{2 * b.Width / cell, 2 * b.Height / cell} }

// mostSpare is how many tiles beyond the next one room is looked for on every way out.
const mostSpare = 8

// anew looks for where to lay a line from so that it can grow longest before it has to be laid anew again: its
// spinner if it has one, else its first tile. Of places as good as each other it takes the one nearest the
// middle.
func anew(l *line.Line, room point) (best anchor, fits bool) {
	spinner, has := l.Spinner()
	for spare, middles := 0, starts(room, has); len(middles) > 0 && spare <= mostSpare; {
		from := anchor{at: middles[0]}
		if has {
			from.piece = spinner
		}
		put, down := place(l, from, room, spare), 0
		if !has {
			// The two ways out never ask how high the board is, so the line is brought to its middle afterwards.
			all := put.around()
			down = (room.y - all.Y1 - all.Y0) / 2
			from.at.y += down
		}
		if !put.sound(room, down) {
			middles = middles[1:]
			continue
		}
		best, fits, spare = from, true, spare+1
	}
	return best, fits
}

// starts are the places tried for the middle of the tile a line is laid from, the nearest to the middle of the
// board first: every one on a level; for a spinner one in each cell of the board.
func starts(room point, spinner bool) (out []point) {
	if spinner {
		for y := 0; y <= room.y; y += short {
			for x := 0; x <= room.x; x += short {
				out = append(out, point{x, y})
			}
		}
	} else {
		for x := range room.x {
			out = append(out, point{x, room.y / 2})
		}
	}
	away := func(p point) int { return (2*p.x-room.x)*(2*p.x-room.x) + (2*p.y-room.y)*(2*p.y-room.y) }
	slices.SortStableFunc(out, func(a, b point) int { return away(a) - away(b) })
	return out
}

// pixels is a line as the page draws it. What is left over at the edges is shared between them.
func (p placed) pixels(b Board, cell, again int) Laid {
	out := Laid{Cell: cell, Again: again, Fits: true, bare: len(p.tiles) == 0}
	room := rooms(b, cell)
	x, y := (2*b.Width-room.x*cell)/4, (2*b.Height-room.y*cell)/4
	px := func(b Box) Box {
		return Box{b.X0 * cell / 2, b.Y0 * cell / 2, b.X1 * cell / 2, b.Y1 * cell / 2}.moved(x, y)
	}
	for _, t := range p.tiles {
		t.Box = px(t.Box)
		out.Tiles = append(out.Tiles, t)
	}
	for e, n := range p.nexts {
		n.single, n.twice = px(n.single), px(n.twice)
		out.nexts[e] = n
	}
	return out
}

// Outline is where a tile would lie at an end and how it would be turned (FR-076). It answers nothing where
// the tile does not fit.
func (l Laid) Outline(t tiles.Tile, e line.End) (Tile, bool) {
	n := l.nexts[e]
	if l.bare {
		n.number = int(t.Low)
	}
	if !n.open || !t.Has(n.number) {
		return Tile{}, false
	}
	b, first, second := n.single, n.number, t.Other(n.number)
	if t.Double() {
		b = n.twice
	}
	if n.back {
		first, second = second, first
	}
	return Tile{b, first, second}, true
}

// Places are the ends a tile fits, in the order they are numbered on the page.
func (l Laid) Places(t tiles.Tile) (out []line.End) {
	for e := range line.Ends {
		if _, fits := l.Outline(t, e); fits {
			out = append(out, e)
		}
	}
	return out
}

// Near is how far from an outline a tap still counts, in pixels (FR-077).
const Near = 45

// Touch is the box round the outline of a tile at an end in which a tap means that place. Where it would lie over
// that of another place it ends halfway between the two. It is empty where the tile does not fit.
func (l Laid) Touch(t tiles.Tile, e line.End) Box {
	o, fits := l.Outline(t, e)
	if !fits {
		return Box{}
	}
	out := Box{o.X0 - Near, o.Y0 - Near, o.X1 + Near, o.Y1 + Near}
	for _, other := range l.Places(t) {
		n, _ := l.Outline(t, other)
		if other == e || !out.hits(Box{n.X0 - Near, n.Y0 - Near, n.X1 + Near, n.Y1 + Near}) {
			continue
		}
		// It is cut across the way in which the two are further apart.
		if max(n.X0-o.X1, o.X0-n.X1) >= max(n.Y0-o.Y1, o.Y0-n.Y1) {
			out.X0, out.X1 = cut(out.X0, out.X1, o.X0, o.X1, n.X0, n.X1)
		} else {
			out.Y0, out.Y1 = cut(out.Y0, out.Y1, o.Y0, o.Y1, n.Y0, n.Y1)
		}
	}
	return out
}

// cut ends the stretch from to to halfway between the two it is about: a to b and the other, c to d.
func cut(from, to, a, b, c, d int) (int, int) {
	if c >= b {
		return from, min(to, (b+c)/2)
	}
	return max(from, (a+d)/2), to
}
