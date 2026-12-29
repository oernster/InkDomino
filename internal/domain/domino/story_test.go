package domino

import (
	"slices"
	"strings"
	"testing"

	"inkdomino/internal/domain/chance"
	"inkdomino/internal/domain/deal"
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/seen"
	"inkdomino/internal/domain/tiles"
)

// some are the tiles of a text.
func some(t *testing.T, text string) (out []tiles.Tile) {
	t.Helper()
	for word := range strings.FieldsSeq(text) {
		tile, err := tiles.Read(word)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, tile)
	}
	return out
}

// set puts other hands into a match and gives the lead to a seat; the rest of the set is the boneyard.
func set(t *testing.T, m Match, leader int, hands ...string) Match {
	t.Helper()
	held, rest := make([]tiles.Hand, len(hands)), tiles.All
	for i, h := range hands {
		held[i] = tiles.Holding(some(t, h)...)
		rest &^= held[i]
	}
	m.now, m.leader = deal.New(m.rules, held, rest.Tiles(), leader), leader
	return m
}

func do(t *testing.T, m Match, text string) Match {
	t.Helper()
	a, err := rules.Read(text)
	if err == nil {
		m, err = m.Play(a)
	}
	if err != nil {
		t.Fatalf("%v; allowed is %v", err, m.Legal())
	}
	return m
}

// score gives a side points as if it had scored them in the deals before.
func score(m Match, points ...int) Match {
	for side, p := range points {
		m.entries = append(m.entries, Entry{Side: side, Points: p})
	}
	return m
}

// FR-060 and rules L3, L6 to L9: the second worked hand of the source, tile by tile. Seats 0 to 3 are its A to D.
func TestTheWorkedHand(t *testing.T) {
	t.Parallel()
	m := set(t, begun(t, "latin-pagat-1", 4, 1), 1,
		"0-5 1-3 1-4 2-2 3-4 4-4 5-6", "0-0 0-1 0-6 1-1 1-6 2-3 2-6", "0-2 2-4 2-5 3-3 3-6 4-5 4-6", "0-3 0-4 1-2 1-5 3-5 5-5 6-6")
	for i, text := range []string{
		"lead 1-1", "pass", "play 1-5 left", "play 1-4 right", "pass", "play 4-5 left",
		"play 0-4 left", "play 0-5 left", "pass", "play 2-5 left", "play 1-2 left", "play 4-4 right",
		"play 0-1 left", "play 0-2 left", "pass", "play 2-2 left", "play 2-6 left", "play 4-6 left",
		"pass", "play 3-4 left", "play 2-3 left", "play 2-4 left",
	} {
		if m.Turn() != (1+i)%4 {
			t.Fatalf("turn %d is of seat %d", i, m.Turn())
		}
		if can := m.Legal(); text == "pass" && len(can) != 1 {
			t.Fatalf("turn %d: a pass is not all there is: %v", i, can)
		}
		m = do(t, m, text)
	}
	c := m.Ended()[0].Count
	if !m.DealOver() || !c.Blocked() || !slices.Equal(c.Pips[:], []int{15, 13, 15, 33}) || !slices.Equal(m.Scores(), []int{46, 0}) || c.Sum != "13 + 33 = 46" {
		t.Errorf("it ends with %+v and scores %v", c, m.Scores())
	}
	if got := m.Legal(); !slices.Equal(got, []rules.Action{{Kind: rules.Next}}) || m.Turn() != rules.Nobody {
		t.Errorf("after the deal %v is allowed to seat %d", got, m.Turn())
	}
	// Rule L5: the lead goes on to the right.
	if m = do(t, m, "deal"); m.Turn() != 2 || m.Deal() != 2 || m.Last().Why != seen.Turn {
		t.Errorf("seat %d leads deal %d", m.Turn(), m.Deal())
	}
}

// FR-032 with rules B3, D2, F2, T3, L4, L5 and L12.
func TestWhoLeads(t *testing.T) {
	t.Parallel()
	tables(func(r *rules.Rules, seats int) {
		c := chance.From(1)
		var first [rules.MostSeats]int
		blocked, again := 0, 0
		for seed := range uint64(400) {
			m := begun(t, r.ID, seats, seed)
			first[m.Turn()]++
			why := seen.Lot
			if r.Teams {
				why = seen.Held
				if can := m.Legal(); len(can) != 1 || can[0].Tile != sixes {
					t.Fatalf("the holder of the double six may do %v", can)
				}
			}
			if m.Last().Why != why || m.Led() != m.Turn() {
				t.Fatalf("%s: seat %d leads for reason %d", r.Name, m.Turn(), m.Last().Why)
			}
			for seed < 100 && !m.Over() {
				led, out := m.leader, rules.Nobody
				for !m.DealOver() && !m.Over() {
					m, _ = step(t, m, c)
				}
				if m.Over() {
					break
				}
				out = m.Last().Seat
				m = do(t, m, "deal")
				switch e := m.Last(); {
				case r.Leading != rules.WentOut:
					if e.Why != seen.Turn || m.Turn() != (led+1)%seats {
						t.Fatalf("%s: seat %d leads after seat %d", r.Name, m.Turn(), led)
					}
				case out != rules.Nobody:
					if e.Why != seen.Won || m.Turn() != out {
						t.Fatalf("%s: seat %d leads though seat %d went out", r.Name, m.Turn(), out)
					}
				default:
					if blocked++; m.Turn() == led {
						again++
					}
					if e.Why != seen.Lot {
						t.Fatalf("%s: no lot after a blocked deal", r.Name)
					}
				}
			}
		}
		for seat, n := range first[:seats] {
			if n < 400/seats*7/10 || n > 400/seats*13/10 {
				t.Errorf("%s for %d: seat %d led %d of 400", r.Name, seats, seat, n)
			}
		}
		if r.Leading == rules.WentOut && (blocked == 0 || again == 0 || again == blocked) {
			t.Errorf("%s for %d: %d blocked, the leader the same in %d", r.Name, seats, blocked, again)
		}
	})
	s := begun(t, "latin-pagat-1", 4, 1).Setting
	for before, want := range map[int]int{1: 1, 4: 0} {
		s.Before = before
		if m, err := New(s, 1); err != nil || m.Turn() != want || len(m.Legal()) != 7 {
			t.Errorf("after seat %d led, seat %d leads with %d tiles, %v", before-1, m.Turn(), len(m.Legal()), err)
		}
	}
}

// Rules B1 and B2, D1 with the numbers of FR-050 and FR-051.
func TestWhatIsLeftOut(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		id                 string
		seats, each, bones int
	}{{"block-pagat-1", 2, 7, 14}, {"block-pagat-1", 3, 5, 13}, {"draw-pagat-1", 4, 6, 4}, {"fives-pagat-1", 2, 9, 10}, {"latin-pagat-1", 4, 7, 0}} {
		o := begun(t, c.id, c.seats, 1).Observe(0)
		if o.Hand.Len() != c.each || o.Boneyard != c.bones {
			t.Errorf("%s for %d: %d tiles each, %d left out", c.id, c.seats, o.Hand.Len(), o.Boneyard)
		}
	}
}

// FR-045 and FR-047: at 94 to 88 a deal worth 6 ends the match at 100.
func TestTheEndOfAMatch(t *testing.T) {
	t.Parallel()
	m := score(set(t, begun(t, "block-pagat-1", 2, 1), 0, "1-2", "1-5"), 94, 88)
	m = do(t, m, "lead 1-2")
	if !m.Over() || m.Winner() != 0 || !slices.Equal(m.Scores(), []int{100, 88}) || !m.DealOver() {
		t.Errorf("it stands at %v, won by %d", m.Scores(), m.Winner())
	}
	if got := m.Entries(); len(got) != 3 || got[2] != (Entry{Deal: 1, Action: 0, Side: 0, Points: 6, Counted: true}) {
		t.Errorf("the entries are %+v", got)
	}
}

// FR-058 with rule F15: the target reached in play ends the match there, with no tile left counted.
func TestTheTargetInPlay(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		id, hand, text string
		before, want   int
		over           bool
	}{
		"240 of 250 and a total of 10":                    {"fives-pagat-1", "5-5 1-2", "lead 5-5", 240, 250, false},
		"the same with the last tile":                     {"fives-pagat-1", "5-5", "lead 5-5", 240, 250, true},
		"58 of 61 and a total of 12":                      {"threes-pagat-1", "6-6 1-2", "lead 6-6", 58, 62, false},
		"the same with the last tile, which adds no more": {"threes-pagat-1", "6-6", "lead 6-6", 58, 62, true},
	} {
		m := do(t, score(set(t, begun(t, c.id, 2, 1), 0, c.hand, "0-1"), c.before, 0), c.text)
		if !m.Over() || m.Winner() != 0 || m.Scores()[0] != c.want || m.DealOver() != c.over || m.Turn() != rules.Nobody || m.Legal() != nil {
			t.Errorf("%s: %v, over %v", name, m.Scores(), m.Over())
		}
	}
	// Case T-7 with rule T7: the last tile leaves 4 and 5 and scores 3 + 1.
	m := do(t, set(t, begun(t, "threes-pagat-1", 2, 1), 0, "4-5", "0-1"), "lead 4-5")
	if m.Scores()[0] != 4 || m.Over() {
		t.Errorf("T-7 scores %v", m.Scores())
	}
}

// Rules F14 and F16, FR-057: blocked at 4, 4 and 13 pips. Where that brings both of the first two to the target the
// higher wins; level, another deal is played.
func TestTwoReachTheTarget(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		before []int
		winner int
	}{
		"neither":    {[]int{10, 20, 0}, rules.Nobody},
		"the second": {[]int{196, 198, 0}, 1},
		"the first":  {[]int{198, 196, 0}, 0},
		"level":      {[]int{195, 195, 0}, rules.Nobody},
	} {
		m := score(set(t, begun(t, "fives-pagat-1", 3, 1), 0, "0-4", "1-3", "6-6 0-1"), c.before...)
		m.now.Fill(nil)
		m.now.Line = m.now.Line.Put(tiles.Of(2, 5), line.Left)
		for range 3 {
			m = do(t, m, "pass")
		}
		if got := m.Scores(); !m.DealOver() || m.Winner() != c.winner || got[0] != c.before[0]+5 || got[1] != c.before[1]+5 || got[2] != 0 {
			t.Errorf("%s: %v, won by %d", name, got, m.Winner())
		}
		if (c.winner == rules.Nobody) != (len(m.Legal()) == 1) {
			t.Errorf("%s: %v is allowed", name, m.Legal())
		}
	}
}

// FR-053 and FR-131: a player may draw all there is; what was drawn or laid open cannot be taken back.
func TestTakingBack(t *testing.T) {
	t.Parallel()
	m := set(t, begun(t, "draw-pagat-1", 2, 1), 0, "1-2 2-5 0-6", "1-1 0-3")
	m = do(t, m, "lead 1-2")
	if !m.CanGoBack(0) || !m.CanGoBack(1) || m.Shut() || m.MayDraw() != 21 {
		t.Errorf("after the first tile: %v, shut %v, %d to draw", m.CanGoBack(0), m.Shut(), m.MayDraw())
	}
	m = do(t, m, "draw")
	m = do(t, m, "play 1-1 left")
	if m.CanGoBack(0) || m.CanGoBack(1) || !m.CanGoBack(2) {
		t.Error("a drawn tile can be taken back or what came after it cannot")
	}
	over := do(t, set(t, begun(t, "block-pagat-1", 2, 1), 0, "1-2", "1-5"), "lead 1-2")
	if over.CanGoBack(0) || !over.CanGoBack(1) {
		t.Error("hands laid open can be covered again")
	}
	if over = do(t, over, "deal"); over.CanGoBack(1) || !over.CanGoBack(2) {
		t.Error("a new deal can be taken back")
	}
	if m.Rules().Name != "Draw" || m.Seed() == over.Seed() {
		t.Error("the match does not know its game")
	}
}
