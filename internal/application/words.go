package application

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/played"

	"inkdomino/internal/domain/domino"
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/seen"
)

// numbers are the few that are written out.
var numbers = []string{"no", "one", "two", "three", "four"}

func capital(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

func many(n int, of string) string { return gamedesk.Many(n, of) }

// listed is some words as a sentence has them: a, b and c.
func listed(of []string) string {
	last := len(of) - 1
	if last < 1 {
		return strings.Join(of, "")
	}
	return strings.Join(of[:last], ", ") + " and " + of[last]
}

// machines is how many seats of a match the computer has.
func machines(g Game) int { return len(g.Seats) - g.People() }

// name is who has a seat in the middle of a sentence and start the same at its beginning. A name by hand gives way
// to its seat; of several computers each is called by its seat.
func (t *Desk) name(g Game, seat int) string {
	switch {
	case g.Seats[seat].Who != played.Machine:
		return t.Spoken(g, seat)
	case machines(g) == 1:
		return "the computer"
	}
	return "Computer " + strconv.Itoa(seat+1)
}

func (t *Desk) start(seat int) string { return capital(t.name(t.Sit.Game(), seat)) }

// sitter is who has a seat as a plate or a list shows it.
func (t *Desk) sitter(g Game, seat int) ink.Words {
	if g.Seats[seat].Who == played.Machine && machines(g) > 1 {
		return gamedesk.Said(t.name(g, seat))
	}
	return t.Sitter(g, seat)
}

// leads says who leads a deal and why (FR-032).
func (t *Desk) leads(e seen.Event) string {
	who := t.start(e.Seat)
	switch e.Why {
	case seen.Lot:
		return "The lot fell on " + t.name(t.Sit.Game(), e.Seat) + ", who leads."
	case seen.Won:
		return who + " went out in the last deal and leads this one."
	case seen.Held:
		return who + " holds the 6-6 and has to lead it."
	}
	return who + " leads this deal."
}

// recent is how many turns are told of at once.
const recent = 2

// happened tells of the last turns before now: what a player finds when the tablet comes to them. A drawn tile is
// never named, not even to whoever drew it (FR-084).
func (t *Desk) happened() string {
	var out []string
	drew := 0
	for _, e := range t.events() {
		switch e.Kind {
		case seen.Dealt:
			out, drew = []string{t.leads(e)}, 0
		case seen.Drew:
			drew++
		case seen.Played, seen.Passed:
			did := t.action(e)
			if drew > 0 {
				did = "drew " + many(drew, "tile") + ", then " + did
			}
			out, drew = append(out, t.start(e.Seat)+" "+did+"."), 0
			if e.Seat == t.match.Turn() { // what a player did themselves they know
				out = out[:0]
			}
		}
	}
	return strings.Join(out[max(0, len(out)-recent):], " ")
}

// action is what somebody did in words.
func (t *Desk) action(e seen.Event) string {
	switch e.Kind {
	case seen.Drew:
		return "drew a tile"
	case seen.Passed:
		return "passed"
	}
	did := "played the " + e.Tile.String()
	if e.Points > 0 {
		did += " and scored " + strconv.Itoa(e.Points)
	}
	return did
}

// did is the last thing that happened in a match, for the pages it is played through on.
func (t *Desk) did(m domino.Match) string {
	events := m.Observe(0).Events
	e, after := events[len(events)-1], ""
	if e.Kind == seen.Counted {
		e, after = events[len(events)-2], " The deal is over."
	}
	if e.Kind == seen.Dealt {
		return t.leads(e)
	}
	return t.start(e.Seat) + " " + t.action(e) + "." + after
}

// scored is what the last tile was worth with how that came about; empty where it was worth nothing (FR-078).
func (t *Desk) scored() string {
	e := t.match.Last()
	if e.Kind != seen.Played || e.Points == 0 {
		return ""
	}
	return fmt.Sprintf("Open ends %s. %s scored %d.", adding(t.match.Line()), t.start(e.Seat), e.Points)
}

// adding is what the open ends add up to, such as 2 + 3 + 10 = 15.
func adding(l line.Line) string {
	var of []string
	for _, n := range l.Counts() {
		of = append(of, strconv.Itoa(n))
	}
	return strings.Join(of, " + ") + " = " + strconv.Itoa(l.Total())
}

// open are the numbers a tile may go on.
func open(l line.Line) (out []string) {
	for e := range line.Ends {
		if l.Open(e) {
			out = append(out, strconv.Itoa(l.Number(e)))
		}
	}
	return out
}

// ends says them in a sentence.
func ends(l line.Line) string {
	of := open(l)
	if same := slices.Compact(slices.Clone(of)); len(same) == 1 {
		if len(of) == 2 {
			return "both ends are " + same[0]
		}
		return "every end is " + same[0]
	}
	return "the ends are " + listed(of)
}

// openEnds is what stands beside the board; where the ends score, what they add up to.
func openEnds(m domino.Match, l line.Line) string {
	switch {
	case l.Len() == 0:
		return ""
	case m.Rules().Unit > 0:
		return "Open ends: " + adding(l)
	}
	return "Open ends: " + listed(open(l))
}

// score is how a match stands, such as 38 to 52, else 62 to 44 and 30. first is the side named first, else Nobody
// for the order of the seats.
func score(scores []int, first int) string {
	var rest []string
	for side, n := range scores {
		if side != first {
			rest = append(rest, strconv.Itoa(n))
		}
	}
	if first == rules.Nobody {
		return rest[0] + " to " + listed(rest[1:])
	}
	return strconv.Itoa(scores[first]) + " to " + listed(rest)
}
