package belief_test

import (
	"math"
	"testing"

	"inkdomino/internal/domain/belief"
	"inkdomino/internal/domain/chance"
	"inkdomino/internal/domain/domino"
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/seen"
	"inkdomino/internal/domain/tiles"
)

// history is what happened to one seat, for the slow count below.
type history struct {
	first int // tiles taken at the deal
	// moments are, in order, what the seat did: held none of never, drew a tile or played one.
	moments []moment
}

type moment struct {
	never tiles.Hand
	drew  bool
	tile  tiles.Tile
}

// ways is in how many ways the tiles a seat ever held can have come to it, found by trying each origin of each
// tile: at the deal or as one of its draws. It is written from the rules anew and shares nothing with the package.
func (h history) ways(now tiles.Hand) int {
	held := now.Tiles()
	draws := 0
	for _, m := range h.moments {
		switch {
		case m.drew:
			draws++
		case m.never == 0:
			held = append(held, m.tile)
		}
	}
	came := make([]int, len(held)) // 0 at the deal, else the number of the draw
	var try func(draw int) int
	try = func(draw int) (n int) {
		if draw > draws {
			hand, drawn := tiles.Hand(0), 0
			for i, tile := range held {
				if came[i] == 0 {
					hand |= tiles.Holding(tile)
				}
			}
			for _, m := range h.moments {
				switch {
				case m.drew:
					drawn++
					for i, tile := range held {
						if came[i] == drawn {
							hand |= tiles.Holding(tile)
						}
					}
				case m.never != 0:
					if hand&m.never != 0 {
						return 0
					}
				case !hand.Has(m.tile):
					return 0
				default:
					hand &^= tiles.Holding(m.tile)
				}
			}
			return 1
		}
		for i := range held {
			if came[i] == 0 {
				came[i] = draw
				n += try(draw + 1)
				came[i] = 0
			}
		}
		return n
	}
	return try(1)
}

// histories reads the deal under way from what everybody saw.
func histories(r *rules.Rules, o seen.Observation) []history {
	out := make([]history, o.Seats)
	l := line.New(r.Spinner)
	for _, e := range o.Events {
		switch e.Kind {
		case seen.Dealt:
			l = line.New(r.Spinner)
			for i := range out {
				out[i] = history{first: r.Each[o.Seats]}
			}
		case seen.Played:
			l = l.Put(e.Tile, e.End)
			out[e.Seat].moments = append(out[e.Seat].moments, moment{tile: e.Tile})
		case seen.Passed:
			out[e.Seat].moments = append(out[e.Seat].moments, moment{never: l.Fitting()})
		case seen.Drew:
			if r.Drawing == rules.WhenStuck {
				out[e.Seat].moments = append(out[e.Seat].moments, moment{never: l.Fitting()})
			}
			out[e.Seat].moments = append(out[e.Seat].moments, moment{drew: true})
		}
	}
	return out
}

// slowly is every way the unseen tiles can lie, each with its weight.
func slowly(r *rules.Rules, o seen.Observation) map[[rules.MostSeats]tiles.Hand]int {
	out := map[[rules.MostSeats]tiles.Hand]int{}
	all := histories(r, o)
	unseen := (tiles.All &^ o.Hand &^ o.Line.Played()).Tiles()
	var hands [rules.MostSeats]tiles.Hand
	var place func(i int)
	place = func(i int) {
		if i == len(unseen) {
			weight := 1
			for seat, held := range o.Held {
				if seat != o.Seat {
					if hands[seat].Len() != held {
						return
					}
					weight *= all[seat].ways(hands[seat])
				}
			}
			if weight > 0 {
				out[hands] = weight
			}
			return
		}
		place(i + 1) // in the boneyard
		for seat := range o.Seats {
			if seat != o.Seat {
				hands[seat] |= tiles.Holding(unseen[i])
				place(i + 1)
				hands[seat] &^= tiles.Holding(unseen[i])
			}
		}
	}
	place(0)
	return out
}

// FR-115, against a slow count that shares nothing with the package: with four unseen tiles every deal that fits
// comes, none other does and each within 5% of its share. The draws are 200,000 rather than the 10,000 asked, so
// that chance alone does not pass that bound.
func TestMadeUpDeals(t *testing.T) {
	t.Parallel()
	const unseen, samples, wanted, mostDraws = 4, 200_000, 12, 3
	for _, r := range rules.All() {
		if r.ID == "block-pagat-1" {
			continue // too many tiles are left out of it; it is played as Partnership is, with passes alone
		}
		t.Run(r.Name, func(t *testing.T) {
			t.Parallel()
			c := chance.From(11)
			found, fewer, uneven, worst := 0, 0, 0, 0.0
			for seed := uint64(0); found < wanted; seed++ {
				seats := r.Least + int(seed)%(r.Most-r.Least+1)
				if r.Reserve > 0 && seats == r.Most {
					continue // two that are never drawn and three other hands are five at least
				}
				m, err := domino.New(domino.Chosen(&r, seats), seed)
				if err != nil {
					t.Fatal(err)
				}
				for !m.DealOver() && !m.Over() {
					o := m.Observe(m.Turn())
					draws := 0
					for _, e := range o.Events {
						if e.Kind == seen.Drew && e.Seat != o.Seat {
							draws++
						}
					}
					if (tiles.All&^o.Hand&^o.Line.Played()).Len() == unseen && draws <= mostDraws {
						want := slowly(&r, o)
						if len(want) < 2 {
							break
						}
						found++
						total, least, most := 0, math.MaxInt, 0
						for _, w := range want {
							total, least, most = total+w, min(least, w), max(most, w)
						}
						if least != most {
							uneven++
						}
						b, came := belief.Of(o), map[[rules.MostSeats]tiles.Hand]int{}
						for range samples {
							var hands [rules.MostSeats]tiles.Hand
							if bone := b.Deal(c, &hands); len(bone) != o.Boneyard {
								t.Fatalf("%d tiles in a boneyard of %d", len(bone), o.Boneyard)
							}
							came[hands]++
						}
						if len(came) != len(want) {
							t.Fatalf("seed %d: %d deals came of %d", seed, len(came), len(want))
						}
						for deal, w := range want {
							off := math.Abs(float64(came[deal])*float64(total)/samples/float64(w) - 1)
							if worst = max(worst, off); off > 0.05 {
								t.Errorf("seed %d: a deal came %d times of %d, its weight %d of %d", seed, came[deal], samples, w, total)
							}
						}
						if len(want) < 6 {
							fewer++
						}
						break
					}
					can := m.Legal()
					if m, err = m.Play(can[c.Below(len(can))]); err != nil {
						t.Fatal(err)
					}
				}
			}
			t.Logf("%d positions, %d of them with fewer than 6 deals, %d of uneven weight; the furthest off its share by %.1f%%", found, fewer, uneven, 100*worst)
		})
	}
}
