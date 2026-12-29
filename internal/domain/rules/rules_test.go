package rules

import (
	"slices"
	"testing"

	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/tiles"
)

func game(t *testing.T, id string) *Rules {
	t.Helper()
	r, known := ByID(id)
	if !known {
		t.Fatalf("no game %s", id)
	}
	return r
}

// FR-022: whoever changes a value of a rule set gives it another ID, since a kept game names the old one.
func TestTheNumberOfARuleSet(t *testing.T) {
	t.Parallel()
	want := map[string]uint32{
		"block-pagat-1": 1423894147, "draw-pagat-1": 1880251001, "fives-pagat-1": 1674318195, "threes-pagat-1": 2068092161, "latin-pagat-1": 1317249135,
	}
	if len(All()) != len(want) {
		t.Errorf("there are %d games", len(All()))
	}
	for _, r := range All() {
		if r.Number() != want[r.ID] {
			t.Errorf("%q: %d", r.ID, r.Number())
		}
		if r.Reserve++; r.Number() == want[r.ID] {
			t.Errorf("%s has the same number with another reserve", r.ID)
		}
	}
	if _, known := ByID("chess"); known {
		t.Error("there is a game that is none")
	}
}

// Rules B1, B2, B10, D1, D10, F1, F15, T2, T11, L1, L2 and L11.
func TestTilesAndTargets(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		id                  string
		seats, each, target int
	}{
		{"block-pagat-1", 2, 7, 100}, {"block-pagat-1", 3, 5, 61}, {"block-pagat-1", 4, 5, 61},
		{"draw-pagat-1", 2, 7, 100}, {"draw-pagat-1", 3, 7, 61}, {"draw-pagat-1", 4, 6, 61},
		{"fives-pagat-1", 2, 9, 250}, {"fives-pagat-1", 3, 7, 200}, {"fives-pagat-1", 4, 5, 200},
		{"threes-pagat-1", 2, 7, 61}, {"threes-pagat-1", 3, 5, 61}, {"threes-pagat-1", 4, 5, 61},
		{"latin-pagat-1", 4, 7, 100},
	} {
		r := game(t, c.id)
		if !r.Takes(c.seats) || r.Each[c.seats] != c.each || r.Target[c.seats] != c.target {
			t.Errorf("%s for %d: %d tiles, to %d", c.id, c.seats, r.Each[c.seats], r.Target[c.seats])
		}
	}
	for _, r := range All() {
		if r.Takes(1) || r.Takes(5) || r.Teams && r.Takes(3) {
			t.Errorf("%s takes a number it should not", r.ID)
		}
	}
	// FR-019.
	if got := game(t, "fives-pagat-1").Targets(2); got != [3]int{125, 250, 500} {
		t.Errorf("All Fives is offered to %v", got)
	}
	// FR-018.
	r := game(t, "latin-pagat-1")
	if r.Sides(4) != 2 || r.Side(0, 4) != r.Side(2, 4) || r.Side(1, 4) != r.Side(3, 4) || r.Side(0, 4) == r.Side(1, 4) {
		t.Error("the teams are wrong")
	}
}

// Cases B-1 to B-5 with rules B8, B9 and B13; All Fives by F12 to F17, the examples of FR-057; the last tile of
// All Threes by T7 and a blocked deal by T10; Partnership by L8 to L10 with FR-061.
func TestTheCountInWords(t *testing.T) {
	t.Parallel()
	const block, draw, fives, threes, latin = "block-pagat-1", "draw-pagat-1", "fives-pagat-1", "threes-pagat-1", "latin-pagat-1"
	for name, c := range map[string]struct {
		id     string
		out    int
		pips   []int
		points []int
		sum    string
	}{
		"B-1":                             {block, 0, []int{0, 17}, []int{17}, "17"},
		"B-2":                             {block, Nobody, []int{5, 12}, []int{7}, "12 - 5 = 7"},
		"B-3":                             {block, Nobody, []int{4, 11, 9}, []int{16}, "11 + 9 - 4 = 16"},
		"B-4":                             {block, Nobody, []int{3, 3, 9}, nil, ""},
		"B-5":                             {block, 0, []int{0, 0, 10}, []int{10}, "0 + 10 = 10"},
		"Draw counts as Block does":       {draw, Nobody, []int{12, 5}, []int{0, 7}, "12 - 5 = 7"},
		"3 and 4 give 5":                  {fives, 0, []int{0, 3, 4}, []int{5}, "3 + 4 = 7, so 5"},
		"3 gives 5":                       {fives, 1, []int{3, 0}, []int{0, 5}, "3, so 5"},
		"2 gives nothing":                 {fives, 0, []int{0, 2}, nil, ""},
		"own pips are not taken off":      {fives, Nobody, []int{20, 6}, []int{0, 20}, "20"},
		"4, 4 and 13 split":               {fives, Nobody, []int{4, 4, 13}, []int{5, 5}, "13, so 5"},
		"10 and 10 of 20":                 {fives, Nobody, []int{4, 20, 4}, []int{10, 0, 10}, "20, so 10"},
		"three alike":                     {fives, Nobody, []int{4, 4, 4}, nil, ""},
		"two alike":                       {fives, Nobody, []int{4, 4}, nil, ""},
		"two alike of four":               {fives, Nobody, []int{4, 4, 9, 9}, nil, ""},
		"the last tile of All Threes":     {threes, 1, []int{9, 0}, []int{0, 1}, "1"},
		"All Threes blocked":              {threes, Nobody, []int{3, 9}, nil, ""},
		"Partnership, played out":         {latin, 1, []int{5, 0, 6, 20}, []int{0, 11}, "5 + 6 = 11"},
		"Partnership, the worked hand":    {latin, Nobody, []int{15, 13, 15, 33}, []int{46}, "13 + 33 = 46"},
		"Partnership, the others blocked": {latin, Nobody, []int{15, 3, 15, 3}, []int{0, 30}, "15 + 15 = 30"},
		"12 + 9 against 20 + 1":           {latin, Nobody, []int{12, 20, 9, 1}, nil, ""},
	} {
		got := game(t, c.id).Counted(c.out, c.pips)
		if !slices.Equal(got.Points[:len(c.points)], c.points) || got.Points[3] != 0 || got.Sum != c.sum || got.Blocked() != (c.out == Nobody) {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

// Rules F8, T6 and T9.
func TestScoresInPlay(t *testing.T) {
	t.Parallel()
	for id, want := range map[string]map[int]int{
		"fives-pagat-1":  {0: 0, 4: 0, 5: 5, 15: 15, 35: 35, 8: 0},
		"threes-pagat-1": {0: 0, 3: 1, 6: 2, 11: 0, 18: 6},
		"block-pagat-1":  {0: 0, 15: 0},
	} {
		for total, points := range want {
			if got := game(t, id).Scores(total); got != points {
				t.Errorf("%s: %d scores %d", id, total, got)
			}
		}
	}
}

func TestAnActionIsReadAsItIsWritten(t *testing.T) {
	t.Parallel()
	all := []Action{{Kind: Draw}, {Kind: Pass}, {Kind: Next}}
	for _, tile := range tiles.Set(tiles.Six) {
		all = append(all, Action{Kind: Lead, Tile: tile})
		for e := range line.Ends {
			all = append(all, Action{Kind: Play, Tile: tile, End: e})
		}
	}
	texts := map[string]bool{}
	for _, a := range all {
		text := Text(a)
		texts[text] = true
		if got, err := Read(text); err != nil || got != a {
			t.Errorf("%q is read as %+v, %v", text, got, err)
		}
	}
	if len(texts) != len(all) || !texts["play 2-5 left"] || !texts["lead 6-6"] || !texts["deal"] {
		t.Errorf("%d texts for %d actions", len(texts), len(all))
	}
	for _, text := range []string{"", "lead", "lead 6-7", "lead 6-6 left", "play 2-5", "play 2-5 middle", "play 2-5 left ", "draw 2-5", "pass ", "Play 2-5 left", "resign", "play  2-5 left"} {
		if got, err := Read(text); err == nil {
			t.Errorf("%q is read as %+v", text, got)
		}
	}
}
