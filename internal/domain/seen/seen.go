// Package seen is what one seat may know at one moment (FR-110): what lies on the table, what everybody saw
// happen and its own hand. It is made of plain values, so that nothing hidden can be reached through it. It
// is all a computer opponent is ever given.
package seen

import (
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/tiles"
)

// Kind is what happened.
type Kind uint8

const (
	Dealt   Kind = iota // a deal began; Seat leads it for the reason Why
	Played              // Seat put Tile at End, as the first of the line where Lead says so; it scored Points
	Drew                // Seat drew a tile; its face is not said
	Passed              // Seat passed
	Counted             // the deal ended and every hand was laid open; Seat played every tile, else it is Nobody
)

// Why is how a seat came to lead.
type Why uint8

const (
	Lot Why = iota
	Turn
	Won  // it played every tile of the deal before
	Held // it holds the double six
)

// Event is one thing everybody at the table saw.
type Event struct {
	Kind Kind
	// Deal and Action are which deal of the match (from 1) and which action of it (from 0) brought it about.
	Deal, Action int
	Seat         int
	Why          Why
	Tile         tiles.Tile
	End          line.End
	Lead         bool
	Points       int
}

// Ended is a deal that has ended: the hands as they were laid open and what they came to.
type Ended struct {
	Deal  int
	Hands [rules.MostSeats]tiles.Hand
	Count rules.Count
}

// Observation is what a seat sees. Hand has no order but that of its numbers.
type Observation struct {
	Rules  string // the ID of the rule set
	Target int
	// Scores are by side: a seat's own, else its team's. Seats in the order of their turns are 0, 1, 2, 3.
	Scores      []int
	Seat, Seats int
	Teams       bool
	// Turn is the seat to play, else Nobody between two deals and after the last.
	Turn int
	Line line.Line
	Hand tiles.Hand
	// Held is how many tiles each seat holds, Boneyard how many nobody does.
	Held     []int
	Boneyard int
	// Can is what this seat may do now.
	Can []rules.Action
	// Events are what everybody saw in this match and Ended its deals that are over.
	Events []Event
	Ended  []Ended
}
