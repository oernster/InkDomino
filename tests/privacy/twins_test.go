package privacy

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkdomino"
	"inkdomino/internal/application"
	"inkdomino/internal/application/sample"
	"inkdomino/internal/domain/domino"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/infrastructure/kept"
	"inkdomino/internal/ui/look"
	"inkdomino/internal/ui/paint"
)

// first is the seed of the match a twin is looked for.
const first = 7

// table is the app on files of its own with a match dealt from a seed.
type table struct {
	*sample.Kit
	folder string
	log    testkit.Log
}

func sits(t *testing.T, seed uint64, game int, texts []string) *table {
	t.Helper()
	s := &table{Kit: sample.New(), folder: t.TempDir()}
	s.Desk = application.Open(kept.In(s.folder, s.Clock.Now, func() uint64 { return seed }, &s.log))
	s.On = s.Desk
	s.Starts(game)
	s.Acts(texts...)
	return s
}

// outside is all that everybody at the table may know of a match.
func outside(m domino.Match) []any {
	var held []int
	for _, h := range m.Hands() {
		held = append(held, h.Len())
	}
	return []any{m.Turn(), held, m.Scores(), m.Observe(0).Events}
}

// twin is another seed from which the same actions can be played with the same to be seen from outside, while the hand
// of whoever is to play is another.
func twin(t *testing.T, r *rules.Rules, texts []string) uint64 {
	t.Helper()
	const most = 2_000_000
	setting := domino.Chosen(r, r.Least)
	m, err := domino.Replay(setting, first, texts)
	if err != nil {
		t.Fatal(err)
	}
	want := outside(m)
	for seed := uint64(first + 1); seed < most; seed++ {
		n, err := domino.Replay(setting, seed, texts)
		if err == nil && n.Hands()[n.Turn()] != m.Hands()[m.Turn()] && reflect.DeepEqual(outside(n), want) {
			return seed
		}
	}
	t.Fatal("no twin was found")
	return 0
}

func painters(t *testing.T) paint.Painters {
	t.Helper()
	f, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	art, err := look.New(f)
	if err != nil {
		t.Fatal(err)
	}
	about, err := screens.NewAbout(inkdomino.Manifest, inkdomino.Logo)
	if err != nil {
		t.Fatal(err)
	}
	return paint.New(f, art, about)
}

// files are all that was kept, by name, with the seed of the match taken out.
func files(t *testing.T, folder string, seed uint64) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		out[strings.TrimPrefix(path, folder)] = strings.ReplaceAll(string(body), `"Seed":`+strconv.FormatUint(seed, 10), "")
		return err
	})
	if err != nil || len(out) < 2 {
		t.Fatal(len(out), err)
	}
	return out
}

// FR-091, FR-095, FR-097 and FR-098: two matches that look the same from outside, with other tiles in the hands, give the
// same frames pixel for pixel, the same log and the same files but for the seed, as long as the curtain is down. With the
// curtain lifted they do not.
func TestTwoTablesWithOtherHandsLookTheSame(t *testing.T) {
	t.Parallel()
	const actions = 3
	for game, r := range rules.All() {
		t.Run(r.Name, func(t *testing.T) {
			t.Parallel()
			k := sample.From(first)
			k.Starts(game)
			k.Goes(actions)
			texts := k.Last().Texts()
			seeds := []uint64{first, twin(t, &r, texts)}
			by := painters(t)
			var both []*table
			for _, seed := range seeds {
				both = append(both, sits(t, seed, game, texts))
			}
			same := func(what string, want bool) {
				t.Helper()
				for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
					// The one art and its pictures serve both, as they do in a run.
					a, b := by.For(l).Page(both[0].Desk).Frame, by.For(l).Page(both[1].Desk).Frame
					if slices.Equal(a.Pix, b.Pix) != want {
						t.Errorf("%s, %s: the same is %v", what, l, !want)
					}
				}
				if want && !reflect.DeepEqual(files(t, both[0].folder, seeds[0]), files(t, both[1].folder, seeds[1])) {
					t.Errorf("%s: what is kept differs", what)
				}
			}
			does := func(a gamedesk.Act, at int) {
				for _, s := range both {
					s.Do(a, at)
				}
			}
			same("the curtain", true)
			does(application.ShowTiles, 0)
			same("the hand", false)
			for _, s := range both {
				s.Stands(true)
			}
			same("under the menu", true)
			for _, s := range both {
				s.Stands(false)
			}
			same("after the menu", true)
			does(application.ShowTiles, 0)
			does(gamedesk.Resign, 0)
			same("the question to give up", true)
			does(gamedesk.No, 0)
			same("after the question", true)
			does(application.ShowTiles, 0)
			for _, s := range both {
				does := s.Table().Hand.Tiles[0]
				s.Do(application.TapTile, application.Index(does)) // another tile of each hand
			}
			does(gamedesk.Pause, 0)
			same("the pause", true)
			does(gamedesk.Resume, 0)
			same("after the pause", true)
			does(gamedesk.GoHome, 0)
			same("the front page", true)
			does(gamedesk.GoGames, 0)
			same("the list", true)
			for i, s := range both {
				s.Desk = application.Open(kept.In(s.folder, s.Clock.Now, func() uint64 { return seeds[i] }, &s.log))
				s.On = s.Desk
			}
			does(gamedesk.OpenGame, 1)
			same("opened again", true)
			if both[0].log.Says("-") || both[1].log.Says("-") {
				t.Error("the log names a tile")
			}
		})
	}
}
