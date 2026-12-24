package app_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/app"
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

// beside runs Lens in the invented world, tall enough for all of Home, with these texts in the panes of its projects.
// The panes are in the window of Lens, in this order: docs-site, storefront, shop-api.
func beside(t *testing.T, change func(*app.App, *world.World), texts [3]string, test func(p *pane, w *world.World, c *counting)) {
	t.Helper()
	w, openers := projects(t)
	files := openers[core.RefFile].(reader.Files)
	vault := notesIn(t, w.Home, files)
	openers[core.RefNote], openers[core.RefSearch] = vault, vault
	hub := openers[core.RefIssue].(github.Client)
	with := app.App{
		Openers: openers, Folders: []string{vault.Dir, hub.Code},
		Known: app.Known{File: files.Find, Commits: openers[core.RefCommit].(git.Repos).Commits, Project: hub.Project, Notes: vault.Names},
	}
	if change != nil {
		change(&with, w)
	}
	runApp(t, with, func(p *pane, _ *agent, c *counting) {
		c.mu.Lock()
		c.Texts = map[core.PaneID]core.Text{}
		for i, f := range folders(w, "docs-site", "storefront", "shop-api") {
			id := core.PaneID(strconv.Itoa(i))
			c.List = append(c.List, core.Pane{ID: id, Folder: f})
			c.Texts[id] = core.Text{Text: texts[i]}
		}
		c.mu.Unlock()
		p.resize(50, 100, 0, 0)
		p.wait(45 * time.Second)
		test(p, w, c)
	})
}

// buttons is the names on Home that open something, in their order.
func buttons(p *pane) (out []core.Ref) {
	for _, b := range p.now().Taps {
		if b.Do.Kind == screen.OpenRef {
			out = append(out, b.Do.Ref)
		}
	}
	return out
}

func names(p *pane) string {
	var out []string
	for _, r := range buttons(p) {
		out = append(out, strings.TrimPrefix(string(r.Kind)+":"+filepath.Base(r.Name), "file:"))
	}
	return strings.Join(out, ", ")
}

func TestWhatTheOtherPanesNameIsOnHomeTheNewestFirst(t *testing.T) {
	texts := [3]string{
		"Guest carts are done, see #42 and src/search.ts:1\n#1 is first. src/gone.ts is not there, 1.5 is no file.\nThen acme/storefront#87, https://github.com/acme/shop-api/pull/42 and [[guest carts]].",
		"shop-api #42, nothing #55, other-api #56 and src/search.ts",
		"",
	}
	beside(t, nil, texts, func(p *pane, w *world.World, _ *counting) {
		p.tap(screen.Action{Kind: screen.AllMentions})
		p.wait(time.Second)
		// From the end of the first pane up. The number alone gives way to the one with its repository.
		if got, want := names(p), "note:Guest carts, issue:shop-api#42, issue:storefront#87, search.ts, search.ts, issue:#56, issue:#55"; got != want {
			t.Errorf("got  %s\nwant %s", got, want)
		}
		files := buttons(p)
		at := func(name string) string { return filepath.Join(w.Home, "dev", name, "src/search.ts") }
		if files[3].Name != at("docs-site") || files[3].Line != 1 || files[4].Name != at("storefront") {
			t.Errorf("a file is not looked for in the folder of its pane first: %v, %v", files[3], files[4])
		}
		p.tap(openThis(files[3]))
		p.wait(time.Second)
		p.shows("search.ts:1\n")
		p.key("h")
		p.wait(time.Second)
		p.tap(openThis(core.Ref{Kind: core.RefIssue, Name: "acme/shop-api#42"}))
		p.wait(time.Second)
		p.shows("#42 fix: keep the cart")
	})
}

func TestACommitIsThereOnlyIfARepositoryHasIt(t *testing.T) {
	w, _ := projects(t)
	r := lastCommit(t, w, "docs-site") // the same in every invented world
	long := r.Name + "00000000000000000000000000000000"
	beside(t, nil, [3]string{"", "Committed " + r.Name + ", not abcdef0123 or " + long, ""}, func(p *pane, w *world.World, _ *counting) {
		got := buttons(p)
		if len(got) != 1 || got[0].Name != r.Name || got[0].In != filepath.Join(w.Home, "dev/storefront") {
			t.Fatalf("got %v", got)
		}
		p.tap(openThis(got[0]))
		p.wait(time.Second)
		p.shows("commit in storefront")
	})
}

// The saved screens, from the text that the session of docs-site shows in the invented world.
func TestMentionsLookLikeThePrototype(t *testing.T) {
	beside(t, nil, [3]string{"Working on src/search.ts, see #42\n\n❯ \n"}, func(p *pane, _ *world.World, _ *counting) {
		for _, c := range []struct {
			name       string
			w, h, rows int
		}{{"home-end", 50, 100, 5}, {"home", 104, 100, 4}, {"home-low", 104, 30, 4}} {
			p.resize(c.w, c.h, 0, 0)
			p.key("h")
			p.wait(time.Second)
			f := p.now()
			out := reference.NewTerminal(f.W, f.H)
			if err := ttytest.Print(out, f); err != nil {
				t.Fatal(err)
			}
			want, err := reference.Load(c.name, c.w)
			if err != nil {
				t.Fatal(err)
			}
			if d := reference.Diff(part(t, out.Screen(), "MENTIONED", c.rows), part(t, want, "MENTIONED", c.rows)); d != "" {
				t.Errorf("%s at %d columns: %s", c.name, c.w, d)
			}
		}
	})
}

func TestOtherPanesAreReadOnlyWhileHomeIsOpen(t *testing.T) {
	beside(t, nil, [3]string{"#11"}, func(p *pane, _ *world.World, c *counting) {
		times := func() int {
			p.now()
			c.mu.Lock()
			defer c.mu.Unlock()
			return c.read
		}
		before := times()
		p.wait(time.Minute)
		if n := times() - before; n < 2 || n > 4 {
			t.Errorf("read %d times in a minute", n)
		}
		p.tap(openA)
		p.wait(time.Second)
		before = times()
		c.mu.Lock()
		c.Texts["0"] = core.Text{Text: "#12"}
		c.mu.Unlock()
		p.wait(10 * time.Minute)
		if n := times() - before; n != 0 {
			t.Errorf("read %d times on the page of a session", n)
		}
		p.key("h")
		p.wait(3 * time.Second)
		if got := names(p); got != "issue:#12" {
			t.Errorf("back on Home: got %q", got)
		}
	})
}

func TestLensWatchNamesTheSessionToRead(t *testing.T) {
	for watch, want := range map[string]string{"": "issue:#11", "play": "issue:#13", "s2": "issue:#13"} {
		beside(t, func(a *app.App, _ *world.World) { a.Watch = watch }, [3]string{"#11", "", "#13"}, func(p *pane, _ *world.World, c *counting) {
			c.mu.Lock()
			for i := range c.List {
				c.List[i].Group, c.List[i].Label = "s1", "work"
			}
			c.List[3].Group, c.List[3].Label = "s2", "play"
			c.mu.Unlock()
			p.wait(time.Minute)
			if got := names(p); got != want {
				t.Errorf("watching %q: got %q, want %q", watch, got, want)
			}
		})
	}
	beside(t, func(a *app.App, _ *world.World) { a.Watch = "nobody" }, [3]string{"#11"}, func(p *pane, _ *world.World, _ *counting) {
		p.shows("Not all read: LENS_WATCH: no session nobody")
		p.hides("#11")
	})
}

// Invariant 8: a pane that cannot be read keeps what it named, and Home says so. One that was closed names nothing.
func TestInvariant8APaneThatCannotBeReadIsNotEmpty(t *testing.T) {
	beside(t, nil, [3]string{"#11", "#12", "#13"}, func(p *pane, w *world.World, c *counting) {
		c.mu.Lock()
		c.Texts["0"], c.Texts["1"], c.Texts["2"] = core.Text{Err: errors.New("made up")}, core.Text{Err: core.ErrGone}, core.Text{Text: "#14"}
		c.mu.Unlock()
		p.wait(22 * time.Second)
		p.shows("Not all read since ", ": made up")
		if got := names(p); got != "issue:#11, issue:#14" {
			t.Errorf("got %q", got)
		}
		c.mu.Lock()
		c.Texts["0"], c.Err = core.Text{}, errors.New("no server")
		c.mu.Unlock()
		p.wait(22 * time.Second)
		p.shows("Not all read since ", ": no server", "#11")
		c.mu.Lock()
		c.Err = nil
		c.mu.Unlock()
		p.wait(22 * time.Second)
		p.hides("Not all read")
		p.hides("#11")
		p.shows("#14")
		if err := os.RemoveAll(filepath.Join(w.Home, "notes")); err != nil {
			t.Fatal(err)
		}
		p.wait(22 * time.Second)
		p.shows("Not all read since ", ": the notes:", "LENS_NOTES: no folder", "#14") // in two rows
	})
}

// Invariant 5: what a pane shows is a text and nothing else, also as the name on a button.
func TestInvariant5APaneCannotReachTheTerminal(t *testing.T) {
	w, _ := projects(t)
	if err := w.Show("docs-site", world.Busy); err != nil {
		t.Fatal(err)
	}
	const name = "od\u202ed\u200b na\u0007me"
	w.Program("docs-site").Draw("\x1b]52;c;aGk=\x07See \x1b[31m#4\x1b[0m2, " + name + " here; $(touch x) `touch y`")
	term := rex.Terminal{Command: filepath.Join(w.Bin, rextest.Name), Env: w.Env()}
	panes, err := term.Panes(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	texts, err := term.Read(t.Context(), []core.PaneID{panes[len(panes)-1].ID})
	if err != nil || texts[0].Err != nil {
		t.Fatal(err, texts)
	}
	change := func(a *app.App, _ *world.World) {
		a.Known.Notes = func(context.Context) ([]string, error) { return []string{"odd name\x1b[2J", "odd name", name}, nil }
	}
	beside(t, change, [3]string{texts[0].Text}, func(p *pane, _ *world.World, _ *counting) {
		p.prints() // fails on every code that Lens does not write itself
		if got := buttons(p); len(got) != 3 || !slices.Contains(got, number("#42")) || !slices.Contains(got, note("odd name")) {
			t.Errorf("got %v:\n%s", got, p.now())
		}
	})
	if keys := w.Typed(); len(keys) != 0 {
		t.Errorf("something was typed: %v", keys)
	}
}
