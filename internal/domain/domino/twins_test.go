package domino

import (
	"reflect"
	"testing"

	"inkdomino/internal/domain/chance"
	"inkdomino/internal/domain/dealing"
	"inkdomino/internal/domain/opponent"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/tiles"
)

// twin is a match in which the tiles a seat cannot see have changed places, each place holding as many as before.
func twin(m Match, seat int, c *chance.Source) Match {
	hidden := dealing.Shuffle((tiles.All &^ m.now.Hands[seat] &^ m.now.Line.Played()).Tiles(), c.Below)
	for i := range m.Setting.Seats {
		if i != seat {
			many := m.now.Hands[i].Len()
			m.now.Hands[i] = tiles.Holding(hidden[:many]...)
			hidden = hidden[many:]
		}
	}
	m.now.Fill(hidden)
	return m
}

// told counts the positions in which a player answers otherwise for a twin, of 1,000.
func told(t *testing.T, r *rules.Rules, answer func(m Match, seat int) any) (out int) {
	t.Helper()
	c := chance.From(17)
	for n, seed := 0, uint64(0); n < 1000; seed++ {
		m := begun(t, r.ID, r.Least+int(seed)%(r.Most-r.Least+1), seed)
		for ; !m.Over() && n < 1000; m, _ = step(t, m, c) {
			seat := m.Turn()
			if len(m.Legal()) == 1 {
				continue
			}
			n++
			if !reflect.DeepEqual(answer(m, seat), answer(twin(m, seat, c), seat)) {
				out++
			}
		}
	}
	return out
}

// FR-112 and FR-113, rule L13: neither what a seat sees nor what the computer does there changes when hidden tiles
// change places, a partner's among them.
func TestTwins(t *testing.T) {
	t.Parallel()
	const samples = 4
	for _, r := range rules.All() {
		t.Run(r.Name, func(t *testing.T) {
			t.Parallel()
			if n := told(t, &r, func(m Match, seat int) any { return m.Observe(seat) }); n != 0 {
				t.Errorf("%d observations differ", n)
			}
			for l := range opponent.Levels {
				if n := told(t, &r, func(m Match, seat int) any {
					return opponent.Choose(m.Observe(seat), l, 5, func(n int) bool { return n >= samples })
				}); n != 0 {
					t.Errorf("%s answers otherwise in %d positions", l.Name(), n)
				}
			}
			// One that is handed a single hidden tile is caught.
			if n := told(t, &r, func(m Match, seat int) any {
				peeked, _ := m.now.Hands[(seat+1)%m.Setting.Seats].Next()
				return peeked
			}); n == 0 {
				t.Error("one that peeks is not caught")
			}
		})
	}
}
