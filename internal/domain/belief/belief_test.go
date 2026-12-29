package belief_test

import (
	"strings"
	"testing"

	"inkdomino/internal/domain/belief"
	"inkdomino/internal/domain/chance"
	"inkdomino/internal/domain/domino"
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/seen"
	"inkdomino/internal/domain/tiles"
)

// told is what seat 0 of two saw: tiles put down such as "1 3-4 left", "1 draw" and "1 pass", the seat first.
func told(t *testing.T, id string, mine string, events ...string) seen.Observation {
	t.Helper()
	r, _ := rules.ByID(id)
	o := seen.Observation{Rules: id, Seats: 2, Line: line.New(r.Spinner), Held: []int{r.Each[2], r.Each[2]}, Events: []seen.Event{{Kind: seen.Dealt}}}
	for word := range strings.FieldsSeq(mine) {
		tile, err := tiles.Read(word)
		if err != nil {
			t.Fatal(err)
		}
		o.Hand |= tiles.Holding(tile)
	}
	for _, text := range events {
		e := seen.Event{Seat: int(text[0] - '0')}
		switch what := text[2:]; what {
		case "pass":
			e.Kind = seen.Passed
		case "draw":
			e.Kind = seen.Drew
			o.Held[e.Seat]++
		default:
			a, err := rules.Read("play " + what)
			if err != nil {
				t.Fatal(err)
			}
			e.Kind, e.Tile, e.End = seen.Played, a.Tile, a.End
			o.Line = o.Line.Put(a.Tile, a.End)
			o.Held[e.Seat]--
		}
		o.Events = append(o.Events, e)
	}
	o.Held[0] = o.Hand.Len()
	o.Boneyard = tiles.Count - o.Line.Len() - o.Held[0] - o.Held[1]
	return o
}

const seven = "0-0 0-1 0-2 0-4 1-1 1-2 2-2"

// never are the tiles a seat is sure not to hold among those that are shown or in seat 0's hand already.
func never(t *testing.T, o seen.Observation) (tiles.Hand, tiles.Hand) {
	t.Helper()
	b := belief.Of(o)
	if !b.Possible() {
		t.Fatal("what was seen cannot be")
	}
	return b.Never(1), tiles.All &^ o.Hand &^ o.Line.Played()
}

// FR-114 with rules B6, D5, F7 and T5 and section 9 of RULES.md: its four examples.
func TestWhatAPassProves(t *testing.T) {
	t.Parallel()
	const block, draw, fives, threes = "block-pagat-1", "draw-pagat-1", "fives-pagat-1", "threes-pagat-1"
	either := tiles.With(3) | tiles.With(5)
	if either.Len() != 13 {
		t.Fatalf("%d tiles have a 3 or a 5", either.Len())
	}

	o := told(t, block, seven, "0 3-5 left", "1 pass", "0 3-4 left", "1 4-6 left")
	if got, unseen := never(t, o); got != either&unseen {
		t.Errorf("after a pass at 3 and 5: %v", got.Tiles())
	}

	// Two of the three tiles drawn hold neither number, nor does any tile held before; the third was played.
	o = told(t, threes, "0-3 1-3 2-3 3-3 3-4 0-5 1-5", "0 3-5 left", "1 draw", "1 draw", "1 draw", "1 3-6 left")
	if got, unseen := never(t, o); got != either&unseen {
		t.Errorf("after three draws at 3 and 5: %v", got.Tiles())
	}

	o = told(t, draw, seven, "0 3-5 left", "1 draw", "1 3-6 left")
	if got, _ := never(t, o); got != 0 {
		t.Errorf("a draw at will proves %v", got.Tiles())
	}

	// Of what was drawn after the pass nothing is known. The rules lead to no such deal, since nobody passes
	// while there is something to draw; the reading of the events does not lean on that.
	o = told(t, fives, "0-3 1-3 2-3 3-3 3-4 0-5 1-5 2-5 4-5", "0 3-5 left", "1 pass", "1 draw")
	if got, _ := never(t, o); got != 0 {
		t.Errorf("a tile drawn after a pass is told of: %v", got.Tiles())
	}
	b, three := belief.Of(o), 0
	c := chance.From(1)
	for range 1000 {
		var hands [rules.MostSeats]tiles.Hand
		b.Deal(c, &hands)
		n := (hands[1] & either).Len()
		if hands[1].Len() != 10 || n > 1 {
			t.Fatalf("%v is dealt after a pass at 3 and 5 and one draw", hands[1].Tiles())
		}
		three += n
	}
	if three == 0 {
		t.Error("the tile drawn never holds a 3 or a 5")
	}
}

// FR-116: what cannot all be true leaves no deal.
func TestNoDealFits(t *testing.T) {
	t.Parallel()
	for name, o := range map[string]seen.Observation{
		"a number passed on and then played": told(t, "block-pagat-1", seven, "0 3-5 left", "1 pass", "1 3-6 left"),
		// Eight of the twenty tiles show neither a 3 nor a 5 and seat 1 needs nine such.
		"too few that are left": told(t, "fives-pagat-1", "0-0 0-1 0-2 0-4 1-1 1-2 2-2 2-4 4-4", "0 3-5 left", "1 pass", "0 1-3 left", "1 pass", "0 1-6 left", "1 pass"),
	} {
		b := belief.Of(o)
		if b.Possible() {
			t.Errorf("%s is possible", name)
		}
	}
	o := told(t, "block-pagat-1", seven, "0 3-5 left")
	o.Held[1]--
	o.Boneyard++
	if b := belief.Of(o); b.Possible() {
		t.Error("a hand with another number of tiles than was seen is possible")
	}
	// Once the hands lie open nothing more is read.
	o = told(t, "block-pagat-1", seven, "0 3-5 left")
	o.Events = append(o.Events, seen.Event{Kind: seen.Counted, Seat: rules.Nobody})
	if b := belief.Of(o); !b.Possible() {
		t.Error("the end of a deal cannot be")
	}
}

// In every game, whatever is said never to be in a hand is not in it and the true deal is among those possible.
func TestTheTrueDealIsPossible(t *testing.T) {
	t.Parallel()
	for _, r := range rules.All() {
		t.Run(r.Name, func(t *testing.T) {
			t.Parallel()
			c, asked, told := chance.From(2), 0, 0
			for seed := range uint64(150) {
				m, err := domino.New(domino.Chosen(&r, r.Least+int(seed)%(r.Most-r.Least+1)), seed)
				if err != nil {
					t.Fatal(err)
				}
				for !m.DealOver() && !m.Over() {
					o := m.Observe(m.Turn())
					b := belief.Of(o)
					if !b.Possible() {
						t.Fatalf("seed %d, action %d: no deal is possible", seed, m.Actions())
					}
					var made [rules.MostSeats]tiles.Hand
					b.Deal(c, &made)
					for seat, h := range m.Hands() {
						if seat == o.Seat {
							continue
						}
						if asked++; b.Never(seat)&^o.Line.Played()&^o.Hand != 0 {
							told++
						}
						if h&b.Never(seat) != 0 || made[seat]&b.Never(seat) != 0 || made[seat].Len() != h.Len() {
							t.Fatalf("seed %d, action %d: seat %d holds %v", seed, m.Actions(), seat, (h & b.Never(seat)).Tiles())
						}
					}
					can := m.Legal()
					if m, err = m.Play(can[c.Below(len(can))]); err != nil {
						t.Fatal(err)
					}
				}
			}
			t.Logf("%d hands weighed, of %d something was certain", asked, told)
		})
	}
}
