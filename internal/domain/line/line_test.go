package line

import (
	"slices"
	"testing"

	"inkdomino/internal/domain/tiles"
)

// laid is a line of tiles written "2-5", each with the end it goes on.
func laid(t *testing.T, spins bool, moves ...string) Line {
	t.Helper()
	l := New(spins)
	for i := 0; i < len(moves); i += 2 {
		tile, err := tiles.Read(moves[i])
		if err != nil {
			t.Fatal(err)
		}
		e, err := ReadEnd(moves[i+1])
		if err != nil {
			t.Fatal(err)
		}
		if l.Len() > 0 && !l.Fits(tile, e) {
			t.Fatalf("%v does not fit %v", tile, e)
		}
		l = l.Put(tile, e)
	}
	return l
}

// open are the numbers at the open ends, by their order.
func open(l Line) (out []int) {
	for e := range Ends {
		if l.Open(e) {
			out = append(out, l.Number(e))
		}
	}
	return out
}

// FR-040.
func TestJoining(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		moves []string
		want  []int
	}{
		"nothing yet":     {nil, nil},
		"the first":       {[]string{"2-5", "left"}, []int{2, 5}},
		"2-5 on a 5":      {[]string{"0-5", "left", "2-5", "right"}, []int{0, 2}},
		"0-3 on a 0":      {[]string{"0-5", "left", "0-3", "left"}, []int{3, 5}},
		"4-4 on a 4":      {[]string{"1-4", "left", "4-4", "right"}, []int{1, 4}},
		"on a lone 4-4":   {[]string{"4-4", "left", "1-4", "left"}, []int{1, 4}},
		"on both of them": {[]string{"4-4", "left", "1-4", "left", "4-6", "right"}, []int{1, 6}},
	} {
		l := laid(t, false, c.moves...)
		if got := open(l); !slices.Equal(got, c.want) {
			t.Errorf("%s: the ends are %v, not %v", name, got, c.want)
		}
	}
}

// FR-042: two ends with one number are two places.
func TestTwoEqualEnds(t *testing.T) {
	t.Parallel()
	l := laid(t, false, "4-4", "left")
	a, b := l.Put(tiles.Of(4, 6), Left), l.Put(tiles.Of(4, 6), Right)
	if !slices.Equal(open(a), []int{6, 4}) || !slices.Equal(open(b), []int{4, 6}) || a == b {
		t.Errorf("the ends are %v and %v", open(a), open(b))
	}
}

// nine are the nine moves of RULES.md, section 5: tile, end, what the ends add, their total.
var nine = []struct {
	tile, end string
	counts    []int
	total     int
	open      int
}{
	{"1-4", "left", []int{1, 4}, 5, 2},
	{"1-1", "left", []int{2, 4}, 6, 2},
	{"4-4", "right", []int{2, 8}, 10, 2},
	{"3-4", "right", []int{2, 3}, 5, 2},
	{"1-2", "left", []int{2, 3}, 5, 4},
	{"1-5", "up", []int{2, 3, 5}, 10, 4},
	{"5-5", "up", []int{2, 3, 10}, 15, 4},
	{"0-5", "up", []int{2, 3, 0}, 5, 4},
	{"1-3", "down", []int{2, 3, 0, 3}, 8, 4},
}

// FR-054, FR-055 and rules F4, F5, F8 to F11: the nine moves and which ends each leaves open.
func TestNineMoves(t *testing.T) {
	t.Parallel()
	l := New(true)
	for i, m := range nine {
		tile, _ := tiles.Read(m.tile)
		e, _ := ReadEnd(m.end)
		if i > 0 && !l.Fits(tile, e) {
			t.Fatalf("move %d does not fit", i+1)
		}
		l = l.Put(tile, e)
		if got := l.Counts(); !slices.Equal(got, m.counts) || l.Total() != m.total || len(open(l)) != m.open {
			t.Errorf("move %d: ends %v add up to %d, %d open", i+1, got, l.Total(), len(open(l)))
		}
	}
	if s, has := l.Spinner(); !has || s != 1 || l.Pieces()[s].Tile() != tiles.Of(1, 1) {
		t.Errorf("the spinner is piece %d", s)
	}
	if l.Len() != len(nine) || l.Played().Len() != len(nine) {
		t.Errorf("%d tiles, %d of them different", l.Len(), l.Played().Len())
	}
	if first := l.First(4); len(open(first)) != 2 || first.Total() != 5 {
		t.Error("the line after four moves is another")
	}
	if want := tiles.With(2) | tiles.With(3) | tiles.With(0); l.Fitting() != want {
		t.Errorf("what fits is %v", l.Fitting().Tiles())
	}
}

// Rules F5 and F10 where the spinner is led: its ends open once both sides are covered; until then it counts both
// its halves.
func TestASpinnerThatIsLed(t *testing.T) {
	t.Parallel()
	l := laid(t, true, "5-5", "left")
	if l.Total() != 10 || len(open(l)) != 2 {
		t.Errorf("alone it counts %d with %d ends", l.Total(), len(open(l)))
	}
	if l = l.Put(tiles.Of(5, 0), Right); l.Total() != 10 || len(open(l)) != 2 {
		t.Errorf("covered once it counts %d with %d ends", l.Total(), len(open(l)))
	}
	if l = l.Put(tiles.Of(5, 1), Left); l.Total() != 1 || len(open(l)) != 4 {
		t.Errorf("covered twice it counts %d with %d ends", l.Total(), len(open(l)))
	}
}

// Rule F8: the highest score of one tile is 35.
func TestTheHighestCount(t *testing.T) {
	t.Parallel()
	l := laid(t, true, "2-2", "left", "2-6", "left", "2-5", "right", "2-4", "up", "2-3", "down", "6-6", "left", "4-4", "up", "3-5", "down", "5-5", "right")
	if l.Total() != 35 {
		t.Errorf("the ends %v add up to %d", l.Counts(), l.Total())
	}
}

func TestNoSuchEnd(t *testing.T) {
	t.Parallel()
	if _, err := ReadEnd("middle"); err == nil {
		t.Error("the middle is an end")
	}
	if e, err := ReadEnd("down"); err != nil || e != Down || e.String() != "down" {
		t.Errorf("down is %v, %v", e, err)
	}
	if _, has := new(Line).Spinner(); has {
		t.Error("an empty line has a spinner")
	}
}
