package application

import (
	"slices"

	"remarkablepro-common/application/gamedesk"

	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/seen"
	"inkdomino/internal/domain/tiles"
)

// mark is the last tile a person has played in this deal, with the action it was; where there is none it is how
// the deal began.
func (t *Desk) mark() seen.Event {
	of := t.events()
	last := len(of) - 1
	for of[last].Kind != seen.Dealt && (of[last].Kind != seen.Played || !t.person(of[last].Seat)) {
		last--
	}
	return of[last]
}

// events are what everybody saw in the match that is open.
func (t *Desk) events() []seen.Event { return t.match.Observe(0).Events }

// canTakeBack reports whether that tile can be taken back: in a casual match, while nobody has drawn a tile or seen
// a hand laid open since (FR-131, FR-135).
func (t *Desk) canTakeBack() bool {
	g, e := t.Sit.Game(), t.mark()
	return !g.Rated && !g.Over() && !t.match.DealOver() && e.Kind == seen.Played && t.match.CanGoBack(e.Action)
}

// takesBack asks every other person whose turn has come since. With nobody to ask it is taken back at once.
func (t *Desk) takesBack() {
	if !t.canTakeBack() || t.Ask != gamedesk.Nothing || t.Sit.Game().Paused {
		return
	}
	if t.asked = t.others(); len(t.asked) == 0 {
		t.goesBackTo(t.mark().Action)
		return
	}
	t.asks(gamedesk.AskBack)
}

// others are those people, the first whose turn came first.
func (t *Desk) others() (out []int) {
	e := t.mark()
	seats := t.match.Setting.Seats
	for turn := e.Action + 1; turn <= t.match.Actions(); turn++ {
		seat := (e.Seat + turn - e.Action) % seats
		if seat != e.Seat && t.person(seat) && !slices.Contains(out, seat) {
			out = append(out, seat)
		}
	}
	return out
}

// goesBackTo leaves the match with its first actions, marked as one with something taken back. The computer then is
// asked with what it saw at that moment (FR-132).
func (t *Desk) goesBackTo(actions int) {
	g := t.Sit.Game().First(actions)
	g.Set.Back++
	g, err := t.Book.Save(g)
	if err != nil {
		t.Says = gamedesk.NotMade
		t.asked = nil
		t.Asks(gamedesk.Nothing)
		return
	}
	if t.Opens(g); g.Clock.Timed() {
		t.Why = ""
		t.Saves(t.Sit.Resume)
	}
}

// canTry reports whether moves can be tried now: by somebody who sees their tiles and can play one, in a casual
// match (FR-135).
func (t *Desk) canTry() bool {
	return t.S.Page == gamedesk.Play && !t.Sit.Game().Rated && t.theirs() && t.open() &&
		slices.ContainsFunc(t.match.Legal(), func(a rules.Action) bool { return a.Kind <= rules.Play })
}

// branch is the line with what was tried on it.
func (t *Desk) branch() line.Line {
	l := t.match.Line()
	for _, a := range t.tried {
		if a.Kind != rules.Pass {
			l = l.Put(a.Tile, a.End)
		}
	}
	return l
}

// trier is the seat whose move is tried next.
func (t *Desk) trier() int { return (t.match.Turn() + len(t.tried)) % t.match.Setting.Seats }

// unseen are the tiles that whoever tries cannot see: those of the boneyard with those of the others, told apart
// nowhere (FR-133).
func (t *Desk) unseen() tiles.Hand {
	l := t.branch()
	return tiles.All &^ l.Played() &^ t.match.Hands()[t.match.Turn()]
}

// offered are the tiles there are to choose from: the hand of whoever is to play, else what another may have.
func (t *Desk) offered() tiles.Hand {
	if t.S.Page != gamedesk.Trying {
		return t.match.Hands()[t.match.Turn()]
	}
	if t.trier() != t.match.Turn() {
		return t.unseen()
	}
	l := t.branch()
	return t.match.Hands()[t.match.Turn()] &^ l.Played()
}

// triedOut reports whether somebody would have no tiles left after what was tried.
func (t *Desk) triedOut() bool {
	held := t.match.Observe(0).Held
	for i, a := range t.tried {
		if seat := (t.match.Turn() + i) % len(held); a.Kind != rules.Pass {
			held[seat]--
		}
	}
	return slices.Contains(held, 0)
}

// can are the actions there are to choose from.
func (t *Desk) can() (out []rules.Action) {
	if len(t.tried) == 0 {
		return t.match.Legal()
	}
	if t.triedOut() {
		return nil
	}
	l := t.branch()
	for _, tile := range t.offered().Tiles() {
		for e := range line.Ends {
			if l.Fits(tile, e) {
				out = append(out, rules.Action{Kind: rules.Play, Tile: tile, End: e})
			}
		}
	}
	return out
}

// tries does something on the copy of the line. The first is always a tile, since that is what may be played.
func (t *Desk) tries(a rules.Action) {
	if a.Kind == rules.Pass && (len(t.tried) == 0 || t.triedOut()) {
		return
	}
	t.choice, t.tried = choice{}, append(t.tried, a)
}

// playsTried plays the first of what was tried in the match itself. The match cannot have gone on meanwhile:
// whatever moves or ends it shows it, which lets go of what was tried.
func (t *Desk) playsTried() {
	if len(t.tried) == 0 || !t.theirs() {
		return
	}
	first := t.tried[0]
	t.Shows()
	t.act(first)
}
