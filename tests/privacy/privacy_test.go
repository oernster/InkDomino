// Package privacy holds that nothing gives away a hand that is not on show: no view, no frame, no log and nothing kept
// but the seed of a match in the match's own file.
package privacy

import (
	"fmt"
	"reflect"
	"regexp"
	"testing"

	"remarkablepro-common/domain/ink"

	"inkdomino/internal/application"
	"inkdomino/internal/application/sample"
	"inkdomino/internal/domain/domino"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/seen"
	"inkdomino/internal/domain/tiles"
)

var named = regexp.MustCompile(`\b[0-6]-[0-6]\b`)

// told are all the tiles a value leads to: tiles, hands of them and those named in a text.
func told(v reflect.Value) (out tiles.Hand) {
	switch v.Type() {
	case reflect.TypeFor[tiles.Tile]():
		return tiles.Holding(v.Interface().(tiles.Tile))
	case reflect.TypeFor[tiles.Hand]():
		return tiles.Hand(v.Uint())
	case reflect.TypeFor[ink.Words]():
		return 0 // a player's own name
	}
	switch v.Kind() {
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() {
				out |= told(v.Field(i))
			}
		}
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			out |= told(v.Index(i))
		}
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			out = told(v.Elem())
		}
	case reflect.String:
		for _, text := range named.FindAllString(v.String(), -1) {
			t, _ := tiles.Read(text)
			out |= tiles.Holding(t)
		}
	}
	return out
}

// stands is the match of a kit as the rules have it, hands and all.
func stands(t *testing.T, k *sample.Kit) domino.Match {
	t.Helper()
	g := k.Last()
	m, err := domino.Replay(g.Set.Setting, g.Seed, g.Texts())
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// shows are all the tiles the page of a match tells of. The tile no choice was made of stands for none.
func shows(k *sample.Kit) (out tiles.Hand) {
	switch k.Kind() {
	case application.Counting:
		return told(reflect.ValueOf(k.Count()))
	case application.Ending:
		return told(reflect.ValueOf(k.Result()))
	case application.Standing:
		return told(reflect.ValueOf(k.Paused()))
	case application.Leaving:
		return told(reflect.ValueOf(k.Leaving()))
	}
	v := k.Table()
	of := v.Line
	out = of.Played()
	picked := len(v.Places) > 0
	chosen := v.Chosen
	v.Line, v.Chosen = application.Table{}.Line, tiles.Tile{}
	if out |= told(reflect.ValueOf(v)) &^ tiles.Holding(tiles.Tile{}); picked {
		out |= tiles.Holding(chosen)
	}
	// The blank double stands for no tile above, so it is looked for by itself.
	for _, t := range v.Hand.Tiles {
		out |= tiles.Holding(t)
	}
	return out
}

// FR-085, FR-090 and FR-097: along whole matches of every game no view tells of a tile but those played; once the
// curtain is lifted it tells of those of whoever is to play too. The hands are laid open when a deal is over.
func TestNoViewTellsOfAHiddenTile(t *testing.T) {
	t.Parallel()
	const steps = 120
	for game, r := range rules.All() {
		t.Run(r.Name, func(t *testing.T) {
			t.Parallel()
			k := sample.From(11)
			k.Starts(game)
			lifted := 0
			for n := range steps {
				if k.Kind() == application.Playing {
					m := stands(t, k)
					at := m.Line()
					open := at.Played()
					if e := m.Last(); e.Kind == seen.Dealt && e.Why == seen.Held {
						open |= tiles.Holding(tiles.Of(6, 6)) // its holder has to lead it, so everybody knows
					}
					down := k.Table().Hand.Title != "" // else whoever has just drawn still sees their hand
					if extra := shows(k) &^ open; extra != 0 && down {
						t.Fatalf("after %d steps the covered page tells of %v", n, extra.Tiles())
					}
					k.Lifts()
					may := open | m.Hands()[m.Turn()]
					if extra := shows(k) &^ may; extra != 0 {
						t.Fatalf("after %d steps the page tells of %v", n, extra.Tiles())
					}
					if down && len(k.Table().Hand.Tiles) == m.Hands()[m.Turn()].Len() {
						lifted++
					}
				}
				if !k.Steps() {
					break
				}
			}
			if lifted < 10 {
				t.Errorf("a hand was seen %d times", lifted)
			}
		})
	}
}

// What is planted is found, else the test above would hold of anything.
func TestAPlantedTileIsFound(t *testing.T) {
	t.Parallel()
	of := struct {
		Said  string
		Plate []struct{ Hand tiles.Hand }
		One   *tiles.Tile
	}{Said: "Player 2 holds the 2-5.", Plate: []struct{ Hand tiles.Hand }{{tiles.Holding(tiles.Of(6, 6))}}, One: &tiles.Tile{Low: 1, High: 3}}
	if got := fmt.Sprint(told(reflect.ValueOf(of)).Tiles()); got != "[1-3 2-5 6-6]" {
		t.Errorf("found %s", got)
	}
}
