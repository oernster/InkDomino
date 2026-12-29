// Package tiles is the dominoes themselves: a tile, a set of them and a hand.
package tiles

import (
	"errors"
	"fmt"
	"math/bits"
)

const (
	// Six is the highest number of the set the games are played with.
	Six = 6
	// Numbers is how many there are on its halves, the blank among them.
	Numbers = Six + 1
	// Count is how many tiles that set has.
	Count = Numbers * (Numbers + 1) / 2
)

// Tile is one domino, its lower number first.
type Tile struct{ Low, High uint8 }

// Of is the tile with two numbers, whichever is named first.
func Of(a, b int) Tile { return Tile{uint8(min(a, b)), uint8(max(a, b))} }

// Set is every tile up to a highest number, in the order of their numbers.
func Set(highest int) (out []Tile) {
	for low := range highest + 1 {
		for high := low; high <= highest; high++ {
			out = append(out, Of(low, high))
		}
	}
	return out
}

// Double reports the same number on both halves.
func (t Tile) Double() bool { return t.Low == t.High }

// Pips is what both halves add up to.
func (t Tile) Pips() int { return int(t.Low) + int(t.High) }

// Has reports whether a half shows a number.
func (t Tile) Has(number int) bool { return int(t.Low) == number || int(t.High) == number }

// Other is the half that is left when a number is joined.
func (t Tile) Other(number int) int {
	if int(t.Low) == number {
		return int(t.High)
	}
	return int(t.Low)
}

// String is a tile as it is written, such as 2-5.
func (t Tile) String() string { return fmt.Sprintf("%d-%d", t.Low, t.High) }

// ErrTile is a text that names no tile.
var ErrTile = errors.New("there is no such tile")

// Read is the tile of a text such as 2-5, the lower number first as String writes it.
func Read(text string) (Tile, error) {
	if len(text) == len("2-5") && text[1] == '-' && text[0] >= '0' && text[0] <= text[2] && text[2] <= '0'+Six {
		return Tile{text[0] - '0', text[2] - '0'}, nil
	}
	return Tile{}, fmt.Errorf("%w: %q", ErrTile, text)
}

// Hand is some tiles of double-six, each once. It has no order of its own, so it cannot tell in which order
// its tiles came.
type Hand uint32

var (
	every = [Count]Tile(Set(Six))
	with  = withNumbers()
)

// All is the whole set.
const All Hand = 1<<Count - 1

// bit is the place of a tile in a hand: those with a lower first number come first.
func bit(t Tile) Hand {
	low, high := int(t.Low), int(t.High)
	return 1 << (low*(2*Six+1-low)/2 + high)
}

func withNumbers() (out [Numbers]Hand) {
	for _, t := range every {
		out[t.Low] |= bit(t)
		out[t.High] |= bit(t)
	}
	return out
}

// With are the tiles that show a number.
func With(number int) Hand { return with[number] }

// Holding is a hand of these tiles.
func Holding(ts ...Tile) (h Hand) {
	for _, t := range ts {
		h |= bit(t)
	}
	return h
}

// Has reports whether a hand holds a tile.
func (h Hand) Has(t Tile) bool { return h&bit(t) != 0 }

// Len is how many tiles it holds.
func (h Hand) Len() int { return bits.OnesCount32(uint32(h)) }

// Next is the first tile by its numbers and the hand without it. An empty hand has none to ask for.
func (h Hand) Next() (Tile, Hand) { return every[bits.TrailingZeros32(uint32(h))], h & (h - 1) }

// Tiles are those of a hand in the order of their numbers.
func (h Hand) Tiles() []Tile {
	out := make([]Tile, 0, h.Len())
	for h != 0 {
		var t Tile
		t, h = h.Next()
		out = append(out, t)
	}
	return out
}

// Pips is what they add up to.
func (h Hand) Pips() (n int) {
	for h != 0 {
		var t Tile
		t, h = h.Next()
		n += t.Pips()
	}
	return n
}
