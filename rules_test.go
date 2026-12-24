package main

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// sources calls check for every Go file of this module, with a slash-separated path.
func sources(t *testing.T, check func(path string, text []byte)) {
	t.Helper()
	n := 0
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && p != "." && (strings.HasPrefix(d.Name(), ".") || d.Name() == "testdata") {
			return fs.SkipDir
		}
		if d.IsDir() || filepath.Ext(p) != ".go" {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		n++
		check(filepath.ToSlash(p), b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatal("no Go files found, so nothing was checked")
	}
}

// Invariant 9: no dependencies outside Go's own library.
func TestInvariant9NoDependencies(t *testing.T) {
	b, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	if regexp.MustCompile(`(?m)^\s*require\b`).Match(b) {
		t.Error("go.mod requires a module")
	}
	sources(t, func(p string, text []byte) {
		f, err := parser.ParseFile(token.NewFileSet(), p, text, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range f.Imports {
			name := strings.Trim(i.Path.Value, `"`)
			first, _, _ := strings.Cut(name, "/")
			own := name == "github.com/breferrari/lens" || strings.HasPrefix(name, "github.com/breferrari/lens/")
			if strings.Contains(first, ".") && !own || name == "C" {
				t.Errorf("%s imports %s", p, name)
			}
		}
	})
}

// allowed is who may import whom, by the plan of the first version. Tests may import anything.
var allowed = map[string]string{
	"internal/core":    "",
	"internal/rex":     "internal/core",
	"internal/claude":  "internal/core",
	"internal/git":     "internal/core",
	"internal/github":  "internal/core",
	"internal/reader":  "internal/core",
	"internal/notes":   "internal/core",
	"internal/screen":  "internal/core",
	"internal/tty":     "internal/screen",
	"internal/control": "internal/core",
	"internal/app":     "internal/core internal/screen internal/tty internal/control",
	".":                "internal/app internal/claude internal/control internal/core internal/git internal/github internal/notes internal/reader internal/rex internal/screen internal/tty",

	// for tests and for invent only: no part of Lens is allowed to import them, because none lists them
	"internal/rex/rextest":  "",
	"internal/terminaltest": "internal/core",
	"internal/tty/ttytest":  "",
	"internal/world":        "internal/rex/rextest",
	"internal/world/invent": "internal/world",

	"internal/world/reference":      "",
	"internal/world/reference/save": "internal/rex/rextest internal/world internal/world/reference",
}

func TestPartsImportOnlyWhatThePlanAllows(t *testing.T) {
	seen := map[string]bool{}
	sources(t, func(p string, text []byte) {
		if strings.HasSuffix(p, "_test.go") {
			return
		}
		part := path.Dir(p)
		may, known := allowed[part]
		if !known {
			t.Errorf("%s is a new part; say in rules_test.go what it may import", part)
			return
		}
		seen[part] = true
		f, err := parser.ParseFile(token.NewFileSet(), p, text, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range f.Imports {
			own, ours := strings.CutPrefix(strings.Trim(i.Path.Value, `"`), "github.com/breferrari/lens/")
			if ours && !slices.Contains(strings.Fields(may), own) {
				t.Errorf("%s imports %s, which the plan does not allow", p, own)
			}
		}
	})
	for part := range allowed {
		if !seen[part] {
			t.Errorf("%s is in the table and has no code", part)
		}
	}
}

// Invariant 10: only internal/rex talks to Rex.
func TestInvariant10RexBehindOneLayer(t *testing.T) {
	runsRex := regexp.MustCompile("[\"`]rex[\"`]")
	sources(t, func(p string, text []byte) {
		if strings.HasPrefix(p, "internal/rex/") || p == "rules_test.go" {
			return
		}
		if runsRex.Match(text) || strings.Contains(string(text), "REX_") {
			t.Errorf("%s talks to Rex directly; go through internal/rex", p)
		}
	})
}
