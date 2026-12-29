// Package belief is what an observation makes certain of the tiles a seat cannot see. It adds nothing to that
// (FR-114). It also deals those tiles anew among the hidden places in keeping with that (FR-115).
//
// A pass proves that the player held none of the numbers at the ends at that moment. So does a draw where a
// game lets a player draw only with nothing to play; where they may draw at will it proves nothing. A tile
// drawn later is not touched by what was proved before.
package belief

import (
	"slices"

	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/seen"
	"inkdomino/internal/domain/tiles"
)

// places are some hidden places of which the same is known: that none of the tiles in never lies there.
type places struct {
	seat  int // Nobody for the boneyard
	many  int
	never tiles.Hand
}

// Belief is what is certain at one moment.
type Belief struct {
	unseen []tiles.Tile
	places []places
	// ways[i] is in how many ways the tiles from the i-th on can fill the places that are left, by how many
	// of each are; step is what one place of each kind is worth in that number.
	ways [][]float64
	step []int
}

// Of is what an observation makes certain.
func Of(o seen.Observation) Belief {
	r, _ := rules.ByID(o.Rules)
	hidden, sound := told(r, o)
	unseen := tiles.All &^ o.Hand &^ o.Line.Played()
	b := Belief{unseen: unseen.Tiles()}
	many := o.Boneyard
	for seat, held := range o.Held {
		if seat == o.Seat {
			continue
		}
		many += held
		for _, p := range hidden[seat] {
			held -= p.many
			if p.many > 0 {
				b.places = merged(b.places, places{seat, p.many, p.never & unseen})
			}
		}
		sound = sound && held == 0
	}
	b.places = append(b.places, places{seat: rules.Nobody, many: o.Boneyard})
	if sound && many == len(b.unseen) {
		b.fill()
	}
	return b
}

// merged adds places to others, as one with the last of them where the same is known of both.
func merged(all []places, p places) []places {
	if last := len(all) - 1; last >= 0 && all[last].seat == p.seat && all[last].never == p.never {
		all[last].many += p.many
		return all
	}
	return append(all, p)
}

// told goes through what everybody saw of this deal. It answers the places in each hand, those longest held
// first; sound is whether all of it can be true.
func told(r *rules.Rules, o seen.Observation) (hidden [rules.MostSeats][]places, sound bool) {
	began := 0
	for i, e := range o.Events {
		if e.Kind == seen.Dealt {
			began = i
		}
	}
	for seat := range o.Seats {
		hidden[seat] = []places{{seat: seat, many: r.Each[o.Seats]}}
	}
	lies := line.New(r.Spinner)
	for _, e := range o.Events[began:] {
		if e.Kind == seen.Counted {
			break // the hands lie open: there is nothing left to prove
		}
		held := hidden[e.Seat]
		switch {
		case e.Kind == seen.Passed, e.Kind == seen.Drew && r.Drawing == rules.WhenStuck:
			for i := range held {
				held[i].never |= lies.Fitting()
			}
		case e.Kind == seen.Played:
			lies = lies.Put(e.Tile, e.End)
			// What was proved of a place holds for every place filled before it. So the tile is taken from the
			// oldest that may have held it: whatever other place it came from, no more could be left open.
			at := slices.IndexFunc(held, func(p places) bool { return p.many > 0 && !p.never.Has(e.Tile) })
			if e.Seat != o.Seat {
				if at < 0 {
					return hidden, false
				}
				held[at].many--
			}
		}
		if e.Kind == seen.Drew {
			hidden[e.Seat] = append(held, places{seat: e.Seat, many: 1})
		}
	}
	return hidden, true
}

// fill counts the ways, from the last tile back.
func (b *Belief) fill() {
	size := 1
	b.step = make([]int, len(b.places))
	for i, p := range b.places {
		b.step[i] = size
		size *= p.many + 1
	}
	b.ways = make([][]float64, len(b.unseen)+1)
	last := make([]float64, size)
	last[0] = 1
	b.ways[len(b.unseen)] = last
	for i := len(b.unseen) - 1; i >= 0; i-- {
		here, after := make([]float64, size), b.ways[i+1]
		for left := range here {
			for k := range b.places {
				if n := b.free(i, k, left); n > 0 {
					here[left] += float64(n) * after[left-b.step[k]]
				}
			}
		}
		b.ways[i] = here
	}
}

// free is how many places of a kind the i-th tile may go to, of those that are left.
func (b *Belief) free(i, kind, left int) int {
	p := b.places[kind]
	if p.never.Has(b.unseen[i]) {
		return 0
	}
	return left / b.step[kind] % (p.many + 1)
}

// Possible reports whether any deal is in keeping with what was seen (FR-116).
func (b *Belief) Possible() bool {
	return b.ways != nil && b.ways[0][len(b.ways[0])-1] > 0
}

// Never are the tiles a seat is sure not to hold.
func (b *Belief) Never(seat int) tiles.Hand {
	out := tiles.All
	for _, p := range b.places {
		if p.seat == seat {
			out &= p.never
		}
	}
	return out
}

// Chance is what a made-up deal is drawn with.
type Chance interface {
	Below(n int) int
	Share() float64
}

// Deal deals the unseen tiles anew, every way that is Possible as likely as any other. It adds to hands what
// the other seats hold and answers the boneyard, the next to be drawn first.
func (b *Belief) Deal(c Chance, hands *[rules.MostSeats]tiles.Hand) (bone []tiles.Tile) {
	left := len(b.ways[0]) - 1
	for i, t := range b.unseen {
		at, to := c.Share()*b.ways[i][left], 0
		for k := range b.places {
			if n := b.free(i, k, left); n > 0 {
				if ways := float64(n) * b.ways[i+1][left-b.step[k]]; ways > 0 {
					to = k // the last that is possible stands where rounding leaves a little over
					if at < ways {
						break
					}
					at -= ways
				}
			}
		}
		left -= b.step[to]
		if seat := b.places[to].seat; seat != rules.Nobody {
			hands[seat] |= tiles.Holding(t)
		} else {
			// Each place of the boneyard is as likely as the next.
			bone = append(bone, t)
			other := c.Below(len(bone))
			bone[len(bone)-1], bone[other] = bone[other], bone[len(bone)-1]
		}
	}
	return bone
}
