package application

import (
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/played"
	"remarkablepro-common/domain/surface"

	"inkdomino/internal/domain/rules"
)

const (
	// inView is how long a hand stays in view without a touch (FR-092).
	inView = time.Minute
	// tardy is how much later than that a hand was covered where the tablet slept meanwhile (FR-093).
	tardy = 5 * time.Second
)

// Why a hand in view was covered.
const (
	coveredAlone = "Nobody touched the tablet for a minute, so the tiles are covered."
	coveredLate  = "The tablet slept with these tiles in view. They are covered only now."
)

// curtain is what covers the hand of whoever is to play until they ask for it.
type curtain struct {
	shown   bool
	touched time.Time
	why     string // said on the curtain where it came down by itself
	way     surface.Layout
}

// private reports whether somebody else could see a hand that is in view: with two people or more, where one alone
// has asked for a curtain and where only computers play.
func (t *Desk) private() bool {
	g := t.Sit.Game()
	return g.People() != 1 || g.Set.Curtain
}

// covers brings the curtain down. What was chosen of the hand goes with it, else the board would show it.
func (t *Desk) covers() {
	if t.private() {
		t.shown, t.choice, t.tried = false, choice{}, nil
		if t.S.Page == gamedesk.Trying {
			t.S.Page = gamedesk.Play
		}
	}
	t.runs()
}

// lifts shows the hand of the person to play.
func (t *Desk) lifts() {
	if t.theirs() {
		t.shown, t.why = true, ""
	}
}

// person reports whether somebody sits in a seat.
func (t *Desk) person(seat int) bool {
	return seat != rules.Nobody && t.Sit.Game().Seats[seat].Who != played.Machine
}

// open reports whether the faces of the one to play may be drawn.
func (t *Desk) open() bool { return t.shown || !t.private() }

// exposed reports whether a hand is in view that is to be covered when nobody is there.
func (t *Desk) exposed() bool {
	return t.Sit != nil && t.shown && t.private() && (t.S.Page == gamedesk.Play || t.S.Page == gamedesk.Trying)
}

// stays is how much longer it stays in view.
func (t *Desk) stays() time.Duration { return inView - t.Now().Sub(t.touched) }

// runs has the clock follow the curtain: a person's runs while they see their tiles, by choice from when the tablet
// is theirs; the computer's while it chooses (FR-126).
func (t *Desk) runs() {
	if t.Sit == nil {
		return
	}
	on := t.S.Page == gamedesk.Play || t.S.Page == gamedesk.Trying
	theirs := !t.person(t.match.Turn()) || t.open() || t.Sit.Game().Set.Waiting
	t.Sit.Stands(t.Ask != gamedesk.Nothing || !on || !theirs)
}

// Stands covers the hand and stops the clock while another screen shows over the match (FR-091), else lets the
// clock go on as it should.
func (t *Desk) Stands(on bool) {
	switch {
	case t.Sit == nil:
	case on:
		t.why = ""
		t.covers()
		t.Sit.Stands(true)
	default:
		t.runs()
	}
}

// Held says which way the tablet is held; a hand in view is covered when that changes (FR-096).
func (t *Desk) Held(way surface.Layout) {
	if t.way != way && t.exposed() {
		t.covers()
	}
	t.way = way
}
