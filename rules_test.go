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

// allowed is who may import whom, by the plan of the first version. Tests may import anything.
var allowed = map[string]string{
	"internal/core":    "",
	"internal/record":  "internal/core",
	"internal/rex":     "internal/core internal/record",
	"internal/claude":  "internal/core",
	"internal/git":     "internal/core",
	"internal/github":  "internal/core",
	"internal/reader":  "internal/core",
	"internal/notes":   "internal/core",
	"internal/screen":  "internal/core",
	"internal/tty":     "internal/screen",
	"internal/control": "internal/core",
	"internal/app":     "internal/core internal/record internal/screen internal/tty internal/control",
	".":                "internal/app internal/claude internal/control internal/core internal/git internal/github internal/notes internal/reader internal/record internal/rex internal/screen internal/tty",

	// for tests and for invent only: no part of Lens is allowed to import them, because none lists them
	"internal/rex/rextest":  "",
	"internal/terminaltest": "internal/core",
	"internal/tty/ttytest":  "internal/screen internal/tty",
	"internal/world":        "internal/rex/rextest",
	"internal/world/invent": "internal/world",

	// for the release workflow and the administrator
	"internal/release":       "",
	"internal/release/sign":  "internal/release",
	"internal/release/setup": "internal/release",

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
