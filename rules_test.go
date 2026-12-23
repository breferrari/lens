package main

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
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
			path := strings.Trim(i.Path.Value, `"`)
			first, _, _ := strings.Cut(path, "/")
			own := path == "github.com/breferrari/lens" || strings.HasPrefix(path, "github.com/breferrari/lens/")
			if strings.Contains(first, ".") && !own || path == "C" {
				t.Errorf("%s imports %s", p, path)
			}
		}
	})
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
