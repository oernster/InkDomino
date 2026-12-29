package sample

import (
	"testing"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"

	"inkdomino/internal/application"
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/opponent"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/tiles"
)

// The kit plays a match of people from its texts and by steps to the same end.
func TestTheKitPlaysAMatch(t *testing.T) {
	t.Parallel()
	for game := range rules.All() {
		k := From(5)
		k.Starts(game)
		k.Goes(200)
		again := From(5)
		again.Starts(game)
		again.Acts(k.Last().Texts()...)
		if len(k.Last().Moves) < 20 || again.Text() != k.Text() {
			t.Errorf("game %d: %q, then %q", game, k.Text(), again.Text())
		}
	}
}

func TestTheKitRunsToTheEndOfAMatch(t *testing.T) {
	t.Parallel()
	k := New()
	k.Starts(0, tap.On(gamedesk.SeatMachine, 1), tap.On(gamedesk.SeatLevel, int(opponent.Levels)))
	k.Goes(2000)
	if !k.Last().Over() || k.Steps() {
		t.Errorf("it goes on after %d actions", len(k.Last().Moves))
	}
	k.Restart()
	if k.Kind() != application.Ending {
		t.Errorf("opened again at %v", k.Kind())
	}
}

// A tile is laid down and can be taken up again.
func TestTheKitChoosesATile(t *testing.T) {
	t.Parallel()
	k := New()
	k.Starts(0)
	k.Lifts()
	k.Taps(k.Table().Hand.Tiles[0], line.Right)
	if v := k.Table(); !v.Placed || len(k.Last().Moves) != 0 {
		t.Errorf("%+v", v)
	}
	k.Do(application.TakeUp, 0)
	if v := k.Table(); v.Placed || v.Chosen != (tiles.Tile{}) {
		t.Errorf("%+v", v)
	}
}
