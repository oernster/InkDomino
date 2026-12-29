package application

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/played"

	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/tiles"
)

// FR-010: a match the rules could not have come to is refused.
func TestGamesTheRulesDoNotKnow(t *testing.T) {
	t.Parallel()
	k := tap.New[Set, State]()
	d := Open(k.Deps(), k.State)
	k.On = d
	k.Does(tap.On(gamedesk.GoNew, 0), tap.On(ChooseGame, 1), tap.On(gamedesk.Start, 0))
	d.Do(ShowTiles, 0)
	good := k.Last()
	with := func(change func(g *Game)) Game {
		g := good
		g.Seats, g.Moves = slices.Clone(g.Seats), slices.Clone(g.Moves)
		change(&g)
		return g
	}
	end := func(e played.End) func(*Game) { return func(g *Game) { g.End = &e } }
	for name, g := range map[string]Game{
		"as it began": good, "given up": with(end(givenUp)), "out of time": with(end(played.End{Winner: 1, Reason: played.TimeUp})),
		"rated": with(func(g *Game) { g.Rated = true }),
	} {
		if err := Check(g); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	lead := good.With("lead " + d.match.Hands()[d.match.Turn()].Tiles()[0].String())
	for name, g := range map[string]Game{
		"a level there is none of":  with(func(g *Game) { g.Seats[0].Level = 9 }),
		"a day there is none of":    with(func(g *Game) { g.Set.Began = "yesterday" }),
		"other rules":               with(func(g *Game) { g.Set.Number++ }),
		"a tile led twice":          lead.With(lead.Moves[0].Text),
		"one seat more":             with(func(g *Game) { g.Seats = append(g.Seats, g.Seats[0]) }),
		"teams":                     with(func(g *Game) { g.Teams = 2 }),
		"less than nothing back":    with(func(g *Game) { g.Set.Back = -1 }),
		"rated with a take-back":    with(func(g *Game) { g.Rated, g.Set.Back = true, 1 }),
		"rated against oneself":     with(func(g *Game) { g.Rated, g.Seats[1] = true, g.Seats[0] }),
		"won for no reason":         with(end(played.End{Winner: 1})),
		"won by nobody at the time": with(end(played.End{Winner: 7, Reason: played.TimeUp})),
	} {
		if Check(g) == nil {
			t.Errorf("%s is taken", name)
		}
	}
	for !d.Sit.Game().Over() {
		if can := d.match.Legal(); !d.act(can[0]) {
			t.Fatal("nothing can be done")
		}
	}
	over := k.Last()
	if err := Check(over); err != nil {
		t.Error(err)
	}
	over.End = nil
	if Check(over) == nil {
		t.Error("a match that is over goes on")
	}
	over.End = &played.End{Winner: 1 - k.Last().End.Winner}
	if Check(over) == nil {
		t.Error("the loser has won")
	}
}

// FR-160 to FR-162 with rules G1 and G2: every page of how to play shows a position the rules came to, says what is so
// and names the rules that are this app's own.
func TestEveryExampleIsPlayed(t *testing.T) {
	t.Parallel()
	for i, e := range []example{middle, stuck, shut, fives, threes, partnered, blank, doubles, twoEnds, nothing, begun} {
		if d, sound := e.played(); !sound || d.Line.Len() == 0 {
			t.Errorf("example %d is not played by the rules: %v", i, d.Line.Pieces())
		}
	}
	bad := begun
	if bad.plays = "lead 6-6, draw"; true {
		if _, sound := bad.played(); sound {
			t.Error("a tile led by whoever does not hold it is allowed")
		}
	}
	k := tap.New[Set, State]()
	d := Open(k.Deps(), k.State)
	d.Do(gamedesk.GoHow, 0)
	titles, all := map[string]bool{}, ""
	for i := range Lessons {
		d.Do(gamedesk.Turn, i)
		l, at, _ := d.Lesson()
		if at != i || l.Title == "" || l.Says == "" || l.Under == "" || !l.Whole && l.Line.Len() == 0 || titles[l.Title] {
			t.Errorf("page %d: %+v", i, l)
		}
		titles[l.Title] = true
		all += l.Says + " " + l.Under + "\n"
	}
	for i, r := range rules.All() {
		if got := lessons[lessonOf(i)]().Title; got != r.Name {
			t.Errorf("%s has the page of %s", r.Name, got)
		}
	}
	for _, want := range []string{
		"11 + 9 - 4 = 16", "2 + 3 + 10 = 15", "6 + 12 = 18: 6 points", "Team 1 has 30 pips, Team 2 has 46, so Team 1 scores 46",
		"even if another has only the 0-0 left", "each scores half, brought down to a five", "Three rules are this app's own", "www.pagat.com",
		"whoever opens that file can work out every hand", "not measured", "the ends are 5 and 3",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("nothing says %q", want)
		}
	}
}

// open and doubled at the edges: an empty line, one with one number, a spinner.
func TestTheEndsInWords(t *testing.T) {
	t.Parallel()
	l := line.New(true)
	if got := openEnds(Desk{}.match, l); got != "" {
		t.Errorf("%q", got)
	}
	l = l.Put(tiles.Of(1, 1), line.Left)
	if got := ends(l); got != "both ends are 1" || doubled(l) {
		t.Errorf("%q", got)
	}
	for _, p := range []struct {
		a int
		e line.End
	}{{2, line.Left}, {3, line.Right}} {
		l = l.Put(tiles.Of(1, p.a), p.e)
	}
	if got := ends(l); got != "the ends are 2, 3, 1 and 1" || doubled(l) {
		t.Errorf("%q", got)
	}
	l = l.Put(tiles.Of(3, 3), line.Right)
	if !doubled(l) || adding(l) != "2 + 6 = 8" {
		t.Errorf("%s", adding(l))
	}
	other := line.New(true)
	for _, p := range []struct {
		a, b int
		e    line.End
	}{{1, 1, line.Left}, {1, 2, line.Left}, {1, 5, line.Right}, {2, 5, line.Left}, {1, 4, line.Up}, {4, 5, line.Up}, {1, 3, line.Down}, {3, 5, line.Down}} {
		other = other.Put(tiles.Of(p.a, p.b), p.e)
	}
	if got := ends(other); got != "every end is 5" {
		t.Errorf("%q", got)
	}
}

// FR-081: a hand lies in the order of its numbers, by what fits where that is asked for.
func TestTheOrderOfAHand(t *testing.T) {
	t.Parallel()
	d := &Desk{}
	l := line.New(false)
	l = l.Put(tiles.Of(3, 5), line.Left)
	h := tiles.Holding(tiles.Of(6, 6), tiles.Of(0, 5), tiles.Of(1, 2), tiles.Of(3, 6))
	if got := d.laidOut(h, l); !reflect.DeepEqual(got, []tiles.Tile{tiles.Of(0, 5), tiles.Of(1, 2), tiles.Of(3, 6), tiles.Of(6, 6)}) {
		t.Errorf("%v", got)
	}
	d.s.ByFit = true
	if got := d.laidOut(h, l); !reflect.DeepEqual(got, []tiles.Tile{tiles.Of(0, 5), tiles.Of(3, 6), tiles.Of(1, 2), tiles.Of(6, 6)}) {
		t.Errorf("%v", got)
	}
}

// FR-046, FR-061 with rules B8, B9, B13, F12 to F17, T7, T10 and L8 to L10: a deal's count in words.
func TestTheCountInWords(t *testing.T) {
	t.Parallel()
	k := tap.New[Set, State]()
	d := Open(k.Deps(), k.State)
	k.On = d
	k.Does(tap.On(gamedesk.GoNew, 0), tap.On(ChooseGame, 4), tap.On(gamedesk.Start, 0))
	for _, c := range []struct {
		id, want string
		out      int
		pips     []int
	}{
		{"block-pagat-1", "Player 2 has every tile played", 1, []int{4, 0}},
		{"block-pagat-1", "Player 1 has the fewest pips left and scores the others' pips less their own.", rules.Nobody, []int{4, 11, 9}},
		{"block-pagat-1", "The fewest pips are shared, so nobody scores.", rules.Nobody, []int{4, 4}},
		{"fives-pagat-1", "Player 1 has played every tile and scores the others' pips, to the nearest five.", 0, []int{0, 9}},
		{"fives-pagat-1", "Player 2 has the fewest pips left and scores the others' pips, to the nearest five.", rules.Nobody, []int{14, 9}},
		{"fives-pagat-1", "Two share the fewest pips, so they share what the third has left.", rules.Nobody, []int{4, 4, 30}},
		{"threes-pagat-1", "which scores 1 point. Tiles left in a hand cost nothing.", 0, []int{0, 9}},
		{"threes-pagat-1", "A blocked deal of All Threes scores nothing.", rules.Nobody, []int{3, 9}},
		{"latin-pagat-1", "That team scores the pips left with the other.", 0, []int{0, 9, 4, 5}},
		{"latin-pagat-1", "The team with fewer pips left scores what the other team has left.", rules.Nobody, []int{1, 9, 4, 5}},
		{"latin-pagat-1", "Both teams have the same number of pips left, so neither scores.", rules.Nobody, []int{12, 20, 9, 1}},
	} {
		r, _ := rules.ByID(c.id)
		got := d.because(r, r.Counted(c.out, c.pips))
		if want := strings.Replace(c.want, "has every tile played", "has played every tile and scores the pips the others have left.", 1); !strings.HasSuffix(got, want) {
			t.Errorf("%s %v: %q", c.id, c.pips, got)
		}
	}
}
