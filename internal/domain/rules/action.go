package rules

import (
	"errors"
	"fmt"
	"strings"

	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/tiles"
)

// Kind is what a player does.
type Kind uint8

const (
	Lead Kind = iota // the first tile of a deal
	Play
	Draw
	Pass
	Next  // the next deal is dealt; anyone may ask for it
	Kinds // the number of them
)

var words = [Kinds]string{"lead", "play", "draw", "pass", "deal"}

// Action is one thing a player does. Tile belongs to Lead and Play, End to Play.
type Action struct {
	Kind Kind
	Tile tiles.Tile
	End  line.End
}

// Text is an action as it is kept: "lead 6-6", "play 2-5 left", "draw", "pass" or "deal". What was drawn is
// not said, since it follows from the deal and nobody else is to read it (FR-097).
func Text(a Action) string {
	switch a.Kind {
	case Lead:
		return words[Lead] + " " + a.Tile.String()
	case Play:
		return words[Play] + " " + a.Tile.String() + " " + a.End.String()
	}
	return words[a.Kind]
}

// ErrAction is a text that names no action.
var ErrAction = errors.New("there is no such action")

// Read is the action of a text, just as Text writes it.
func Read(text string) (a Action, err error) {
	word, rest, _ := strings.Cut(text, " ")
	tile, end, _ := strings.Cut(rest, " ")
	for k, w := range words {
		if w == word {
			a.Kind = Kind(k)
		}
	}
	if a.Kind <= Play {
		if a.Tile, err = tiles.Read(tile); err != nil {
			return Action{}, err
		}
	}
	if a.Kind == Play {
		if a.End, err = line.ReadEnd(end); err != nil {
			return Action{}, err
		}
	}
	if Text(a) != text {
		return Action{}, fmt.Errorf("%w: %q", ErrAction, text)
	}
	return a, nil
}
