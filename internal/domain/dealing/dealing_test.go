package dealing

import (
	"fmt"
	"slices"
	"testing"

	"inkdomino/internal/domain/tiles"
)

// FR-026: every run of choices once gives every order once.
func TestEveryOrderOnce(t *testing.T) {
	t.Parallel()
	set := tiles.Set(tiles.Six)[:4]
	came := map[string]bool{}
	for run := range 4 * 3 * 2 {
		var asked []int
		left := run
		order := Shuffle(set, func(n int) int {
			asked = append(asked, n)
			pick := left % n
			left /= n
			return pick
		})
		came[fmt.Sprint(order)] = true
		if !slices.Equal(asked, []int{4, 3, 2}) {
			t.Fatalf("choices were asked among %v", asked)
		}
	}
	if len(came) != 24 {
		t.Errorf("%d orders of 24", len(came))
	}
	if !slices.Equal(set, tiles.Set(tiles.Six)[:4]) {
		t.Error("the set itself was changed")
	}
}

// FR-030: the dealer is given the set and the source of chance and nothing else.
func TestWhatTheDealerIsGiven(t *testing.T) {
	t.Parallel()
	var dealer func(set []tiles.Tile, below func(int) int) []tiles.Tile = Shuffle
	if len(dealer(nil, nil)) != 0 {
		t.Error("something was dealt from nothing")
	}
}
