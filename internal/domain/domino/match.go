// Package domino is a match at the table: several deals played to a target by one of the five games. It alone
// holds the hidden tiles.
//
// How the app uses it: New opens a match from what was chosen and a seed, dealt and with its leader named.
// Turn is the seat to play, Legal what it may do and Play the match after one such action; the text of an
// action (rules.Text) is what is kept. After a deal DealOver reports true, Ended says what it came to and the
// one action left is the next deal, which is anyone's. Over reports the end of the match and Winner the side
// that won it. Replay brings a match back from its texts alone. Observe is what a seat may see; it is all a
// page of the game or an opponent needs and all it may have.
package domino

import (
	"errors"
	"fmt"
	"slices"

	"inkdomino/internal/domain/chance"
	"inkdomino/internal/domain/deal"
	"inkdomino/internal/domain/dealing"
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/seen"
	"inkdomino/internal/domain/tiles"
)

// Setting is what is chosen before a match.
type Setting struct {
	Rules string // the ID of a rule set
	// Number is that of the rule set when the match began (FR-022).
	Number        uint32
	Target, Seats int
	// Before is, for four who play Partnership again, the seat that led the first deal of the match before,
	// counted from 1 (L12); else 0.
	Before int
}

// Chosen is a match by a game's own rules for so many players.
func Chosen(r *rules.Rules, seats int) Setting {
	return Setting{Rules: r.ID, Number: r.Number(), Target: r.Target[seats], Seats: seats}
}

// Entry is points a side scored: every score is worked out from these (FR-045).
type Entry struct {
	Deal, Action int
	Side, Points int
	// Counted is whether they are for the end of the deal, not for a tile played.
	Counted bool
}

// Match is where a match stands. It is never changed: an action answers another.
type Match struct {
	Setting Setting
	rules   *rules.Rules
	seed    uint64
	number  int // of the deal, from 1
	first   int // the seat that led the first deal
	leader  int // the seat that led this one
	actions int
	now     deal.Deal
	entries []Entry
	events  []seen.Event
	ended   []seen.Ended
	winner  int
}

// Why a match cannot be begun or an action is refused.
var (
	ErrRules  = errors.New("there is no such game")
	ErrValues = errors.New("the rules of the game have changed since")
	ErrSeats  = errors.New("the game is not for so many players")
	ErrTarget = errors.New("the game is not played to that")
	ErrBefore = errors.New("nobody can have led from that seat")
	ErrNow    = errors.New("the rules do not allow that now")
)

// New is a match with its first deal dealt. Everything chance gives follows from the seed.
func New(s Setting, seed uint64) (Match, error) {
	r, known := rules.ByID(s.Rules)
	switch {
	case !known:
		return Match{}, fmt.Errorf("%w: %q", ErrRules, s.Rules)
	case s.Number != r.Number():
		return Match{}, ErrValues
	case !r.Takes(s.Seats):
		return Match{}, ErrSeats
	case !slices.Contains(targets(r, s.Seats), s.Target):
		return Match{}, ErrTarget
	case s.Before < 0 || s.Before > s.Seats || s.Before > 0 && !r.Teams:
		return Match{}, ErrBefore
	}
	m := Match{Setting: s, rules: r, seed: seed, winner: rules.Nobody}
	m.deal()
	m.first = m.leader
	return m, nil
}

func targets(r *rules.Rules, seats int) []int {
	t := r.Targets(seats)
	return t[:]
}

// deal shuffles the set and shares it out: each seat takes its tiles in one piece, what is left is the
// boneyard in its order.
func (m *Match) deal() {
	m.number++
	source := chance.From(chance.Apart(m.seed, "deal", m.number))
	order := dealing.Shuffle(tiles.Set(tiles.Six), source.Below)
	hands, each := make([]tiles.Hand, m.Setting.Seats), m.rules.Each[m.Setting.Seats]
	for i := range hands {
		hands[i] = tiles.Holding(order[i*each : (i+1)*each]...)
	}
	leader, why := m.leads(hands, chance.From(chance.Apart(m.seed, "lot", m.number)))
	m.leader = leader
	m.now = deal.New(m.rules, hands, order[len(hands)*each:], leader)
	if why == seen.Held {
		m.now.Must = tiles.Holding(sixes)
	}
	m.tell(seen.Event{Kind: seen.Dealt, Seat: leader, Why: why})
}

// sixes is the tile that is led first in Partnership.
var sixes = tiles.Of(tiles.Six, tiles.Six)

// leads is who leads a deal and why. m still stands at the end of the deal before.
func (m *Match) leads(hands []tiles.Hand, lot *chance.Source) (int, seen.Why) {
	seats := len(hands)
	first := m.number == 1
	switch {
	case first && m.Setting.Before > 0:
		return m.Setting.Before % seats, seen.Turn
	case first && m.rules.Leading == rules.HeldSix:
		return slices.IndexFunc(hands, func(h tiles.Hand) bool { return h.Has(sixes) }), seen.Held
	case !first && m.rules.Leading != rules.WentOut:
		return (m.leader + 1) % seats, seen.Turn
	case !first && m.now.Out() != rules.Nobody:
		return m.now.Out(), seen.Won
	}
	return lot.Below(seats), seen.Lot
}

func (m *Match) tell(e seen.Event) {
	e.Deal, e.Action = m.number, m.actions
	m.events = append(m.events, e)
}

// Replay is a match as its texts have left it, as far as the rules allow them; the error names the first they
// do not.
func Replay(s Setting, seed uint64, texts []string) (Match, error) {
	m, err := New(s, seed)
	if err != nil {
		return m, err
	}
	for i, text := range texts {
		a, err := rules.Read(text)
		if err == nil && !slices.Contains(m.Legal(), a) {
			err = ErrNow
		}
		if err != nil {
			return m, fmt.Errorf("action %d, %q: %w", i+1, text, err)
		}
		m.do(a)
	}
	return m, nil
}

// Legal is what may be done now: by the seat to play; between two deals by anyone.
func (m Match) Legal() []rules.Action {
	switch {
	case m.Over():
		return nil
	case m.DealOver():
		return []rules.Action{{Kind: rules.Next}}
	}
	return m.now.Legal(nil)
}

// Play is the match after an action. One the rules do not allow is refused and changes nothing (FR-041).
func (m Match) Play(a rules.Action) (Match, error) {
	if !slices.Contains(m.Legal(), a) {
		return m, fmt.Errorf("%w: %s", ErrNow, rules.Text(a))
	}
	m.entries, m.events, m.ended = slices.Clip(m.entries), slices.Clip(m.events), slices.Clip(m.ended)
	m.do(a)
	return m, nil
}

// do carries out an action that is allowed.
func (m *Match) do(a rules.Action) {
	seat := m.now.Turn
	switch a.Kind {
	case rules.Next:
		m.deal()
	case rules.Draw:
		m.now.Play(a)
		m.tell(seen.Event{Kind: seen.Drew, Seat: seat})
	case rules.Pass:
		m.now.Play(a)
		m.tell(seen.Event{Kind: seen.Passed, Seat: seat})
	default:
		points := m.now.Play(a)
		m.tell(seen.Event{Kind: seen.Played, Seat: seat, Tile: a.Tile, End: a.End, Lead: a.Kind == rules.Lead, Points: points})
		m.score(m.rules.Side(seat, m.Setting.Seats), points, false)
	}
	if a.Kind != rules.Next && m.now.Over() {
		m.count()
	}
	m.actions++
}

// count lays the hands open and pays what the deal is worth; nothing where a tile in play has just won the
// match (F15, FR-058).
func (m *Match) count() {
	pips := m.now.Pips()
	c := m.rules.Counted(m.now.Out(), pips)
	if m.Over() {
		c.Points, c.Sum = [rules.MostSeats]int{}, ""
	}
	m.tell(seen.Event{Kind: seen.Counted, Seat: c.Out})
	m.ended = append(m.ended, seen.Ended{Deal: m.number, Hands: m.now.Hands, Count: c})
	for side, p := range c.Points {
		m.score(side, p, true)
	}
}

// score adds points to a side and sees whether that wins the match.
func (m *Match) score(side, points int, counted bool) {
	if points == 0 {
		return
	}
	m.entries = append(m.entries, Entry{Deal: m.number, Action: m.actions, Side: side, Points: points, Counted: counted})
	scores := m.Scores()
	most := slices.Max(scores)
	m.winner = rules.Nobody
	// Two can pass the target with one count (F14): the higher wins; level, they play another deal.
	if at := slices.Index(scores, most); most >= m.Setting.Target && !slices.Contains(scores[at+1:], most) {
		m.winner = at
	}
}

// Rules are those it is played by.
func (m Match) Rules() *rules.Rules { return m.rules }

// Deal is which one is being played, from 1.
func (m Match) Deal() int { return m.number }

// Actions is how many have been done.
func (m Match) Actions() int { return m.actions }

// Led is the seat that led the first deal, for a match of the same four after this one (L12).
func (m Match) Led() int { return m.first }

// DealOver reports that the deal has ended, whether or not the match has.
func (m Match) DealOver() bool { return m.now.Over() }

// Over reports that a side has reached the target. Winner is that side, else Nobody.
func (m Match) Over() bool  { return m.winner != rules.Nobody }
func (m Match) Winner() int { return m.winner }

// Turn is the seat to play, else Nobody between two deals and after the last.
func (m Match) Turn() int {
	if m.Over() || m.DealOver() {
		return rules.Nobody
	}
	return m.now.Turn
}

// Entries are all points scored so far.
func (m Match) Entries() []Entry { return slices.Clone(m.entries) }

// Scores is what each side has, worked out from the entries.
func (m Match) Scores() []int {
	out := make([]int, m.rules.Sides(m.Setting.Seats))
	for _, e := range m.entries {
		out[e.Side] += e.Points
	}
	return out
}

// Last is the event the last action brought about: Counted where it ended a deal.
func (m Match) Last() seen.Event { return m.events[len(m.events)-1] }

// Ended are the deals that are over, each with its hands and what it came to.
func (m Match) Ended() []seen.Ended { return slices.Clone(m.ended) }

// Hands are what the seats hold, for a deal that is laid open and for the pages of a finished match.
func (m Match) Hands() []tiles.Hand { return slices.Clone(m.now.Hands[:m.Setting.Seats]) }

// Shut reports a line nobody can ever play on, so that a player may as well draw all there is (FR-053);
// MayDraw is how many that would be.
func (m Match) Shut() bool   { return m.now.Shut() }
func (m Match) MayDraw() int { return m.now.MayDraw() }

// CanGoBack reports whether everything since so many actions can be taken back (FR-131): nobody has drawn a
// tile, seen a hand laid open or been dealt another since. The match then is Replay of its first texts.
func (m Match) CanGoBack(actions int) bool {
	return !slices.ContainsFunc(m.events, func(e seen.Event) bool {
		seenMore := e.Kind == seen.Drew || e.Kind == seen.Counted || e.Kind == seen.Dealt && e.Deal > 1
		return seenMore && e.Action >= actions
	})
}

// Seed is where an opponent's own chance starts from at this moment. The dealer's cannot be had from it.
func (m Match) Seed() uint64 { return chance.Apart(m.seed, "turn", m.actions) }

// Observe is what a seat may see now (FR-110).
func (m Match) Observe(seat int) seen.Observation {
	o := seen.Observation{
		Rules: m.rules.ID, Target: m.Setting.Target, Scores: m.Scores(),
		Seat: seat, Seats: m.Setting.Seats, Teams: m.rules.Teams, Turn: m.Turn(),
		Line: m.now.Line, Hand: m.now.Hands[seat], Boneyard: m.now.Boneyard(),
		Events: slices.Clone(m.events), Ended: m.Ended(),
	}
	for _, h := range m.now.Hands[:m.Setting.Seats] {
		o.Held = append(o.Held, h.Len())
	}
	if o.Turn == seat {
		o.Can = m.Legal()
	}
	return o
}

// Line is what has been played in this deal.
func (m Match) Line() line.Line { return m.now.Line }
