package application

import (
	"fmt"

	"remarkablepro-common/application/gamedesk"

	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/tiles"
)

// trying is a copy of the line on which moves are tried (FR-133).
func (t *Desk) trying(v *Table) {
	v.Title, v.Line = "Trying", t.branch()
	for _, a := range t.tried {
		if a.Kind != rules.Pass {
			v.Tried |= tiles.Holding(a.Tile)
		}
	}
	mine := t.trier() == t.match.Turn()
	v.Tools = nil
	v.Hand = Hand{Tiles: t.laidOut(t.offered(), v.Line), Live: true}
	home := gamedesk.Button{Label: "Back to the game", Act: gamedesk.LeaveTrying}
	if t.picks(v) {
		v.Buttons = append(v.Buttons, home)
		return
	}
	who := t.start(t.trier())
	switch {
	case t.picked:
		v.Said += "Tap another."
	case len(t.tried) == 0:
		v.Said = "Nothing is tried yet. Tap one of your tiles."
	case t.triedOut():
		v.Said, v.Hand = "Somebody has no tiles left there, so the deal would be over.", Hand{}
	case mine:
		v.Said = "You are to play again. Tap one of your tiles."
	default:
		v.Said = fmt.Sprintf("You tried the %s. Now tap a tile you think %s has.", t.lastTried(), t.name(t.Sit.Game(), t.trier()))
	}
	if len(t.tried) > 0 {
		v.Buttons = append(v.Buttons, gamedesk.Button{Label: fmt.Sprintf("Play the %s", t.tried[0].Tile), Act: gamedesk.PlayTried, Strong: true})
		if !t.triedOut() {
			if mine {
				who = "You"
			}
			pass := " passes"
			if mine {
				pass = " pass"
			}
			v.Buttons = append(v.Buttons, gamedesk.Button{Label: who + pass, Act: TryPass})
		}
	}
	v.Buttons = append(v.Buttons, home)
}

// triedBy is how many tiles were tried for a seat.
func (t *Desk) triedBy(seat int) (n int) {
	for i, a := range t.tried {
		if a.Kind != rules.Pass && (t.match.Turn()+i)%t.match.Setting.Seats == seat {
			n++
		}
	}
	return n
}

// lastTried is the last tile that was tried; the first thing tried is always one.
func (t *Desk) lastTried() (out tiles.Tile) {
	for _, a := range t.tried {
		if a.Kind != rules.Pass {
			out = a.Tile
		}
	}
	return out
}
