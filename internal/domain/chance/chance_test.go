package chance

import (
	"slices"
	"testing"
)

// The first numbers splitmix64 gives for a seed of 1234567, as its published test has them.
func TestThePublishedNumbers(t *testing.T) {
	t.Parallel()
	s := From(1234567)
	for i, want := range []uint64{6457827717110365317, 3203168211198807973, 9817491932198370423} {
		if got := s.next(); got != want {
			t.Errorf("number %d is %d, not %d", i, got, want)
		}
	}
}

func TestEvenChoices(t *testing.T) {
	t.Parallel()
	const each, faces = 10_000, 7
	s := From(1)
	var came [faces]int
	low, high := 1.0, 0.0
	for range each * faces {
		came[s.Below(faces)]++
		x := s.Share()
		low, high = min(low, x), max(high, x)
	}
	for face, n := range came {
		if n < each*95/100 || n > each*105/100 {
			t.Errorf("%d came %d times, not about %d", face, n, each)
		}
	}
	if low < 0 || low > 0.01 || high >= 1 || high < 0.99 {
		t.Errorf("shares run from %f to %f", low, high)
	}
}

// Of the numbers 0 to 7 a choice of three has to drop two; else some would come more often.
func TestADrawIsThrownAway(t *testing.T) {
	t.Parallel()
	given := []uint64{0, 1 << 63}
	next := func() uint64 {
		x := given[0]
		given = given[1:]
		return x
	}
	if got := even(3, next); got != 1 || len(given) != 0 {
		t.Errorf("the choice is %d with %d numbers left", got, len(given))
	}
}

func TestSeedsApart(t *testing.T) {
	t.Parallel()
	seeds := []uint64{Apart(1, "deal", 1), Apart(1, "deal", 2), Apart(1, "lot", 1), Apart(2, "deal", 1), Apart(1, "deal")}
	slices.Sort(seeds)
	if len(slices.Compact(seeds)) != 5 {
		t.Error("two purposes have one seed")
	}
	if again := Apart(1, "deal", 1); !slices.Contains(seeds, again) {
		t.Error("a seed does not come again")
	}
}
