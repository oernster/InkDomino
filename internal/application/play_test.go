package application_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/played"

	. "inkdomino/internal/application"
	"inkdomino/internal/application/sample"
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/tiles"
)

var errDisk = errors.New("the disk is full")

// The five games by their place.
const (
	block = iota
	draw
	fives
	threes
	partnership
)

// texts are the actions of the last match.
func texts(k *sample.Kit) (out []string) {
	for _, m := range k.Last().Moves {
		out = append(out, m.Text)
	}
	return out
}

func labels(of []gamedesk.Button) string {
	var out []string
	for _, b := range of {
		out = append(out, b.Label)
	}
	return strings.Join(out, ", ")
}

// until plays on till something is so.
func until(t *testing.T, k *sample.Kit, what string, so func() bool) {
	t.Helper()
	for range 4000 {
		if so() {
			return
		}
		if !k.Steps() {
			break
		}
	}
	if !so() {
		t.Fatalf("it never came to %s", what)
	}
}

// find is a match of a game that comes to something, from the first number that does.
func find(t *testing.T, game int, what string, so func(k *sample.Kit) bool, taps ...tap.Tap) *sample.Kit {
	t.Helper()
	for seed := uint64(1); seed < 400; seed++ {
		k := sample.From(seed)
		k.Starts(game, taps...)
		for range 60 {
			if k.Kind() != Playing {
				break
			}
			k.Lifts()
			if so(k) {
				return k
			}
			if !k.Steps() {
				break
			}
		}
	}
	t.Fatalf("no match came to %s", what)
	return nil
}

func can(k *sample.Kit, label string) bool { return strings.Contains(labels(k.Table().Buttons), label) }

// FR-021, FR-044, FR-046, FR-047 and FR-050 to FR-060: a match of every game from its first tile to its result,
// with people and with computers.
func TestEveryGameIsPlayedToItsEnd(t *testing.T) {
	t.Parallel()
	for game, r := range rules.All() {
		for seats := r.Least; seats <= r.Most; seats++ {
			t.Run(fmt.Sprint(r.Name, seats), func(t *testing.T) {
				t.Parallel()
				k := sample.From(uint64(7 + game))
				var taps []tap.Tap
				for i := 2; i < seats && !r.Teams; i++ {
					taps = append(taps, tap.On(gamedesk.SeatNamed, i))
				}
				taps = append(taps, tap.On(gamedesk.SeatMachine, 1))
				k.Starts(game, taps...)
				deals := 0
				until(t, k, "its end", func() bool {
					if k.Kind() == Counting {
						deals++
						if v := k.Count(); len(v.Of) != seats || v.Says == "" || v.Scored == "" {
							t.Errorf("a count of %+v", v)
						}
					}
					return k.Kind() == Ending
				})
				g := k.Last()
				if err := Check(g); err != nil || !g.Over() || deals == 0 {
					t.Fatalf("%v after %d deals, over %v", err, deals, g.Over())
				}
				if v := k.Result(); !strings.HasSuffix(v.Title, " wins") || len(v.Deals) == 0 || len(v.Says) == 0 {
					t.Errorf("a result of %+v", v)
				}
				k.Do(gamedesk.Rematch, 0)
				if n := k.Last(); n.ID == g.ID || n.Over() || !slices.Equal(n.Seats, g.Seats) || n.Set.Target != g.Set.Target {
					t.Error("the same again is not the same")
				}
			})
		}
	}
}

// FR-076, FR-082 and FR-083: a tile is chosen, laid on the board, taken up and played; nothing is saved before.
func TestPlayingATile(t *testing.T) {
	t.Parallel()
	var twice, never tiles.Tile
	k := find(t, draw, "a tile for two ends and one for none", func(k *sample.Kit) bool {
		v := k.Table()
		twice, never = tiles.Tile{}, tiles.Tile{}
		a, b := -1, -1
		if v.Line.Len() > 0 {
			a, b = v.Line.Number(line.Left), v.Line.Number(line.Right)
		}
		for _, one := range v.Hand.Tiles {
			if a != b && one == tiles.Of(max(a, 0), max(b, 0)) {
				twice = one
			}
			if v.Line.Len() > 0 && !v.Line.Fitting().Has(one) {
				never = one
			}
		}
		return twice != tiles.Tile{} && never != tiles.Tile{}
	})
	before, hand := texts(k), k.Table().Hand.Tiles
	k.Do(TapTile, Index(twice))
	v := k.Table()
	if len(v.Places) != 2 || !v.Hand.Up.Has(twice) || labels(v.Buttons) != "Place 1, Place 2" || v.Said != fmt.Sprintf("The %s fits at both ends. Tap a place.", twice) {
		t.Errorf("%q with %v", v.Said, v.Buttons)
	}
	if !strings.Contains(v.Key, "Black frame") || len(v.Tools) != 2 {
		t.Errorf("the key says %q, tools %v", v.Key, v.Tools)
	}
	k.Do(TapPlace, int(line.Up)) // a place that is not there
	k.Do(TapPlace, int(line.Right))
	v = k.Table()
	if !v.Placed || slices.Contains(v.Hand.Tiles, twice) || labels(v.Buttons) != "Play, Take it up" || !strings.Contains(v.Key, "Dashed") || !slices.Equal(texts(k), before) {
		t.Errorf("%+v", v)
	}
	k.Do(TakeUp, 0)
	if v = k.Table(); v.Placed || !slices.Equal(v.Hand.Tiles, hand) {
		t.Error("the tile is not back in the hand")
	}
	k.Do(PlayIt, 0) // nothing is laid
	k.Do(TapTile, Index(never))
	if v = k.Table(); !strings.HasPrefix(v.Said, fmt.Sprintf("The %s does not fit: the ends are ", never)) || len(v.Places) != 0 {
		t.Errorf("%q", v.Said)
	}
	k.Do(TapTile, Index(never)) // tapped again it goes back
	k.Do(TapTile, 99)
	if v = k.Table(); v.Hand.Up != 0 || !slices.Equal(texts(k), before) {
		t.Error("something was played")
	}
	k.Taps(twice, line.Left)
	k.Do(PlayIt, 0)
	if got := texts(k); got[len(got)-1] != fmt.Sprintf("play %s left", twice) {
		t.Errorf("%q was played", got[len(got)-1])
	}
}

// FR-043, FR-051, FR-052 and FR-084: drawing and passing are offered when the rules allow them.
func TestDrawingAndPassing(t *testing.T) {
	t.Parallel()
	k := find(t, draw, "a hand with nothing that fits", func(k *sample.Kit) bool {
		return strings.HasPrefix(k.Table().Said, "None of your tiles fits") && can(k, "Draw")
	})
	held := len(k.Table().Hand.Tiles)
	if can(k, "Pass") {
		t.Error("a player who has to draw may pass")
	}
	k.Do(DrawOne, 0)
	v := k.Table()
	if len(v.Hand.Tiles) != held+1 || v.Hand.New.Len() != 1 || !strings.HasPrefix(v.Said, "You drew the ") || !strings.Contains(v.Key, "just drawn") {
		t.Errorf("%q %q with %d tiles", v.Said, v.Key, len(v.Hand.Tiles))
	}
	k = find(t, draw, "a player who can only pass", func(k *sample.Kit) bool { return can(k, "Pass") })
	if v := k.Table(); !strings.Contains(v.Said, "never drawn") || labels(v.Buttons) != "Pass" {
		t.Errorf("%q, %q", v.Said, labels(v.Buttons))
	}
	k = find(t, block, "a pass in Block", func(k *sample.Kit) bool { return can(k, "Pass") })
	k.Do(PassNow, 0)
	if v := k.Table(); !strings.Contains(v.Said, "passed") || len(v.Hand.Tiles) != 0 {
		t.Errorf("%q", v.Said)
	}
	k = find(t, threes, "an empty boneyard", func(k *sample.Kit) bool { return can(k, "Pass") })
	if v := k.Table(); !strings.Contains(v.Said, "the boneyard is empty") {
		t.Errorf("%q", v.Said)
	}
}

// FR-053: a line nobody can ever play on is drawn to the last tile with one tap.
func TestDrawingThemAll(t *testing.T) {
	t.Parallel()
	k := find(t, draw, "a line that is shut", func(k *sample.Kit) bool { return can(k, "Draw all") })
	before := len(texts(k))
	k.Games.Err = errDisk
	k.Do(DrawAll, 0)
	if k.Note() != gamedesk.NotMade || len(texts(k)) != before {
		t.Errorf("%q after %d draws", k.Note(), len(texts(k))-before)
	}
	k.Games.Err = nil
	k.Do(DrawAll, 0)
	if got := texts(k)[before:]; len(got) < 2 || slices.ContainsFunc(got, func(s string) bool { return s != "draw" }) || !can(k, "Pass") {
		t.Errorf("%q", got)
	}
}

// FR-007, FR-008, FR-028 and FR-029: what cannot be saved is not shown and the same tile comes later.
func TestSavedBeforeShown(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Games.Err = errDisk
	k.Starts(draw)
	if k.Note() != gamedesk.NotMade || k.Page() != Seating {
		t.Errorf("%q on page %v", k.Note(), k.Page())
	}
	k.Games.Err = nil
	k = find(t, draw, "a player who may draw", func(k *sample.Kit) bool { return can(k, "Draw (") })
	hand := k.Table().Hand.Tiles
	k.Games.Err = errDisk
	k.Do(DrawOne, 0)
	if k.Note() != gamedesk.NotMade || !slices.Equal(k.Table().Hand.Tiles, hand) {
		t.Error("a tile shows that was not saved")
	}
	k.Games.Err = nil
	k.Do(DrawOne, 0)
	first := k.Table().Hand.New
	k.Restart()
	k.Lifts()
	got := tiles.Holding(k.Table().Hand.Tiles...)
	if first.Len() != 1 || got != tiles.Holding(hand...)|first {
		t.Errorf("%v came, then %v", first.Tiles(), got.Tiles())
	}
}

// FR-041 and FR-085: what the rules do not allow now changes nothing, nor does a tile of another hand.
func TestWhatIsNotAllowed(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Starts(draw)
	k.Lifts()
	k.Do(gamedesk.Rematch, 0)
	k.Do(PassNow, 0)
	k.Do(DrawOne, 0)
	if len(texts(k)) != 0 || k.Note() != gamedesk.NotMade || len(k.Games.Kept) != 1 {
		t.Errorf("%q, %q", texts(k), k.Note())
	}
	hand := tiles.Holding(k.Table().Hand.Tiles...)
	k.Do(TapTile, Index((tiles.All &^ hand).Tiles()[0]))
	if v := k.Table(); v.Hand.Up != 0 || v.Placed {
		t.Error("a tile of another hand was taken")
	}
}

// FR-081: the corner menu sorts a hand the other way.
func TestSortingAHand(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Starts(draw)
	for _, want := range []string{"Sort the tiles by what fits", "Sort the tiles by number"} {
		if _, labels := k.Extras(); !slices.Contains(labels, want) {
			t.Errorf("%q", labels)
		}
		k.Do(SortHand, 0)
	}
}

// FR-086: a player who can do nothing else passes by themselves where that was chosen.
func TestPassingByItself(t *testing.T) {
	t.Parallel()
	for seed := uint64(1); seed < 40; seed++ {
		k := sample.From(seed)
		k.Starts(block, tap.On(SetPassing, 0))
		for k.Kind() == Playing {
			if k.Lifts(); can(k, "Pass") {
				t.Fatal("somebody has to pass by hand")
			}
			k.Steps()
		}
		if slices.Contains(texts(k), "pass") {
			return
		}
	}
	t.Error("nobody ever passed")
}

// FR-027: where the tablet has no chance to give nothing is dealt and it is said.
func TestNoChance(t *testing.T) {
	t.Parallel()
	k := sample.From(0)
	k.Starts(draw)
	if len(k.Games.Kept) != 0 || k.Page() != Seating || !strings.Contains(k.Note(), "nothing was dealt") {
		t.Errorf("%q, %d matches", k.Note(), len(k.Games.Kept))
	}
}

// FR-033: a match given up has no winner and stays in Games.
func TestGivenUp(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Starts(draw)
	k.Goes(3)
	k.Lifts()
	k.Do(gamedesk.Resign, 0)
	v := k.Leaving()
	if k.Kind() != Leaving || labels(v.Buttons) != "Keep playing, Give up the match" || len(v.Says) != 3 {
		t.Errorf("%+v", v)
	}
	k.Do(gamedesk.No, 0)
	if k.Kind() != Playing || len(k.Table().Hand.Tiles) != 0 {
		t.Error("the hand is open after the question")
	}
	k.Do(gamedesk.Resign, 0)
	k.Do(gamedesk.Yes, 0)
	r := k.Result()
	if g := k.Last(); !g.Over() || g.End.Winner != played.Nobody || r.Title != "Given up" || Check(g) != nil || !strings.Contains(r.Deals[0].Name, "given up") {
		t.Errorf("%+v", r)
	}
	k.Do(gamedesk.Resign, 0) // it is over
	k.Do(gamedesk.GoGames, 0)
	if row := k.Desk.Games(8).Rows[0]; row.How[0].Typed != "Given up at 0 to 0" {
		t.Errorf("%q", row.How[0].Typed)
	}
	k.Starts(draw)
	k.Do(gamedesk.Resign, 0)
	k.Games.Err = errDisk
	k.Do(gamedesk.Yes, 0)
	if k.Note() != gamedesk.NotMade || k.Kind() != Playing {
		t.Error("what was not saved is shown")
	}
	k.Passes(time.Hour)
}
