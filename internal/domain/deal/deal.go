// Package deal plays one deal of any of the games from any hands: what the one to play may do, what it comes
// to and when the deal is over. The game on the table is played with it; so are the deals an opponent makes
// up. It knows nothing of who holds the real tiles: package domino keeps those.
package deal

import (
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/tiles"
)

// Deal is where a deal stands. It is a plain value: a copy plays on by itself.
type Deal struct {
	Rules *rules.Rules
	Seats int
	Hands [rules.MostSeats]tiles.Hand
	Line  line.Line
	// Turn is the seat to play. Passed is how many have passed one after another.
	Turn, Passed int
	// Must is a tile that has to be led, if any (L4).
	Must tiles.Hand

	bone [tiles.Count]tiles.Tile
	left int // how many of bone nobody holds; the last of them is the next to be drawn
	out  int // the seat that played every tile, counted from 1
	over bool
}

// New is a deal before its first tile. bone are the tiles nobody holds, the next to be drawn first.
func New(r *rules.Rules, hands []tiles.Hand, bone []tiles.Tile, leader int) Deal {
	d := Deal{Rules: r, Seats: len(hands), Turn: leader, Line: line.New(r.Spinner)}
	copy(d.Hands[:], hands)
	d.Fill(bone)
	return d
}

// Fill makes these the tiles nobody holds, the next to be drawn first.
func (d *Deal) Fill(bone []tiles.Tile) {
	d.left = len(bone)
	for i, t := range bone {
		d.bone[d.left-1-i] = t
	}
}

// Bone are the tiles nobody holds, the next to be drawn first.
func (d *Deal) Bone() []tiles.Tile {
	out := make([]tiles.Tile, d.left)
	for i := range out {
		out[i] = d.bone[d.left-1-i]
	}
	return out
}

// Boneyard is how many there are.
func (d *Deal) Boneyard() int { return d.left }

// MayDraw is how many of them can still be drawn (D4, D6).
func (d *Deal) MayDraw() int {
	if d.Rules.Drawing == rules.Never {
		return 0
	}
	return max(0, d.left-d.Rules.Reserve)
}

// Over reports whether the deal has ended. Out is the seat that played every tile, else Nobody.
func (d *Deal) Over() bool { return d.over }
func (d *Deal) Out() int   { return d.out - 1 }

// Shut reports a line that no tile outside it can ever go on, as anybody can see.
func (d *Deal) Shut() bool {
	return d.Line.Len() > 0 && d.Line.Fitting()&^d.Line.Played() == 0
}

// Legal adds what the one to play may do to into (FR-041); nothing once the deal is over.
func (d *Deal) Legal(into []rules.Action) []rules.Action {
	if d.over {
		return into
	}
	hand := d.Hands[d.Turn]
	if d.Line.Len() == 0 {
		if d.Must != 0 {
			hand = d.Must
		}
		for hand != 0 {
			var t tiles.Tile
			t, hand = hand.Next()
			into = append(into, rules.Action{Kind: rules.Lead, Tile: t})
		}
		return into
	}
	none := len(into)
	for hand &= d.Line.Fitting(); hand != 0; {
		var t tiles.Tile
		t, hand = hand.Next()
		for e := range line.Ends {
			if d.Line.Fits(t, e) {
				into = append(into, rules.Action{Kind: rules.Play, Tile: t, End: e})
			}
		}
	}
	stuck := len(into) == none
	switch {
	case d.MayDraw() > 0 && (stuck || d.Rules.Drawing == rules.AtWill):
		into = append(into, rules.Action{Kind: rules.Draw})
	case stuck:
		into = append(into, rules.Action{Kind: rules.Pass})
	}
	return into
}

// Play does what Legal allows and answers what it scored at once. Whether it is allowed is for the caller to
// have asked.
func (d *Deal) Play(a rules.Action) (scored int) {
	switch a.Kind {
	case rules.Draw:
		d.left--
		d.Hands[d.Turn] |= tiles.Holding(d.bone[d.left])
		return 0
	case rules.Pass:
		d.Passed++
	default:
		d.Line = d.Line.Put(a.Tile, a.End)
		d.Hands[d.Turn] &^= tiles.Holding(a.Tile)
		d.Passed = 0
		if d.Hands[d.Turn] == 0 {
			d.out = d.Turn + 1
		}
		scored = d.Rules.Scores(d.Line.Total())
	}
	// Whoever draws all there is still passes before a shut line ends the deal, so that they see what they
	// drew (case D-4).
	d.over = d.out > 0 || d.Passed == d.Seats || d.MayDraw() == 0 && d.Shut()
	if !d.over {
		d.Turn = (d.Turn + 1) % d.Seats
	}
	return scored
}

// Pips are what each seat holds.
func (d *Deal) Pips() []int {
	out := make([]int, d.Seats)
	for i := range out {
		out[i] = d.Hands[i].Pips()
	}
	return out
}
