package app_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/claude"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/git"
	"github.com/breferrari/lens/internal/github"
	"github.com/breferrari/lens/internal/reader"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/rex/rextest"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/tty/ttytest"
	"github.com/breferrari/lens/internal/world"
	"github.com/breferrari/lens/internal/world/reference"
)

// spy keeps what each kind of opener was asked for.
type spy struct {
	core.Opener
	mu    *sync.Mutex
	asked *[]core.Ref
}

func (s spy) Open(ctx context.Context, r core.Ref, folders []string) (core.Document, error) {
	s.mu.Lock()
	*s.asked = append(*s.asked, r)
	s.mu.Unlock()
	return s.Opener.Open(ctx, r, folders)
}

// other is what happens in the panes beside Lens.
type other struct {
	*telling
	mu    sync.Mutex
	asked []core.Ref
}

func (o *other) hears(kind core.EventKind, pane core.PaneID, text string) {
	o.news <- core.Event{Kind: kind, Pane: pane, Group: "s1", Text: core.NewCopied(text)}
	synctest.Wait()
}

// follows runs Lens in the invented world. The panes of docs-site, storefront and shop-api are in its session.
func follows(t *testing.T, change func(*app.App), test func(p *pane, o *other, a *agent, w *world.World)) {
	t.Helper()
	w, openers := projects(t)
	files := openers[core.RefFile].(reader.Files)
	vault := notesIn(t, w.Home, files)
	openers[core.RefNote], openers[core.RefSearch] = vault, vault
	hub := openers[core.RefIssue].(github.Client)
	o := &other{telling: &telling{}}
	for k, x := range openers {
		openers[k] = spy{x, &o.mu, &o.asked}
	}
	with := app.App{
		Openers: openers, Folders: []string{vault.Dir, hub.Code}, PID: 99,
		Known: app.Known{File: files.Find, Commits: git.Repos{Env: w.Env()}.Commits, Project: hub.Project, Notes: vault.Names},
	}
	if change != nil {
		change(&with)
	}
	synctest.Test(t, func(t *testing.T) {
		p, a := &pane{t: t, w: 50, h: 40}, &agent{}
		a.say(session("a", core.Working))
		o.news, o.fail = make(chan core.Event), make(chan error)
		o.List = []core.Pane{{ID: "mine", PIDs: []int{99}, Group: "s1"}, {ID: "elsewhere", Group: "s2", Label: "play"}}
		for i, f := range folders(w, "docs-site", "storefront", "shop-api") {
			o.List = append(o.List, core.Pane{ID: core.PaneID([]string{"docs", "store", "shop"}[i]), Folder: f, Group: "s1"})
		}
		ctx, stop := context.WithCancel(t.Context())
		ended := make(chan error, 1)
		with.Terminal, with.Agent, with.Options, with.Still = o, a, p.options(), true
		go func() { ended <- with.Run(ctx) }()
		defer func() {
			stop()
			if err := <-ended; err != nil {
				t.Error(err)
			}
		}()
		time.Sleep(3 * time.Second)
		synctest.Wait()
		test(p, o, a, w)
	})
}

func TestWhatIsCopiedElsewhereOpens(t *testing.T) {
	t.Parallel()
	w, _ := projects(t)
	commit := lastCommit(t, w, "docs-site").Name // the same in every invented world
	follows(t, nil, func(p *pane, o *other, _ *agent, w *world.World) {
		for _, c := range []struct {
			kind       core.EventKind
			pane, text string
			want       []string
		}{
			{core.TextCopied, "shop", "acme/shop-api#42", []string{"fix: keep the cart"}},
			{core.TextSelected, "docs", " (shop-api #42), ", []string{"fix: keep the cart"}},
			{core.TextSelected, "docs", "shop-api#42", []string{"fix: keep the cart"}},
			{core.TextSelected, "docs", "It is in acme/shop-api#42, I think.", []string{"fix: keep the cart"}},
			{core.LinkClicked, "docs", "https://github.com/acme/shop-api/pull/42#issuecomment-1", []string{"fix: keep the cart"}},
			{core.TextCopied, "docs", "github.com/acme/shop-api/pull/42", []string{"fix: keep the cart"}},
			{core.TextSelected, "store", "src/search.ts:1:7", []string{"search.ts:1  ~/dev/storefront/src/search.ts\n", "storefront/src"}}, // of the pane it came from
			{core.TextSelected, "docs", "`src/search.ts`", []string{"search.ts\n", "docs-site/src"}},
			{core.TextSelected, "docs", "~/dev/shop-api", []string{"shop-api/  ~/dev/shop-api\n"}},
			{core.TextSelected, "store", commit, []string{"commit in storefront"}},
			{core.TextSelected, "docs", "[[guest carts|the guests]]", []string{"They live in the browser."}},
			{core.TextSelected, "docs", "Carts expire after\n   thirty days", []string{"Carts expire after thirty days\n  ~/notes"}},
			{core.TextSelected, "docs", "how long carts are kept", []string{`"how long carts are kept"`, "in your notes", "Guest carts"}},
			{core.LinkClicked, "docs", "https://example.com/carts", []string{"in your notes"}},
		} {
			p.key("h")
			p.wait(2 * time.Second)
			o.hears(c.kind, core.PaneID(c.pane), c.text)
			p.wait(2 * time.Second)
			before := t.Failed()
			if p.shows(c.want...); t.Failed() && !before {
				t.Fatalf("after %q", c.text)
			}
		}
		p.key("left")
		p.shows("SESSIONS") // it was opened from Home
	})
}

func TestOnlyPanesOfTheSameSessionAreFollowed(t *testing.T) {
	t.Parallel()
	follows(t, nil, func(p *pane, o *other, _ *agent, _ *world.World) {
		o.hears(core.TextSelected, "mine", "~/dev/shop-api")
		o.news <- core.Event{Kind: core.TextSelected, Pane: "elsewhere", Group: "s2", Text: core.NewCopied("~/dev/shop-api")}
		p.wait(2 * time.Second)
		p.shows("SESSIONS")
		p.hides("last heard")
		o.hears(core.TextSelected, "opened just now", "~/dev/shop-api") // Lens has not seen that pane yet
		p.wait(2 * time.Second)
		p.shows("shop-api/  ~/dev/shop-api\n")
	})
	follows(t, func(a *app.App) { a.Watch = "play" }, func(p *pane, o *other, _ *agent, _ *world.World) {
		o.hears(core.TextSelected, "docs", "~/dev/shop-api")
		p.wait(2 * time.Second)
		p.shows("SESSIONS")
		o.news <- core.Event{Kind: core.TextSelected, Pane: "elsewhere", Group: "s2", Text: core.NewCopied("~/dev/shop-api")}
		p.wait(2 * time.Second)
		p.shows("shop-api/  ~/dev/shop-api\n")
	})
}

func TestFollowCanBeTurnedOff(t *testing.T) {
	t.Parallel()
	toggle := screen.Action{Kind: screen.ToggleFollow}
	follows(t, nil, func(p *pane, o *other, _ *agent, _ *world.World) {
		lit := func() bool { // it does not look like Zoom, which is off
			f := p.now()
			i := slices.IndexFunc(f.Taps, func(b screen.Tap) bool { return b.Do == toggle })
			full := slices.IndexFunc(f.Taps, func(b screen.Tap) bool { return b.Do.Kind == screen.FillWindow })
			return f.Rows[f.Taps[i].Y][f.Taps[i].X+1] != f.Rows[f.Taps[full].Y][f.Taps[full].X+1] // the rule over it
		}
		if !lit() {
			t.Error("Follow starts on, and does not look so")
		}
		p.tap(toggle)
		p.shows("Follow is off: what you copy opens nothing here")
		if lit() {
			t.Error("Follow is off, and looks on")
		}
		o.hears(core.TextCopied, "docs", "~/dev/shop-api")
		p.wait(2 * time.Second)
		p.shows("SESSIONS")
		p.key("h")
		p.shows("last heard: copy, 14 characters")
		p.key("p")
		p.shows("Follow is on: what you copy elsewhere opens here")
		o.hears(core.TextCopied, "docs", "~/dev/shop-api ")
		p.wait(2 * time.Second)
		p.shows("shop-api/  ~/dev/shop-api\n")
	})
}

// Rex tells of one selection twice, and a second copy wins over the first.
func TestTheLastCopyWins(t *testing.T) {
	t.Parallel()
	l := &library{docs: map[string]core.Document{}, errs: map[string]error{}}
	l.set("one.md", nil, "This is one.")
	l.set("two.md", nil, "This is two.")
	follows(t, func(a *app.App) { a.Openers = map[core.RefKind]core.Opener{core.RefFile: l} }, func(p *pane, o *other, _ *agent, _ *world.World) {
		o.hears(core.TextSelected, "docs", "slow.md")
		p.shows("looking…")
		o.hears(core.TextSelected, "docs", "one.md")
		time.Sleep(500 * time.Millisecond)
		o.hears(core.TextSelected, "docs", "two.md")
		p.wait(3 * time.Second)
		p.shows("This is two.")
		o.hears(core.TextSelected, "docs", "one.md")
		o.hears(core.TextCopied, "docs", "one.md")
		p.wait(3 * time.Second)
		p.shows("This is one.")
		p.key("left")
		p.wait(3 * time.Second)
		p.shows("This is two.") // so it was opened once
	})
}

// Invariant 6: what leads to nothing is not on any screen, is not asked of GitHub, and is in no error either.
func TestInvariant6WhatLeadsToNothingIsNotShownAndStaysHere(t *testing.T) {
	t.Parallel()
	secrets := []string{
		"hunter2", "correct horse battery staple", "x/y.z", "Tr0ub4dor&3", "pw=ab/cd#12", "S3cr3t!acme/shop#42x", "a#42", "\x1b[31msecret\x07 é",
		"https://user:hunter2@example.com/a#42", "deadbeef00", "~/hunter2.txt", strings.Repeat("hunter2 ", 60),
	}
	for _, fail := range []bool{false, true} {
		change := func(a *app.App) {
			for k, x := range a.Openers {
				s := x.(spy)
				s.Opener = nothing{fail}
				a.Openers[k] = s
			}
		}
		follows(t, change, func(p *pane, o *other, _ *agent, _ *world.World) {
			for _, secret := range secrets {
				o.hears(core.TextSelected, "docs", secret)
				for range 5 {
					time.Sleep(300 * time.Millisecond)
					clean := core.Readable(secret)
					for _, piece := range append(strings.Fields(clean), clean) {
						if len(piece) > 2 {
							p.hides(piece)
						}
					}
				}
				n := core.NewCopied(secret).String()
				if p.shows("selection, " + n); !strings.Contains(p.now().String(), "nothing found for that selection, "+n) && !fail {
					t.Errorf("it does not say that it found nothing:\n%s", p.now())
				}
				p.key("h")
				p.shows("last heard: selection, " + n)
			}
			for _, r := range o.asked {
				if r.Kind == core.RefIssue {
					t.Errorf("GitHub was asked for %q", r.Name)
				}
			}
		})
	}
	// Of a text that names an issue, only that goes out.
	follows(t, nil, func(p *pane, o *other, _ *agent, _ *world.World) {
		o.hears(core.TextSelected, "docs", "hunter2 is for #4711")
		p.wait(2 * time.Second)
		if want := number("#4711"); o.asked[0] != want {
			t.Errorf("GitHub was asked for %v", o.asked[0])
		}
	})
}

// nothing finds nothing, or fails with an error that names what it was asked for.
type nothing struct{ fails bool }

func (n nothing) Open(_ context.Context, r core.Ref, _ []string) (core.Document, error) {
	if n.fails {
		return core.Document{}, fmt.Errorf("no answer about %s", r)
	}
	return core.Document{}, os.ErrNotExist
}

// Invariant 8: not being able to look is not the same as nothing.
func TestInvariant8AFailedLookIsNotNothing(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]string{
		"#4711": "GitHub gave no answer: selection, 5 characters", "a/b.c": "it could not be read: selection, 5 characters",
		"a bc d": "notes not searched: selection, 6 characters",
	} {
		change := func(a *app.App) { a.Openers = map[core.RefKind]core.Opener{} }
		follows(t, func(a *app.App) {
			change(a)
			for _, k := range []core.RefKind{core.RefIssue, core.RefFile, core.RefCommit, core.RefSearch} {
				a.Openers[k] = nothing{true}
			}
		}, func(p *pane, o *other, _ *agent, _ *world.World) {
			o.hears(core.TextSelected, "docs", text)
			p.wait(time.Second)
			p.shows(want)
		})
	}
}

// Invariant 5: what was copied can be shown as the title of what was found, and in no other place.
func TestInvariant5ACopyCannotReachTheTerminal(t *testing.T) {
	t.Parallel()
	follows(t, nil, func(p *pane, o *other, _ *agent, _ *world.World) {
		o.hears(core.TextSelected, "docs", "how \x1b[2J\x1b]52;c;aGk=\x07long\u202e carts\u009b are \x00kept; $(touch x)")
		p.wait(2 * time.Second)
		p.shows(`"how long carts are kept touch x"`, "in your notes")
		p.prints() // fails on every code that Lens does not write itself
	})
}

// spoken is the stand-in for Rex, where a test says what is copied.
type spoken struct {
	rex.Terminal
	news chan core.Event
}

func (s spoken) Events(ctx context.Context, to func(core.Event)) error {
	for {
		select {
		case e := <-s.news:
			to(e)
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// answers runs Lens beside a session that has something to answer.
func answers(t *testing.T, kind world.Kind, test func(p *pane, copies func(string))) {
	t.Helper()
	w, err := world.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if err := w.Show("storefront", kind); err != nil {
		t.Fatal(err)
	}
	term := rex.Terminal{Command: filepath.Join(w.Bin, rextest.Name), Env: w.Env()}
	panes, err := term.Panes(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		p, news := &pane{t: t, w: 50, h: 40}, make(chan core.Event)
		ctx, stop := context.WithCancel(t.Context())
		ended := make(chan error, 1)
		go func() {
			ended <- app.App{
				Terminal: spoken{term, news},
				Agent:    claude.New(filepath.Join(w.Home, ".claude")),
				Openers:  map[core.RefKind]core.Opener{core.RefFile: reader.Files{Home: w.Home, Bat: "/nowhere", Pictures: &reader.Pictures{}}},
				Watch:    "invented", Options: p.options(), Still: true, Home: w.Home,
			}.Run(ctx)
		}()
		defer func() {
			stop()
			if err := <-ended; err != nil {
				t.Error(err)
			}
		}()
		time.Sleep(3 * time.Second)
		test(p, func(text string) {
			news <- core.Event{Kind: core.TextCopied, Pane: panes[0].ID, Group: panes[0].Group, Text: core.NewCopied(text)}
			synctest.Wait()
		})
	})
}

var earlier = func(a screen.Tap) bool { return a.Do.Kind == screen.OpenEarlier }

func TestAQuestionIsNeverReplacedByACopy(t *testing.T) {
	t.Parallel()
	answers(t, world.Question, func(p *pane, copies func(string)) {
		p.tap(screen.Action{Kind: screen.OpenSession, Session: "storefront-0000"})
		time.Sleep(time.Second)
		question := p.now().Taps
		copies("~/dev/docs-site")
		time.Sleep(time.Second)
		p.shows("that copy can be opened: it waits on Home", "What should the empty cart show?")
		if got := p.now().Taps; !slices.Equal(got, question) {
			t.Errorf("the buttons are %v, and were %v", got, question)
		}
		p.key("h")
		p.wait(time.Second)
		for range 10 {
			if slices.ContainsFunc(p.now().Taps, earlier) {
				break
			}
			p.key("page down")
			p.wait(time.Second)
		}
		i := slices.IndexFunc(p.now().Taps, earlier)
		p.shows("docs-site/")
		p.tap(p.now().Taps[i].Do)
		p.wait(time.Second)
		p.shows("~/dev/docs-site", "src")
	})
}

// Yes and No to a session at rest hold the page only once one of them is chosen.
func TestACopyReplacesASessionAtRest(t *testing.T) {
	t.Parallel()
	answers(t, world.RealRest, func(p *pane, copies func(string)) {
		p.tap(screen.Action{Kind: screen.OpenSession, Session: "storefront-0000"})
		time.Sleep(time.Second)
		p.shows("Yes", "No")
		copies("~/dev/docs-site")
		time.Sleep(time.Second)
		p.shows("docs-site/")
		p.key("left")
		p.wait(time.Second)
		p.shows("Yes", "No")
	})
}

// The words of a message stand above the button that sends them, and the line about the copy stands above the words.
func TestACopyDoesNotHideTheWordsToSend(t *testing.T) {
	t.Parallel()
	answers(t, world.RealRest, func(p *pane, copies func(string)) {
		p.tap(screen.Action{Kind: screen.OpenSession, Session: "storefront-0000"})
		time.Sleep(time.Second)
		i := slices.IndexFunc(p.now().Taps, func(a screen.Tap) bool { return a.Do.Kind == screen.Choose })
		p.tap(p.now().Taps[i].Do)
		p.shows("types: yes")
		copies("~/dev/docs-site")
		for range 10 {
			time.Sleep(300 * time.Millisecond)
			p.shows("types: yes")
			p.hides("looking")
		}
		p.shows("that copy can be opened: it waits on Home")
	})
}

func TestWhatWasHeardLooksLikeThePrototype(t *testing.T) {
	t.Parallel()
	follows(t, nil, func(p *pane, o *other, _ *agent, _ *world.World) {
		line := func(name, from string) {
			t.Helper()
			f := p.now()
			out := reference.NewTerminal(f.W, f.H)
			if err := ttytest.Print(out, f); err != nil {
				t.Fatal(err)
			}
			want, err := reference.Load(name, f.W)
			if err != nil {
				t.Fatal(err)
			}
			got, was := part(t, out.Screen(), from, 1), part(t, want, from, 1)
			if row := got.Cells[0]; strings.TrimSpace(row[1].Text) == "" { // it may have the margin of the page
				got.Cells[0] = append(slices.Clone(row[1:]), row[0])
			}
			if d := reference.Diff(got, was); d != "" {
				t.Errorf("%s at %d columns: %s", name, f.W, d)
			}
		}
		for _, w := range reference.Widths {
			p.resize(w, 40, 0, 0)
			p.wait(2 * time.Second)
			o.hears(core.TextSelected, "docs", "nothing Lens knows") // the stand-in for qmd finds something for all words
			p.key("h")
			line("home-heard", "last heard")
			o.hears(core.TextSelected, "docs", "!!!!!!!!!!!!!!!!!?")
			o.hears(core.TextSelected, "docs", "!!!!!!!!!!!!!!!!!!")
			p.wait(2 * time.Second)
			line("home-not-found", "nothing found")
		}
	})
}
