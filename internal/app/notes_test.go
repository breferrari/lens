package app_test

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/notes"
	"github.com/breferrari/lens/internal/tty/ttytest"
	"github.com/breferrari/lens/internal/world/reference"
)

func note(name string) core.Ref { return core.Ref{Kind: core.RefNote, Name: name} }

// notesIn puts two notes into a home folder, and a stand-in for qmd that finds both. Its answer is the one that the
// prototype's screen was saved with.
func notesIn(t *testing.T, home string, files core.Opener) notes.Folder {
	t.Helper()
	f := notes.Folder{Dir: filepath.Join(home, "notes"), Index: "invented", Command: filepath.Join(home, "bin/qmd"), Files: files}
	for name, text := range map[string]string{
		"notes/Carts expire after thirty days.md": "# Carts expire after thirty days\n",
		"notes/Guest carts.md":                    "# Guest carts\nThey live in the browser.\n",
		"bin/qmd": `#!/bin/sh
cat <<'JSON'
[{"title":"Carts expire after thirty days","snippet":"@@ -1,3 @@\nA cart that nobody opens is removed after thirty days."},{"title":"Guest carts","snippet":"A guest cart lives in the browser until somebody signs in."}]
JSON
`,
	} {
		at := filepath.Join(home, name)
		if err := errors.Join(os.MkdirAll(filepath.Dir(at), 0o700), os.WriteFile(at, []byte(text), 0o700)); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func with(f notes.Folder, others map[core.RefKind]core.Opener) app.App {
	openers := map[core.RefKind]core.Opener{core.RefNote: f, core.RefSearch: f}
	maps.Copy(openers, others)
	return app.App{Openers: openers, Folders: []string{f.Dir}}
}

// said runs Lens with a session that said something, and opens its page.
func said(t *testing.T, a app.App, text string, test func(p *pane)) {
	t.Helper()
	runApp(t, a, func(p *pane, ag *agent, _ *counting) {
		s := session("a", core.Working)
		s.Last = text
		ag.say(s)
		p.wait(3 * time.Second)
		p.tap(openA)
		p.wait(time.Second)
		test(p)
	})
}

// The whole way, by taps: a name that is no note, the notes that have its words, one of them, and back.
func TestANameThatIsNoNoteListsTheNotesAsInThePrototype(t *testing.T) {
	t.Parallel()
	home, files := shelf(t, false)
	f := notesIn(t, home, files)
	said(t, with(f, map[core.RefKind]core.Opener{core.RefFile: files}), "And [[how long carts are kept]] says why.", func(p *pane) {
		for _, w := range [][2]int{{50, 40}, {104, 44}} {
			p.resize(w[0], taller(w[0], w[1]), 0, 0)
			p.key("h")
			p.wait(time.Second)
			p.tap(openA)
			p.wait(time.Second)
			p.tap(openThis(note("how long carts are kept")))
			p.wait(time.Second)
			check(t, "notes-found", cut(p.now(), w[1]))
		}
		p.tap(openRef(filepath.Join(home, "notes/Guest carts.md")))
		p.wait(time.Second)
		p.shows("Guest carts  ~/notes/Guest carts.md", "They live in the browser.")
		p.key("left")
		p.wait(time.Second)
		p.shows("in your notes")
		p.hides("again")
	})
}

func TestANameInATextOpensTheNote(t *testing.T) {
	t.Parallel()
	home, files := shelf(t, false)
	f := notesIn(t, home, files)
	all := map[core.RefKind]core.Opener{core.RefFile: files}
	said(t, with(f, all), "See [[guest carts|the guests]].", func(p *pane) {
		p.tap(openThis(note("guest carts")))
		p.wait(time.Second)
		p.shows("They live in the browser.")
	})
	// A file may stand between the brackets too, as in the prototype.
	said(t, with(f, all), "See [[shelf/cart.ts]] and [[~/shelf/cart.ts]].", func(p *pane) {
		p.tap(openThis(note("~/shelf/cart.ts")))
		p.wait(time.Second)
		p.shows("cart.ts  ~/shelf/cart.ts")
	})
}

// What looks like something to open and is not there is searched for too, and so is what Lens cannot open.
func TestWhatIsNothingToOpenIsSearchedFor(t *testing.T) {
	t.Parallel()
	home, files := shelf(t, false)
	w, openers := projects(t)
	f := notesIn(t, home, files)
	openers[core.RefFile] = files
	for text, r := range map[string]core.Ref{
		"none.md":                file("none.md"),
		"#4711":                  number("#4711"),
		"abcdef0123":             {Kind: core.RefCommit, Name: "abcdef0123"},
		"https://example.com/a?": {Kind: core.RefSearch, Name: "https://example.com/a?"},
	} {
		a := with(f, openers)
		inProjects(t, w, a.Openers, "See "+text, func(p *pane) {
			p.tap(openThis(r))
			p.wait(time.Second)
			p.shows("in your notes", "Guest carts")
		})
	}
	// The name of a note wins over a search.
	said(t, with(f, openers), "It is in carts.md", func(p *pane) {
		if err := os.WriteFile(filepath.Join(f.Dir, "sub.md"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := errors.Join(os.Mkdir(filepath.Join(f.Dir, "sub"), 0o700), os.WriteFile(filepath.Join(f.Dir, "sub/carts.md"), []byte("Deep down."), 0o600)); err != nil {
			t.Fatal(err)
		}
		p.tap(openThis(file("carts.md")))
		p.wait(time.Second)
		p.shows("Deep down.")
	})
}

// A page that is gone must not turn into a search when the user comes back to it.
func TestAPageThatIsGoneIsNotSearchedFor(t *testing.T) {
	t.Parallel()
	home, files := shelf(t, false)
	f := notesIn(t, home, files)
	said(t, with(f, map[core.RefKind]core.Opener{core.RefFile: files}), "See [[Guest carts]].", func(p *pane) {
		p.tap(openThis(note("Guest carts")))
		p.wait(time.Second)
		p.key("h")
		if err := os.Remove(filepath.Join(f.Dir, "Guest carts.md")); err != nil {
			t.Fatal(err)
		}
		p.key("right")
		p.wait(time.Second)
		p.shows("Could not be read again: it is gone", "They live in the browser.")
	})
}

func TestWithoutTheSettingsNotesAreNotMentioned(t *testing.T) {
	t.Parallel()
	home, files := shelf(t, false)
	all := map[core.RefKind]core.Opener{core.RefFile: files}
	said(t, with(notes.Folder{Files: files}, all), "See [[Guest carts]].", func(p *pane) {
		p.tap(openThis(note("Guest carts")))
		p.wait(time.Second)
		p.shows("nothing found for Guest carts")
	})
	named := notesIn(t, home, files)
	named.Index = ""
	said(t, with(named, all), "See none.md.", func(p *pane) {
		p.tap(openRef("none.md"))
		p.wait(time.Second)
		p.shows("nothing found for none.md")
	})
}

// Invariant 8, up to the screen, where each reason has to fit at 50 columns.
func TestInvariant8LensSaysThatItCouldNotLookInTheNotes(t *testing.T) {
	t.Parallel()
	home, files := shelf(t, false)
	good := notesIn(t, home, files)
	noQmd, noFolder := good, good
	noQmd.Command = "qmd-that-is-nowhere"
	noFolder.Dir = filepath.Join(home, "nowhere")
	for want, f := range map[string]notes.Folder{
		"could not search the notes: qmd is not installed": noQmd,
		"could not read the notes: LENS_NOTES: no folder":  noFolder,
	} {
		said(t, with(f, map[core.RefKind]core.Opener{core.RefFile: files}), "See none.md or [[how long carts are kept]].", func(p *pane) {
			for _, r := range []core.Ref{file("none.md"), note("how long carts are kept")} {
				p.tap(openThis(r))
				p.wait(time.Second)
				p.shows("See none.md", want)
			}
			if f.Dir == good.Dir { // what needs no qmd works without it
				p.hides("Guest")
			}
		})
	}
	said(t, with(noQmd, map[core.RefKind]core.Opener{core.RefFile: files}), "See [[Guest carts]].", func(p *pane) {
		p.tap(openThis(note("Guest carts")))
		p.wait(time.Second)
		p.shows("They live in the browser.")
		p.hides("qmd")
	})
}

// Invariant 5, up to what the terminal gets.
func TestInvariant5ANoteCannotReachTheTerminal(t *testing.T) {
	t.Parallel()
	home, files := shelf(t, false)
	f := notesIn(t, home, files)
	const bad = "\x1b[2J\x1b]52;c;aGk=\x07one\u202etwo"
	if err := errors.Join(
		os.WriteFile(filepath.Join(f.Dir, bad+".md"), []byte(bad), 0o600),
		os.WriteFile(f.Command, []byte("#!/bin/sh\ncat <<'JSON'\n"+`[{"title":"\u001b[2J\u001b]52;c;aGk=\u0007one\u202etwo","snippet":"\u001b[2J\u001b]52;c;aGk=\u0007three\u202efour \u009b31m\r\b"}]`+"\nJSON\n"), 0o700),
	); err != nil {
		t.Fatal(err)
	}
	said(t, with(f, map[core.RefKind]core.Opener{core.RefFile: files}), "See [[something else]].", func(p *pane) {
		p.tap(openThis(note("something else")))
		p.wait(time.Second)
		p.shows("onetwo", "threefour")
		p.prints() // fails on every code that Lens does not write itself
		p.key("1")
		p.wait(time.Second)
		p.shows("onetwo  ~/notes/")
		p.prints()
	})
}

func (p *pane) prints() {
	p.t.Helper()
	f := p.now()
	if err := ttytest.Print(reference.NewTerminal(f.W, f.H), f); err != nil {
		p.t.Error(err)
	}
}
