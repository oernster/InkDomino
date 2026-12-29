package opponent

import (
	"reflect"
	"slices"
	"testing"

	"inkdomino/internal/domain/belief"
	"inkdomino/internal/domain/domino"
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/seen"
	"inkdomino/internal/domain/tiles"
)

// after stops once so many deals were played on.
func after(most int) Stop { return func(samples int) bool { return samples >= most } }

func begun(t *testing.T, id string, seats int, seed uint64) domino.Match {
	t.Helper()
	r, known := rules.ByID(id)
	if !known {
		t.Fatalf("no game %s", id)
	}
	m, err := domino.New(domino.Chosen(r, seats), seed)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// FR-111 and FR-119: every level plays every game to its end with actions the rules allow.
func TestWholeMatches(t *testing.T) {
	t.Parallel()
	for _, r := range rules.All() {
		for seats := r.Least; seats <= r.Most; seats++ {
			m := begun(t, r.ID, seats, 3)
			for !m.Over() {
				if m.DealOver() {
					m, _ = m.Play(m.Legal()[0])
					continue
				}
				o := m.Observe(m.Turn())
				a := Choose(o, Level(m.Turn())%Levels, m.Seed(), after(5))
				if a.Fell {
					t.Fatalf("%s: no deal is in keeping with what was seen", r.Name)
				}
				next, err := m.Play(a.Action)
				if err != nil {
					t.Fatalf("%s: %v of %v", r.Name, err, o.Can)
				}
				m = next
			}
		}
	}
}

func TestTheirNames(t *testing.T) {
	t.Parallel()
	if Beginner.Name() != "Beginner" || Intermediate.Name() != "Intermediate" || Advanced.Name() != "Advanced" {
		t.Error("a level has another name")
	}
}

// FR-117: Beginner chooses evenly.
func TestBeginner(t *testing.T) {
	t.Parallel()
	o := begun(t, "block-pagat-1", 2, 1)
	seat, came := o.Turn(), map[rules.Action]int{}
	for seed := range uint64(7000) {
		came[Choose(o.Observe(seat), Beginner, seed, nil).Action]++
	}
	for a, n := range came {
		if n < 900 || n > 1100 {
			t.Errorf("%s came %d times of 7000", rules.Text(a), n)
		}
	}
	if len(came) != 7 {
		t.Errorf("%d actions of 7", len(came))
	}
}

func line2(moves ...rules.Action) line.Line {
	l := line.New(false)
	for _, m := range moves {
		l = l.Put(m.Tile, m.End)
	}
	return l
}

func play(a, b int, e line.End) rules.Action {
	return rules.Action{Kind: rules.Play, Tile: tiles.Of(a, b), End: e}
}

// What Intermediate looks at: points, pips and what the next player lacks. It never draws while it can play.
func TestIntermediate(t *testing.T) {
	t.Parallel()
	fives, _ := rules.ByID("fives-pagat-1")
	block, _ := rules.ByID("block-pagat-1")
	l := line2(play(1, 2, line.Left)) // ends 1 and 2
	for name, c := range map[string]struct {
		rules *rules.Rules
		hand  tiles.Hand
		never tiles.Hand
		can   []rules.Action
		want  int
	}{
		"a score in play":         {fives, 0, 0, []rules.Action{play(1, 6, line.Left), play(1, 3, line.Left)}, 1},
		"more pips":               {block, 0, 0, []rules.Action{play(1, 0, line.Left), play(1, 6, line.Left)}, 1},
		"a number of its own":     {block, tiles.Holding(tiles.Of(0, 5), tiles.Of(5, 5)), 0, []rules.Action{play(1, 6, line.Left), play(1, 5, line.Left)}, 1},
		"one the next lacks":      {block, 0, tiles.With(5), []rules.Action{play(1, 6, line.Left), play(1, 5, line.Left)}, 1},
		"a tile before the draw":  {block, 0, 0, []rules.Action{play(1, 0, line.Left), {Kind: rules.Draw}}, 0},
		"level, the first of two": {block, 0, 0, []rules.Action{play(1, 5, line.Left), play(1, 5, line.Left)}, 0},
	} {
		v := view{c.rules, &l, c.hand, c.never}
		if got := v.best(c.can); got != c.can[c.want] {
			t.Errorf("%s: it does %s", name, rules.Text(got))
		}
	}
}

// FR-115: what a made-up player goes by has no room for another hand than its own.
func TestWhatAMadeUpPlayerGoesBy(t *testing.T) {
	t.Parallel()
	var fields []string
	for f := range reflect.TypeFor[view]().Fields() {
		fields = append(fields, f.Name)
	}
	if !slices.Equal(fields, []string{"rules", "line", "hand", "never"}) {
		t.Errorf("a made-up player is given %v", fields)
	}
}

// Advanced finds what can be counted out: with every hidden place known it takes the way that scores most.
func TestAdvancedCountsItOut(t *testing.T) {
	t.Parallel()
	// Block, ends 0 and 1. Seat 1 passed at 0 and 1 before, so it can follow only on what seat 0 opens: 6-6 is
	// the one six it may hold.
	o := begun(t, "block-pagat-1", 2, 1).Observe(0)
	o.Line = line2(play(0, 1, line.Left))
	o.Hand = tiles.Holding(tiles.Of(1, 5), tiles.Of(1, 1))
	o.Held, o.Boneyard, o.Turn = []int{2, 7}, 18, 0
	o.Can = []rules.Action{play(1, 1, line.Right), play(1, 5, line.Right)}
	o.Events = []seen.Event{{Kind: seen.Dealt}, {Kind: seen.Played, Seat: 0, Tile: tiles.Of(0, 1), Lead: true}, {Kind: seen.Passed, Seat: 1}}
	a := Choose(o, Advanced, 1, after(500))
	// After 1-1 seat 1 still cannot move and 1-5 goes out; after 1-5 it may.
	if a.Action != o.Can[0] || a.Samples != 500 || a.Fell || len(a.Estimates) != 2 || a.Estimates[0].Mean <= a.Estimates[1].Mean {
		t.Errorf("it answers %+v", a)
	}
}

// FR-116.
func TestNoDealFound(t *testing.T) {
	t.Parallel()
	o := begun(t, "block-pagat-1", 2, 1).Observe(0)
	o.Can = []rules.Action{{Kind: rules.Lead, Tile: tiles.Of(1, 1)}, {Kind: rules.Lead, Tile: tiles.Of(0, 0)}}
	o.Events = append(o.Events, seen.Event{Kind: seen.Drew, Seat: 1})
	a := Choose(o, Advanced, 1, after(5))
	if want := Choose(o, Intermediate, 1, nil); !a.Fell || a.Action != want.Action || want.Fell || a.Samples != 0 {
		t.Errorf("it answers %+v where Intermediate does %+v", a, want)
	}
}

// FR-121: a player that is stopped answers with what it has, one deal at the least.
func TestStopped(t *testing.T) {
	t.Parallel()
	m := begun(t, "draw-pagat-1", 2, 1)
	asked := 0
	a := Choose(m.Observe(m.Turn()), Advanced, 1, func(int) bool { asked++; return true })
	if asked != 1 || a.Samples != 1 || !slices.Contains(m.Legal(), a.Action) {
		t.Errorf("asked %d times it answers %+v", asked, a)
	}
}

// How far a side is ahead: of three others the average counts.
func TestAhead(t *testing.T) {
	t.Parallel()
	if got := ahead([]int{10, 4, 2, 0}, 0); got != 8 {
		t.Errorf("10 against 4, 2 and 0 is %f", got)
	}
}

// How many made-up deals are played on in a second at the first choice of a deal, where there is most to weigh.
func BenchmarkSamples(b *testing.B) {
	const each = 200
	for _, r := range rules.All() {
		b.Run(r.Name, func(b *testing.B) {
			m, err := domino.New(domino.Chosen(&r, r.Least), 1)
			if err != nil {
				b.Fatal(err)
			}
			m, _ = m.Play(m.Legal()[0])
			o := m.Observe(m.Turn())
			b.ReportAllocs()
			for b.Loop() {
				Choose(o, Advanced, 1, after(each))
			}
			b.ReportMetric(float64(each)*float64(b.N)/b.Elapsed().Seconds(), "deals/s")
			b.ReportMetric(float64(len(o.Can)), "actions")
		})
	}
}

// What comes before the first of them: reading the events and counting the ways.
func BenchmarkBelief(b *testing.B) {
	r, _ := rules.ByID("threes-pagat-1")
	m, err := domino.New(domino.Chosen(r, r.Most), 1)
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		belief.Of(m.Observe(0))
	}
}
