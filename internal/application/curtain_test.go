package application_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/played"
	"remarkablepro-common/domain/surface"

	. "inkdomino/internal/application"
	"inkdomino/internal/application/sample"
)

// ends are the places of clocks on the page of a new match.
const (
	minutes10 = 1
	minutes20 = 2
)

func covered(k *sample.Kit) bool {
	h := k.Table().Hand
	return len(h.Tiles) == 0 && h.Backs > 0 && h.Title != ""
}

// FR-090, FR-091 and FR-095: every turn of a person begins covered and one button alone lifts the curtain.
func TestTheCurtain(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Starts(draw)
	v := k.Table()
	if !covered(k) || !strings.HasSuffix(v.Hand.Title, ", the tablet is yours") || !strings.Contains(v.Said, "who leads. Hand the tablet to ") || v.Info != "Draw, deal 1, to 100" {
		t.Errorf("%q %+v", v.Said, v.Hand)
	}
	for _, a := range []gamedesk.Act{TapTile, TapPlace, PlayIt, DrawOne, PassNow, DrawAll, TryPass, gamedesk.TryMove, gamedesk.PlayTried, SeeResult, NextDeal, NextAction} {
		if k.Do(a, 0); !covered(k) || len(texts(k)) != 0 {
			t.Fatalf("act %d does something behind the curtain", a)
		}
	}
	k.Do(ShowTiles, 0)
	if v = k.Table(); len(v.Hand.Tiles) != 7 || !v.Hand.Live || !strings.HasSuffix(v.Said, "You lead: tap any tile.") {
		t.Errorf("%q %+v", v.Said, v.Hand)
	}
	k.Steps()
	if v = k.Table(); !covered(k) || !strings.Contains(v.Said, " played the ") || !strings.Contains(v.Said, "Hand the tablet to") {
		t.Errorf("%q", v.Said)
	}
	k.Do(ShowTiles, 0)
	k.Stands(true)
	k.Stands(false)
	if !covered(k) {
		t.Error("the menu lies over a hand in view")
	}
	k.Do(ShowTiles, 0)
	k.Do(gamedesk.GoGames, 0)
	k.Stands(true)
	k.Do(gamedesk.GoOn, 0)
	if !covered(k) {
		t.Error("another page left the hand in view")
	}
	k.Do(ShowTiles, 0)
	k.Restart()
	if k.Page() != gamedesk.Play || !covered(k) {
		t.Error("the app opened with a hand in view")
	}
}

// FR-092 and FR-093: a hand nobody touches is covered after a minute; later than that where the tablet slept.
func TestLeftInView(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Starts(draw)
	if k.Clocked() != 0 {
		t.Error("a covered hand is watched")
	}
	k.Do(ShowTiles, 0)
	k.Clock.Pass(50 * time.Second)
	if k.Tick() || covered(k) {
		t.Error("covered too soon")
	}
	k.Do(TapTile, 0)
	if k.Clocked() != time.Minute {
		t.Errorf("a touch leaves %v", k.Clocked())
	}
	k.Passes(time.Minute)
	if v := k.Table(); !covered(k) || v.Said != "Nobody touched the tablet for a minute, so the tiles are covered." || v.Hand.Up != 0 || v.Placed {
		t.Errorf("%q", v.Said)
	}
	k.Do(ShowTiles, 0)
	k.Clock.Pass(time.Hour)
	if k.Clocked() <= 0 || !k.Tick() || !covered(k) || !strings.Contains(k.Table().Said, "slept") {
		t.Errorf("%q", k.Table().Said)
	}
}

// FR-096: a hand in view is covered when the tablet is turned.
func TestTurnedIsCovered(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Starts(draw)
	k.Held(surface.Landscape)
	k.Do(ShowTiles, 0)
	k.Held(surface.Landscape)
	if covered(k) {
		t.Error("covered though nothing turned")
	}
	k.Held(surface.Portrait)
	if !covered(k) {
		t.Error("the hand is in view the other way round")
	}
}

// FR-003 and FR-099: one person against the computer needs no curtain, keeps a tile chosen when the tablet is turned
// and may ask for one.
func TestOnePerson(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Starts(draw, tap.On(gamedesk.SeatMachine, 1))
	until(t, k, "the person's turn", func() bool { _, thinks := k.Job(); return !thinks })
	k.Held(surface.Landscape)
	k.Do(TapTile, Index(k.Table().Hand.Tiles[0]))
	k.Held(surface.Portrait)
	v := k.Table()
	if v.Chosen != v.Line.Pieces()[0].Tile() && v.Hand.Up == 0 && !v.Placed {
		t.Errorf("the tile chosen is lost: %+v", v)
	}
	k.Stands(true)
	k.Stands(false)
	k.Passes(time.Hour)
	if len(k.Table().Hand.Tiles) == 0 {
		t.Error("the hand of one person is covered")
	}
	k = sample.New()
	k.Starts(draw, tap.On(gamedesk.SeatMachine, 1), tap.On(SetCurtain, 0))
	until(t, k, "the person's turn", func() bool { _, thinks := k.Job(); return !thinks })
	if v := k.Table(); !covered(k) || strings.Contains(v.Said, "Hand the tablet") {
		t.Errorf("%q", v.Said)
	}
}

// FR-100: with two people facing each other the page turns to whoever plays or answers.
func TestFacing(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Starts(draw, tap.On(gamedesk.SetTurning, 1))
	seen := map[bool]bool{}
	for range 6 {
		if k.Kind() == Playing {
			seen[k.Turned()] = true
			if want := k.Table().Plates[1].Turn; k.Turned() != want {
				t.Errorf("turned %v while seat 2 is to play is %v", k.Turned(), want)
			}
		}
		k.Steps()
	}
	if len(seen) != 2 {
		t.Errorf("%v", seen)
	}
	k.Do(gamedesk.GoHome, 0)
	if k.Turned() {
		t.Error("the front page is turned")
	}
	k.Do(gamedesk.SetTurning, 0)
	k.Do(gamedesk.GoOn, 0)
	if k.Turned() {
		t.Error("turned though it is not wanted")
	}
}

// FR-125 and FR-126: a clock runs from the lifted curtain to the end of the turn, neither behind the curtain nor
// during a question nor between two deals.
func TestWhenAClockRuns(t *testing.T) {
	t.Parallel()
	k := sample.From(3)
	k.Starts(draw, tap.On(SetClock, minutes10))
	left := func(seat int) time.Duration { return k.Sit.Left(seat).Round(time.Second) }
	first := k.Sit.Turn()
	k.Passes(time.Minute)
	if left(first) != 10*time.Minute {
		t.Errorf("%v left behind the curtain", left(first))
	}
	k.Do(ShowTiles, 0)
	k.Passes(20 * time.Second)
	if k.Table().Plates[first].Clock != "9:40" {
		t.Errorf("the plate shows %s", k.Table().Plates[first].Clock)
	}
	k.Do(gamedesk.Resign, 0)
	k.Passes(time.Minute)
	k.Do(gamedesk.No, 0)
	k.Passes(time.Minute)
	if left(first) != 9*time.Minute+40*time.Second {
		t.Errorf("%v left after a question", left(first))
	}
	k.Steps()
	if left(first) != 9*time.Minute+45*time.Second {
		t.Errorf("%v left after the turn", left(first))
	}
	until(t, k, "the end of a deal", func() bool { return k.Kind() == Counting })
	was := []time.Duration{left(0), left(1)}
	k.Passes(time.Hour)
	if !slices.Equal(was, []time.Duration{left(0), left(1)}) {
		t.Error("a clock ran between two deals")
	}
	k = sample.From(3)
	k.Starts(draw, tap.On(SetClock, minutes10), tap.On(SetWaiting, 0))
	k.Passes(time.Minute)
	if k.Sit.Left(first).Round(time.Second) != 9*time.Minute {
		t.Errorf("%v left though the clock was to run at once", k.Sit.Left(first))
	}
}

// FR-127: a time that ran out loses for the seat and its team; the highest of the others wins.
func TestTimeOut(t *testing.T) {
	t.Parallel()
	out := func(game int, taps ...tap.Tap) (*sample.Kit, int) {
		k := sample.From(5)
		k.Starts(game, append(taps, tap.On(SetClock, minutes20))...)
		seat := k.Sit.Turn()
		for !k.Last().Over() {
			k.Lifts()
			k.Passes(55 * time.Second)
			k.Do(SortHand, 0)
		}
		return k, seat
	}
	k, seat := out(draw)
	if e := k.Ends(); e.Winner != 1-seat || e.Reason != played.TimeUp || k.Kind() != Ending || Check(k.Last()) != nil {
		t.Errorf("seat %d lost: %+v", seat, e)
	}
	if v := k.Result(); !strings.Contains(strings.Join(v.Says, " "), "ran out") || v.Deals[0].Name != "1, out of time" {
		t.Errorf("%+v", v)
	}
	k, seat = out(partnership)
	if e := k.Ends(); e.Winner != 1-seat%2 || k.Last().Won(seat) || !k.Last().Won((seat+1)%4) || !k.Last().Won((seat+3)%4) {
		t.Errorf("seat %d lost: %+v", seat, e)
	}
	k, _ = out(draw, tap.On(gamedesk.SeatNamed, 2))
	if e := k.Ends(); e.Winner != played.Nobody || k.Result().Title != "No winner" || Check(k.Last()) != nil {
		t.Errorf("of three nobody had a point: %+v", e)
	}
	k.Do(gamedesk.GoGames, 0)
	if how := k.Desk.Games(1).Rows[0].How[0].Typed; how != "Out of time at 0 to 0 and 0" {
		t.Errorf("%q", how)
	}
}

// FR-127: a tile played after the time ran out is not played.
func TestTooLate(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Starts(draw, tap.On(SetClock, minutes20))
	k.Do(ShowTiles, 0)
	k.Do(TapTile, Index(k.Table().Hand.Tiles[0]))
	k.Clock.Pass(time.Hour)
	k.Do(PlayIt, 0)
	if e := k.Ends(); e.Reason != played.TimeUp || len(texts(k)) != 0 || k.Kind() != Ending || k.Note() != "" {
		t.Errorf("%+v after %q", e, texts(k))
	}
	k.Do(gamedesk.GoGames, 0)
	if how := words(k.Desk.Games(1).Rows[0].How); !strings.HasSuffix(how, " won on time, 0 to 0") {
		t.Errorf("%q", how)
	}
	k.Do(gamedesk.GoPlayers, 0)
	if did := k.Everyone(1).Of[0].Played; !strings.HasSuffix(did, " won. 0 deals: none won.") {
		t.Errorf("%q", did)
	}
	k.Do(gamedesk.OpenPlayer, 1)
	k.Do(OtherFigures, 0)
	if of := k.Player().Tables[0].Rows[0].Of; !slices.Equal(of, []int{0, 0, 0, 0}) {
		t.Errorf("%v", of)
	}
}

// FR-128: closed or asleep the match stands paused at the time last saved and says so.
func TestAClockThatJumps(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Starts(draw, tap.On(SetClock, minutes10))
	k.Do(ShowTiles, 0)
	k.Clock.Pass(90 * time.Second)
	if !k.Tick() || k.Kind() != Standing || !strings.Contains(k.Paused().Beside, "for a while") {
		t.Errorf("%+v", k.Paused())
	}
	v := k.Paused()
	if v.Plates[0].Under != "0 points" || v.Said != "The clocks are stopped. Every hand is covered." || k.Turned() {
		t.Errorf("%+v", v)
	}
	k.Do(gamedesk.Resign, 0) // no question while it stands
	k.Do(gamedesk.Delete, 0)
	if v = k.Paused(); !strings.HasPrefix(v.Said, "Delete this match") {
		t.Errorf("%q", v.Said)
	}
	k.Do(gamedesk.No, 0)
	k.Do(gamedesk.Resume, 0)
	if k.Kind() != Playing || !covered(k) {
		t.Error("it does not go on covered")
	}
	k.Do(ShowTiles, 0)
	k.Do(gamedesk.Pause, 0)
	k.Restart()
	if k.Kind() != Standing {
		t.Error("it is not paused after a restart")
	}
}
