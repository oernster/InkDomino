package application

import (
	"fmt"
	"slices"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/played"

	"inkdomino/internal/domain/opponent"
	"inkdomino/internal/domain/rules"
)

// kind is the matches whose ratings go together: of one game between two, with a clock or without (FR-141).
type kind struct {
	rules string
	timed bool
}

// usual is the one the list of players shows.
var usual = kind{rules: "draw-pagat-1"}

func kindOf(g Game) kind { return kind{g.Set.Rules, g.Clock.Timed()} }

func (k kind) has(g Game) bool { return kindOf(g) == k }

func kin(one, other Game) bool { return kindOf(one) == kindOf(other) }

func (k kind) name() string {
	r, _ := rules.ByID(k.rules)
	if k.timed {
		return r.Name + ", with a clock"
	}
	return r.Name + ", without a clock"
}

// account is what a finished match adds to the figures of those who played it, by side.
type account struct {
	deals, blocked int
	won, points    []int
}

// accounted is that of a match, worked out once.
func (t *Desk) accounted(g Game) account {
	if a, ok := t.sums[g.ID]; ok {
		return a
	}
	m := t.read.of(g)
	r := m.Rules()
	a := account{points: m.Scores(), won: make([]int, r.Sides(len(g.Seats)))}
	for _, d := range m.Ended() {
		a.deals++
		if d.Count.Blocked() {
			a.blocked++
			for side := range a.won {
				if scored(d.Count.Points[side]) {
					a.won[side]++
				}
			}
			continue
		}
		a.won[r.Side(d.Count.Out, len(g.Seats))]++
	}
	t.sums[g.ID] = a
	return a
}

// row is a line of a player's figures.
type total struct {
	name                                      string
	matches, matchesWon                       int
	deals, dealsWon, dealsBlocked, dealPoints int
}

func (a *total) add(b total) {
	a.matches += b.matches
	a.matchesWon += b.matchesWon
	a.deals += b.deals
	a.dealsWon += b.dealsWon
	a.dealsBlocked += b.dealsBlocked
	a.dealPoints += b.dealPoints
}

// totals are a player's figures from every match that came to a result, a line for each name that called gives a
// match; an empty name leaves one out.
func (t *Desk) totals(player int, called func(Game) string) (out []total) {
	for _, g := range t.Book.Games(Game.Over) {
		name := called(g)
		if g.End.Void || name == "" {
			continue
		}
		a := t.accounted(g)
		for seat, s := range g.Seats {
			if s.Who != played.Named || s.Player != player {
				continue
			}
			side := t.read.of(g).Rules().Side(seat, len(g.Seats))
			one := total{name: name, matches: 1, deals: a.deals, dealsWon: a.won[side], dealsBlocked: a.blocked, dealPoints: a.points[side]}
			if g.Won(seat) {
				one.matchesWon = 1
			}
			at := slices.IndexFunc(out, func(o total) bool { return o.name == name })
			if at < 0 {
				out, at = append(out, total{name: name}), len(out)
			}
			out[at].add(one)
		}
	}
	slices.SortStableFunc(out, func(a, b total) int { return b.matches - a.matches })
	return out
}

// someone puts right what a player is listed with.
func (t *Desk) someone(s *gamedesk.Someone) {
	var all total
	for _, one := range t.totals(s.ID, func(Game) string { return "all" }) {
		all.add(one)
	}
	if s.Played = "no matches yet"; all.matches > 0 {
		s.Played = fmt.Sprintf("%s: %s won. %s: %s won.", manyOf(all.matches, "match", "matches"), few(all.matchesWon), many(all.deals, "deal"), few(all.dealsWon))
	}
	if len(t.Book.Ratings(s.ID, usual.has)) == 1 {
		s.Rating = "none yet"
	}
}

func manyOf(n int, one, more string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, more)
}

func few(n int) string {
	if n == 0 {
		return "none"
	}
	return fmt.Sprint(n)
}

// How many lines the two tables of a player have.
const (
	withPeople = 5
	withOthers = 4
)

// others is what the lines are called that have no room of their own.
const others = "All others"

// Player is the page of the player looked at (FR-143).
func (t *Desk) Player() gamedesk.PlayerView {
	id := t.Looked().ID
	pools := t.pools(id)
	k := pools[t.shows%len(pools)]
	v := t.PlayerView(k.has)
	v.Each = "match"
	people := t.totals(id, func(g Game) string {
		if machines(g) > 0 {
			return ""
		}
		r, _ := rules.ByID(g.Set.Rules)
		if r.Least == r.Most {
			return r.Name
		}
		return fmt.Sprintf("%s, %s players", r.Name, numbers[len(g.Seats)])
	})
	computer := t.totals(id, func(g Game) string {
		r, _ := rules.ByID(g.Set.Rules)
		return against(r.Name, g)
	})
	v.Tables = []gamedesk.Figures{t.figures("With people", people, withPeople), t.figures("Against the computer", computer, withOthers)}
	v.Title = "Rating at " + k.name() + ": none yet"
	if v.Rated > 0 {
		v.Title = fmt.Sprintf("Rating at %s: %d after %s", k.name(), v.Ratings[len(v.Ratings)-1], manyOf(v.Rated, "rated match", "rated matches"))
	}
	v.Says = "It holds on this tablet only. After few matches it is a rough guide. A match given up counts nowhere."
	other := "The deals"
	if t.deals {
		other = "The matches"
		v.Says += " Points are those a deal brought on average."
	}
	v.Buttons = append(v.Buttons, gamedesk.Button{Label: other, Act: OtherFigures})
	if len(pools) > 1 {
		v.Buttons = append(v.Buttons, gamedesk.Button{Label: "Another rating", Act: NextPool})
	}
	return v
}

// against is what a match with computers counts under, empty for one with none.
func against(name string, g Game) string {
	level := gamedesk.None
	for _, s := range g.Seats {
		switch {
		case s.Who != played.Machine:
		case level == gamedesk.None:
			level = s.Level
		case level != s.Level:
			return name + ", several levels"
		}
	}
	if level == gamedesk.None {
		return ""
	}
	return name + ", " + opponent.Level(level).Name()
}

// pools are the kinds of match a player has a rating for, the last played first; the usual one where there is none.
func (t *Desk) pools(player int) (out []kind) {
	for _, g := range t.Book.Games(func(g Game) bool { return g.Counts() && g.Has(player) }) {
		if k := kindOf(g); !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	if len(out) == 0 {
		return []kind{usual}
	}
	return out
}

// figures is one of a player's tables with room for so many lines.
func (t *Desk) figures(title string, of []total, room int) gamedesk.Figures {
	f := gamedesk.Figures{Title: title, Heads: []string{"matches", "won", "deals"}}
	if t.deals {
		f.Heads = []string{"deals", "won", "blocked", "points"}
	}
	if len(of) > room {
		rest := total{name: others}
		for _, one := range of[room-1:] {
			rest.add(one)
		}
		of = append(slices.Clone(of[:room-1]), rest)
	}
	for _, one := range of {
		row := []int{one.matches, one.matchesWon, one.deals}
		if t.deals {
			row = []int{one.deals, one.dealsWon, one.dealsBlocked, average(one.dealPoints, one.deals)}
		}
		f.Rows = append(f.Rows, gamedesk.Figure{Name: one.name, Of: row})
	}
	return f
}

// average is a sum shared out, to the nearest whole.
func average(sum, among int) int {
	if among == 0 {
		return 0
	}
	return (sum + among/2) / among
}
