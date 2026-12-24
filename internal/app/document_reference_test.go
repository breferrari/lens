package app_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/reader"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/tty/ttytest"
	"github.com/breferrari/lens/internal/world/reference"
)

// shelf puts the invented files of the saved screens into a home folder, and gives what reads them. A script stands in
// for bat and prints what bat made of cart.ts, so the colours are bat's and no test needs it.
func shelf(t *testing.T, bat bool) (home string, f reader.Files) {
	t.Helper()
	home = t.TempDir()
	put := func(name, text string, mode os.FileMode) string {
		at := filepath.Join(home, name)
		if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(at, []byte(text), mode); err != nil {
			t.Fatal(err)
		}
		return at
	}
	for name, text := range reference.Shelf() {
		put("shelf/"+name, text, 0o600)
	}
	for name, png := range reference.Album() {
		put("pictures/"+name, png, 0o600)
	}
	// They are PNG already and not too large, so all that a helper has to do is to hand them back.
	f = reader.Files{Home: home, Bat: filepath.Join(home, "bin/bat"), Pictures: &reader.Pictures{Magick: put("bin/magick", "#!/bin/sh\ncat\n", 0o700)}}
	if bat {
		saved := put("colours", reference.Colours, 0o600)
		put("bin/bat", "#!/bin/sh\ncat > /dev/null\ncat '"+saved+"'\n", 0o700)
	}
	return home, f
}

// The bar has a seventh button, and nothing else may differ but what the plan names.
func below(h, w int) reference.Area {
	rows := 4
	if w >= 70 {
		rows = 3
	}
	return reference.Area{Row: h - rows + 1, Col: 1, Rows: rows, Cols: w}
}

// The size of a cell that the stand-in for the terminal gave the prototype.
const cellW, cellH = 9, 19

func check(t *testing.T, name string, f *screen.Frame, leaveOut ...reference.Area) {
	t.Helper()
	out := reference.NewTerminal(f.W, f.H)
	if err := ttytest.Print(out, f); err != nil {
		t.Fatal(err)
	}
	reference.Check(t, name, out.Screen(), append(leaveOut, below(f.H, f.W))...)
}

func TestDocumentsLookLikeThePrototype(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		file     string
		line     int
		bat      bool
		scrolled bool
	}{
		"folder":            {file: "~/shelf"},
		"markdown":          {file: "~/shelf/Plan for the cart.md"},
		"markdown-scrolled": {file: "~/shelf/Plan for the cart.md", scrolled: true},
		"code":              {file: "~/shelf/cart.ts", bat: true},
		"show-titled":       {file: "~/shelf/cart.ts", bat: true},
		"code-line":         {file: "~/shelf/cart.ts", line: 30, bat: true},
		"code-plain":        {file: "~/shelf/cart.ts"},
		"too-big":           {file: "~/shelf/large.txt"},
		"binary":            {file: "~/shelf/data.bin"},
		"picture":           {file: "~/pictures/01 Morning.png"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, f := shelf(t, c.bat)
			d, err := f.Open(t.Context(), core.Ref{Kind: core.RefFile, Name: c.file, Line: c.line}, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, size := range [][2]int{{50, 40}, {104, 44}} {
				w, h := size[0], size[1]
				if name == "show-titled" { // which the loop puts there
					d.Title = "The code of the cart"
				}
				v := screen.View{Doc: &d, Fresh: true, Note: d.Note, CellW: cellW, CellH: cellH}
				got := screen.Draw(v, w, h)
				if c.scrolled {
					v.Fresh, v.Scroll = false, got.Page
					got = screen.Draw(v, w, h)
				}
				var leaveOut []reference.Area
				if name == "code-plain" { // it says why there are no colours, in the line above the bar
					leaveOut = append(leaveOut, reference.Area{Row: below(h, w).Row - 1, Col: 1, Rows: 1, Cols: w})
				}
				check(t, name, got, leaveOut...)
			}
		})
	}
}

// The gallery that the button on Home opens.
func TestTheGalleryLooksLikeThePrototype(t *testing.T) {
	t.Parallel()
	home, f := shelf(t, false)
	d, err := reader.Album{Files: f, Dir: filepath.Join(home, "pictures")}.Open(t.Context(), core.Ref{Kind: core.RefPictures}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range [][2]int{{50, 40}, {104, 44}} {
		check(t, "gallery", screen.Draw(screen.View{Doc: &d, Fresh: true, CellW: cellW, CellH: cellH}, size[0], size[1]))
	}
}

// The end of Home, down to where the button that quits begins. What the prototype has above it comes with other tasks.
func TestTheEndOfHomeLooksLikeThePrototype(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ w, h, rows int }{{50, 100, 10}, {104, 100, 7}} {
		v := screen.View{Earlier: []screen.Earlier{{Page: 2, Title: "cart.ts"}, {Page: 1, Title: "shelf/"}}}
		v.Picture.Pictures.Set(9, nil, time.Now())
		out := reference.NewTerminal(c.w, c.h)
		if err := ttytest.Print(out, screen.Draw(v, c.w, c.h)); err != nil {
			t.Fatal(err)
		}
		want, err := reference.Load("home-end", c.w)
		if err != nil {
			t.Fatal(err)
		}
		if d := reference.Diff(part(t, out.Screen(), "MORE", c.rows), part(t, want, "MORE", c.rows)); d != "" {
			t.Errorf("home-end at %d columns: %s", c.w, d)
		}
	}
}

// The whole way: a session names a file and its line, and a tap opens it.
func TestTheWayToAFileLooksLikeThePrototype(t *testing.T) {
	_, f := shelf(t, true)
	runApp(t, appWith(f), func(p *pane, a *agent, _ *counting) {
		s := session("a", core.Working)
		s.Last = "See ~/shelf/cart.ts:30 for the code."
		a.say(s)
		p.wait(3 * time.Second)
		p.tap(screen.Action{Kind: screen.OpenSession, Session: "a"})
		p.wait(time.Second)
		p.tap(screen.Action{Kind: screen.OpenRef, Ref: core.Ref{Kind: core.RefFile, Name: "~/shelf/cart.ts", Line: 30}})
		p.wait(time.Second)
		check(t, "code-line", p.now())
	})
}

// Invariant 5, up to what the terminal gets: a file full of codes draws letters and nothing else.
func TestInvariant5AFileCannotReachTheTerminal(t *testing.T) {
	t.Parallel()
	home, f := shelf(t, false)
	for name, text := range map[string]string{
		"a.md": "# a\x1b[2J\n\x1b]52;c;aGk=\x07one\u202etwo\u200f \u009b31m`\x1b[5n`\n```\n\x1b[1;1Hthree\n```\n",
		"a.ts": "a\x1b[2J\n\x1b]52;c;aGk=\x07one\u202etwo\u200f \u009b31m\r\x08\x1b[1;1Hthree",
	} {
		if err := os.WriteFile(filepath.Join(home, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		d, err := f.Open(t.Context(), core.Ref{Kind: core.RefFile, Name: "~/" + name}, nil)
		if err != nil {
			t.Fatal(err)
		}
		// This terminal fails on every code that Lens does not write itself, and on what cannot be seen.
		out := reference.NewTerminal(50, 40)
		if err := ttytest.Print(out, screen.Draw(screen.View{Doc: &d}, 50, 40)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		found := false
		for _, l := range out.Screen().Lines() {
			found = found || len(l) > 8 && l[2:8] == "onetwo"
		}
		if !found {
			t.Errorf("%s: the text is gone: %q", name, out.Screen().Lines())
		}
	}
}
