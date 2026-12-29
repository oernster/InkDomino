package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"

	. "inkdomino/internal/application"
	"inkdomino/internal/application/sample"
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/tiles"
)

// laid is how many tiles the line on the page has.
func laid(k *sample.Kit) int {
	l := k.Table().Line
	return l.Len()
}

func offers(k *sample.Kit, a gamedesk.Act) bool { return slices.Contains(k.Table().Tools, a) }

// FR-130 and FR-132: what was played is taken back when every other person agrees whose turn has come since; the
// match is marked.
func TestTakingBack(t *testing.T) {
	t.Parallel()
	k := sample.From(1)
	k.Starts(block, tap.On(gamedesk.SeatNamed, 2), tap.On(SetClock, minutes10))
	if offers(k, gamedesk.TakeBack) {
		t.Error("there is something to take back before the first tile")
	}
	k.Do(gamedesk.TakeBack, 0)
	k.Goes(1)
	was, hands, time0 := k.Table().Line, k.Table().Plates, k.Sit.Game().Left
	k.Lifts()
	k.Steps()
	v := k.Table()
	if !offers(k, gamedesk.TakeBack) {
		t.Fatalf("nothing is offered: %+v", v)
	}
	k.Do(gamedesk.TakeBack, 0)
	v = k.Table()
	last := v.Line.Pieces()[v.Line.Len()-1].Tile()
	if !strings.Contains(v.Said, fmt.Sprintf("asks to take back the %s. Player ", last)) || len(v.Hand.Note) != 2 || labels(v.Buttons) != "Yes, take it back, No, it stays" || len(v.Hand.Tiles) != 0 {
		t.Errorf("%+v", v)
	}
	k.Do(gamedesk.No, 0)
	if !strings.Contains(k.Note(), "did not agree") || laid(k) != 2 {
		t.Errorf("%q", k.Note())
	}
	k.Do(gamedesk.TakeBack, 0)
	if k.Turned() || k.Table().Plates[0].Tag+k.Table().Plates[1].Tag+k.Table().Plates[2].Tag != "to answer" {
		t.Errorf("%+v", k.Table().Plates)
	}
	k.Do(gamedesk.TakeBack, 0) // it is being asked
	k.Do(gamedesk.Yes, 0)
	if v = k.Table(); v.Line != was || v.Plates[0].Lines != hands[0].Lines || k.Last().Set.Back != 1 || k.Kind() != Playing || !slices.Equal(k.Sit.Game().Left, time0) {
		t.Errorf("%+v", v)
	}
	k.Do(gamedesk.GoGames, 0)
	if what := k.Desk.Games(1).Rows[0].What; what != "Block to 61, deal 1, 1 take-back, today" {
		t.Errorf("%q", what)
	}
}

// FR-130: two people are asked where the turns of both have come since. A save that fails changes nothing.
func TestEverybodyIsAsked(t *testing.T) {
	t.Parallel()
	k := find(t, block, "a player who can only pass", func(k *sample.Kit) bool {
		return can(k, "Pass") && laid(k) > 0
	}, tap.On(gamedesk.SeatNamed, 2))
	k.Do(PassNow, 0)
	if k.Kind() != Playing || laid(k) == 0 {
		t.Skip("the deal ended with that pass")
	}
	was := laid(k)
	k.Do(gamedesk.TakeBack, 0)
	k.Do(gamedesk.Yes, 0)
	if v := k.Table(); v.Line.Len() != was || !strings.Contains(v.Said, "do you agree?") {
		t.Errorf("one of two was asked: %q", v.Said)
	}
	k.Games.Err = errDisk
	k.Do(gamedesk.Yes, 0)
	if k.Note() != gamedesk.NotMade || laid(k) != was {
		t.Error("taken back though it was not saved")
	}
	k.Games.Err = nil
	k.Do(gamedesk.TakeBack, 0)
	k.Do(gamedesk.Yes, 0)
	k.Do(gamedesk.Yes, 0)
	if laid(k) != was-1 {
		t.Error("nothing was taken back")
	}
}

// FR-131: nothing is taken back once a tile was drawn.
func TestNotAfterADraw(t *testing.T) {
	t.Parallel()
	k := find(t, draw, "a player who may draw", func(k *sample.Kit) bool { return can(k, "Draw (") && offers(k, gamedesk.TakeBack) })
	k.Do(DrawOne, 0)
	if offers(k, gamedesk.TakeBack) {
		t.Error("a draw can be undone")
	}
}

// FR-130 and FR-132: against computers alone nobody has to be asked; the computer is asked again with what it saw then.
func TestTakingBackFromTheComputer(t *testing.T) {
	t.Parallel()
	k := sample.From(4)
	k.Starts(block, tap.On(gamedesk.SeatMachine, 1))
	until(t, k, "two tiles of the person", func() bool {
		_, thinks := k.Job()
		return !thinks && k.Kind() == Playing && offers(k, gamedesk.TakeBack)
	})
	before := laid(k)
	k.Do(gamedesk.TakeBack, 0)
	if v := k.Table(); v.Line.Len() >= before || k.Last().Set.Back != 1 || len(v.Hand.Tiles) == 0 {
		t.Errorf("%d tiles after %d", v.Line.Len(), before)
	}
}

// FR-133 and FR-134: tiles are tried on a copy of the line, their own and any the player cannot see.
func TestTrying(t *testing.T) {
	t.Parallel()
	k := find(t, draw, "a tile that fits", func(k *sample.Kit) bool { return offers(k, gamedesk.TryMove) && laid(k) > 3 })
	mine, before, was := tiles.Holding(k.Table().Hand.Tiles...), texts(k), k.Table().Line
	k.Do(gamedesk.TryMove, 0)
	k.Do(TryPass, 0) // the first is always a tile
	v := k.Table()
	if v.Title != "Trying" || !strings.HasPrefix(v.Said, "Nothing is tried yet") || labels(v.Buttons) != "Back to the game" || len(v.Tools) != 0 {
		t.Errorf("%+v", v)
	}
	lays := func() tiles.Tile {
		for _, one := range k.Table().Hand.Tiles {
			k.Do(TapTile, Index(one))
			if places := k.Table().Places; len(places) > 0 {
				if !strings.HasSuffix(labels(k.Table().Buttons), "Back to the game") {
					t.Error("no way back while a place is chosen")
				}
				k.Do(TapPlace, int(places[0].End))
			}
			if k.Table().Tried.Has(one) {
				return one
			}
		}
		t.Fatal("nothing can be tried")
		return tiles.Tile{}
	}
	first := lays()
	v = k.Table()
	me := slices.IndexFunc(v.Plates, func(p Plate) bool { return p.Tag == "trying" })
	if !strings.HasPrefix(v.Said, "You tried the "+first.String()+". Now tap a tile you think ") || !strings.Contains(v.Key, "tiles you cannot see") || me < 0 || !v.Plates[me].Turn || v.Plates[1-me].Tag != "" {
		t.Errorf("%q, %q, %+v", v.Said, v.Key, v.Plates)
	}
	if has := fmt.Sprintf("%d tiles", mine.Len()-1); v.Plates[me].Lines[1] != has {
		t.Errorf("%q, not %s", v.Plates[me].Lines[1], has)
	}
	on := was.Played() | mine
	if got := tiles.Holding(v.Hand.Tiles...); got != tiles.All&^on {
		t.Errorf("%v are offered for the other player", got.Tiles())
	}
	for _, one := range v.Hand.Tiles {
		if !v.Line.Fitting().Has(one) {
			k.Do(TapTile, Index(one))
			if !strings.Contains(k.Table().Said, "does not fit") || !strings.HasSuffix(k.Table().Said, "Tap another.") {
				t.Errorf("%q", k.Table().Said)
			}
			break
		}
	}
	lays()
	if v = k.Table(); !strings.HasPrefix(v.Said, "You are to play again") || !strings.Contains(labels(v.Buttons), "You pass") {
		t.Errorf("%q with %s", v.Said, labels(v.Buttons))
	}
	k.Do(TryPass, 0)
	if v = k.Table(); !strings.HasPrefix(v.Said, "You tried the ") {
		t.Errorf("%q", v.Said)
	}
	if k.Do(gamedesk.LeaveTrying, 0); k.Table().Line != was || !slices.Equal(texts(k), before) {
		t.Error("trying changed the match")
	}
	k.Lifts()
	k.Do(gamedesk.TryMove, 0)
	k.Do(gamedesk.PlayTried, 0) // nothing is tried
	first = lays()
	k.Do(gamedesk.PlayTried, 0)
	if got := texts(k); len(got) != len(before)+1 || !strings.Contains(got[len(before)], first.String()) {
		t.Errorf("%q after %q", got, before)
	}
}

// FR-042 and FR-133: a tile that fits at both ends has two places while it is tried, with the way back beside them.
func TestTryingAtBothEnds(t *testing.T) {
	t.Parallel()
	k := find(t, block, "a tile for both ends", func(k *sample.Kit) bool {
		for _, one := range k.Table().Hand.Tiles {
			if k.Do(TapTile, Index(one)); len(k.Table().Places) == 2 {
				return offers(k, gamedesk.Pause)
			}
		}
		return false
	})
	one := k.Table().Chosen
	k.Do(TakeUp, 0)
	k.Do(gamedesk.TryMove, 0)
	k.Do(TapTile, Index(one))
	if got := labels(k.Table().Buttons); got != "Place 1, Place 2, Back to the game" {
		t.Errorf("%q", got)
	}
	k.Do(TapPlace, int(line.Right))
	if k.Table().Tried != tiles.Holding(one) {
		t.Error("it is not tried")
	}
}

// FR-133: a tried line ends where somebody would have no tiles left. FR-092: it is let go of with the hand.
func TestTryingToTheEnd(t *testing.T) {
	t.Parallel()
	k := find(t, block, "a last tile that fits", func(k *sample.Kit) bool {
		return offers(k, gamedesk.TryMove) && len(k.Table().Hand.Tiles) == 1
	})
	k.Do(gamedesk.TryMove, 0)
	k.Taps(k.Table().Hand.Tiles[0], line.Left)
	if v := k.Table(); v.Tried == 0 {
		k.Do(TapPlace, int(k.Table().Places[0].End))
	}
	v := k.Table()
	if !strings.HasPrefix(v.Said, "Somebody has no tiles left") || strings.Contains(labels(v.Buttons), "pass") {
		t.Errorf("%q, %q", v.Said, labels(v.Buttons))
	}
	k.Do(TapTile, 0)
	k.Do(TryPass, 0)
	k.Passes(2 * time.Minute)
	if k.Page() != gamedesk.Play || !covered(k) {
		t.Error("what was tried is still in view")
	}
}

// FR-135: in a rated match neither trying nor taking back is offered; made casual it offers both.
func TestRatedStandsAlone(t *testing.T) {
	t.Parallel()
	k := sample.From(6)
	k.Starts(block, tap.On(SetRated, 1))
	k.Goes(2)
	k.Lifts()
	k.Do(gamedesk.TryMove, 0)
	if offers(k, gamedesk.TakeBack) || offers(k, gamedesk.TryMove) || k.Page() != gamedesk.Play || !strings.HasSuffix(k.Table().Info, ", rated") {
		t.Errorf("%v on page %v", k.Table().Tools, k.Page())
	}
	acts, _ := k.Extras()
	if !slices.Contains(acts, gamedesk.MakeCasual) {
		t.Error("it cannot be made casual")
	}
	k.Do(gamedesk.MakeCasual, 0)
	if v := k.Table(); k.Kind() != Playing || !strings.HasPrefix(v.Said, "Make this match casual") || len(v.Hand.Tiles) != 0 || len(v.Hand.Note) != 1 {
		t.Errorf("%+v", v)
	}
	k.Do(gamedesk.Yes, 0)
	if k.Last().Rated || !offers(k, gamedesk.TakeBack) {
		t.Error("it is not casual")
	}
}

// FR-059 with rule T6 and FR-078: where the ends score, their sum is said with what a tile has scored.
func TestTheOpenEnds(t *testing.T) {
	t.Parallel()
	for _, game := range []int{fives, threes} {
		k := find(t, game, "a tile that scored", func(k *sample.Kit) bool { return strings.Contains(k.Table().Said, " scored ") })
		v := k.Table()
		r := rules.All()[game]
		points := r.Scores(v.Line.Total())
		if v.Ends != fmt.Sprintf("Open ends: %s", strings.TrimSuffix(strings.SplitN(v.Said, "Open ends ", 2)[1], strings.SplitN(v.Said, ".", 2)[1])[:len(v.Ends)-len("Open ends: ")]) {
			t.Errorf("%q beside %q", v.Ends, v.Said)
		}
		plus := v.Plates[0].Plus + v.Plates[1].Plus
		if points == 0 || plus != fmt.Sprintf("+%d", points) || !strings.Contains(v.Said, fmt.Sprintf(" scored %d.", points)) {
			t.Errorf("%q with %q for %d", v.Said, plus, points)
		}
	}
}
