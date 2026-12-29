// Package speed times the pages and the computer's actions; it holds no checks.
package speed

import (
	"fmt"
	"image"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/infrastructure/qtfb"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkdomino/internal/application"
	"inkdomino/internal/application/sample"
	"inkdomino/internal/domain/opponent"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/ui/look"
	"inkdomino/internal/ui/paint"
	"inkdomino/internal/ui/shot"
)

var (
	size  = image.Pt(screens.ShortSide, screens.LongSide)
	panel = make([]byte, qtfb.Bytes(size))
	turns = map[surface.Layout]qtfb.Turn{surface.Portrait: qtfb.TurnNone, surface.Landscape: qtfb.TurnLeft}
)

func painters(b *testing.B) paint.Painters {
	b.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	art, err := look.New(fonts)
	if err != nil {
		b.Fatal(err)
	}
	return paint.New(fonts, art, screens.About{})
}

// NFR-SPEED-001: from a tap to the frame handed to AppLoad. "first" has nothing kept from a page before.
func BenchmarkPages(b *testing.B) {
	kept := painters(b)
	for _, s := range shot.All() {
		for l, turn := range turns {
			for name, fresh := range map[string]bool{"first": true, "again": false} {
				b.Run(fmt.Sprintf("%s/%s/%s", name, s.Name, l), func(b *testing.B) {
					for b.Loop() {
						by := kept
						if fresh {
							b.StopTimer()
							by = painters(b)
							b.StartTimer()
						}
						if err := qtfb.Pack(panel, s.Draw(by.For(l)).Frame, size, turn); err != nil {
							b.Fatal(err)
						}
					}
				})
			}
		}
	}
}

// NFR-THINK-001 and FR-121: a whole action of each level in a position with several, without the second it is held back,
// then how long one goes on once it is halted.
func BenchmarkActions(b *testing.B) {
	for game, r := range rules.All() {
		for l := range opponent.Levels {
			job := asked(b, game, l)
			chosen := func(stop opponent.Stop) opponent.Answer { return opponent.Choose(*job.Sees, l, job.Seed, stop) }
			b.Run(r.Name+"/"+l.Name(), func(b *testing.B) {
				samples := 0
				for b.Loop() {
					began := time.Now()
					samples += chosen(func(n int) bool { return n >= opponent.Enough || time.Since(began) >= job.Within }).Samples
				}
				b.ReportMetric(float64(samples)/float64(b.N), "deals/op")
			})
			b.Run(r.Name+"/"+l.Name()+"-halted", func(b *testing.B) {
				for b.Loop() {
					chosen(func(int) bool { return true })
				}
			})
		}
	}
}

// asked is what the computer is asked in a match of its own as soon as it has several choices.
func asked(b *testing.B, game int, l opponent.Level) application.Job {
	b.Helper()
	const tries = 200
	for seed := range uint64(tries) {
		k := sample.From(seed + 1)
		k.Starts(game, tap.On(gamedesk.SeatMachine, 1), tap.On(gamedesk.SeatLevel, int(opponent.Levels)+int(l)))
		for k.Kind() == application.Playing {
			if job, thinks := k.Job(); thinks && len(job.Sees.Can) > 2 && job.Sees.Line.Len() > 2 {
				return job
			}
			if !k.Steps() {
				break
			}
		}
	}
	b.Fatal("the computer never has a choice")
	return application.Job{}
}
