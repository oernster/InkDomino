// Package opponent is the computer's players. Each is given the observation of its own seat, a level, a seed
// and a budget and nothing else (FR-111), so none can see a hidden tile. What it answers is one of the
// actions the observation lists; the rules check it like anybody's (FR-119).
package opponent

import (
	"inkdomino/internal/domain/belief"
	"inkdomino/internal/domain/chance"
	"inkdomino/internal/domain/deal"
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/seen"
	"inkdomino/internal/domain/tiles"
)

// Level is how well the computer plays.
type Level int

const (
	Beginner Level = iota
	Intermediate
	Advanced
	Levels // the number of them
)

var names = [Levels]string{"Beginner", "Intermediate", "Advanced"}

// Name is what a level is called.
func (l Level) Name() string { return names[l] }

// Enough is how many made-up deals Advanced is asked to play on where there is time. More of them brought little:
// tests/strength measures it.
const Enough = 500

// Stop is asked between two made-up deals whether to end, with how many have been played on.
type Stop func(samples int) bool

// Estimate is what an action came to on average in the deals played on: the points of its own side less
// those of the others.
type Estimate struct {
	Action rules.Action
	Mean   float64
}

// Answer is what a level does. Samples is how many made-up deals it rests on. Fell is whether Advanced found
// no deal in keeping with what it saw and chose as Intermediate does (FR-116).
type Answer struct {
	Action    rules.Action
	Samples   int
	Fell      bool
	Estimates []Estimate
}

// Choose is what a level does in its turn. The same observation, seed and number of samples give the same
// answer (FR-112). At least one deal is played on before stop is asked.
func Choose(o seen.Observation, l Level, seed uint64, stop Stop) Answer {
	c := chance.From(seed)
	switch {
	case len(o.Can) == 1:
		return Answer{Action: o.Can[0]}
	case l == Beginner:
		return Answer{Action: o.Can[c.Below(len(o.Can))]}
	}
	b := belief.Of(o)
	if l == Advanced && b.Possible() {
		return weighed(o, &b, c, stop)
	}
	next := (o.Seat + 1) % o.Seats
	r, _ := rules.ByID(o.Rules)
	v := view{r, &o.Line, o.Hand, b.Never(next)}
	return Answer{Action: v.best(o.Can), Fell: l == Advanced}
}

// weighed plays each action on in the same made-up deals and takes the one that comes to most.
func weighed(o seen.Observation, b *belief.Belief, c *chance.Source, stop Stop) Answer {
	a := Answer{Estimates: make([]Estimate, len(o.Can))}
	table := set(o, b)
	for a.Samples == 0 || !stop(a.Samples) {
		d := table
		d.now.Fill(b.Deal(c, &d.now.Hands))
		for i, can := range o.Can {
			on := d
			a.Estimates[i].Mean += on.play(can)
		}
		a.Samples++
	}
	best := 0
	for i := range a.Estimates {
		e := &a.Estimates[i]
		e.Action, e.Mean = o.Can[i], e.Mean/float64(a.Samples)
		if e.Mean > a.Estimates[best].Mean {
			best = i
		}
	}
	a.Action = o.Can[best]
	return a
}

// made is a made-up deal and what everybody at its table could tell of the hands.
type made struct {
	now   deal.Deal
	side  int
	never [rules.MostSeats]tiles.Hand
}

// set is the table as the observation has it, with the hidden places empty.
func set(o seen.Observation, b *belief.Belief) made {
	r, _ := rules.ByID(o.Rules)
	m := made{side: r.Side(o.Seat, o.Seats)}
	m.now = deal.Deal{Rules: r, Seats: o.Seats, Line: o.Line, Turn: o.Seat}
	m.now.Hands[o.Seat] = o.Hand
	for i := len(o.Events) - 1; o.Events[i].Kind == seen.Passed; i-- {
		m.now.Passed++
	}
	for seat := range o.Seats {
		if seat != o.Seat {
			m.never[seat] = b.Never(seat)
		}
	}
	return m
}

// play is what an action comes to when everybody then plays as Intermediate does, each with no more than its
// own hand and what the table shows (FR-115).
func (m *made) play(a rules.Action) float64 {
	d := &m.now
	r := d.Rules
	var points [rules.MostSeats]int
	var room [tiles.Count * 2]rules.Action
	for {
		seat, ends := d.Turn, d.Line.Fitting
		switch a.Kind {
		case rules.Draw:
			m.never[seat] = 0
		case rules.Pass:
			m.never[seat] |= ends()
		}
		points[r.Side(seat, d.Seats)] += d.Play(a)
		if d.Over() {
			break
		}
		can := d.Legal(room[:0])
		a = can[0]
		if len(can) > 1 {
			v := view{r, &d.Line, d.Hands[d.Turn], m.never[(d.Turn+1)%d.Seats]}
			a = v.best(can)
		}
	}
	for side, p := range r.Pays(d.Out(), d.Pips()) {
		points[side] += p
	}
	return ahead(points[:r.Sides(d.Seats)], m.side)
}

// ahead is how far a side is before the others on average.
func ahead(points []int, side int) float64 {
	others := 0
	for i, p := range points {
		if i != side {
			others += p
		}
	}
	return float64(points[side]) - float64(others)/float64(len(points)-1)
}

// view is what a player goes by who only weighs the tile in front of them: the line, their own hand and what
// the next player is sure not to hold.
type view struct {
	rules *rules.Rules
	line  *line.Line
	hand  tiles.Hand
	never tiles.Hand
}

// What Intermediate gives for each thing. A point scored at once is worth 1.
const (
	perPip    = 0.25 // shed from the hand
	perDouble = 1.5  // gone, since it fits only one number
	perOwn    = 0.8  // tile of the hand that fits afterwards
	perOther  = 0.35 // unseen tile the next player may hold that fits afterwards
)

// best is the action of most worth, the first where two are level. A tile is drawn at will only when nothing
// else can be done.
func (v *view) best(can []rules.Action) rules.Action {
	best, most := can[0], 0.0
	for i, a := range can {
		if a.Kind == rules.Draw {
			break
		}
		if worth := v.worth(a); i == 0 || worth > most {
			best, most = a, worth
		}
	}
	return best
}

func (v *view) worth(a rules.Action) float64 {
	after := v.line.Put(a.Tile, a.End)
	hand := v.hand &^ tiles.Holding(a.Tile)
	fits := after.Fitting()
	theirs := fits &^ after.Played() &^ hand &^ v.never
	worth := float64(v.rules.Scores(after.Total())) + perPip*float64(a.Tile.Pips()) + perOwn*float64((fits&hand).Len()) - perOther*float64(theirs.Len())
	if a.Tile.Double() {
		worth += perDouble
	}
	return worth
}
