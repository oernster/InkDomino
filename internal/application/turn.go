package application

import (
	"errors"
	"slices"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/sitting"

	"inkdomino/internal/domain/domino"
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/tiles"
)

// noChance is said where the tablet has no chance to give (FR-027).
const noChance = "The tablet gave no chance to shuffle with, so nothing was dealt."

// plays reports whether an act is one this app answers itself on the page of a match.
func plays(a gamedesk.Act) bool {
	switch a {
	case gamedesk.TakeBack, gamedesk.TryMove, gamedesk.PlayTried, gamedesk.Rematch, gamedesk.Yes, gamedesk.No, gamedesk.Resign, gamedesk.MakeCasual, gamedesk.Delete:
		return true
	}
	return a >= ShowTiles && a <= TryPass || a == LayOpen || a == GoDeal
}

// plays answers a tap on the page of a match.
func (t *Desk) plays(a gamedesk.Act, at int) {
	switch a {
	case gamedesk.TakeBack:
		t.takesBack()
	case gamedesk.TryMove:
		if t.canTry() {
			t.choice, t.S.Page = choice{}, gamedesk.Trying
		}
	case gamedesk.PlayTried:
		t.playsTried()
	case gamedesk.Rematch:
		t.again()
	case gamedesk.Resign:
		t.asks(GivingUp)
	case gamedesk.Yes:
		t.agrees()
	case gamedesk.No:
		t.declines()
	case gamedesk.MakeCasual, gamedesk.Delete:
		t.Does(a, at)
		t.covers()
	case ShowTiles:
		t.lifts()
	case SortHand:
		t.s.ByFit = !t.s.ByFit
	case SeeResult:
		t.counted = false
	case LayOpen:
		t.laid = !t.laid
	case GoDeal:
		t.goesToDeal(at)
	case NextDeal:
		if t.match.DealOver() {
			t.act(rules.Action{Kind: rules.Next})
		}
	case NextAction:
		t.steps = t.sees != nil
	default:
		if t.open() && t.theirs() {
			t.hand(a, at)
		}
	}
}

// theirs reports whether a person is to play on the page showing or a move is tried there.
func (t *Desk) theirs() bool {
	g := t.Sit.Game()
	on := t.S.Page == gamedesk.Play || t.S.Page == gamedesk.Trying
	return on && t.Ask == gamedesk.Nothing && !g.Over() && !g.Paused && t.person(t.match.Turn())
}

// hand answers a tap on the hand in view or on what can be done with it.
func (t *Desk) hand(a gamedesk.Act, at int) {
	trying := t.S.Page == gamedesk.Trying
	switch {
	case a == TapTile:
		if all := tiles.All.Tiles(); at >= 0 && at < len(all) {
			t.taps(all[at])
		}
	case a == TakeUp:
		t.choice = choice{fresh: t.fresh, drew: t.drew}
	case a == TapPlace:
		t.goes(line.End(at))
	case a == PlayIt && t.placed && !trying:
		t.act(t.place)
	case a == PassNow && !trying:
		t.act(rules.Action{Kind: rules.Pass})
	case a == DrawOne && !trying:
		t.act(rules.Action{Kind: rules.Draw})
	case a == DrawAll && !trying:
		t.drawsAll()
	case a == TryPass && trying:
		t.tries(rules.Action{Kind: rules.Pass})
	}
}

// taps chooses a tile, else puts the one chosen back. One with a single place goes there at once.
func (t *Desk) taps(tile tiles.Tile) {
	if !t.offered().Has(tile) {
		return
	}
	was := t.choice
	if t.choice = (choice{fresh: was.fresh, drew: was.drew}); was.picked && was.tile == tile {
		return
	}
	t.tile, t.picked = tile, true
	if can := t.places(); len(can) == 1 {
		t.puts(can[0])
	}
}

// goes puts the tile chosen at one of its places.
func (t *Desk) goes(e line.End) {
	for _, a := range t.places() {
		if a.End == e {
			t.puts(a)
		}
	}
}

// puts lays the tile chosen on the board: to be played after another tap, else at once where it is only tried.
func (t *Desk) puts(a rules.Action) {
	if t.S.Page == gamedesk.Trying {
		t.tries(a)
		return
	}
	t.place, t.placed = a, true
}

// places are the actions that play the tile chosen.
func (t *Desk) places() (out []rules.Action) {
	if !t.picked {
		return nil
	}
	for _, a := range t.can() {
		if a.Kind <= rules.Play && a.Tile == t.tile {
			out = append(out, a)
		}
	}
	return out
}

// act does something in the match itself and saves it before anything of it shows. A hand in view stays there
// while the turn is not over, as after a draw.
func (t *Desk) act(a rules.Action) bool {
	next, err := t.match.Play(a)
	if err != nil {
		t.Says = gamedesk.NotMade
		return false
	}
	shown, seat, before := t.shown, t.match.Turn(), t.match
	err = t.Sit.Play(rules.Text(a), ended(next))
	if err != nil && !(errors.Is(err, sitting.ErrTime) && t.Sit.Game().Over()) {
		t.Says = gamedesk.NotMade
		return false
	}
	t.Shows()
	if err != nil {
		return false
	}
	if scored := next.Entries(); next.Over() {
		t.counted = scored[len(scored)-1].Counted
	}
	if a.Kind == rules.Draw && t.person(seat) {
		t.drew, t.fresh = true, drawn(before, next, seat)
		if t.shown = shown; t.shown {
			t.runs()
		}
	}
	t.passes()
	return true
}

// drawn is the tile a seat has drawn.
func drawn(before, after domino.Match, seat int) tiles.Tile {
	return (after.Observe(seat).Hand &^ before.Observe(seat).Hand).Tiles()[0]
}

// passes passes for a player who can do nothing else, where that was chosen (FR-086).
func (t *Desk) passes() {
	pass := rules.Action{Kind: rules.Pass}
	if can := t.match.Legal(); t.Sit.Game().Set.Passing && t.person(t.match.Turn()) && slices.Equal(can, []rules.Action{pass}) {
		t.act(pass)
	}
}

// drawsAll draws every tile there is on a line nobody can ever play on (FR-053).
func (t *Desk) drawsAll() {
	for n := t.match.MayDraw(); n > 0 && t.match.Shut(); n-- {
		if !t.act(rules.Action{Kind: rules.Draw}) {
			return
		}
	}
}

// asks puts a question; no hand stays in view behind one.
func (t *Desk) asks(a gamedesk.Ask) {
	if t.Sit.Game().Over() || t.Sit.Game().Paused {
		return
	}
	t.Asks(a)
	t.covers()
}

// agrees does what was asked about.
func (t *Desk) agrees() {
	switch t.Ask {
	case GivingUp:
		t.Saves(func() error { return t.Sit.Ends(givenUp) })
	case gamedesk.AskBack:
		if t.asked = t.asked[1:]; len(t.asked) == 0 {
			t.goesBackTo(t.mark().Action)
		}
	default:
		t.Does(gamedesk.Yes, 0)
	}
}

func (t *Desk) declines() {
	if t.Ask == gamedesk.AskBack {
		t.Says = t.start(t.asked[0]) + " did not agree, so nothing is taken back."
	}
	t.asked = nil
	t.Asks(gamedesk.Nothing)
}

// begins starts a match, whose hands follow from a number of the tablet's own chance.
func (t *Desk) begins(g Game) {
	if t.next = t.chance(); t.next == 0 {
		t.Says = noChance
		return
	}
	g.Set.Began = t.Now().Format(dayForm)
	t.Begins(g)
}

// again starts another match with the same choices. Of four who play Partnership again the one after whoever led
// the first deal leads (L12).
func (t *Desk) again() {
	g := t.Sit.Game()
	if !g.Over() {
		return
	}
	next := Game{Start: g.Start}
	if next.Set.Back, next.Set.Before = 0, 0; t.match.Rules().Teams {
		next.Set.Before = t.match.Led() + 1
	}
	t.begins(next)
}
