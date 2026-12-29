package domino

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"inkdomino/internal/domain/chance"
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/seen"
	"inkdomino/internal/domain/tiles"
)

func begun(t *testing.T, id string, seats int, seed uint64) Match {
	t.Helper()
	r, known := rules.ByID(id)
	if !known {
		t.Fatalf("no game %s", id)
	}
	m, err := New(Chosen(r, seats), seed)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// tables are every game with every number of players.
func tables(each func(r *rules.Rules, seats int)) {
	for _, r := range rules.All() {
		for seats := r.Least; seats <= r.Most; seats++ {
			each(&r, seats)
		}
	}
}

// step is the match after an action chosen by chance; the text is that action's.
func step(t *testing.T, m Match, c *chance.Source) (Match, string) {
	t.Helper()
	can := m.Legal()
	a := can[c.Below(len(can))]
	next, err := m.Play(a)
	if err != nil {
		t.Fatal(err)
	}
	return next, rules.Text(a)
}

// FR-031: 10,000 deals of each game played at random, looked at after each action. Each tile is in one place.
func TestEachTileOnce(t *testing.T) {
	t.Parallel()
	for _, r := range rules.All() {
		t.Run(r.Name, func(t *testing.T) {
			t.Parallel()
			c := chance.From(1)
			deals, most := 0, 0
			for seed := uint64(0); deals < 10_000; seed++ {
				m := begun(t, r.ID, r.Least+int(seed)%(r.Most-r.Least+1), seed)
				for !m.Over() {
					all, many := m.now.Line.Played(), m.now.Line.Len()
					for _, h := range m.Hands() {
						all, many, most = all|h, many+h.Len(), max(most, h.Len())
					}
					for _, tile := range m.now.Bone() {
						all, many = all|tiles.Holding(tile), many+1
					}
					if all != tiles.All || many != tiles.Count {
						t.Fatalf("seed %d, action %d: %d places hold %d tiles", seed, m.Actions(), many, all.Len())
					}
					m, _ = step(t, m, c)
				}
				deals += m.Deal()
			}
			t.Logf("%d deals; the largest hand held %d", deals, most)
		})
	}
}

// Rules B11, F18 and L3: seats are numbered in the order of their turns. A tile or a pass hands on to the next one; whoever
// draws stays.
func TestTurnsGoRound(t *testing.T) {
	t.Parallel()
	tables(func(r *rules.Rules, seats int) {
		c := chance.From(5)
		m := begun(t, r.ID, seats, 11)
		for !m.Over() {
			seat, deal := m.Turn(), m.Deal()
			next, text := step(t, m, c)
			want := (seat + 1) % seats
			if a, _ := rules.Read(text); a.Kind == rules.Draw {
				want = seat
			}
			if got := next.Turn(); seat != rules.Nobody && got != rules.Nobody && next.Deal() == deal && got != want {
				t.Fatalf("%s for %d: after %q of seat %d comes %d", r.Name, seats, text, seat, got)
			}
			m = next
		}
	})
}

// FR-009 and FR-045 as far as the rules go: from its texts alone a match comes back the same after every action.
func TestAMatchComesBackFromItsTexts(t *testing.T) {
	t.Parallel()
	tables(func(r *rules.Rules, seats int) {
		c := chance.From(7)
		m := begun(t, r.ID, seats, 42)
		var texts []string
		for {
			back, err := Replay(m.Setting, 42, texts)
			if err != nil || !reflect.DeepEqual(back, m) {
				t.Fatalf("%s for %d after %d actions: %v", r.Name, seats, len(texts), err)
			}
			if m.Over() {
				break
			}
			var text string
			m, text = step(t, m, c)
			texts = append(texts, text)
		}
		if m.Actions() != len(texts) || m.Legal() != nil || m.Turn() != rules.Nobody {
			t.Errorf("%s for %d goes on after its end", r.Name, seats)
		}
	})
}

// FR-041: of every action there is, those of the list are taken and all others refused, the match unchanged.
func TestRefused(t *testing.T) {
	t.Parallel()
	all := []rules.Action{{Kind: rules.Draw}, {Kind: rules.Pass}, {Kind: rules.Next}}
	for _, tile := range tiles.Set(tiles.Six) {
		all = append(all, rules.Action{Kind: rules.Lead, Tile: tile})
		for e := range line.Ends {
			all = append(all, rules.Action{Kind: rules.Play, Tile: tile, End: e})
		}
	}
	for _, r := range rules.All() {
		c := chance.From(3)
		for seen, seed := 0, uint64(0); seen < 1000; seed++ {
			m := begun(t, r.ID, r.Most, seed)
			for ; !m.Over() && seen < 1000; seen++ {
				taken := 0
				for _, a := range all {
					next, err := m.Play(a)
					if err == nil {
						taken++
					} else if !errors.Is(err, ErrNow) || next.Actions() != m.Actions() || next.now != m.now {
						t.Fatalf("%s: %s is refused with %v", r.Name, rules.Text(a), err)
					}
				}
				if taken != len(m.Legal()) {
					t.Fatalf("%s: %d taken of %d", r.Name, taken, len(m.Legal()))
				}
				m, _ = step(t, m, c)
			}
		}
	}
}

// Text from a file is foreign.
func TestTextsThatAreNoMatch(t *testing.T) {
	t.Parallel()
	good := begun(t, "block-pagat-1", 2, 1)
	for name, texts := range map[string][]string{
		"no action":       {"shout"},
		"an empty one":    {""},
		"a tile not held": {rules.Text(rules.Action{Kind: rules.Lead, Tile: (tiles.All &^ good.Hands()[good.Turn()]).Tiles()[0]})},
		"a pass at first": {"pass"},
		"another deal":    {"deal"},
	} {
		if m, err := Replay(good.Setting, 1, texts); err == nil || !reflect.DeepEqual(m, good) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, c := range map[string]struct {
		change func(*Setting)
		want   error
	}{
		"no game":            {func(s *Setting) { s.Rules = "chess" }, ErrRules},
		"other rules":        {func(s *Setting) { s.Number++ }, ErrValues},
		"nobody":             {func(s *Setting) { s.Seats = 0 }, ErrSeats},
		"fewer than none":    {func(s *Setting) { s.Seats = -1 }, ErrSeats},
		"five":               {func(s *Setting) { s.Seats = 5 }, ErrSeats},
		"another target":     {func(s *Setting) { s.Target = 1 }, ErrTarget},
		"a leader of before": {func(s *Setting) { s.Before = 1 }, ErrBefore},
		"none of before":     {func(s *Setting) { s.Before = -1 }, ErrBefore},
	} {
		s := good.Setting
		c.change(&s)
		if _, err := Replay(s, 1, nil); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// A kept game is dealt again as it was: this deal may never change (FR-029).
func TestTheSameDealAgain(t *testing.T) {
	t.Parallel()
	m := begun(t, "draw-pagat-1", 2, 20261229)
	var got []string
	for _, tile := range append(append(m.Hands()[0].Tiles(), m.Hands()[1].Tiles()...), m.now.Bone()...) {
		got = append(got, tile.String())
	}
	const want = "0-2 1-1 1-2 2-3 2-6 4-4 4-6 0-1 0-4 0-5 1-4 3-3 3-6 5-5 2-5 1-3 1-5 2-4 4-5 2-2 3-5 0-0 5-6 3-4 0-6 1-6 6-6 0-3"
	if strings.Join(got, " ") != want || m.Turn() != 0 {
		t.Errorf("seat %d leads and the deal is %q", m.Turn(), got)
	}
}

// Observe gives a seat what is on the table and its own hand (FR-110, FR-085).
func TestWhatASeatSees(t *testing.T) {
	t.Parallel()
	c := chance.From(5)
	m := begun(t, "draw-pagat-1", 3, 9)
	for range 200 {
		if m.Over() {
			break
		}
		for seat, h := range m.Hands() {
			o := m.Observe(seat)
			if o.Hand != h || o.Seat != seat || o.Line != m.Line() || o.Held[seat] != h.Len() || o.Boneyard != m.now.Boneyard() || !slices.Equal(o.Scores, m.Scores()) {
				t.Fatalf("seat %d sees %+v", seat, o)
			}
			if mine := seat == m.Turn(); mine != (len(o.Can) > 0) {
				t.Fatalf("seat %d may do %v in the turn of %d", seat, o.Can, m.Turn())
			}
			for _, e := range o.Events {
				if e.Kind != seen.Played && e.Tile != (tiles.Tile{}) {
					t.Fatalf("an event shows a tile: %+v", e)
				}
			}
			if over := m.Deal() - 1; len(o.Ended) != over && len(o.Ended) != over+1 || len(o.Ended) > over != m.DealOver() {
				t.Fatalf("%d deals are laid open in deal %d", len(o.Ended), m.Deal())
			}
			o.Events[0].Seat = 99
			if m.events[0].Seat == 99 {
				t.Fatal("what a seat sees can change the match")
			}
		}
		m, _ = step(t, m, c)
	}
}
