// Package run has the whole app run on a screen a test taps.
package run

import (
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit/deskkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkdomino"
	"inkdomino/internal/application"
	"inkdomino/internal/application/sample"
	"inkdomino/internal/domain/opponent"
	"inkdomino/internal/ui/look"
	"inkdomino/internal/ui/paint"
)

func starts(t *testing.T, k *sample.Kit) *deskkit.Rig {
	t.Helper()
	files := screens.Files{Manifest: inkdomino.Manifest, Logo: inkdomino.Logo, Subtitle: "s", Version: "1", Licence: "one line\n", Address: "a"}
	info, err := screens.NewInfo(files)
	if err != nil {
		t.Fatal(err)
	}
	f, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	art, err := look.New(f)
	if err != nil {
		t.Fatal(err)
	}
	return deskkit.Runs(t, paint.New(f, art, info.About).App(k.Desk, application.NewThinker(time.Now, time.After)), files, func() (string, int) {
		v := k.Table()
		return v.Said, v.Line.Len()
	})
}

// has reports whether a place that does something is on the page.
func has(s deskkit.Seen, act gamedesk.Act) bool {
	for _, p := range s.Spots {
		if p.Act == act {
			return true
		}
	}
	return false
}

// covered is a page with the curtain down: one button lifts it and no tile answers.
func covered(s deskkit.Seen) bool {
	return has(s, application.ShowTiles) && !has(s, application.TapTile)
}

func uncovered(s deskkit.Seen) bool {
	return has(s, application.TapTile) && !has(s, application.ShowTiles)
}

// plays taps a tile that may lead and plays it.
func plays(r *deskkit.Rig, k int) {
	r.T.Helper()
	r.Taps(application.TapTile, k)
	r.Taps(application.PlayIt, 0)
}

// first is a tile of the hand on show, as its place is tapped.
func first(r *deskkit.Rig) int {
	r.T.Helper()
	for _, p := range r.Sees("a hand", uncovered).Spots {
		if p.Act == application.TapTile {
			return p.At
		}
	}
	return 0
}

// FR-091 and FR-092: the first page after a tile was played is covered, as is the page after the corner menu and that of
// a hand nobody has touched for a minute, for which the app wakes by itself.
func TestTheCurtainOnTheScreen(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Starts(1)
	r := starts(t, k)
	r.Sees("the curtain", covered)
	r.Taps(application.ShowTiles, 0)
	plays(r, first(r))
	r.Sees("the curtain of the next", func(s deskkit.Seen) bool { return s.Moves == 1 && covered(s) })
	r.Taps(application.ShowTiles, 0)
	r.Sees("the next hand", uncovered)
	const rows = 5 // more than Back
	r.Menu(0, rows)
	r.Sees("the curtain after the menu", covered)
	r.Taps(application.ShowTiles, 0)
	r.Sees("the hand again", uncovered)
	if wait := time.Duration(r.Waits.Load()); wait <= 0 || wait > time.Minute {
		t.Errorf("the app looks at a hand in view again after %v", wait)
	}
	k.Clock.Pass(time.Minute)
	r.Due <- time.Time{}
	r.Sees("the curtain after a minute", covered)
}

// FR-096: the first page after the tablet was turned is covered.
func TestTurnedWithAHandInView(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Starts(0)
	r := starts(t, k)
	r.Taps(application.ShowTiles, 0)
	r.Sees("the hand", uncovered)
	r.Panel.Turn(t, surface.Portrait)
	r.Sees("the curtain", func(s deskkit.Seen) bool { return s.Size.X < s.Size.Y && covered(s) })
}

// FR-111 and FR-122: the computer answers by itself, not before a second has passed.
func TestTheComputerAnswers(t *testing.T) {
	t.Parallel()
	const some = 40
	k := sample.New()
	for seed := range uint64(some) { // until the person leads
		k = sample.From(seed + 1)
		k.Starts(0, tap.On(gamedesk.SeatMachine, 1), tap.On(gamedesk.SeatLevel, int(opponent.Levels)+int(opponent.Advanced)))
		if _, thinks := k.Job(); !thinks {
			break
		}
	}
	r := starts(t, k)
	began := time.Now()
	plays(r, first(r))
	r.Sees("the answer", func(s deskkit.Seen) bool {
		return !strings.HasPrefix(s.Said, "The computer is choosing") && s.Moves >= 1 && uncovered(s)
	})
	if took := time.Since(began); took < time.Second {
		t.Errorf("the computer answered after %v", took)
	}
}
