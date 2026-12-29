// Package shot is a sample of every page: what the tests lay out and what the pictures of the README show. Its
// names are nobody's.
package shot

import (
	"time"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/ink"
	byhand "remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/gameroom/shots"

	"inkdomino/internal/application"
	"inkdomino/internal/application/sample"
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/opponent"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/tiles"
)

// Sample is a page with a desk that shows it.
type Sample = shots.Shot[*application.Desk]

// The five games by their places.
const (
	block = iota
	draw
	fives
	threes
	partnership
)

type taps = []tap.Tap

// at is a match dealt from a number after so many steps, each by whoever is to play.
type at struct {
	seed  uint64
	steps int
	game  int
	taps  taps
}

func (a at) kit() *sample.Kit {
	k := sample.From(a.seed)
	k.Starts(a.game, a.taps...)
	k.Goes(a.steps)
	return k
}

// The positions the pages show, found by looking through matches for one like that of the drawing.
var (
	middle    = at{seed: 56, steps: 64, game: draw}
	drawing   = at{seed: 1, steps: 13, game: draw}
	stuck     = at{seed: 1, steps: 60, game: block, taps: named(2)}
	fifteen   = at{seed: 2, steps: 85, game: fives}
	four      = at{seed: 1, steps: 14, game: fives, taps: named(2, 3)}
	late      = at{seed: 2, steps: 79, game: partnership}
	large     = at{seed: 21, steps: 106, game: draw}
	timed     = at{seed: 18, steps: 40, game: draw, taps: taps{tap.On(application.SetClock, 1), tap.On(application.SetRated, 1)}}
	timedFour = at{seed: 2, steps: 20, game: partnership, taps: taps{tap.On(application.SetClock, 2)}}
	thinking  = at{seed: 3, steps: 60, game: draw, taps: against(1, opponent.Advanced)}
	counted   = at{seed: 15, steps: 61, game: block, taps: named(2)}
	countFour = at{seed: 2, steps: 53, game: partnership}
	won       = at{seed: 28, steps: 175, game: draw}
	wonFour   = at{seed: 4, steps: toTheEnd, game: fives, taps: append(named(1, 2), against(3, opponent.Beginner)...)}
)

func named(seats ...int) (out taps) {
	for _, s := range seats {
		out = append(out, tap.On(gamedesk.SeatNamed, s))
	}
	return out
}

func against(seat int, l opponent.Level) taps {
	return taps{tap.On(gamedesk.SeatMachine, seat), tap.On(gamedesk.SeatLevel, seat*int(opponent.Levels)+int(l))}
}

// written is a name by hand.
var written = byhand.ByHand("player three")

// chooses taps a tile of the hand on show for which want holds of how many places it has.
func chooses(k *sample.Kit, want func(places int) bool) tiles.Tile {
	k.Lifts()
	for _, t := range k.Table().Hand.Tiles {
		k.Do(application.TapTile, application.Index(t))
		v := k.Table()
		n := len(v.Places)
		if !v.Placed && want(n) {
			return t
		}
		if v.Placed {
			k.Do(application.TakeUp, 0)
		}
	}
	return tiles.Tile{}
}

func several(n int) bool { return n > 1 }

const (
	toTheEnd = 2000 // steps are more than any match has
	day      = 24 * time.Hour
)

// Kept is a kit with matches of every kind behind it, the last an unfinished one.
func Kept() *sample.Kit {
	k := sample.New()
	short := func(game int, of ...tap.Tap) {
		k.Chance = nil
		k.Starts(game, append(taps{tap.On(gamedesk.SeatNamed, 1), tap.On(application.SetTarget, 0), tap.On(application.SetRated, 0)}, of...)...)
		k.Goes(toTheEnd)
		k.Clock.Pass(day)
	}
	for range 5 {
		short(draw, tap.On(application.SetRated, 1))
	}
	short(draw, tap.On(gamedesk.SeatGuest, 1))
	short(threes)
	short(fives, against(1, opponent.Advanced)...)
	short(draw, against(1, opponent.Beginner)...)
	k.Starts(threes, tap.On(gamedesk.SeatNamed, 1))
	k.Goes(20)
	k.Does(tap.On(gamedesk.Resign, 0), tap.On(gamedesk.Yes, 0))
	k.Clock.Pass(day)
	short(block, named(2)...)
	short(partnership)
	short(draw, tap.On(application.SetRated, 1))
	k.Chance = func() uint64 { return middle.seed }
	k.Starts(draw, tap.On(gamedesk.SeatNamed, 1), tap.On(application.SetTarget, 1), tap.On(application.SetRated, 0))
	k.Goes(middle.steps)
	return k
}

func does(k *sample.Kit, of ...tap.Tap) *application.Desk {
	for _, t := range of {
		k.Do(t.Do, t.At)
	}
	return k.Desk
}

// All are the pages in the order they were drawn in, with some that are fuller than any of the drawings.
func All() []Sample {
	set := func(game int, of ...tap.Tap) *application.Desk {
		return does(sample.New(), append(taps{tap.On(gamedesk.GoNew, 0), tap.On(application.ChooseGame, game)}, of...)...)
	}
	everyone := func() (out taps) {
		for seat := range rules.MostSeats {
			out = append(out, against(seat, opponent.Level(seat%int(opponent.Levels)))...)
		}
		return append(out, tap.On(application.SetClock, 2), tap.On(application.SetCurtain, 0))
	}
	open := func(a at, of ...tap.Tap) *application.Desk {
		k := a.kit()
		k.Lifts()
		return does(k, of...)
	}
	chosen := func(a at, want func(int) bool, of ...tap.Tap) *application.Desk {
		k := a.kit()
		chooses(k, want)
		return does(k, of...)
	}
	asks := func() *application.Desk {
		k := middle.kit()
		chooses(k, several)
		return does(k, tap.On(application.TapPlace, int(line.Right)), tap.On(application.PlayIt, 0), tap.On(gamedesk.TakeBack, 0))
	}
	tries := func() *application.Desk {
		k := middle.kit()
		k.Lifts()
		k.Do(gamedesk.TryMove, 0)
		chooses(k, several)
		return does(k, tap.On(application.TapPlace, int(line.Right)))
	}
	clocks := func() *sample.Kit {
		k := timed.kit()
		k.Do(gamedesk.SetLook, int(application.Plain))
		k.Clock.Pass(3 * time.Second)
		k.Lifts()
		return k
	}
	computer := func() *application.Desk {
		k := thinking.kit()
		return does(k, tap.On(gamedesk.SetLook, int(application.Walnut)), tap.On(application.SetCloth, int(application.White)))
	}
	replay := func(a at) *application.Desk {
		k := a.kit()
		k.Goes(toTheEnd)
		does(k, tap.On(gamedesk.GoHome, 0), tap.On(gamedesk.OpenGame, k.Last().ID), tap.On(application.GoDeal, -1), tap.On(application.LayOpen, 0))
		return does(k, tap.On(gamedesk.Step, k.Replay().Step+7))
	}
	name := func() *sample.Kit {
		k := sample.New()
		k.Does(tap.On(gamedesk.GoPlayers, 0), tap.On(gamedesk.AddPlayer, 0))
		return k
	}
	pen, typed := name(), name()
	pen.Named(written)
	typed.Do(gamedesk.TypeName, 0)
	typed.Named(ink.Words{Typed: "Player 5"})
	menu := func() *application.Desk { // the hand is covered while it is open
		d := open(middle)
		d.Stands(true)
		return d
	}
	kept := Kept()
	from := func(of ...tap.Tap) *application.Desk {
		k := *kept // the stores are shared and only read
		k.Restart()
		return does(&k, of...)
	}
	contrast := tap.On(gamedesk.SetLook, int(application.HighContrast))
	out := []Sample{
		{Name: "front", Desk: from(tap.On(gamedesk.GoHome, 0))},
		{Name: "new-game", Desk: does(sample.New(), tap.On(gamedesk.GoNew, 0))},
		{Name: "seats", Desk: set(draw)},
		{Name: "teams", Desk: set(partnership)},
		{Name: "team-computer", Desk: set(partnership, against(2, opponent.Intermediate)...)},
		{Name: "computers", Desk: set(draw, everyone()...)},
		{Name: "seats-clock", Desk: set(draw, tap.On(application.SetClock, 1), tap.On(application.SetRated, 1), tap.On(gamedesk.SeatGuest, 1))},
		{Name: "curtain", Desk: middle.kit().Desk},
		{Name: "game", Desk: open(middle)},
		{Name: "chosen", Desk: chosen(middle, several)},
		{Name: "play", Desk: chosen(middle, several, tap.On(application.TapPlace, int(line.Right)))},
		{Name: "no-fit", Desk: chosen(middle, func(n int) bool { return n == 0 })},
		{Name: "draw", Desk: open(drawing, tap.On(application.DrawOne, 0))},
		{Name: "pass", Desk: open(stuck)},
		{Name: "all-fives", Desk: open(fifteen)},
		{Name: "four-places", Desk: chosen(four, func(n int) bool { return n > 2 })},
		{Name: "partnership", Desk: open(late)},
		{Name: "large-hand", Desk: open(large)},
		{Name: "clocks", Desk: clocks().Desk},
		{Name: "clocks-four", Desk: open(timedFour)},
		{Name: "computer", Desk: computer()},
		{Name: "count", Desk: counted.kit().Desk},
		{Name: "count-four", Desk: countFour.kit().Desk},
		{Name: "won", Desk: does(won.kit(), tap.On(application.SeeResult, 0))},
		{Name: "won-four", Desk: does(wonFour.kit(), tap.On(application.SeeResult, 0))},
		{Name: "take-back", Desk: asks()},
		{Name: "trying", Desk: tries()},
		{Name: "give-up", Desk: open(middle, tap.On(gamedesk.Resign, 0))},
		{Name: "paused", Desk: does(clocks(), tap.On(gamedesk.Pause, 0))},
		{Name: "paused-four", Desk: open(late, tap.On(gamedesk.Pause, 0))},
		{Name: "games", Desk: from(tap.On(gamedesk.GoGames, 0))},
		{Name: "through", Desk: replay(won)},
		{Name: "through-four", Desk: replay(countFour)},
		{Name: "players", Desk: from(tap.On(gamedesk.GoPlayers, 0))},
		{Name: "player", Desk: from(tap.On(gamedesk.GoPlayers, 0), tap.On(gamedesk.OpenPlayer, 1))},
		{Name: "player-deals", Desk: from(tap.On(gamedesk.GoPlayers, 0), tap.On(gamedesk.OpenPlayer, 1), tap.On(application.OtherFigures, 0))},
		{Name: "looks", Desk: does(sample.New(), tap.On(gamedesk.GoLooks, 0))},
		{Name: "looks-contrast", Desk: does(sample.New(), tap.On(gamedesk.GoLooks, 0), contrast, tap.On(application.SetFigures, 1))},
		{Name: "contrast", Desk: chosen(middle, several, contrast)},
		{Name: "numbers", Desk: open(middle, tap.On(application.SetFigures, 1), tap.On(application.SetCloth, int(application.Wood)))},
	}
	for i := range application.Lessons {
		out = append(out, Sample{Name: "how-" + ways[i], Desk: does(sample.New(), tap.On(gamedesk.GoHow, 0), tap.On(gamedesk.Turn, i))})
	}
	return append(out,
		Sample{Name: "rules", Desk: set(fives, tap.On(application.GoRules, 0))},
		Sample{Name: "menu", Desk: menu(), Menu: true},
		Sample{Name: "name", Desk: pen.Desk},
		Sample{Name: "name-typed", Desk: typed.Desk},
		Sample{Name: "front-first", Desk: sample.New().Desk})
}

// ways are the pages of how to play by a word each.
var ways = [...]string{"tiles", "turn", "blank", "double", "end", "passing", "boneyard", "spinner", "block", "draw", "fives", "threes", "partnership", "tablet", "fair", "whose"}
