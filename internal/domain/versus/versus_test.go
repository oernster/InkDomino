package versus

import (
	"strings"
	"testing"

	"inkdomino/internal/domain/opponent"
	"inkdomino/internal/domain/rules"
)

// A few deals; tests/strength plays the whole contest.
func TestAContest(t *testing.T) {
	t.Parallel()
	r, _ := rules.ByID("draw-pagat-1")
	c := Contest{Rules: r, Seats: 2, Level: opponent.Intermediate, Lesser: opponent.Beginner, Deals: 200, Seed: 1}
	got := Play(c, 3)
	if !got.Enough() || !strings.HasPrefix(got.String(), "Draw for 2, Intermediate against Beginner: +") {
		t.Errorf("%s", got)
	}
	if again := Play(c, 1); again.Mean != got.Mean {
		t.Errorf("one worker finds %f, three %f", again.Mean, got.Mean)
	}
	strong := c
	strong.Level, strong.Lesser, strong.Deals, strong.Samples = opponent.Advanced, opponent.Beginner, 100, 3
	if got := Play(strong, 3); !got.Enough() {
		t.Errorf("%s", got)
	}
	// A level against itself is level: each deal is played from both sides.
	c.Lesser, c.Samples = c.Level, 1
	if same := Play(c, 3); same.Mean != 0 || same.Error != 0 || same.Enough() {
		t.Errorf("a level against itself: %s", same)
	}
}
