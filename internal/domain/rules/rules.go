// Package rules is what sets the five games apart: how many tiles each player takes, who leads, when a tile
// may be drawn, what scores in play and how a deal is counted. Each is one whole, as its source has it.
//
// Seats are numbered in the order of their turns, so the next one is always one more: to the left of the
// table in four of the games (B11, F18), to the right in Partnership (L3).
package rules

import (
	"fmt"
	"hash/fnv"
)

// MostSeats is the most players a game takes.
const MostSeats = 4

// Drawing is when a player may draw a tile.
type Drawing int

const (
	Never     Drawing = iota
	AtWill            // even with a tile that fits (D5)
	WhenStuck         // only with none that fits, until one does (F7, T5)
)

// Leading is who leads the deals after the first; with HeldSix it is the first as well.
type Leading int

const (
	InTurn  Leading = iota // the first by lot, then the next seat each time (B3, D2)
	WentOut                // the first by lot, then whoever played every tile, else by lot again (F2, T3)
	HeldSix                // the holder of the double six, then the next seat each time (L4, L5)
)

// Counting is what a deal is worth at its end.
type Counting int

const (
	Difference Counting = iota // the others' pips less the winner's own (B8, B9, D10)
	Nearest                    // the opponents' pips to the nearest unit (F12 to F17)
	GoingOut                   // one point for playing every tile and nothing else (T7, T10)
	Losers                     // the losing team's pips (L8 to L10)
)

// Rules is one game by one source.
type Rules struct {
	ID, Name string
	// Least and Most are how many may play.
	Least, Most int
	// Each is how many tiles a player takes and Target what is played to, by the number of players.
	Each, Target [MostSeats + 1]int
	Drawing      Drawing
	// Reserve is how many tiles of the boneyard are never drawn.
	Reserve  int
	Leading  Leading
	Counting Counting
	// Spinner is whether the first double opens four ways.
	Spinner bool
	// Teams is whether seats 0 and 2 play together against 1 and 3.
	Teams bool
	// Unit is what the open ends have to add up to a multiple of to score, 0 where they never do; Worth is
	// what each unit scores.
	Unit, Worth int
}

// all are the games in the order they are offered.
var all = []Rules{
	{
		ID: "block-pagat-1", Name: "Block", Least: 2, Most: 4,
		Each: [...]int{2: 7, 3: 5, 4: 5}, Target: [...]int{2: 100, 3: 61, 4: 61},
		Drawing: Never, Leading: InTurn, Counting: Difference,
	},
	{
		ID: "draw-pagat-1", Name: "Draw", Least: 2, Most: 4,
		Each: [...]int{2: 7, 3: 7, 4: 6}, Target: [...]int{2: 100, 3: 61, 4: 61},
		Drawing: AtWill, Reserve: 2, Leading: InTurn, Counting: Difference,
	},
	{
		ID: "fives-pagat-1", Name: "All Fives", Least: 2, Most: 4,
		Each: [...]int{2: 9, 3: 7, 4: 5}, Target: [...]int{2: 250, 3: 200, 4: 200},
		Drawing: WhenStuck, Leading: WentOut, Counting: Nearest, Spinner: true, Unit: 5, Worth: 5,
	},
	{
		ID: "threes-pagat-1", Name: "All Threes", Least: 2, Most: 4,
		Each: [...]int{2: 7, 3: 5, 4: 5}, Target: [...]int{2: 61, 3: 61, 4: 61},
		Drawing: WhenStuck, Leading: WentOut, Counting: GoingOut, Unit: 3, Worth: 1,
	},
	{
		ID: "latin-pagat-1", Name: "Partnership", Least: 4, Most: 4,
		Each: [...]int{4: 7}, Target: [...]int{4: 100},
		Drawing: Never, Leading: HeldSix, Counting: Losers, Teams: true,
	},
}

// All are the five games.
func All() []Rules { return append([]Rules(nil), all...) }

// ByID is the game with an ID. It is shared and is not to be changed.
func ByID(id string) (*Rules, bool) {
	for i := range all {
		if all[i].ID == id {
			return &all[i], true
		}
	}
	return nil, false
}

// Number is worked out from every value of the rules, so that a kept game can tell whether they are still
// those it was begun with (FR-022).
func (r *Rules) Number() uint32 {
	sum := fnv.New32a()
	fmt.Fprintf(sum, "%+v", *r)
	return sum.Sum32()
}

// Takes reports whether so many can play.
func (r *Rules) Takes(seats int) bool { return seats >= r.Least && seats <= r.Most }

// Targets are what a match of so many may be played to: half that of the rules, theirs, twice theirs (FR-019).
func (r *Rules) Targets(seats int) [3]int {
	t := r.Target[seats]
	return [...]int{t / 2, t, 2 * t}
}

// Sides is how many scores are kept: one for each seat, else one for each team.
func (r *Rules) Sides(seats int) int {
	if r.Teams {
		return seats / 2
	}
	return seats
}

// Side is whose score a seat plays for.
func (r *Rules) Side(seat, seats int) int { return seat % r.Sides(seats) }

// Scores is what ends adding up to total are worth in play (F8, T6, T9).
func (r *Rules) Scores(total int) int {
	if r.Unit == 0 || total%r.Unit != 0 {
		return 0
	}
	return total / r.Unit * r.Worth
}
