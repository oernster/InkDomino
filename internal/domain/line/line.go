// Package line is the tiles played, joined end to end. It has the ends where another may go. It knows how tiles
// join and what the ends add up to; which of them a game lets a player use is for the rules.
package line

import (
	"errors"
	"fmt"

	"inkdomino/internal/domain/tiles"
)

// End is a place where a tile may be joined. It stays the same end while tiles are added there, whatever
// number it shows (FR-042). Up and Down are the two ends of a spinner.
type End uint8

const (
	Left End = iota
	Right
	Up
	Down
	Ends // the number of them
)

var names = [Ends]string{"left", "right", "up", "down"}

// String is what an end is called in a kept game.
func (e End) String() string { return names[e] }

// ErrEnd is a text that names no end.
var ErrEnd = errors.New("there is no such end")

// ReadEnd is the end of a text such as left.
func ReadEnd(text string) (End, error) {
	for e, n := range names {
		if n == text {
			return End(e), nil
		}
	}
	return 0, fmt.Errorf("%w: %q", ErrEnd, text)
}

// Piece is a tile as it was joined: Near lies against the tile before it, Far is the new end. The first
// tile of a line has Near on its left and Far on its right; its On says nothing.
type Piece struct {
	Near, Far uint8
	On        End
}

// Tile is the domino it is.
func (p Piece) Tile() tiles.Tile { return tiles.Of(int(p.Near), int(p.Far)) }

// Line is what has been played, in the order it was. It is a plain value: a copy shares nothing.
type Line struct {
	spins  bool // the first double is a spinner
	n      uint8
	pieces [tiles.Count]Piece
	played tiles.Hand
	// last is the piece at each end, counted from 1; 0 where none has begun.
	last [Ends]uint8
	// spinner is the first double, counted from 1; covered is how many of its long sides are.
	spinner, covered uint8
}

// New is an empty line; spins is whether its first double is a spinner.
func New(spins bool) Line { return Line{spins: spins} }

// Len is how many tiles are in it.
func (l *Line) Len() int { return int(l.n) }

// Pieces are they, in the order they were played.
func (l *Line) Pieces() []Piece {
	return append([]Piece(nil), l.pieces[:l.n]...)
}

// Played are they as a hand.
func (l *Line) Played() tiles.Hand { return l.played }

// Spinner is which piece is the spinner, from 0.
func (l *Line) Spinner() (int, bool) { return int(l.spinner) - 1, l.spinner > 0 }

// First is the line as it was after so many tiles.
func (l *Line) First(n int) Line {
	out := New(l.spins)
	for _, p := range l.pieces[:n] {
		out = out.Put(p.Tile(), p.On)
	}
	return out
}

// Open reports whether a tile may be joined at an end. A spinner's own ends open once both its long sides
// are covered (F5).
func (l *Line) Open(e End) bool {
	const sides = 2
	return l.n > 0 && (e <= Right || l.covered == sides)
}

// Number is what an open end shows.
func (l *Line) Number(e End) int {
	switch {
	case l.last[e] == 0:
		return int(l.pieces[l.spinner-1].Far)
	case l.last[e] == 1 && e == Left:
		return int(l.pieces[0].Near)
	}
	return int(l.pieces[l.last[e]-1].Far)
}

// Fits reports whether a tile goes on an end.
func (l *Line) Fits(t tiles.Tile, e End) bool { return l.Open(e) && t.Has(l.Number(e)) }

// Fitting are the tiles of the whole set that show the number of an open end.
func (l *Line) Fitting() (out tiles.Hand) {
	for e := range Ends {
		if l.Open(e) {
			out |= tiles.With(l.Number(e))
		}
	}
	return out
}

// Put is the line with another tile at an end where it fits; the first of a line goes anywhere.
func (l *Line) Put(t tiles.Tile, e End) Line {
	next := *l
	next.n++
	next.played |= tiles.Holding(t)
	p := Piece{t.Low, t.High, e}
	if l.n > 0 {
		near := l.Number(e)
		p = Piece{uint8(near), uint8(t.Other(near)), e}
		if l.spinner > 0 && l.last[e] == l.spinner {
			next.covered++
		}
		next.last[e] = next.n
	} else {
		next.last[Left], next.last[Right] = next.n, next.n
	}
	next.pieces[l.n] = p
	if l.spins && l.spinner == 0 && t.Double() {
		next.spinner = next.n
		if l.n > 0 {
			next.covered++ // it was joined by one of its sides
		}
	}
	return next
}

// counted is what an end adds to the count: a double counts both its halves until a tile is played on its
// free side (F9, F10); a spinner's end that waits for a tile counts nothing (F11).
func (l *Line) counted(e End) int {
	if l.last[e] == 0 {
		return 0
	}
	number, p := l.Number(e), l.pieces[l.last[e]-1]
	if p.Near == p.Far && l.n > 1 {
		return 2 * number
	}
	return number // the two halves of a double that lies alone are its two ends
}

// Counts is what each end that has begun adds, in the order of the ends.
func (l *Line) Counts() (out []int) {
	for e := range Ends {
		if l.last[e] > 0 {
			out = append(out, l.counted(e))
		}
	}
	return out
}

// Total is what they add up to.
func (l *Line) Total() (n int) {
	for e := range Ends {
		n += l.counted(e)
	}
	return n
}
