package laying

import (
	"flag"
	"math"
	"slices"
	"testing"

	"inkdomino/internal/domain/chance"
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/tiles"
)

var lines = flag.Int("lines", 100, "deals of each game that are laid on each board")

func joined(t *testing.T, spins bool, moves ...string) line.Line {
	t.Helper()
	l := line.New(spins)
	for i := 0; i < len(moves); i += 2 {
		tile, err := tiles.Read(moves[i])
		if err != nil {
			t.Fatal(err)
		}
		e, err := line.ReadEnd(moves[i+1])
		if err != nil {
			t.Fatal(err)
		}
		l = l.Put(tile, e)
	}
	return l
}

// chain is a line of as many tiles as can be joined one after another from a number, found by chance; the ends it
// may use are given. It is no deal of any game: it is the longest line there can be.
func chain(c *chance.Source, l line.Line, ends []line.End, want int) (line.Line, bool) {
	for tried := 0; l.Len() < want; {
		t, e := tiles.Set(tiles.Six)[c.Below(tiles.Count)], ends[c.Below(len(ends))]
		if !l.Played().Has(t) && (l.Len() == 0 || l.Fits(t, e)) {
			l, tried = l.Put(t, e), 0
		} else if tried++; tried > 2000 {
			return l, false
		}
	}
	return l, true
}

// FR-072: lines of all 28 tiles. On the boards of the requirements they fit at 100 px a cell or more, on the lower
// ones that were drawn at 80 px or more.
func TestTheSizes(t *testing.T) {
	t.Parallel()
	c := chance.From(1)
	least := map[Board]int{}
	for found := 0; found < *lines; {
		l, whole := chain(c, line.New(false), []line.End{line.Left, line.Right}, tiles.Count)
		if !whole {
			continue
		}
		found++
		for _, b := range slices.Concat(drawn, wider) {
			got := Lay(b, l)
			checked(t, b, l, got)
			if least[b] == 0 || got.Cell < least[b] {
				least[b] = got.Cell
			}
		}
	}
	t.Log(least)
	for i, want := range []int{80, 100} {
		for _, b := range [][]Board{drawn, wider}[i] {
			if least[b] < want {
				t.Errorf("28 tiles on %v come down to %d px", b, least[b])
			}
		}
	}
}

// FR-075 and FR-072: a spinner with as many tiles as there can be in one arm.
func TestFourArms(t *testing.T) {
	t.Parallel()
	c := chance.From(2)
	least, longest := map[Board]int{}, 0
	for found := 0; found < *lines; {
		start := joined(t, true, "3-3", "left", "3-4", "right")
		arm := line.Left
		if found%2 == 1 {
			start, arm = start.Put(tiles.Of(0, 3), line.Left), line.Down
		}
		l, _ := chain(c, start, []line.End{arm}, tiles.Count)
		if l.Len() < 24 {
			continue
		}
		found++
		longest = max(longest, l.Len())
		for _, b := range slices.Concat(drawn, wider) {
			got := Lay(b, l)
			checked(t, b, l, got)
			if least[b] == 0 || got.Cell < least[b] {
				least[b] = got.Cell
			}
		}
	}
	t.Log(longest, "tiles;", least)
	for b, cell := range least {
		if cell < 70 {
			t.Errorf("a long arm on %v comes down to %d px", b, cell)
		}
	}
}

// FR-071: a double lies across its run. It lies along it where fewer than three cells are left or where the tile before
// it turned the line.
func TestDoublesAndBends(t *testing.T) {
	t.Parallel()
	room := func(left int) *arm {
		return &arm{at: point{0, 20}, run: right, turn: down, within: limits{0, 0, left, 40}}
	}
	for left, want := range map[int]Box{
		across:     {0, 18, 2, 22},
		across - 1: {0, 19, 4, 21},
		long:       {0, 19, 4, 21},
		long - 1:   {-2, 21, 0, 25},
	} {
		a := room(left)
		if b, _ := a.step(true); b != want {
			t.Errorf("with %d halves of a cell left a double lies at %v", left, b)
		}
	}
	a := room(long - 1)
	a.step(false)
	if b, run := a.step(true); b != (Box{-4, 25, 0, 27}) || run != left {
		t.Errorf("behind a bend a double lies at %v and runs %v", b, run)
	}
}

// FR-073 and FR-074: while the next tile fits every tile keeps its place; where it does not, the line is laid anew at
// the same size or the next that will do, never a larger one. The ends and their numbers stay the same.
func TestTilesStay(t *testing.T) {
	t.Parallel()
	for _, r := range rules.All() {
		moved, steps := 0, 0
		for seed := range uint64(*lines) {
			l, b := played(&r, seed), drawn[seed%2]
			before := Lay(b, l.First(0))
			for n := 1; n <= l.Len(); n++ {
				now := Lay(b, l.First(n))
				same := now.Cell == before.Cell && slices.Equal(now.Tiles[:n-1], before.Tiles)
				if steps++; !same {
					moved++
				}
				if now.Again == before.Again && !same || now.Again != before.Again && now.Again != before.Again+1 || now.Cell > before.Cell {
					t.Fatalf("%s, seed %d, tile %d: from %d px, laid %d times, to %d px, laid %d", r.Name, seed, n, before.Cell, before.Again, now.Cell, now.Again)
				}
				before = now
			}
		}
		t.Logf("%s: tiles changed their places at %d of %d", r.Name, moved, steps)
	}
}

// FR-076: the outline of a tile at each end it fits, turned as it would lie.
func TestWhereATileMayGo(t *testing.T) {
	t.Parallel()
	b := drawn[0]
	empty := Lay(b, line.New(false))
	for _, tile := range tiles.Set(tiles.Six) {
		o, fits := empty.Outline(tile, line.Left)
		if !fits || !slices.Equal(empty.Places(tile), []line.End{line.Left}) || o.First != int(tile.Low) || o.Second != int(tile.High) || o.Upright() != tile.Double() {
			t.Errorf("%v would be led as %+v", tile, o)
		}
	}
	l := joined(t, false, "4-4", "left")
	got := Lay(b, l)
	if ends := got.Places(tiles.Of(4, 6)); !slices.Equal(ends, []line.End{line.Left, line.Right}) {
		t.Fatalf("4-6 goes on %v", ends)
	}
	left, _ := got.Outline(tiles.Of(4, 6), line.Left)
	right, _ := got.Outline(tiles.Of(4, 6), line.Right)
	if left.First != 6 || left.Second != 4 || right.First != 4 || right.Second != 6 || left.X1 != got.Tiles[0].X0 || right.X0 != got.Tiles[0].X1 {
		t.Errorf("4-6 lies as %+v or %+v beside %+v", left, right, got.Tiles[0])
	}
	if ends := got.Places(tiles.Of(1, 2)); ends != nil {
		t.Errorf("1-2 goes on %v", ends)
	}
	// What is played lies where its outline was.
	for _, e := range []line.End{line.Left, line.Right} {
		o, _ := got.Outline(tiles.Of(4, 6), e)
		if put := Lay(b, l.Put(tiles.Of(4, 6), e)); put.Tiles[1] != o {
			t.Errorf("played at %v it lies as %+v, not %+v", e, put.Tiles[1], o)
		}
	}
}

// FR-077 and NFR-TOUCH-001: a tap within 45 px of an outline means that place; between two it is the nearer. In every
// game a finger has at least 90 px each way.
func TestAPlaceToTouch(t *testing.T) {
	t.Parallel()
	got, tile := Lay(drawn[0], joined(t, false, "4-4", "left")), tiles.Of(4, 6)
	left, _ := got.Outline(tile, line.Left)
	if b := got.Touch(tile, line.Left); b != (Box{left.X0 - Near, left.Y0 - Near, left.X1 + Near, left.Y1 + Near}) {
		t.Errorf("round %+v a tap counts in %+v", left, b)
	}
	if b := got.Touch(tiles.Of(1, 2), line.Left); b != (Box{}) {
		t.Errorf("a tile that fits nowhere has %+v", b)
	}
	const finger = 90
	least, together := math.MaxInt, 0
	for _, r := range rules.All() {
		for seed := range uint64(*lines) {
			l, b := played(&r, seed), drawn[seed%2]
			for n := range l.Len() {
				now := Lay(b, l.First(n))
				for _, one := range tiles.Set(tiles.Six) {
					var before []Box
					for _, e := range now.Places(one) {
						o, _ := now.Outline(one, e)
						touch := now.Touch(one, e)
						least = min(least, touch.X1-touch.X0, touch.Y1-touch.Y0)
						if touch.X0 > o.X0 || touch.Y0 > o.Y0 || touch.X1 < o.X1 || touch.Y1 < o.Y1 {
							t.Fatalf("%+v is not all of %+v", touch, o)
						}
						for _, other := range before {
							if touch.hits(other) {
								t.Fatalf("%s, seed %d, tile %d: %v means two places", r.Name, seed, n, one)
							}
							together++
						}
						before = append(before, touch)
					}
				}
			}
		}
	}
	if least < finger || together == 0 {
		t.Errorf("a finger has %d px at least, with %d pairs of places", least, together)
	}
	t.Logf("a finger has %d px at least", least)
}

// A board too small for any size lays nothing, not even its first tile.
func TestNoRoom(t *testing.T) {
	t.Parallel()
	if got := Lay(Board{90, 90}, line.New(false)); got.Fits || got.Tiles != nil {
		t.Errorf("an empty line on 90 px: %+v", got)
	}
	if got := Lay(Board{400, 130}, joined(t, true, "1-2", "left", "2-2", "right", "2-3", "right", "2-4", "up")); got.Fits {
		t.Errorf("a spinner with an arm on 130 px: %+v", got)
	}
}
