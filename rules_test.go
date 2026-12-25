package main

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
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

// libraries are the modules that the maintainer allowed, in decision-3. Code imports only these.
var libraries = []string{
	"charm.land/bubbles/v2",
	"charm.land/bubbletea/v2",
	"charm.land/lipgloss/v2",
	"github.com/charmbracelet/harmonica",
}

// needed is what the libraries need themselves. A new version of one may need another: look at it before it goes here.
var needed = []string{
	"github.com/atotto/clipboard",
	"github.com/bits-and-blooms/bitset",
	"github.com/charmbracelet/colorprofile",
	"github.com/charmbracelet/ultraviolet",
	"github.com/charmbracelet/x/ansi",
	"github.com/charmbracelet/x/term",
	"github.com/charmbracelet/x/termios",
	"github.com/charmbracelet/x/windows",
	"github.com/clipperhouse/displaywidth",
	"github.com/clipperhouse/uax29/v2",
	"github.com/lucasb-eyer/go-colorful",
	"github.com/mattn/go-runewidth",
	"github.com/muesli/cancelreader",
	"github.com/rivo/uniseg",
	"github.com/xo/terminfo",
	"golang.org/x/sync",
	"golang.org/x/sys",
}

// module finds the required modules in a go.mod, one on a line, alone or in a block.
var module = regexp.MustCompile(`(?m)^(?:require)?\s*([^\s/]+\.[^\s/]+/\S+) v\S+`)

// strangers gives the modules of a go.mod that nobody allowed, and every replacement of one.
func strangers(mod string) (out []string) {
	for _, m := range module.FindAllStringSubmatch(mod, -1) {
		if !slices.Contains(libraries, m[1]) && !slices.Contains(needed, m[1]) {
			out = append(out, m[1])
		}
	}
	return append(out, regexp.MustCompile(`(?m)^\s*(?:replace\b.*|.*=>.*)`).FindAllString(mod, -1)...)
}

// Invariant 9: outside Go's own library only the modules that were allowed.
func TestInvariant9OnlyAllowedModules(t *testing.T) {
	for mod, want := range map[string]int{
		"module x\n\ngo 1.27\n":                   0,
		"require charm.land/lipgloss/v2 v2.1.1\n": 0,
		"require example.com/a v1.0.0\n":          1,
		"require (\n\tcharm.land/lipgloss/v2 v2.1.1\n\texample.com/a v1.0.0 // indirect\n)": 1,
		"require charm.land/lipgloss v1.0.0\n":                                              1,
		"replace charm.land/lipgloss/v2 => ../lipgloss\n":                                   1,
	} {
		if got := strangers(mod); len(got) != want {
			t.Errorf("%q: found %q", mod, got)
		}
	}
	b, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range strangers(string(b)) {
		t.Errorf("go.mod has %s, which no decision allows", m)
	}
	sources(t, func(p string, text []byte) {
		f, err := parser.ParseFile(token.NewFileSet(), p, text, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range f.Imports {
			name := strings.Trim(i.Path.Value, `"`)
			first, _, _ := strings.Cut(name, "/")
			from := func(m string) bool { return name == m || strings.HasPrefix(name, m+"/") }
			if strings.Contains(first, ".") && !from("github.com/breferrari/lens") && !slices.ContainsFunc(libraries, from) || name == "C" {
				t.Errorf("%s imports %s", p, name)
			}
		}
	})
}

// The log takes only the words of Lens. A text from outside becomes one only by a conversion, and the three that there are
// convert kinds of Lens. The words of the terminal come from the part that talks to it.
func TestNoTextFromOutsideReachesTheLog(t *testing.T) {
	converts := regexp.MustCompile(`record\.Word\(([^)]*)\)`)
	n := 0
	sources(t, func(p string, text []byte) {
		if strings.HasSuffix(p, "_test.go") || strings.HasPrefix(p, "internal/record/") {
			return
		}
		for _, m := range converts.FindAllStringSubmatch(string(text), -1) {
			if strings.HasPrefix(m[1], `"`) {
				continue
			}
			if n++; !slices.Contains([]string{"internal/app/log.go a.Kind", "internal/app/log.go a.Ref.Kind", "internal/app/follow.go e.Kind"}, p+" "+m[1]) {
				t.Errorf("%s makes a word of the log from %s", p, m[1])
			}
		}
		if strings.Contains(string(text), "record.Version(") && !slices.Contains([]string{"internal/app/log.go", "internal/rex/rex.go", "reload.go"}, p) {
			t.Errorf("%s writes a version into the log, and any one word can be one", p)
		}
		if strings.Contains(string(text), "record.Said(") && !strings.HasPrefix(p, "internal/rex/") {
			t.Errorf("%s writes the words of an error into the log", p)
		}
	})
	if n != 3 {
		t.Errorf("found %d conversions, so this test may look for the wrong thing", n)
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
