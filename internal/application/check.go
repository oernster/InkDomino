package application

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"remarkablepro-common/domain/played"

	"inkdomino/internal/domain/domino"
	"inkdomino/internal/domain/opponent"
	"inkdomino/internal/domain/rules"
)

// What a match that was kept is refused for.
var (
	errSet   = errors.New("not a match this app has")
	errEnded = errors.New("it did not end as its tiles did")
)

// partners is how many teams a match in teams has.
const partners = 2

// teams is how many teams play by some rules; 0 where each plays alone.
func teams(r *rules.Rules) int {
	if r.Teams {
		return partners
	}
	return 0
}

// Check refuses a match that the rules could not have come to.
func Check(g Game) error {
	for _, s := range g.Seats {
		if s.Level < 0 || s.Level >= int(opponent.Levels) {
			return errSet
		}
	}
	if _, err := time.Parse(dayForm, g.Set.Began); err != nil {
		return errors.Join(errSet, err)
	}
	m, err := domino.Replay(g.Set.Setting, g.Seed, g.Texts())
	if err != nil {
		return err
	}
	if len(g.Seats) != g.Set.Seats || g.Teams != teams(m.Rules()) || g.Set.Back < 0 || g.Rated && (!rates(g.Seats) || g.Set.Back > 0) {
		return errSet
	}
	return fairly(g, m)
}

// fairly refuses an end that is not the one the match came to.
func fairly(g Game, m domino.Match) error {
	want := ended(m)
	switch {
	case want != nil && (g.End == nil || *g.End != *want):
		return errEnded
	case want == nil && g.End != nil && *g.End != givenUp && (g.End.Reason != played.TimeUp || g.End.Winner >= len(g.Seats)):
		return fmt.Errorf("%w: %+v", errEnded, *g.End)
	}
	return nil
}

// ended is how the rules end a match; nil while it goes on. A team is named by the first of its seats.
func ended(m domino.Match) *played.End {
	if !m.Over() {
		return nil
	}
	return &played.End{Winner: m.Winner()}
}

// givenUp is how a match ends that is given up: with no winner and for no rating (FR-033).
var givenUp = played.End{Winner: played.Nobody, Reason: played.Resigned, Void: true}

// late is what comes of it that a seat's time ran out: it loses with its team. Of two others or more the one with
// the most points wins; where they share them, nobody does (FR-127).
func late(m domino.Match, seat int) *played.End {
	scores, lost := m.Scores(), m.Rules().Side(seat, m.Setting.Seats)
	scores[lost] = played.Nobody
	most := slices.Max(scores)
	end := played.End{Winner: slices.Index(scores, most), Reason: played.TimeUp}
	if slices.Contains(scores[end.Winner+1:], most) {
		end.Winner = played.Nobody
	}
	return &end
}

// rates reports whether a match of these seats can be rated: between two people with names.
func rates(of []played.Seat) bool {
	return len(of) == 2 && of[0].Who == played.Named && of[1].Who == played.Named && of[0].Player != of[1].Player
}

// reader replays matches. What is asked for one after another is mostly one match an action further on, so it
// keeps the last.
type reader struct {
	seed  uint64
	texts []string
	match domino.Match
}

// of is a sound match as its texts have left it.
func (r *reader) of(g Game) domino.Match { return r.first(g, len(g.Moves)) }

// first is it after so many of them.
func (r *reader) first(g Game, n int) domino.Match {
	texts := g.Texts()[:n]
	if r.match.Setting != g.Set.Setting || r.seed != g.Seed || len(r.texts) > n || !slices.Equal(r.texts, texts[:len(r.texts)]) {
		r.seed, r.texts = g.Seed, nil
		r.match, _ = domino.New(g.Set.Setting, g.Seed)
	}
	for _, text := range texts[len(r.texts):] {
		a, _ := rules.Read(text)
		r.match, _ = r.match.Play(a)
	}
	r.texts = texts
	return r.match
}
