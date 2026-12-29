package structural

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/archtest"
)

var (
	// trade matches tile games sold under a name of their own, however they are spaced.
	trade = regexp.MustCompile(`(?i)tri[\s._-]?omino(?:e?s)?\b|rumm[i]kub|bend[o]mino|kingd[o]mino|qw[i]rkle`)
	// told are the kinds of file whose words are read; of any other only its name is.
	told = []string{"", ".go", ".md", ".json", ".html", ".css", ".txt", ".svg", ".xml", ".ps1", ".sh", ".py", ".mod"}
	// row is the number of a rule at the head of a row of RULES.md; named is one or a run of them in a comment.
	row   = regexp.MustCompile(`(?m)^\| ([A-Z])([0-9]+) \|`)
	named = regexp.MustCompile(`\b([A-Z])([0-9]+)(?: to [A-Z]([0-9]+))?\b`)
	// random are the packages that chance comes from; one file may ask the system for it.
	random = regexp.MustCompile(`"(?:crypto/rand|math/rand(?:/v2)?)"`)
)

const (
	book   = "RULES.md"
	dealer = "cmd/inkdomino/main.go"
)

// each reads every file of the tree that is not git's or built.
func each(root fs.FS, do func(path, text string)) error {
	return fs.WalkDir(root, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "build" {
				return fs.SkipDir
			}
			return nil
		}
		var body []byte
		if slices.Contains(told, filepath.Ext(path)) {
			if body, err = fs.ReadFile(root, path); err != nil {
				return err
			}
		}
		do(path, string(body))
		return nil
	})
}

// traded are the files that name a game as it is sold.
func traded(root fs.FS) (out []string, err error) {
	err = each(root, func(path, text string) {
		if trade.MatchString(path) || trade.MatchString(text) {
			out = append(out, path)
		}
	})
	return out, err
}

// chancy are the files that ask for chance and are not the one that may.
func chancy(root fs.FS) (out []string, err error) {
	err = each(root, func(path, text string) {
		if strings.HasSuffix(path, ".go") && path != dealer && random.MatchString(text) {
			out = append(out, path)
		}
	})
	return out, err
}

// untested are the rules of RULES.md that no comment of a test names.
func untested(root fs.FS) (out []string, err error) {
	rules, err := fs.ReadFile(root, book)
	if err != nil {
		return nil, err
	}
	has := map[string]bool{}
	err = each(root, func(path, text string) {
		if !strings.HasSuffix(path, "_test.go") {
			return
		}
		for line := range strings.Lines(text) {
			_, comment, ok := strings.Cut(line, "//")
			if !ok {
				continue
			}
			for _, m := range named.FindAllStringSubmatch(comment, -1) {
				from, _ := strconv.Atoi(m[2])
				to, _ := strconv.Atoi(m[3])
				for n := from; n <= max(from, to); n++ {
					has[fmt.Sprint(m[1], n)] = true
				}
			}
		}
	})
	for _, m := range row.FindAllStringSubmatch(string(rules), -1) {
		if r := m[1] + m[2]; !has[r] {
			out = append(out, r)
		}
	}
	return out, err
}

func clean(t *testing.T, of func(fs.FS) ([]string, error)) {
	t.Helper()
	found, err := of(os.DirFS(filepath.Join("..", "..")))
	if err != nil || len(found) != 0 {
		t.Errorf("found %q, %v", found, err)
	}
}

// Section 4.1 of REQUIREMENTS.md.
func TestNoTradeName(t *testing.T) {
	t.Parallel()
	clean(t, traded)
}

// FR-026.
func TestOneSourceOfChance(t *testing.T) {
	t.Parallel()
	clean(t, chancy)
}

// NFR-RULES-001.
func TestEveryRuleHasATest(t *testing.T) {
	t.Parallel()
	clean(t, untested)
}

// NFR-NET-001.
func TestNoNetwork(t *testing.T) {
	t.Parallel()
	archtest.Offline(t, filepath.Join("..", ".."), "./cmd/inkdomino")
}

// Each guard finds what is planted for it.
func TestTheGuardsBite(t *testing.T) {
	t.Parallel()
	sold, asks := "Rummi"+"kub", "import \"math/"+"rand\"\n"
	two := "| No. |\n|---|\n| X1 | One |\n| X2 | Two |\n| X3 | Three |\n"
	for name, c := range map[string]struct {
		of    func(fs.FS) ([]string, error)
		files map[string]string
		want  []string
	}{
		"a trade name":        {traded, map[string]string{"README.md": "Like " + sold + "."}, []string{"README.md"}},
		"a file named so":     {traded, map[string]string{"docs/" + sold + ".png": ""}, []string{"docs/" + sold + ".png"}},
		"the common name":     {traded, map[string]string{"README.md": "Dominoes and InkDomino."}, nil},
		"another chance":      {chancy, map[string]string{"internal/a.go": asks}, []string{"internal/a.go"}},
		"the one that may":    {chancy, map[string]string{dealer: asks}, nil},
		"a rule without test": {untested, map[string]string{book: two, "a_test.go": "// Rule X1.\nvar x = `X2`\n"}, []string{"X2", "X3"}},
		"a run of rules":      {untested, map[string]string{book: two, "a_test.go": "// Rules X1 to X3.\n"}, nil},
		"named elsewhere":     {untested, map[string]string{book: two, "a.go": "// X1 to X3\n"}, []string{"X1", "X2", "X3"}},
	} {
		dir := t.TempDir()
		for path, text := range c.files {
			at := filepath.Join(dir, filepath.FromSlash(path))
			if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(at, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if found, err := c.of(os.DirFS(dir)); err != nil || !slices.Equal(found, c.want) {
			t.Errorf("%s: %q, %v", name, found, err)
		}
	}
}
