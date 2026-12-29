package kept

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/infrastructure/gamefiles"
	"remarkablepro-common/testkit"

	"inkdomino/internal/application"
	"inkdomino/internal/application/sample"
)

func seven() uint64 { return 7 }

// run is the app on files, which a test may end at any moment by opening another on them.
type run struct {
	t      *testing.T
	folder string
	log    testkit.Log
	*sample.Kit
}

func opened(t *testing.T, folder string) *run {
	r := &run{t: t, folder: folder, Kit: sample.New()}
	r.killed()
	return r
}

func (r *run) killed() {
	r.Desk = application.Open(In(r.folder, r.Clock.Now, seven, &r.log))
	r.On = r.Desk
}

// texts are the actions of the only match there is, read from its file.
func (r *run) texts() []string {
	r.t.Helper()
	games, err := gamefiles.In[application.Set](r.folder, formats.Games, application.Check).Games()
	if err != nil || len(games) == 0 {
		r.t.Fatal(len(games), err)
	}
	return games[len(games)-1].Texts()
}

// FR-007, FR-009, FR-028 and FR-029: the app is ended after every action of a match of each game and opened again; it
// stands as it would have, with the hand covered.
func TestEndedAtEveryAction(t *testing.T) {
	t.Parallel()
	const steps = 60
	for game := range 5 {
		plain := sample.From(7)
		plain.Starts(game)
		plain.Goes(steps)
		texts := plain.Last().Texts()
		r := opened(t, t.TempDir())
		r.Starts(game)
		for i, text := range texts {
			r.killed()
			if r.Page() != gamedesk.Play {
				t.Fatalf("game %d opens at page %v", game, r.Page())
			}
			if r.Kind() == application.Playing && r.Table().Hand.Title == "" {
				t.Fatalf("game %d opens after %d actions with a hand in view", game, i)
			}
			r.Acts(text)
			if got := r.texts(); !slices.Equal(got, texts[:i+1]) {
				t.Fatalf("game %d after %d actions: %q", game, i+1, got)
			}
		}
	}
}

// copied is a folder that holds what a release kept.
func copied(t *testing.T, release string) string {
	t.Helper()
	to := t.TempDir()
	if err := os.CopyFS(to, os.DirFS(filepath.Join("testdata", release))); err != nil {
		t.Fatal(err)
	}
	return to
}

// NFR-DATA-002: what each release kept opens in this one.
func TestFilesOfEveryRelease(t *testing.T) {
	t.Parallel()
	releases, err := os.ReadDir("testdata")
	if err != nil || len(releases) == 0 {
		t.Fatal(len(releases), err)
	}
	for _, release := range releases {
		r := opened(t, copied(t, release.Name()))
		if r.Page() != gamedesk.Play || r.Note() != "" || r.Table().Info != "Draw, deal 1, to 100" || len(r.texts()) != 6 {
			t.Errorf("%s opens at page %v, saying %q", release.Name(), r.Page(), r.Note())
		}
		if r.Do(gamedesk.GoHome, 0); r.Front().Games != "2 kept" {
			t.Errorf("%s has %s", release.Name(), r.Front().Games)
		}
	}
}

// FR-010: a file that is damaged or tells of what the rules do not allow is set aside, not lost.
func TestADamagedFile(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		file string
		harm func(string) string
	}{
		{gamefiles.StateFile, func(s string) string { return s[:min(100, len(s)-1)] }},
		{"games/2.json", func(s string) string { return s[:100] }},
		{"games/2.json", func(s string) string { return strings.Replace(s, `"Number":`, `"Number":1`, 1) }},
		{"games/2.json", func(s string) string { return strings.Replace(s, `"Text":"lead `, `"Text":"lead 9-`, 1) }},
	} {
		folder := copied(t, "1.0.0")
		at := filepath.Join(folder, filepath.FromSlash(c.file))
		body, err := os.ReadFile(at)
		if err != nil {
			t.Fatal(err)
		}
		harmed := c.harm(string(body))
		if harmed == string(body) {
			t.Fatalf("%s was not harmed", c.file)
		}
		if err := os.WriteFile(at, []byte(harmed), 0o600); err != nil {
			t.Fatal(err)
		}
		r := opened(t, folder)
		if r.Page() != gamedesk.Front || r.Note() == "" {
			t.Errorf("%s: page %v, saying %q", c.file, r.Page(), r.Note())
		}
		beside, err := filepath.Glob(at + "*")
		kept := false
		for _, b := range beside {
			body, readErr := os.ReadFile(b)
			kept = kept || readErr == nil && string(body) == harmed
		}
		if err != nil || !kept {
			t.Errorf("%s was not kept: %q, %v", c.file, beside, err)
		}
	}
}

// NFR-LOG-001: no player's name reaches the log.
func TestTheLogNamesNobody(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	r := opened(t, folder)
	if err := os.WriteFile(filepath.Join(folder, gamefiles.StateFile), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	r.killed()
	if !r.log.Says("remembered") || r.log.Says("Player") {
		t.Error("the log does not say what happened, else it names a player")
	}
}
