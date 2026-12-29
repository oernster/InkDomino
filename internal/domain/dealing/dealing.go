// Package dealing puts a set in the order it is dealt in. It is given the set and a source of chance and
// nothing else, so that no score, player or level can bend a deal (FR-030).
package dealing

import (
	"slices"

	"inkdomino/internal/domain/tiles"
)

// Shuffle is a set in another order by the way of Fisher and Yates: below(n) is asked for an even choice
// among n numbers from 0, once for each place but the first.
func Shuffle(set []tiles.Tile, below func(n int) int) []tiles.Tile {
	out := slices.Clone(set)
	for top := len(out) - 1; top > 0; top-- {
		pick := below(top + 1)
		out[top], out[pick] = out[pick], out[top]
	}
	return out
}
