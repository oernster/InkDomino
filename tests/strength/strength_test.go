// Package strength plays the computer's levels against each other (FR-117). The suite plays a few deals; the
// whole contest is
//
//	go test ./tests/strength -v -timeout 0 -args -deals 2000 -samples 500 -every
package strength

import (
	"flag"
	"fmt"
	"runtime"
	"testing"

	"inkdomino/internal/domain/opponent"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/versus"
)

var (
	deals   = flag.Int("deals", 1000, "deals for each contest")
	samples = flag.Int("samples", 100, "made-up deals Advanced plays on for each choice")
	seed    = flag.Uint64("seed", 1, "the first deal's seed")
	every   = flag.Bool("every", false, "with every number of seats, not the fewest alone")
)

// FR-117 asks it of Block, Draw and All Fives for two; it is held of every game with the fewest seats it takes. With more
// it is told, not held.
func TestTheLevels(t *testing.T) {
	for _, r := range rules.All() {
		most := r.Least
		if *every {
			most = r.Most
		}
		for seats := r.Least; seats <= most; seats++ {
			of := versus.Contest{Rules: &r, Seats: seats, Deals: *deals, Samples: *samples, Seed: *seed}
			for of.Level = opponent.Intermediate; of.Level < opponent.Levels; of.Level++ {
				of.Lesser = of.Level - 1
				t.Run(fmt.Sprintf("%s-%d-%s", r.ID, seats, of.Level.Name()), func(t *testing.T) {
					got := versus.Play(of, runtime.GOMAXPROCS(0))
					t.Log(got)
					if !got.Enough() && seats == r.Least {
						t.Errorf("not enough: %s", got)
					}
				})
			}
		}
	}
}
