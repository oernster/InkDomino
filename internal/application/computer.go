package application

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"remarkablepro-common/application/gamedesk"

	"inkdomino/internal/domain/opponent"
	"inkdomino/internal/domain/seen"
)

// Job is an action the computer is to choose: in which match, after how many actions, for which time of asking and
// within how long. Two that are equal ask for the same. All it knows of the match is what its own seat may see
// (FR-111).
type Job struct {
	Game, Actions, Try int
	Level              opponent.Level
	Seed               uint64
	Within             time.Duration
	Sees               *seen.Observation
}

const (
	// budget is how long Advanced takes at most; a clock may leave it less, shareOfAll being how much of what
	// is left goes into one action.
	budget     = 2 * time.Second
	shareOfAll = 8
	// least is how long an action takes at least, so that the time taken tells nothing (FR-122).
	least = time.Second
	// patience is how long an answer is waited for (FR-120).
	patience = 5 * time.Second
	// look is how often the desk is asked whether the answer is still wanted (FR-121).
	look = 50 * time.Millisecond
)

// Job is what the computer has to do now; false for nothing.
func (t *Desk) Job() (Job, bool) {
	if t.sees == nil || t.Sit == nil || t.S.Page != gamedesk.Play || t.Ask != gamedesk.Nothing || t.Failed {
		return Job{}, false
	}
	g := t.Sit.Game()
	if g.Over() || g.Paused || g.People() == 0 && !t.steps {
		return Job{}, false
	}
	seat := t.sees.Seat
	j := Job{Game: g.ID, Actions: len(g.Moves), Try: t.Tries, Level: opponent.Level(g.Seats[seat].Level), Seed: t.match.Seed(), Within: budget, Sees: t.sees}
	if g.Clock.Timed() {
		j.Within = min(j.Within, g.Left[seat]/shareOfAll)
	}
	return j, true
}

// Took plays what an answer names. One to a job that is no longer the one to do is dropped. Where there is no
// answer or one the rules do not allow, Intermediate's choice is played and the log says so, without a tile.
func (t *Desk) Took(j Job, a opponent.Answer, err error) {
	if now, ok := t.Job(); !ok || now != j {
		return
	}
	t.Says = ""
	if err == nil && !slices.Contains(j.Sees.Can, a.Action) {
		err = errors.New("it is not allowed")
	}
	switch {
	case err != nil:
		t.log.Printf("the computer's action %d of match %d: %v; Intermediate chose in its place", j.Actions+1, j.Game, err)
		a = opponent.Choose(*j.Sees, opponent.Intermediate, j.Seed, nil)
	case a.Fell:
		t.log.Printf("action %d of match %d: no made-up deal fits what was seen, so Advanced chose as Intermediate", j.Actions+1, j.Game)
	}
	if !t.act(a.Action) && !t.Sit.Game().Over() {
		t.Failed = true
	}
	t.Keep()
}

// Thinker looks for the computer's actions.
type Thinker struct {
	now   func() time.Time
	after func(time.Duration) <-chan time.Time
	// choose is opponent.Choose but in a test.
	choose func(seen.Observation, opponent.Level, uint64, opponent.Stop) opponent.Answer
}

// NewThinker is a thinker with a clock.
func NewThinker(now func() time.Time, after func(time.Duration) <-chan time.Time) *Thinker {
	return &Thinker{now: now, after: after, choose: opponent.Choose}
}

// Think answers the action for a job once enough deals were played on, its time is up or halted says so. A fault
// in it is answered as an error, as is no answer in time.
func (t *Thinker) Think(j Job, halted func() bool) (opponent.Answer, error) {
	type found struct {
		answer opponent.Answer
		err    error
	}
	began, got := t.now(), make(chan found, 1)
	go func() {
		var f found
		defer func() {
			if p := recover(); p != nil {
				f.err = fmt.Errorf("the search failed: %v", p)
			}
			got <- f
		}()
		f.answer = t.choose(*j.Sees, j.Level, j.Seed, func(samples int) bool {
			return samples >= opponent.Enough || halted() || t.now().Sub(began) >= j.Within
		})
	}()
	var f found
	select {
	case f = <-got:
	case <-t.after(patience):
		return f.answer, errors.New("it gave no answer in time")
	}
	for !halted() && t.now().Sub(began) < least {
		<-t.after(look)
	}
	return f.answer, f.err
}
