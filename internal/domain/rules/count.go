package rules

import (
	"slices"
	"strconv"
	"strings"
)

// Nobody is the seat or the side where there is none.
const Nobody = -1

// Count is what the end of a deal came to.
type Count struct {
	Seats int
	// Out is the seat that played every tile, else Nobody: the deal was blocked.
	Out int
	// Pips are what each seat had left.
	Pips [MostSeats]int
	// Points are what each side scored for it.
	Points [MostSeats]int
	// Sum is how the points came about, such as "11 + 9 - 4 = 16"; empty where nobody scored.
	Sum string
}

// Blocked reports whether nobody played every tile.
func (c Count) Blocked() bool { return c.Out == Nobody }

// Pays is what a deal is worth, without how it came about in words. out is the seat that played every tile,
// else Nobody.
func (r *Rules) Pays(out int, pips []int) (points [MostSeats]int) {
	switch r.Counting {
	case GoingOut:
		if out != Nobody {
			points[out] = 1
		}
	case Losers:
		r.teams(out, pips, &points)
	default:
		r.lowest(out, pips, &points)
	}
	return points
}

// teams gives the winners what is left in the hands of the others.
func (r *Rules) teams(out int, pips []int, points *[MostSeats]int) {
	var left [2]int
	for seat, p := range pips {
		left[r.Side(seat, len(pips))] += p
	}
	switch {
	case out != Nobody:
		side := r.Side(out, len(pips))
		points[side] = left[1-side]
	case left[0] < left[1]:
		points[0] = left[1]
	case left[1] < left[0]:
		points[1] = left[0]
	}
}

// lowest pays whoever went out, else whoever has the fewest pips alone.
func (r *Rules) lowest(out int, pips []int, points *[MostSeats]int) {
	all, least, sharing, first := 0, slices.Min(pips), 0, out
	for seat, p := range pips {
		all += p
		if p == least {
			sharing++
			if first == Nobody {
				first = seat
			}
		}
	}
	others := all - pips[first]
	switch {
	case r.Counting == Difference:
		if out != Nobody || sharing == 1 {
			points[first] = others - pips[first]
		}
	case out != Nobody || sharing == 1:
		points[first] = r.nearest(others)
	case sharing == 2 && len(pips) == 3:
		// The two that share the lowest count split the points of the third (F14, F16).
		half := r.nearest(all-2*least) / 2 / r.Unit * r.Unit
		for seat, p := range pips {
			if p == least {
				points[seat] = half
			}
		}
	}
}

// nearest is a number of pips brought to the nearest unit (F13).
func (r *Rules) nearest(pips int) int { return (pips + r.Unit/2) / r.Unit * r.Unit }

// Counted is the end of a deal with its points and how they came about (FR-046).
func (r *Rules) Counted(out int, pips []int) Count {
	c := Count{Seats: len(pips), Out: out, Points: r.Pays(out, pips)}
	copy(c.Pips[:], pips)
	side := slices.IndexFunc(c.Points[:], func(p int) bool { return p > 0 })
	if side == Nobody {
		return c
	}
	points := c.Points[side]
	if r.Counting == GoingOut {
		c.Sum = strconv.Itoa(points)
		return c
	}
	var from []string
	sum := 0
	for seat, p := range pips {
		if c.Points[r.Side(seat, len(pips))] == 0 {
			from, sum = append(from, strconv.Itoa(p)), sum+p
		}
	}
	c.Sum = strings.Join(from, " + ")
	less := r.Counting == Difference && pips[side] > 0
	if less {
		c.Sum, sum = c.Sum+" - "+strconv.Itoa(pips[side]), sum-pips[side]
	}
	if less || len(from) > 1 {
		c.Sum += " = " + strconv.Itoa(sum)
	}
	if sum != points {
		c.Sum += ", so " + strconv.Itoa(points)
	}
	return c
}
