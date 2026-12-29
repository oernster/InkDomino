package deal

import (
	"slices"
	"strings"
	"testing"

	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/tiles"
)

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

// table is a deal of a game with these hands, a boneyard and a line, whose tiles each say their end.
func table(t *testing.T, id string, hands []string, bone string, moves ...string) Deal {
	t.Helper()
	r, known := rules.ByID(id)
	if !known {
		t.Fatalf("no game %s", id)
	}
	held := make([]tiles.Hand, len(hands))
	for i, h := range hands {
		held[i] = tiles.Holding(some(t, h)...)
	}
	d := New(r, held, some(t, bone), 0)
	for i := 0; i < len(moves); i += 2 {
		e, err := line.ReadEnd(moves[i+1])
		if err != nil {
			t.Fatal(err)
		}
		d.Line = d.Line.Put(some(t, moves[i])[0], e)
	}
	return d
}

func texts(d *Deal) (out []string) {
	for _, a := range d.Legal(nil) {
		out = append(out, rules.Text(a))
	}
	return out
}

// do plays an action by its text, which has to be allowed. It answers what that scored.
func do(t *testing.T, d *Deal, text string) int {
	t.Helper()
	a, err := rules.Read(text)
	if err != nil || !slices.Contains(d.Legal(nil), a) {
		t.Fatalf("%q is not among %q, %v", text, texts(d), err)
	}
	return d.Play(a)
}

const (
	block  = "block-pagat-1"
	draw   = "draw-pagat-1"
	fives  = "fives-pagat-1"
	threes = "threes-pagat-1"
	latin  = "latin-pagat-1"
)

// ends35 is a line with 3 at its left end and 5 at its right.
var ends35 = []string{"3-6", "left", "5-6", "right"}

// FR-043 with rules B5, B6 and B12: a player who can play has to, one who cannot passes.
func TestPassing(t *testing.T) {
	t.Parallel()
	for _, id := range []string{block, latin} {
		d := table(t, id, []string{"1-2 3-4", "1-2 0-6"}, "", ends35...)
		if got := texts(&d); !slices.Equal(got, []string{"play 3-4 left"}) {
			t.Errorf("%s: with a tile that fits: %q", id, got)
		}
		d.Turn = 1
		if got := texts(&d); !slices.Equal(got, []string{"pass"}) {
			t.Errorf("%s: with none: %q", id, got)
		}
	}
}

// Cases D-1 to D-5 with rules D3 to D8, FR-051 and FR-052.
func TestDraw(t *testing.T) {
	t.Parallel()
	d1 := table(t, draw, []string{"1-2 3-4", "0-0"}, "0-6 1-1 2-2 4-4 2-4 0-2", ends35...)
	if got := texts(&d1); !slices.Equal(got, []string{"play 3-4 left", "draw"}) || d1.MayDraw() != 4 {
		t.Errorf("D-1: %q with %d", got, d1.MayDraw())
	}
	d2 := table(t, draw, []string{"1-2", "0-0"}, "0-6 1-1 2-2 4-4 2-4", ends35...)
	for i := range 3 {
		if got := texts(&d2); !slices.Equal(got, []string{"draw"}) || d2.Boneyard() != 5-i {
			t.Errorf("D-2 after %d: %q with %d", i, got, d2.Boneyard())
		}
		do(t, &d2, "draw")
	}
	if got := texts(&d2); !slices.Equal(got, []string{"pass"}) || d2.Hands[0] != tiles.Holding(some(t, "1-2 0-6 1-1 2-2")...) {
		t.Errorf("D-3: %q with %v", got, d2.Hands[0].Tiles())
	}
	if !slices.Equal(d2.Bone(), some(t, "4-4 2-4")) {
		t.Errorf("the last two are %v", d2.Bone())
	}
	d5 := table(t, draw, []string{"3-4", "0-0"}, "4-4 2-4", ends35...)
	if got := texts(&d5); !slices.Equal(got, []string{"play 3-4 left"}) {
		t.Errorf("D-5: %q", got)
	}
}

// sixes is a line with all seven sixes in it and a six at both its ends.
var sixes = []string{"0-6", "left", "0-1", "left", "1-6", "left", "6-6", "left", "2-6", "left", "2-3", "left", "3-6", "left", "4-6", "right", "4-5", "right", "5-6", "right"}

// Case D-4, FR-053 and rule D8: with all sixes played and a six at both ends the next player draws seven of the
// nine, then passes, which ends the deal (D9).
func TestDrawingThemAll(t *testing.T) {
	t.Parallel()
	d := table(t, draw, []string{"0-0 0-2", "1-1"}, "2-2 3-3 4-4 5-5 0-3 0-4 0-5 1-2 1-3", sixes...)
	if !d.Shut() || d.MayDraw() != 7 {
		t.Fatalf("shut %v with %d to draw", d.Shut(), d.MayDraw())
	}
	for range 7 {
		if got := texts(&d); !slices.Equal(got, []string{"draw"}) {
			t.Fatalf("%q", got)
		}
		do(t, &d, "draw")
	}
	do(t, &d, "pass")
	if !d.Over() || d.Out() != rules.Nobody || len(d.Legal(nil)) != 0 {
		t.Error("the deal goes on")
	}
}

// FR-044 with rules B7, D9, F12 and L7.
func TestTheEndOfADeal(t *testing.T) {
	t.Parallel()
	last := table(t, block, []string{"5-5", "1-2"}, "", ends35...)
	if do(t, &last, "play 5-5 right"); !last.Over() || last.Out() != 0 || last.Turn != 0 {
		t.Error("every tile played and the deal goes on")
	}
	// The fifth six and the last are both ends' number: nobody can ever play again.
	shut := table(t, block, []string{"5-6 0-0", "1-1"}, "", sixes[:len(sixes)-2]...)
	if do(t, &shut, "play 5-6 right"); !shut.Over() || shut.Out() != rules.Nobody || !slices.Equal(shut.Pips(), []int{0, 2}) {
		t.Error("a line that is shut goes on")
	}
	// A tile that fits lies among those left out, so only the passes show that nobody has it.
	passed := table(t, block, []string{"1-2", "0-0", "0-1"}, "3-3 5-5", ends35...)
	for i := range 3 {
		if passed.Over() || passed.Turn != i {
			t.Fatalf("after %d passes: over %v, seat %d", i, passed.Over(), passed.Turn)
		}
		do(t, &passed, "pass")
	}
	if !passed.Over() {
		t.Error("everybody passed and the deal goes on")
	}
}

// FR-056 with rules F6, F7, T5 and T8: nothing is drawn while a tile fits; of what is drawn the first that fits is
// the only one that may be played.
func TestDrawnAndPlayed(t *testing.T) {
	t.Parallel()
	for _, id := range []string{fives, threes} {
		d := table(t, id, []string{"2-3", "0-5"}, "4-5 0-0 2-6 1-1", "1-4", "left", "4-6", "right")
		for range 3 {
			if got := texts(&d); !slices.Equal(got, []string{"draw"}) {
				t.Fatalf("%s: %q", id, got)
			}
			do(t, &d, "draw")
		}
		if got := texts(&d); !slices.Equal(got, []string{"play 2-6 right"}) || d.Boneyard() != 1 {
			t.Errorf("%s: %q with %d left", id, got, d.Boneyard())
		}
		// With the boneyard empty and nothing that fits a player passes.
		none := table(t, id, []string{"2-3", "0-5"}, "", "1-4", "left", "4-6", "right")
		if got := texts(&none); !slices.Equal(got, []string{"pass"}) {
			t.Errorf("%s: %q with an empty boneyard", id, got)
		}
	}
}

// Cases T-1 to T-6 with rules T1, T4 and T6.
func TestAllThrees(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		moves []string
		play  string
		want  int
	}{
		"T-1":          {nil, "lead 1-2", 1},
		"T-2":          {nil, "lead 3-3", 2},
		"T-3":          {[]string{"3-3", "left"}, "play 3-5 right", 0},
		"T-4":          {[]string{"1-6", "left", "1-2", "left", "2-6", "left"}, "play 6-6 right", 6},
		"T-5":          {[]string{"4-5", "left", "4-4", "left"}, "play 5-5 right", 6},
		"T-6":          {nil, "lead 0-0", 0},
		"T-7, in play": {[]string{"1-4", "left"}, "play 1-5 left", 3},
	} {
		tile := strings.Fields(c.play)[1]
		d := table(t, threes, []string{tile + " 2-2", "1-1"}, "", c.moves...)
		if got := do(t, &d, c.play); got != c.want {
			t.Errorf("%s scores %d, not %d", name, got, c.want)
		}
		if _, has := d.Line.Spinner(); has {
			t.Errorf("%s has a spinner", name)
		}
	}
}

// Rules B4, F3, T3, L4 and L5: any tile may be led but for one that must be.
func TestLeading(t *testing.T) {
	t.Parallel()
	d := table(t, latin, []string{"0-0 6-6", "1-1", "1-2", "1-3"}, "")
	if got := texts(&d); !slices.Equal(got, []string{"lead 0-0", "lead 6-6"}) {
		t.Errorf("%q", got)
	}
	d.Must = tiles.Holding(tiles.Of(6, 6))
	if got := texts(&d); !slices.Equal(got, []string{"lead 6-6"}) {
		t.Errorf("where it must be led: %q", got)
	}
	if d.MayDraw() != 0 {
		t.Error("tiles may be drawn in Partnership")
	}
}

// Section 6 of RULES.md: the most tiles one hand can hold is 21 (All Threes for two); in Draw it is 19.
func TestTheLargestHands(t *testing.T) {
	t.Parallel()
	const sixesAll = "0-6 1-6 2-6 3-6 4-6 5-6 6-6"
	var rest []string
	for _, tile := range (tiles.All &^ tiles.With(tiles.Six)).Tiles() {
		rest = append(rest, tile.String())
	}
	for id, want := range map[string]int{threes: 21, draw: 19} {
		d := table(t, id, []string{sixesAll, strings.Join(rest[:7], " ")}, strings.Join(rest[7:], " "))
		do(t, &d, "lead 6-6")
		for d.MayDraw() > 0 {
			do(t, &d, "draw")
		}
		if got := d.Hands[1].Len(); got != want {
			t.Errorf("%s: %d tiles", id, got)
		}
	}
}
