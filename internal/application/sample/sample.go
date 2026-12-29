// Package sample is the app on stores in memory with a clock moved by hand, for its pictures and its tests.
package sample

import (
	"sync/atomic"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/gamedesk/sample"

	"inkdomino/internal/application"
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/tiles"
)

// Kit is a desk with all it stands on. Chance is what the tablet's own gives, where a test wants to choose it.
type Kit struct {
	*application.Desk
	*sample.Kit[application.Set, application.State]
	Chance func() uint64
}

// New is a kit of an app started for the first time.
func New() *Kit {
	k := &Kit{Kit: sample.New[application.Set, application.State]()}
	k.Restart()
	return k
}

// From is one whose matches are dealt from a number.
func From(seed uint64) *Kit {
	k := New()
	k.Chance = func() uint64 { return seed }
	return k
}

// Restart is the app killed and started again.
func (k *Kit) Restart() {
	d := k.Deps()
	first := d.Seed
	d.Seed = func() uint64 {
		if k.Chance != nil {
			return k.Chance()
		}
		return first()
	}
	k.Desk = application.Open(d, k.State)
	k.On = k.Desk
}

// Starts begins a match of one of the five games after some more taps.
func (k *Kit) Starts(game int, taps ...sample.Tap) {
	k.Does(sample.On(gamedesk.GoNew, 0), sample.On(application.ChooseGame, game))
	k.Does(taps...)
	k.Does(sample.On(gamedesk.Start, 0))
}

// Lifts lifts the curtain where there is one.
func (k *Kit) Lifts() {
	if k.Table().Hand.Title != "" {
		k.Do(application.ShowTiles, 0)
	}
}

// Taps chooses a tile and one of its places without playing it.
func (k *Kit) Taps(t tiles.Tile, e line.End) {
	k.Lifts()
	k.Do(application.TapTile, application.Index(t))
	if v := k.Table(); !v.Placed {
		k.Do(application.TapPlace, int(e))
	}
}

// Acts does actions given as texts with a person's taps.
func (k *Kit) Acts(texts ...string) {
	for _, text := range texts {
		a, _ := rules.Read(text)
		if a.Kind == rules.Next {
			k.Do(application.NextDeal, 0)
			continue
		}
		k.Lifts()
		switch a.Kind {
		case rules.Draw:
			k.Do(application.DrawOne, 0)
		case rules.Pass:
			k.Do(application.PassNow, 0)
		default:
			k.Taps(a.Tile, a.End)
			k.Do(application.PlayIt, 0)
		}
	}
}

// Steps has whoever is to play do something allowed, a person by tapping what their page offers and a computer by
// thinking: the first tile that fits, else a draw, else a pass. It answers whether the match went on.
func (k *Kit) Steps() bool {
	before := len(k.Last().Moves)
	switch k.Kind() {
	case application.Counting:
		k.Do(k.Count().Next.Act, 0)
		return len(k.Last().Moves) > before
	case application.Playing:
	default:
		return false
	}
	if _, thinks := k.Job(); thinks {
		_ = k.Thinks()
		return true
	}
	k.Lifts()
	for _, t := range k.Table().Hand.Tiles {
		k.Do(application.TapTile, application.Index(t))
		v := k.Table()
		if !v.Placed && len(v.Places) > 0 {
			k.Do(application.TapPlace, int(v.Places[0].End))
			v = k.Table()
		}
		if v.Placed {
			k.Do(application.PlayIt, 0)
			return true
		}
	}
	for _, b := range k.Table().Buttons {
		k.Do(b.Act, b.At)
		break
	}
	return len(k.Last().Moves) > before
}

// Goes has so many of these steps done.
func (k *Kit) Goes(steps int) {
	for range steps {
		if !k.Steps() {
			return
		}
	}
}

// Thinks has the computer do what it has to do, with no time spent waiting.
func (k *Kit) Thinks() error {
	j, _ := k.Job()
	after := func(d time.Duration) <-chan time.Time {
		c := make(chan time.Time, 1)
		if d < time.Second { // the short waits alone pass at once, not the one for an answer that never comes
			k.Clock.Pass(d)
			c <- k.Clock.Now()
		}
		return c
	}
	a, err := application.NewThinker(k.Clock.Now, after).Think(j, new(atomic.Bool).Load)
	k.Took(j, a, err)
	return err
}
