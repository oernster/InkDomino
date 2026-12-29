package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/played"

	"inkdomino/internal/domain/domino"
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/tiles"
)

// Left is what a player had left when a deal ended.
type Left struct {
	Name   ink.Words
	Points string
	Tiles  []tiles.Tile
	Pips   int
	Won    bool
}

// CountView is the count of a deal with how it came about (FR-046).
type CountView struct {
	Title, Info, Says, Sum, Scored string
	Line                           line.Line
	Of                             []Left
	Next                           gamedesk.Button
	Tools                          []gamedesk.Act
}

// Count is the page of the deal that has just ended.
func (t *Desk) Count() CountView {
	g, m := t.Sit.Game(), t.match
	ended := m.Ended()
	last := ended[len(ended)-1]
	c, r := last.Count, m.Rules()
	v := CountView{Title: "The deal is over", Info: t.About(g), Line: m.Line(), Sum: c.Sum, Tools: []gamedesk.Act{gamedesk.GoHome},
		Next: gamedesk.Button{Label: "Next deal", Act: NextDeal, Strong: true}}
	if t.counted {
		v.Next = gamedesk.Button{Label: "See the result", Act: SeeResult, Strong: true}
	}
	scores := m.Scores()
	for seat := range g.Seats {
		side := r.Side(seat, len(g.Seats))
		p := Left{Name: t.sitter(g, seat), Points: many(scores[side], "point"), Tiles: last.Hands[seat].Tiles(), Pips: c.Pips[seat], Won: c.Points[side] > 0}
		if p.Won {
			p.Points = fmt.Sprintf("%d + %d = %s", scores[side]-c.Points[side], c.Points[side], p.Points)
		}
		if r.Teams {
			p.Points = teamName(side) + ": " + strings.TrimSuffix(p.Points, " points") // there is no room for the word
		}
		v.Of = append(v.Of, p)
	}
	v.Says = t.because(r, c)
	var won []string
	for side, p := range c.Points {
		if p > 0 {
			won = append(won, fmt.Sprintf("%s scores %s", t.side(g, side), many(p, "point")))
		}
	}
	if v.Scored = "Nobody scores for this deal."; len(won) > 0 {
		v.Scored = capital(listed(won)) + "."
	}
	return v
}

// because says in words how a deal is counted.
func (t *Desk) because(r *rules.Rules, c rules.Count) string {
	who := "Nobody could play."
	if !c.Blocked() {
		who = t.start(c.Out) + " has played every tile"
	}
	nobody := c.Points == [rules.MostSeats]int{}
	switch {
	case r.Counting == rules.GoingOut && c.Blocked():
		return who + " A blocked deal of All Threes scores nothing."
	case r.Counting == rules.GoingOut:
		return who + ", which scores 1 point. Tiles left in a hand cost nothing."
	case r.Counting == rules.Losers && c.Blocked() && nobody:
		return who + " Both teams have the same number of pips left, so neither scores."
	case r.Counting == rules.Losers && c.Blocked():
		return who + " The team with fewer pips left scores what the other team has left."
	case r.Counting == rules.Losers:
		return who + ". That team scores the pips left with the other."
	case c.Blocked() && nobody:
		return who + " The fewest pips are shared, so nobody scores."
	case r.Counting == rules.Difference && c.Blocked():
		return who + " " + t.first(c) + " has the fewest pips left and scores the others' pips less their own."
	case r.Counting == rules.Difference:
		return who + " and scores the pips the others have left."
	case c.Blocked() && shares(c) == 1:
		return who + " " + t.first(c) + " has the fewest pips left and scores the others' pips, to the nearest five."
	case c.Blocked():
		return who + " Two share the fewest pips, so they share what the third has left."
	}
	return who + " and scores the others' pips, to the nearest five."
}

// scored is whether a side scored for a deal, shares how many did and first who was the first of them.
func scored(points int) bool { return points > 0 }

func shares(c rules.Count) (n int) {
	for _, p := range c.Points {
		if scored(p) {
			n++
		}
	}
	return n
}

func (t *Desk) first(c rules.Count) string { return t.start(slices.IndexFunc(c.Points[:], scored)) }

// side is who a score belongs to in the middle of a sentence.
func (t *Desk) side(g Game, side int) string {
	if g.Teams > 0 {
		return teamName(side)
	}
	return t.name(g, side)
}

// DealRow is what a deal brought each side.
type DealRow struct {
	Name string
	Of   []int
}

// ResultView is the page of a match that is over.
type ResultView struct {
	Title, Info, Score string
	Line               line.Line
	Heads              []ink.Words
	Deals              []DealRow
	Says               []string
	Buttons            []gamedesk.Button
	Tools              []gamedesk.Act
}

// dealRows is how many deals a result has room for; the first of a longer match are taken together.
const dealRows = 9

// Result is the page of the match open once it is over.
func (t *Desk) Result() ResultView {
	g, m := t.Sit.Game(), t.match
	v := ResultView{
		Title: t.wonBy(g), Info: fmt.Sprintf("%s to %d, %s", m.Rules().Name, g.Set.Target, gamedesk.Counts(g)),
		Score: score(m.Scores(), g.End.Winner), Line: m.Line(), Deals: dealt(g, m), Says: []string{t.ratedFor(g)},
		Buttons: []gamedesk.Button{{Label: "Rematch", Act: gamedesk.Rematch, Strong: true}, {Label: "Play it through", Act: gamedesk.OpenGame, At: g.ID}},
		Tools:   []gamedesk.Act{gamedesk.GoHome, gamedesk.Notes},
	}
	for side := range m.Scores() {
		head := gamedesk.Said(teamName(side))
		if g.Teams == 0 {
			head = t.sitter(g, side)
		}
		v.Heads = append(v.Heads, head)
	}
	if v.Line.Len() > 0 {
		v.Says = append(v.Says, "Framed: the last tile played.")
	}
	if g.End.Reason == played.TimeUp {
		v.Says = append(v.Says, "The time of "+t.name(g, m.Turn())+" ran out.")
	}
	return v
}

// wonBy is how a match ended, as a title.
func (t *Desk) wonBy(g Game) string {
	switch {
	case g.End.Void:
		return "Given up"
	case g.End.Winner == played.Nobody:
		return "No winner"
	}
	return capital(t.side(g, g.End.Winner)) + " wins"
}

// ratedFor says what the match did to the ratings and why it did nothing (FR-142).
func (t *Desk) ratedFor(g Game) string {
	switch {
	case g.End.Void:
		return "It was given up, so there is no winner and no rating changes."
	case g.Rated:
		return fmt.Sprintf("Local ratings now: %s %d, %s %d.", t.start(0), t.Rating(g, g.Seats[0].Player), t.start(1), t.Rating(g, g.Seats[1].Player))
	case g.Set.Back > 0:
		return "Something was taken back, so no rating changes."
	case machines(g) > 0:
		return "A match with the computer changes no rating."
	case len(g.Seats) > ratable:
		return "Only a match of two changes ratings."
	}
	return "A casual match changes no rating."
}

// dealt is what each deal brought: the points in play with those of its end.
func dealt(g Game, m domino.Match) (out []DealRow) {
	ended, sides := m.Ended(), len(m.Scores())
	for n := 1; n <= m.Deal(); n++ {
		row := DealRow{Name: fmt.Sprintf("%d, %s", n, cutShort(g)), Of: make([]int, sides)}
		if n <= len(ended) {
			if row.Name = fmt.Sprintf("%d, played out", n); ended[n-1].Count.Blocked() {
				row.Name = fmt.Sprintf("%d, blocked", n)
			}
		}
		out = append(out, row)
	}
	for _, e := range m.Entries() {
		out[e.Deal-1].Of[e.Side] += e.Points
	}
	if over := len(out) - dealRows; over > 0 {
		first := DealRow{Name: fmt.Sprintf("1 to %d", over+1), Of: make([]int, sides)}
		for _, row := range out[:over+1] {
			for side, p := range row.Of {
				first.Of[side] += p
			}
		}
		out = append([]DealRow{first}, out[over+1:]...)
	}
	return out
}

// cutShort says why a deal has no end of its own.
func cutShort(g Game) string {
	switch {
	case g.End.Void:
		return "given up"
	case g.End.Reason == played.TimeUp:
		return "out of time"
	}
	return "target reached"
}

// LeavingView is the question whether to give a match up (FR-033).
type LeavingView struct {
	Title, Info string
	Line        line.Line
	Says        []string
	Buttons     []gamedesk.Button
	Tools       []gamedesk.Act
}

// Leaving is that page.
func (t *Desk) Leaving() LeavingView {
	return LeavingView{
		Title: "Give up this match?", Info: t.About(t.Sit.Game()), Line: t.match.Line(),
		Says: []string{"The match ends here with no winner.",
			fmt.Sprintf("It stands at %s. Games keeps it as given up; no rating changes.", score(t.match.Scores(), rules.Nobody)),
			"To go on later, choose Home instead: the match waits for you."},
		Buttons: []gamedesk.Button{{Label: "Keep playing", Act: gamedesk.No, Strong: true}, {Label: "Give up the match", Act: gamedesk.Yes}},
		Tools:   []gamedesk.Act{gamedesk.GoHome},
	}
}

// Paused is the page of a match that stands, with every hand and the board covered.
func (t *Desk) Paused() gamedesk.Table {
	m := t.match
	v := t.Desk.Table(func(Game, int) string { return "" })
	for seat := range v.Plates {
		v.Plates[seat].Name = t.sitter(t.Sit.Game(), seat)
		v.Plates[seat].Under = many(m.Scores()[m.Rules().Side(seat, len(v.Plates))], "point")
		if v.Plates[seat].Tag != "" {
			v.Plates[seat].Tag = "to play"
		}
	}
	t.Desk.Paused(&v, "Every hand")
	if t.Ask != gamedesk.Nothing {
		t.Question(&v)
	}
	return v
}
