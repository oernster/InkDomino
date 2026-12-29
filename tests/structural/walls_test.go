package structural

import (
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"inkdomino/internal/domain/seen"
)

// The packages that hold or make the real hands. No opponent may reach one, directly or through another.
var hidden = []string{module + "internal/domain/domino", module + "internal/domain/dealing"}

// sealed lists where a type could lead to something that is not a plain value or to a type that holds the table.
func sealed(t reflect.Type, at string) (bad []string) {
	if slices.Contains(hidden, t.PkgPath()) {
		bad = append(bad, at+" is a "+t.String())
	}
	switch t.Kind() {
	case reflect.Struct:
		for f := range t.Fields() {
			bad = append(bad, sealed(f.Type, at+"."+f.Name)...)
		}
	case reflect.Slice, reflect.Array:
		bad = append(bad, sealed(t.Elem(), at+"[]")...)
	case reflect.Pointer, reflect.Func, reflect.Interface, reflect.Chan, reflect.Map, reflect.UnsafePointer, reflect.Uintptr:
		bad = append(bad, at+" is a "+t.Kind().String())
	}
	return bad
}

// FR-110, the first wall.
func TestAnObservationIsPlain(t *testing.T) {
	t.Parallel()
	if bad := sealed(reflect.TypeFor[seen.Observation](), "Observation"); len(bad) != 0 {
		t.Errorf("an observation is more than plain values: %q", bad)
	}
	type planted struct {
		Seat  int
		Table []struct{ Hands *int }
		Ask   func()
		Said  map[string]any
	}
	want := []string{"planted.Table[].Hands is a ptr", "planted.Ask is a func", "planted.Said is a map"}
	if bad := sealed(reflect.TypeFor[planted](), "planted"); !slices.Equal(bad, want) {
		t.Errorf("of what was planted %q is found", bad)
	}
}

// reaches are the packages of a list that hold the real hands or lie outside the domain and the language.
func reaches(list string) (out []string) {
	for p := range strings.FieldsSeq(list) {
		own := strings.HasPrefix(p, module) || strings.HasPrefix(p, "remarkablepro-common/")
		if slices.Contains(hidden, p) || own && !strings.HasPrefix(p, module+"internal/domain/") {
			out = append(out, p)
		}
	}
	return out
}

// FR-111, the second wall.
func TestWhatOpponentsImport(t *testing.T) {
	t.Parallel()
	list := exec.Command("go", "list", "-deps", "./internal/domain/opponent")
	list.Dir = filepath.Join("..", "..")
	out, err := list.Output()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), module+"internal/domain/belief") {
		t.Fatalf("the list is %q", out)
	}
	if bad := reaches(string(out)); len(bad) != 0 {
		t.Errorf("the opponents reach %q", bad)
	}
	planted := "fmt\n" + hidden[0] + "\n" + module + "internal/domain/line\n" + module + "internal/infrastructure/kept\nremarkablepro-common/infrastructure/log\n"
	if bad := reaches(planted); len(bad) != 3 {
		t.Errorf("of what was planted %q is found", bad)
	}
}
