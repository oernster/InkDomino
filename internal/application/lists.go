package application

import (
	"fmt"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/played"

	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/seen"
)

// narrowings are the ways to narrow the list of matches (FR-144).
func narrowings() []gamedesk.Narrowing[Set] {
	games := gamedesk.Narrowing[Set]{Under: "Game", Choices: []gamedesk.Wanted[Set]{{Button: "All five"}}}
	for _, r := range rules.All() {
		games.Choices = append(games.Choices, gamedesk.Wanted[Set]{Button: r.Name, After: " of " + r.Name, Wants: func(g Game, _ int) bool { return g.Set.Rules == r.ID }})
	}
	return []gamedesk.Narrowing[Set]{games, {Under: "Player", Player: true}, {Under: "Shown", Choices: []gamedesk.Wanted[Set]{
		{Button: "All games"},
		{Button: "Unfinished", Before: "unfinished ", Wants: func(g Game, _ int) bool { return !g.Over() }},
		{Button: "Finished", Before: "finished ", Wants: func(g Game, _ int) bool { return g.Over() }},
	}}}
}

// row puts right how a match is listed: with its score and the day it began.
func (t *Desk) row(r *gamedesk.Row[Set]) {
	g := r.Game
	m := t.read.of(g)
	r.How, r.Who = t.how(g, m.Scores()), nil
	named, last := len(g.Seats), " and "
	if named == rules.MostSeats { // a line has no room for four names
		named, last = named/2, ", "
		defer func() { r.Who = append(r.Who, gamedesk.Said(" and two others")) }()
	}
	for seat := range named {
		switch {
		case seat == 0:
		case seat == named-1:
			r.Who = append(r.Who, gamedesk.Said(last))
		default:
			r.Who = append(r.Who, gamedesk.Said(", "))
		}
		r.Who = append(r.Who, t.listing(g, seat))
	}
	r.What = fmt.Sprintf("%s to %d", m.Rules().Name, g.Set.Target)
	if !g.Over() {
		r.What += fmt.Sprintf(", deal %d", m.Deal())
	}
	if g.Rated {
		r.What += ", rated"
	}
	if g.Set.Back > 0 {
		r.What += ", " + many(g.Set.Back, "take-back")
	}
	r.What += ", " + day(g.Set.Began, t.Now())
}

// how is how it ended, else how it stands.
func (t *Desk) how(g Game, scores []int) []ink.Words {
	switch {
	case !g.Over():
		return []ink.Words{gamedesk.Said("Going on: " + score(scores, rules.Nobody))}
	case g.End.Void:
		return []ink.Words{gamedesk.Said("Given up at " + score(scores, rules.Nobody))}
	case g.End.Winner == played.Nobody:
		return []ink.Words{gamedesk.Said("Out of time at " + score(scores, rules.Nobody))}
	}
	won := " won, "
	if g.End.Reason == played.TimeUp {
		won = " won on time, "
	}
	who := gamedesk.Said(teamName(g.End.Winner))
	if g.Teams == 0 {
		if who = t.sitter(g, g.End.Winner); g.Seats[g.End.Winner].Who == played.Machine {
			who = gamedesk.Said(capital(t.name(g, g.End.Winner)))
		}
	}
	return []ink.Words{who, gamedesk.Said(won + score(scores, g.End.Winner))}
}

// listing is who has a seat as the list says it: a computer alone with its level.
func (t *Desk) listing(g Game, seat int) ink.Words {
	switch s := g.Seats[seat]; {
	case s.Who == played.Machine && machines(g) == 1 && seat > 0:
		return gamedesk.Said("the computer, " + t.Level(g, seat))
	case s.Who == played.Machine && machines(g) == 1:
		return gamedesk.Said("The computer, " + t.Level(g, seat))
	case s.Who == played.Guest && seat > 0:
		return gamedesk.Said("a guest")
	}
	return t.sitter(g, seat)
}

// day is when a match began in the words of a list.
func day(began string, now time.Time) string {
	on, _ := time.Parse(dayForm, began) // Check has parsed it
	switch {
	case began == now.Format(dayForm):
		return "today"
	case on.Year() == now.Year():
		return on.Format("2 January")
	}
	return on.Format("2 January 2006")
}

// Shown is the line a match of the list has come to.
func (t *Desk) Shown(g Game) line.Line {
	m := t.read.of(g)
	return m.Line()
}

// Front is the front page.
func (t *Desk) Front() gamedesk.FrontView[Set] {
	return t.Desk.Front(func(g Game) []string {
		m := t.read.of(g)
		next := "The next deal is to be dealt."
		if turn := m.Turn(); turn != rules.Nobody {
			next = capital(t.name(g, turn)) + " to play"
		}
		out := []string{t.About(g), "It stands at " + score(m.Scores(), rules.Nobody) + ".", next}
		if g.People() > 1 || g.Set.Curtain {
			out = append(out, "The tiles stay covered until you ask.")
		}
		return out
	})
}

// ReplayView is a match that is over, played through action by action (FR-145).
type ReplayView struct {
	Title, Info, Said, Note string
	Line                    line.Line
	Hands                   []Left // no tiles while they are covered
	Backs                   []int
	Steps, Step             int
	Buttons                 []gamedesk.Button
	Tools                   []gamedesk.Act
}

// Replay is it after as many actions as the desk shows.
func (t *Desk) Replay() ReplayView {
	g := t.Sit.Game()
	m := t.read.first(g, t.S.Step)
	v := ReplayView{Title: "Playing it through", Info: t.About(g), Line: m.Line(), Steps: len(g.Moves), Step: t.S.Step, Tools: []gamedesk.Act{gamedesk.GoHome, gamedesk.Notes}}
	from, to := t.span(m.Deal())
	v.Info = fmt.Sprintf("%s, deal %d, action %d of %d", m.Rules().Name, m.Deal(), v.Step-from, to-from)
	for seat, h := range m.Hands() {
		one := Left{Name: t.sitter(g, seat)}
		if t.laid {
			one.Tiles = h.Tiles()
		}
		v.Hands, v.Backs = append(v.Hands, one), append(v.Backs, h.Len())
	}
	v.Said = t.did(m)
	if left := m.Observe(0).Boneyard; left > 0 {
		v.Note = many(left, "tile") + " in the boneyard. "
	}
	if v.Line.Len() > 0 {
		v.Note += "Framed: the last tile played."
	}
	lay := "Lay the hands open"
	if t.laid {
		lay = "Cover the hands"
	}
	v.Buttons = []gamedesk.Button{{Label: lay, Act: LayOpen}}
	if m.Deal() > 1 {
		v.Buttons = append(v.Buttons, gamedesk.Button{Label: "The deal before", Act: GoDeal, At: -1})
	}
	if t.match.Deal() > m.Deal() {
		v.Buttons = append(v.Buttons, gamedesk.Button{Label: "The next deal", Act: GoDeal, At: 1})
	}
	return v
}

// goesToDeal shows the start of the deal before or after the one showing.
func (t *Desk) goesToDeal(by int) {
	if t.S.Page != gamedesk.Replay {
		return
	}
	m := t.read.first(t.Sit.Game(), t.S.Step)
	if want := m.Deal() + by; want > 0 && want <= t.match.Deal() {
		t.S.Step, _ = t.span(want)
	}
}

// span is how many actions there were when a deal began and when it was over.
func (t *Desk) span(deal int) (from, to int) {
	to = t.match.Actions()
	for _, e := range t.events() {
		switch {
		case e.Kind != seen.Dealt:
		case e.Deal == deal && deal > 1:
			from = e.Action + 1 // the action that dealt it
		case e.Deal == deal+1:
			to = e.Action
		}
	}
	return from, to
}
