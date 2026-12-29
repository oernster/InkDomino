// Package versus plays the levels of the computer against each other, to hold that each is stronger than the
// one below it (FR-117).
package versus

import (
	"fmt"
	"math"

	"inkdomino/internal/domain/domino"
	"inkdomino/internal/domain/opponent"
	"inkdomino/internal/domain/rules"
)

// sides is how many levels meet.
const sides = 2

// Contest is one level against another at one game. Every other seat is the first's.
type Contest struct {
	Rules         *rules.Rules
	Seats         int
	Level, Lesser opponent.Level
	// Deals is how many are played, an even number: each is played twice with the levels changing seats.
	Deals int
	// Samples is how many made-up deals Advanced plays on for each choice.
	Samples int
	Seed    uint64
}

// Result is what the first level scored a deal more than the second.
type Result struct {
	Contest
	// Mean is by the deal; Error is its standard error, the two games with one deal counted as one trial.
	Mean, Error float64
}

// Enough reports whether that is more than two standard errors above nothing.
func (r Result) Enough() bool { return r.Mean > 2*r.Error }

func (r Result) String() string {
	return fmt.Sprintf("%s for %d, %s against %s: %+.2f points a deal, standard error %.2f, over %d deals",
		r.Rules.Name, r.Seats, r.Level.Name(), r.Lesser.Name(), r.Mean, r.Error, r.Deals)
}

// Play is the whole contest, shared among so many workers.
func Play(c Contest, workers int) Result {
	trials := c.Deals / sides
	todo, done := make(chan int), make(chan float64)
	for range workers {
		go func() {
			for n := range todo {
				done <- (c.once(n, 0) + c.once(n, 1)) / sides
			}
		}()
	}
	go func() {
		for n := range trials {
			todo <- n
		}
		close(todo)
	}()
	var sum, squares float64
	for range trials {
		x := <-done
		sum, squares = sum+x, squares+x*x
	}
	n := float64(trials)
	mean := sum / n
	return Result{Contest: c, Mean: mean, Error: math.Sqrt((squares/n - mean*mean) / (n - 1))}
}

// once is the n-th deal with the first level in every other seat from first on: its points less the other's.
func (c Contest) once(n, first int) float64 {
	setting := domino.Chosen(c.Rules, c.Seats)
	m, _ := domino.New(setting, c.Seed+uint64(n))
	stop := func(samples int) bool { return samples >= c.Samples }
	for turn := m.Turn(); turn != rules.Nobody; turn = m.Turn() {
		level := c.Level
		if turn%sides != first {
			level = c.Lesser
		}
		m, _ = m.Play(opponent.Choose(m.Observe(turn), level, m.Seed(), stop).Action)
	}
	points := 0
	for side, p := range m.Scores() {
		if side%sides == first {
			points += p
		} else {
			points -= p
		}
	}
	return float64(points)
}
