package fit

import (
	"fmt"
	"testing"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit/deskkit"

	"inkdomino/internal/application"
	"inkdomino/internal/application/sample"
	"inkdomino/internal/domain/opponent"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/ui/paint"
)

// FR-070, FR-072, FR-077 and NFR-TOUCH-001: along matches of every game with as many players as it takes, the board of each
// page has its places inside it, each large enough for a finger and clear of all else that answers.
func TestEveryPlaceOfAMatchFits(t *testing.T) {
	t.Parallel()
	const steps = 40
	for game := range 5 {
		t.Run(fmt.Sprint(game), func(t *testing.T) {
			t.Parallel()
			by := painters(t)
			k := sample.From(uint64(game) + 3)
			k.Starts(game)
			for n := range steps {
				if k.Kind() == application.Playing {
					k.Lifts()
					for _, tile := range k.Table().Hand.Tiles {
						k.Do(application.TapTile, application.Index(tile))
						if v := k.Table(); !v.Placed && len(v.Places) > 0 {
							for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
								deskkit.Fits(t, fmt.Sprintf("game %d after %d steps with %v, %s", game, n, tile, l), by.For(l).Page(k.Desk))
							}
							break
						}
					}
				}
				if !k.Steps() {
					break
				}
			}
		})
	}
}

// FR-143: the figures and the results of every kind of match fit their pages: each game with every number of seats and
// against each level.
func TestEveryKindOfFigureFits(t *testing.T) {
	t.Parallel()
	const toTheEnd = 2000
	by := painters(t)
	k := sample.New()
	for game, r := range rules.All() {
		for seats := r.Least; seats <= r.Most; seats++ {
			for l := opponent.Level(-1); l < opponent.Levels; l++ {
				of := []tap.Tap{tap.On(application.SetTarget, 0)}
				for seat := 1; seat < seats; seat++ {
					if of = append(of, tap.On(gamedesk.SeatNamed, seat)); l >= 0 {
						of = append(of, tap.On(gamedesk.SeatMachine, seat), tap.On(gamedesk.SeatLevel, seat*int(opponent.Levels)+int(l)))
					}
				}
				k.Starts(game, of...)
				k.Goes(toTheEnd)
				fits(t, by, k, "result")
				k.Do(gamedesk.GoHome, 0)
			}
			k.Does(tap.On(gamedesk.GoNew, 0), tap.On(application.ChooseGame, game))
		}
	}
	for player := 1; player <= rules.MostSeats; player++ {
		k.Does(tap.On(gamedesk.GoPlayers, 0), tap.On(gamedesk.OpenPlayer, player))
		fits(t, by, k, "matches of a player")
		k.Do(application.OtherFigures, 0)
		fits(t, by, k, "deals of a player")
	}
}

// FR-125: with a clock beside every player the names, the points and the tiles have their room through whole matches.
func TestEveryClockFits(t *testing.T) {
	t.Parallel()
	const apart, atMost = 7, 60 // looked at after so many steps, so many times
	for game, r := range rules.All() {
		for seats := r.Least; seats <= r.Most; seats++ {
			t.Run(fmt.Sprintf("%s with %d", r.ID, seats), func(t *testing.T) {
				t.Parallel()
				by, k := painters(t), sample.New()
				of := []tap.Tap{tap.On(application.SetClock, 2)}
				for seat := 1; seat < seats; seat++ {
					of = append(of, tap.On(gamedesk.SeatNamed, seat))
				}
				k.Starts(game, of...)
				for n := 0; n < atMost && k.Kind() != application.Ending; n++ {
					k.Goes(apart)
					fits(t, by, k, fmt.Sprintf("clocks after %d steps", n*apart))
				}
			})
		}
	}
}

func fits(t *testing.T, by paint.Painters, k *sample.Kit, what string) {
	t.Helper()
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		deskkit.Fits(t, fmt.Sprintf("%s after %d matches, %s", what, len(k.Games.Kept), l), by.For(l).Page(k.Desk))
	}
}
