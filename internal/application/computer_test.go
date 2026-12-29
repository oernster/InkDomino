package application

import (
	"bytes"
	"errors"
	"log"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/played"

	"inkdomino/internal/domain/opponent"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/seen"
	"inkdomino/internal/domain/tiles"
)

// thinking is a match against the computer, which is to play, with what the log says.
func thinking(t *testing.T, taps ...tap.Tap) (*tap.Kit[Set, State], *Desk, *bytes.Buffer) {
	t.Helper()
	k, said := tap.New[Set, State](), new(bytes.Buffer)
	d := k.Deps()
	d.Log = log.New(said, "", 0)
	desk := Open(d, k.State)
	k.On = desk
	k.Does(tap.On(gamedesk.GoNew, 0), tap.On(ChooseGame, 0), tap.On(gamedesk.SeatMachine, 0), tap.On(gamedesk.SeatLevel, int(opponent.Intermediate)))
	k.Does(taps...)
	for range 40 {
		k.Does(tap.On(gamedesk.Start, 0))
		if _, thinks := desk.Job(); thinks {
			return k, desk, said
		}
		k.Does(tap.On(gamedesk.GoNew, 0), tap.On(ChooseGame, 0))
	}
	t.Fatal("the computer never leads")
	return nil, nil, nil
}

// FR-111, FR-119 and FR-121: a job holds the observation of its seat alone; an answer to another is dropped.
func TestWhatTheComputerIsGiven(t *testing.T) {
	t.Parallel()
	_, d, _ := thinking(t)
	j, _ := d.Job()
	if again, _ := d.Job(); again != j || j.Sees.Seat != 0 || j.Within != budget {
		t.Errorf("%+v", j)
	}
	if v := d.Table(); v.Said != "The computer is choosing. You may look at your tiles." || v.Info != "Block, level: Intermediate" || len(v.Hand.Tiles) != 7 || v.Hand.Live {
		t.Errorf("%+v", v)
	}
	a := opponent.Answer{Action: j.Sees.Can[0]}
	old := j
	old.Actions = 9
	d.Took(old, a, nil)
	if d.match.Actions() != 0 {
		t.Error("an answer to another position was played")
	}
	d.Asks(gamedesk.AskDelete)
	d.Took(j, a, nil)
	d.Asks(gamedesk.Nothing)
	if d.match.Actions() != 0 {
		t.Error("the computer played during a question")
	}
	d.Took(j, a, nil)
	if d.match.Actions() != 1 {
		t.Error("its answer was not played")
	}
	if _, more := d.Job(); more {
		t.Error("it is asked for the other's turn")
	}
}

// FR-120 and FR-116: no answer, one that is not allowed and one that fell back are written in the log without a tile.
func TestNoAnswer(t *testing.T) {
	t.Parallel()
	for want, c := range map[string]struct {
		answer opponent.Answer
		err    error
	}{
		"it gave no answer; Intermediate chose": {err: errors.New("it gave no answer")},
		"it is not allowed; Intermediate chose": {answer: opponent.Answer{Action: rules.Action{Kind: rules.Play, Tile: tiles.Of(6, 6)}}},
	} {
		_, d, said := thinking(t)
		j, _ := d.Job()
		d.Took(j, c.answer, c.err)
		if d.match.Actions() != 1 || !strings.Contains(said.String(), want) || strings.Contains(said.String(), d.match.Last().Tile.String()) {
			t.Errorf("%q", said)
		}
	}
	_, d, said := thinking(t)
	j, _ := d.Job()
	d.Took(j, opponent.Answer{Action: j.Sees.Can[0], Fell: true}, nil)
	if !strings.Contains(said.String(), "no made-up deal fits") {
		t.Errorf("%q", said)
	}
}

// FR-008: a computer's move that cannot be saved is not made and is asked for again only when somebody says so.
func TestAMoveOfTheComputerNotSaved(t *testing.T) {
	t.Parallel()
	k, d, _ := thinking(t)
	j, _ := d.Job()
	k.Games.Err = errors.New("the disk is full")
	d.Took(j, opponent.Answer{Action: j.Sees.Can[0]}, nil)
	if _, thinks := d.Job(); thinks || !strings.HasPrefix(d.Table().Said, "The computer's move could not be saved") {
		t.Errorf("%q", d.Table().Said)
	}
	k.Games.Err = nil
	d.Do(gamedesk.TryAgain, 0)
	if again, thinks := d.Job(); !thinks || again == j {
		t.Error("it is not asked again")
	}
}

// FR-122 and FR-120: an answer takes at least a second; one that never comes or fails is an error.
func TestTheLeastTime(t *testing.T) {
	t.Parallel()
	_, d, _ := thinking(t)
	j, _ := d.Job()
	now := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	began := now
	short := func(d time.Duration) <-chan time.Time {
		c := make(chan time.Time, 1)
		if d < least {
			now = now.Add(d)
			c <- now
		}
		return c
	}
	never := func() bool { return false }
	th := NewThinker(func() time.Time { return now }, short)
	th.choose = func(o seen.Observation, _ opponent.Level, _ uint64, stop opponent.Stop) opponent.Answer {
		return opponent.Answer{Action: o.Can[0], Fell: stop(opponent.Enough)}
	}
	if a, err := th.Think(j, never); err != nil || !a.Fell || now.Sub(began) != least {
		t.Errorf("%+v, %v after %v", a, err, now.Sub(began))
	}
	now = began
	if _, err := th.Think(j, func() bool { return true }); err != nil || now != began {
		t.Errorf("%v: one that is halted waits %v", err, now.Sub(began))
	}
	th.choose = func(seen.Observation, opponent.Level, uint64, opponent.Stop) opponent.Answer { panic("lost") }
	if _, err := th.Think(j, never); err == nil || !strings.Contains(err.Error(), "lost") {
		t.Errorf("%v", err)
	}
	wait := make(chan struct{})
	defer close(wait)
	th.choose = func(seen.Observation, opponent.Level, uint64, opponent.Stop) opponent.Answer {
		<-wait
		return opponent.Answer{}
	}
	th.after = func(time.Duration) <-chan time.Time { c := make(chan time.Time, 1); c <- now; return c }
	if _, err := th.Think(j, never); err == nil {
		t.Error("an answer that never comes is one")
	}
}

// FR-125: a clock leaves the computer an eighth of what it has.
func TestAComputerWithAClock(t *testing.T) {
	t.Parallel()
	_, d, _ := thinking(t, tap.On(SetClock, 1))
	g := d.Sit.Game()
	g.Left = []time.Duration{8 * time.Second, time.Minute}
	if _, err := d.Book.Save(g); err != nil {
		t.Fatal(err)
	}
	g, _ = d.Book.Game(g.ID)
	d.Opens(g)
	d.Do(gamedesk.Resume, 0)
	if j, thinks := d.Job(); !thinks || j.Within != time.Second {
		t.Errorf("%v within %v", thinks, j.Within)
	}
}

// FR-123: computers alone do one action for each tap, with every hand covered.
func TestComputersAlone(t *testing.T) {
	t.Parallel()
	k := tap.New[Set, State]()
	d := Open(k.Deps(), k.State)
	k.On = d
	k.Does(tap.On(gamedesk.GoNew, 0), tap.On(ChooseGame, 4))
	for seat := range rules.MostSeats {
		k.Does(tap.On(gamedesk.SeatMachine, seat))
	}
	k.Does(tap.On(gamedesk.Start, 0))
	taps := 0
	for taps = 0; !d.Sit.Game().Over() && taps < 2000; taps++ {
		if _, thinks := d.Job(); thinks {
			t.Fatal("it plays on by itself")
		}
		if d.Kind() == Counting {
			d.Do(NextDeal, 0)
			continue
		}
		v := d.Table()
		if len(v.Hand.Tiles) > 0 || v.Hand.Backs == 0 || v.Buttons[0].Act != NextAction || !strings.HasPrefix(v.Said, "Computer ") {
			t.Fatalf("%+v", v)
		}
		d.Do(NextAction, 0)
		j, thinks := d.Job()
		if !thinks {
			t.Fatal("a tap asks for nothing")
		}
		d.Took(j, opponent.Choose(*j.Sees, j.Level, j.Seed, nil), nil)
	}
	if g := d.Sit.Game(); !g.Over() || g.Counts() || g.Seats[0].Who != played.Machine || !strings.HasPrefix(d.Result().Title, "Team ") {
		t.Errorf("after %d taps %+v", taps, d.Result())
	}
}
