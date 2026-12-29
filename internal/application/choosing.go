package application

import (
	"fmt"

	"remarkablepro-common/application/gamedesk"

	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/tiles"
)

// choosesTile is a person's turn with their hand in view.
func (t *Desk) choosesTile(v *Table) {
	hand := t.match.Hands()[t.match.Turn()]
	if t.placed {
		hand &^= tiles.Holding(t.tile)
	}
	v.Hand = Hand{Tiles: t.laidOut(hand, v.Line), Live: !t.placed}
	if t.drew {
		v.Hand.New = tiles.Holding(t.fresh) & hand
	}
	if t.picks(v) {
		v.Tools = append(v.Tools, gamedesk.Pause)
		return
	}
	v.Said += t.wanted()
	can := t.match.Legal()
	switch left := t.match.MayDraw(); {
	case can[0].Kind == rules.Pass:
		v.Buttons = []gamedesk.Button{{Label: "Pass", Act: PassNow, Strong: true}}
	case can[len(can)-1].Kind == rules.Draw:
		v.Buttons = []gamedesk.Button{{Label: fmt.Sprintf("Draw (%d left)", left), Act: DrawOne, Strong: len(can) == 1}}
		if t.match.Shut() && left > 1 {
			v.Buttons = append(v.Buttons, gamedesk.Button{Label: fmt.Sprintf("Draw all %d", left), Act: DrawAll})
		}
	}
	if t.canTakeBack() {
		v.Tools = append(v.Tools, gamedesk.TakeBack)
	}
	if t.canTry() {
		v.Tools = append(v.Tools, gamedesk.TryMove)
	}
	v.Tools = append(v.Tools, gamedesk.Pause, gamedesk.Resign)
}

// picks fills in what becomes of the tile chosen. It answers whether that is all there is to say: a tile that
// fits nowhere leaves the rest of the page as it was.
func (t *Desk) picks(v *Table) bool {
	if !t.picked {
		return false
	}
	places := t.places()
	v.Chosen, v.Placed = t.tile, t.placed
	if t.placed {
		v.Places = []Place{{End: t.place.End}}
		v.Said = fmt.Sprintf("The %s is not played yet.", t.tile)
		v.Buttons = []gamedesk.Button{{Label: "Play", Act: PlayIt, Strong: true}, {Label: "Take it up", Act: TakeUp}}
		return true
	}
	v.Hand.Up, v.Hand.New = tiles.Holding(t.tile), 0
	if len(places) == 0 {
		v.Said = fmt.Sprintf("The %s does not fit: %s. ", t.tile, ends(v.Line))
		if v.Line.Len() == 0 {
			v.Said = "" // whoever has to lead the 6-6 is told so
		}
		return false
	}
	both := "fits at both ends"
	if len(places) > 2 {
		both = fmt.Sprintf("fits in %s places", numbers[len(places)])
	}
	v.Said = fmt.Sprintf("The %s %s. Tap a place.", t.tile, both)
	for i, a := range places {
		v.Places = append(v.Places, Place{End: a.End, Number: i + 1})
		v.Buttons = append(v.Buttons, gamedesk.Button{Label: fmt.Sprintf("Place %d", i+1), Act: TapPlace, At: int(a.End)})
	}
	return true
}

// wanted is what is asked of a person who has chosen nothing that fits.
func (t *Desk) wanted() string {
	can, r, l := t.match.Legal(), t.match.Rules(), t.match.Line()
	before := ""
	switch {
	case t.picked:
	case t.drew:
		before = fmt.Sprintf("You drew the %s. ", t.fresh)
	case !t.private():
		before = t.told() + " "
	default:
		before = t.scored()
	}
	stuck := len(can) == 1 && !t.picked
	switch {
	case stuck && can[0].Kind == rules.Pass:
		return before + passing(r)
	case stuck && can[0].Kind == rules.Draw && t.match.Shut():
		return before + "No tile fits this line any more, so all that may be drawn is."
	case stuck && can[0].Kind == rules.Draw && t.drew:
		return before + "It does not fit either, so draw again."
	case stuck && can[0].Kind == rules.Draw:
		return before + "None of your tiles fits, so draw."
	case l.Len() == 0 && len(can) == 1:
		return before + "The 6-6 has to be led. Tap it."
	case t.picked:
		return ""
	case t.drew && l.Fitting().Has(t.fresh):
		return before + "It fits."
	case before != "" && t.private():
		return before
	case l.Len() == 0:
		return before + "You lead: tap any tile."
	}
	return before + "Tap one of your tiles."
}

// passing says why a player passes.
func passing(r *rules.Rules) string {
	switch {
	case r.Reserve > 0:
		return "Nothing fits. The last two tiles are never drawn, so you pass."
	case r.Drawing != rules.Never:
		return "Nothing fits and the boneyard is empty, so you pass."
	}
	return "None of your tiles fits, so you pass."
}
