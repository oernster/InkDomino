package laying

import (
	"fmt"
	"slices"
	"testing"

	"inkdomino/internal/domain/chance"
	"inkdomino/internal/domain/deal"
	"inkdomino/internal/domain/dealing"
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/tiles"
)

// The boards of the drawn pages with the room inside their frame, then those of REQUIREMENTS.md 3.6.
var (
	drawn = []Board{{1470, 1070}, {1480, 964}}
	wider = []Board{{1490, 1540}, {1540, 1220}}
)

// played is a deal played to its end at random; its Line is what lies on the table then.
func played(r *rules.Rules, seed uint64) line.Line {
	c := chance.From(seed)
	seats := r.Least
	order := dealing.Shuffle(tiles.Set(tiles.Six), c.Below)
	hands, each := make([]tiles.Hand, seats), r.Each[seats]
	for i := range hands {
		hands[i] = tiles.Holding(order[i*each : (i+1)*each]...)
	}
	d := deal.New(r, hands, order[seats*each:], 0)
	for !d.Over() {
		can := d.Legal(nil)
		d.Play(can[c.Below(len(can))])
	}
	return d.Line
}

// checked holds that a line lies as it should: on the board, nothing over anything else, each tile showing its
// own numbers and touching the one it was joined to with the same number.
func checked(t *testing.T, b Board, l line.Line, got Laid) {
	t.Helper()
	if !got.Fits || len(got.Tiles) != l.Len() {
		t.Fatalf("%v on %v is not laid", l.Pieces(), b)
	}
	var boxes []Box
	pieces := l.Pieces()
	last := [line.Ends]int{}
	spinner, _ := l.Spinner()
	last[line.Up], last[line.Down] = spinner, spinner
	for i, tile := range got.Tiles {
		p := pieces[i]
		if tiles.Of(tile.First, tile.Second) != p.Tile() {
			t.Fatalf("tile %d shows %d-%d, not %v", i, tile.First, tile.Second, p.Tile())
		}
		w, h := tile.X1-tile.X0, tile.Y1-tile.Y0
		if min(w, h) != got.Cell || max(w, h) != 2*got.Cell {
			t.Fatalf("tile %d is %d by %d at %d", i, w, h, got.Cell)
		}
		boxes = append(boxes, tile.Box)
		if i > 0 {
			before := got.Tiles[last[p.On]]
			if !meet(before, tile, int(p.Near), got.Cell) {
				t.Fatalf("%v: tile %d, %+v, does not meet %+v with its %d", pieces, i, tile, before, p.Near)
			}
			last[p.On] = i
		}
	}
	for e := range line.Ends {
		if !l.Open(e) {
			continue
		}
		for other := range tiles.Numbers {
			o, fits := got.Outline(tiles.Of(l.Number(e), other), e)
			if !fits || !meet(got.Tiles[last[e]], o, l.Number(e), got.Cell) {
				t.Fatalf("%v: no place for %d-%d %v", pieces, l.Number(e), other, e)
			}
			for i, b := range boxes {
				if b.hits(o.Box) {
					t.Fatalf("%v: the place %v lies over tile %d", pieces, e, i)
				}
			}
		}
	}
	for i, x := range boxes {
		if x.X0 < 0 || x.Y0 < 0 || x.X1 > b.Width || x.Y1 > b.Height {
			t.Fatalf("tile %d, %v, leaves the board %v", i, x, b)
		}
		for j, y := range boxes[i+1:] {
			if x.hits(y) {
				t.Fatalf("%v: tile %d lies over tile %d", pieces, i, i+1+j)
			}
		}
	}
}

// meet reports whether two tiles touch where each has a half with a number.
func meet(a, b Tile, number, cell int) bool {
	for _, x := range halves(a, number, cell) {
		for _, y := range halves(b, number, cell) {
			side := (x.X1 == y.X0 || y.X1 == x.X0) && x.Y0 < y.Y1 && y.Y0 < x.Y1
			over := (x.Y1 == y.Y0 || y.Y1 == x.Y0) && x.X0 < y.X1 && y.X0 < x.X1
			if side || over {
				return true
			}
		}
	}
	return false
}

func halves(t Tile, number, cell int) (out []Box) {
	first, second := Box{t.X0, t.Y0, t.X0 + cell, t.Y0 + cell}, Box{t.X1 - cell, t.Y1 - cell, t.X1, t.Y1}
	if t.First == number {
		out = append(out, first)
	}
	if t.Second == number {
		out = append(out, second)
	}
	return out
}

// tally is how often each thing came, for the log.
func tally(all map[string]int) (out []string) {
	for k, n := range all {
		out = append(out, fmt.Sprintf("%s: %d", k, n))
	}
	slices.Sort(out)
	return out
}

// FR-070 and FR-075: deals of each game on every board, played at random to their end. With -lines 1000 it is the
// number the requirement asks.
func TestNoTileOverAnother(t *testing.T) {
	t.Parallel()
	for _, r := range rules.All() {
		t.Run(r.Name, func(t *testing.T) {
			t.Parallel()
			for _, b := range slices.Concat(drawn, wider) {
				sizes, again := map[string]int{}, map[string]int{}
				for seed := range uint64(*lines) {
					l := played(&r, seed)
					got := Lay(b, l)
					checked(t, b, l, got)
					sizes[fmt.Sprintf("%3d px", got.Cell)]++
					again[fmt.Sprintf("anew %2d", got.Again)]++
				}
				t.Log(b, tally(sizes), tally(again))
			}
		})
	}
}
