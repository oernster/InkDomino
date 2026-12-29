// Package application is what InkDomino does, apart from any screen: the matches being played and kept, whose hand
// is on show, the computer's part and what is remembered between runs. A page asks for a view and answers a tap
// with Do. A view holds the faces of no hand but the one on show.
package application

import (
	"slices"
	"strconv"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/played"

	"inkdomino/internal/domain/domino"
	"inkdomino/internal/domain/rules"
)

// What the app is called and says of itself.
const (
	Name  = "InkDomino"
	Motto = "Every tile tells a strategy"
)

// Set is what a match asks before it begins, kept with it.
type Set struct {
	domino.Setting
	// Curtain covers the hand of somebody who plays the computer alone as well (FR-099).
	Curtain bool `json:",omitempty"`
	// Waiting runs a clock from when the tablet is a player's, not from when they look at their tiles (FR-126).
	Waiting bool `json:",omitempty"`
	// Passing passes for a player who can do nothing else (FR-086).
	Passing bool `json:",omitempty"`
	// Back is how many times something was taken back (FR-132).
	Back int `json:",omitempty"`
	// Began is the day it began.
	Began string
}

// dayForm is how a day is kept.
const dayForm = time.DateOnly

// Game is a match as it is kept.
type Game = played.Game[Set]

// Look is what the tiles look like, by its number in what is remembered.
type Look int

const (
	Ivory Look = iota
	Walnut
	Plain
	HighContrast
	Looks // the number of them
)

// Cloth is what they lie on.
type Cloth int

const (
	Felt Cloth = iota
	Wood
	White
	Cloths // the number of them
)

// Setup is what is chosen before a match of one game. A seat keeps its player while someone else sits there.
type Setup struct {
	Seats [rules.MostSeats]played.Seat
	// Target is which of the three the rules offer and Clock which of clocks.
	Target, Clock             int
	Rated                     bool
	Curtain, Waiting, Passing bool
}

// State is what is remembered between runs beside the matches and the players.
type State struct {
	gamedesk.State
	// Rules is the game chosen, by its place in rules.All; Setups is what was last chosen for each.
	Rules  int
	Setups []Setup
	Cloth  Cloth
	// Figures has numbers on the tiles in place of pips.
	Figures bool
	// ByFit sorts a hand by what can be played.
	ByFit bool
}

// ownTarget is the target of the rules themselves among the three they offer.
const ownTarget = 1

// clocks are those to choose from.
var clocks = []gameclock.Setting{
	{},
	{Kind: gameclock.Increment, Base: 10 * time.Minute, Extra: 5 * time.Second},
	{Kind: gameclock.Increment, Base: 20 * time.Minute, Extra: 10 * time.Second},
}

// firstSetups are what a new install offers: everybody a player of their own.
func firstSetups(of []played.Player) (out []Setup) {
	for _, r := range rules.All() {
		s := Setup{Target: ownTarget}
		for i := range s.Seats {
			s.Seats[i].Player = of[i].ID
			if i >= r.Least {
				s.Seats[i].Who = played.Absent
			}
		}
		out = append(out, s)
	}
	return out
}

// sound puts right what was read from a file and this app could not have written.
func (t *Desk) sound() {
	if t.s.Cloth < 0 || t.s.Cloth >= Cloths {
		t.s.Cloth = Felt
	}
	games := rules.All()
	if t.s.Rules < 0 || t.s.Rules >= len(games) {
		t.s.Rules = 0
	}
	good := len(t.s.Setups) == len(games)
	for i := range t.s.Setups {
		good = good && t.sounds(t.s.Setups[i], games[i].Least)
	}
	if !good {
		t.s.Setups = firstSetups(t.four())
	}
	for i := range t.s.Setups {
		for j := range t.s.Setups[i].Seats {
			if s := &t.s.Setups[i].Seats[j]; !t.known(s.Player) {
				s.Player = t.Book.Players()[0].ID
			}
		}
	}
}

func (t *Desk) known(player int) bool {
	_, ok := t.Book.Player(player)
	return ok
}

func (t *Desk) sounds(s Setup, least int) bool {
	return t.SoundSeats(s.Seats[:], least) && s.Target >= 0 && s.Target < len(new(rules.Rules).Targets(0)) && s.Clock >= 0 && s.Clock < len(clocks)
}

// four are as many players as a table has seats, those that are missing being added.
func (t *Desk) four() []played.Player {
	for n := len(t.Book.Players()) + 1; n <= rules.MostSeats; n++ {
		if _, err := t.Book.Add(ink.Words{Typed: "Player " + strconv.Itoa(n)}); err != nil {
			t.log.Printf("adding a player: %v", err)
			break
		}
	}
	of := slices.Clone(t.Book.Players())
	for len(of) < rules.MostSeats {
		of = append(of, of[0])
	}
	return of
}
