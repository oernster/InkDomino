package tiles

import (
	"slices"
	"testing"
)

// FR-025 and facts G1 to G3 of RULES.md.
func TestTheSets(t *testing.T) {
	t.Parallel()
	for highest, want := range map[int]int{6: 28, 9: 55, 12: 91, 15: 136, 18: 190} {
		set := Set(highest)
		seen := map[Tile]bool{}
		for _, tile := range set {
			seen[tile] = true
			if tile.Low > tile.High {
				t.Errorf("%v has its higher number first", tile)
			}
		}
		if len(set) != want || len(seen) != want {
			t.Errorf("double-%d has %d tiles, %d of them different, not %d", highest, len(set), len(seen), want)
		}
	}
	if Count != 28 || All.Len() != Count || All.Pips() != 168 || !slices.Equal(All.Tiles(), Set(Six)) {
		t.Errorf("the whole set is %v with %d pips", All.Tiles(), All.Pips())
	}
	for n := range Numbers {
		halves := 0
		for _, tile := range With(n).Tiles() {
			if !tile.Has(n) {
				t.Errorf("%v is among those with %d", tile, n)
			}
			if halves++; tile.Double() {
				halves++
			}
		}
		if With(n).Len() != 7 || halves != 8 {
			t.Errorf("%d is on %d tiles and %d halves", n, With(n).Len(), halves)
		}
	}
}

func TestATile(t *testing.T) {
	t.Parallel()
	tile := Of(5, 2)
	if tile != Of(2, 5) || tile.String() != "2-5" || tile.Pips() != 7 || tile.Double() || !Of(4, 4).Double() {
		t.Errorf("the tile is %v", tile)
	}
	if tile.Other(5) != 2 || tile.Other(2) != 5 || Of(4, 4).Other(4) != 4 || tile.Has(3) {
		t.Errorf("the halves of %v", tile)
	}
	h := Holding(Of(6, 6), Of(0, 0), tile)
	if !h.Has(tile) || h.Has(Of(1, 1)) || !slices.Equal(h.Tiles(), []Tile{Of(0, 0), tile, Of(6, 6)}) {
		t.Errorf("the hand is %v", h.Tiles())
	}
}

func TestATileIsReadAsItIsWritten(t *testing.T) {
	t.Parallel()
	for _, tile := range Set(Six) {
		if got, err := Read(tile.String()); err != nil || got != tile {
			t.Errorf("%v is read as %v, %v", tile, got, err)
		}
	}
	for _, text := range []string{"", "5-2", "2-7", "2_5", "2-55", "-1-2", "2-", "ab-", "\xff-\xff"} {
		if got, err := Read(text); err == nil {
			t.Errorf("%q is read as %v", text, got)
		}
	}
}
