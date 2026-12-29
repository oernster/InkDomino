// Package chance is a run of even choices that follows from a seed alone, so that a kept game is dealt again
// as it was. The seed itself comes from outside.
package chance

import (
	"crypto/sha256"
	"encoding/binary"
	"math/bits"
)

// Source is one run of choices.
type Source struct{ state uint64 }

// From is the run of a seed.
func From(seed uint64) *Source { return &Source{seed} }

// next is a number of 64 even bits: splitmix64, by Sebastiano Vigna, in the public domain.
func (s *Source) next() uint64 {
	s.state += 0x9E3779B97F4A7C15
	x := s.state
	x = (x ^ x>>30) * 0xBF58476D1CE4E5B9
	x = (x ^ x>>27) * 0x94D049BB133111EB
	return x ^ x>>31
}

// Below is one of the numbers from 0 to n - 1, each as likely as the others.
func (s *Source) Below(n int) int {
	return even(uint64(n), s.next)
}

// even takes the upper half of a product, as Daniel Lemire showed; a draw among the few that would make some
// numbers likelier is thrown away.
func even(n uint64, next func() uint64) int {
	for few := -n % n; ; {
		if high, low := bits.Mul64(next(), n); low >= few {
			return int(high)
		}
	}
}

// Share is a number from 0 up to but not reaching 1.
func (s *Source) Share() float64 {
	const exact = 53 // the bits a float64 holds
	return float64(s.next()>>(64-exact)) / (1 << exact)
}

// Apart is another seed for a purpose, worked out so that the first cannot be had back from it.
func Apart(seed uint64, purpose string, numbers ...int) uint64 {
	text := binary.BigEndian.AppendUint64([]byte(purpose), seed)
	for _, n := range numbers {
		text = binary.BigEndian.AppendUint64(text, uint64(n))
	}
	sum := sha256.Sum256(text)
	return binary.BigEndian.Uint64(sum[:])
}
