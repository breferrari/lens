package app_test

import (
	"cmp"
	"context"
	"errors"
	"os"
	"os/exec"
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
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/tty"
	"github.com/breferrari/lens/internal/tty/ttytest"
	"github.com/breferrari/lens/internal/world"
	"github.com/breferrari/lens/internal/world/reference"
)

func number(name string) core.Ref { return core.Ref{Kind: core.RefIssue, Name: name} }

func openThis(r core.Ref) screen.Action { return screen.Action{Kind: screen.OpenRef, Ref: r} }

// projects is an invented world with what opens the things in it. A script stands in for bat, as in shelf.
func projects(t *testing.T) (w *world.World, openers map[core.RefKind]core.Opener) {
	t.Helper()
	w, err := world.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(w.Close)
	colours, bat := filepath.Join(w.Home, "colours"), filepath.Join(w.Home, "bat")
	if err := errors.Join(
		os.WriteFile(colours, []byte(reference.CommitColours), 0o600),
		os.WriteFile(bat, []byte("#!/bin/sh\ncat > /dev/null\ncat '"+colours+"'\n"), 0o700),
	); err != nil {
		t.Fatal(err)
	}
	files := reader.Files{Home: w.Home, Bat: bat}
	repos := git.Repos{Home: w.Home, Env: append(w.Env(), "GIT_TEST_DATE_NOW="+strconv.FormatInt(world.Now.Unix(), 10)), Lines: files.Code}
	return w, map[core.RefKind]core.Opener{
		core.RefFile: files, core.RefCommit: repos, core.RefChanges: repos,
		core.RefIssue: github.Client{
			Command: filepath.Join(w.Bin, "gh"), Env: w.Env(), Code: filepath.Join(w.Home, "dev"),
			Markdown: reader.Markdown, Distinct: repos.Distinct,
		},
	}
}

func folders(w *world.World, names ...string) (out []string) {
	for _, n := range names {
		out = append(out, filepath.Join(w.Home, "dev", n))
	}
	return out
}

// lastCommit is the short hash of what was committed last in a project.
func lastCommit(t *testing.T, w *world.World, name string) core.Ref {
	t.Helper()
	c := exec.Command("git", "rev-parse", "--short=8", "HEAD")
	c.Dir, c.Env = filepath.Join(w.Home, "dev", name), w.Env()
	o, err := c.Output()
	if err != nil {
		t.Fatal(err)
	}
	return core.Ref{Kind: core.RefCommit, Name: strings.TrimSpace(string(o))}
}

func TestIssuesAndCommitsLookLikeThePrototype(t *testing.T) {
	t.Parallel()
	w, openers := projects(t)
	all := folders(w, "shop-api", "storefront", "docs-site")
	for name, r := range map[string]core.Ref{
		"issue":                   number("acme/shop-api#39"),
		"several-repositories":    number("#39"),
		"pull-request-no-session": number("#42"),
		"commit":                  lastCommit(t, w, "docs-site"),
	} {
		at := all
		if r.Kind == core.RefCommit { // the invented projects begin with the same commit, so this one is asked first
			at = folders(w, "docs-site")
		}
		d, err := openers[r.Kind].Open(t.Context(), r, at)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, size := range [][2]int{{50, 40}, {104, 44}} {
			var leaveOut []reference.Area
			if name == "pull-request-no-session" { // it says its state too
				leaveOut = append(leaveOut, reference.Area{Row: 2, Col: 1, Rows: 1, Cols: size[0]})
			}
			check(t, name, screen.Draw(screen.View{Doc: &d, Note: d.Note}, size[0], size[1]), leaveOut...)
		}
	}
}

// inProjects runs Lens beside the three invented projects, with a session that said something.
func inProjects(t *testing.T, w *world.World, openers map[core.RefKind]core.Opener, said string, test func(p *pane)) {
	t.Helper()
	with := app.App{Openers: openers, Folders: []string{filepath.Join(w.Home, "notes")}}
	runApp(t, with, func(p *pane, a *agent, c *counting) {
		s := session("a", core.Working)
		s.Folder, s.Last = filepath.Join(w.Home, "dev/docs-site"), said
		a.say(s)
		c.mu.Lock()
		for i, f := range folders(w, "shop-api", "storefront", "docs-site") {
			c.List = append(c.List, core.Pane{ID: core.PaneID(strconv.Itoa(i)), Folder: f})
		}
		c.mu.Unlock()
		p.wait(22 * time.Second)
		p.tap(openA)
		p.wait(time.Second)
		test(p)
	})
}

// The whole way, by taps: what a session said, a pull request, and the issue it names. The number means the repository
// of the pull request, though others have it too.
func TestFromASessionToAPullRequestToItsIssue(t *testing.T) {
	w, openers := projects(t)
	inProjects(t, w, openers, "I am done with #42.", func(p *pane) {
		p.tap(openThis(number("#42")))
		p.wait(time.Second)
		p.shows("#42 fix: keep the cart", "acme/shop-api pull request")
		x, y := p.find(openThis(number("#39")))
		p.send(at(tty.Press, x+3, y+1), at(tty.Release, x+3, y+1)) // just beside it
		p.wait(time.Second)
		check(t, "issue", p.now())
		p.key("left")
		p.wait(time.Second)
		p.shows("#42 fix: keep the cart")
		p.hides("again")
	})
}

func TestANumberInSeveralRepositoriesLetsTheUserChoose(t *testing.T) {
	w, openers := projects(t)
	inProjects(t, w, openers, "See #39.", func(p *pane) {
		p.tap(openThis(number("#39")))
		p.wait(time.Second)
		p.shows("exists in several repos open here", "acme/shop-api issue", "acme/storefront issue", "acme/docs-site issue")
		p.tap(openThis(number("acme/storefront#39")))
		p.wait(time.Second)
		p.shows("acme/storefront issue", "I put three things")
		p.key("left")
		p.wait(time.Second)
		p.shows("exists in several repos open here", "acme/shop-api issue")
		p.hides("again")
	})
}

func TestACommitThatASessionNamed(t *testing.T) {
	w, openers := projects(t)
	r := lastCommit(t, w, "docs-site")
	inProjects(t, w, openers, "Committed "+r.Name+".", func(p *pane) {
		p.tap(openThis(r))
		p.wait(time.Second)
		check(t, "commit", p.now())
	})
}

// Invariant 8, up to the screen.
func TestInvariant8LensSaysThatGitHubDidNotAnswer(t *testing.T) {
	w, openers := projects(t)
	broken := filepath.Join(w.Home, "broken-gh")
	if err := os.WriteFile(broken, []byte("#!/bin/sh\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	c := openers[core.RefIssue].(github.Client)
	c.Command = broken
	openers[core.RefIssue] = c
	inProjects(t, w, openers, "See #39, not #1234567.", func(p *pane) {
		p.tap(openThis(number("#39")))
		p.wait(time.Second)
		p.shows("See #39", "could not open #39: GitHub did not answer")
	})
}

// asks remembers what it was asked for.
type asks struct {
	refs    []core.Ref
	folders [][]string
}

func (a *asks) Open(_ context.Context, r core.Ref, folders []string) (core.Document, error) {
	a.refs, a.folders = append(a.refs, r), append(a.folders, folders)
	d := page(r.Name, "It names #1, 8844baeb and a.md.")
	d.Ref = r
	d.Ref.In = cmp.Or(r.In, "/in/"+string(r.Kind))
	return d, nil
}

func TestAPageTellsItsOwnKindWhereItIs(t *testing.T) {
	a := &asks{}
	with := app.App{Folders: []string{"/notes"}, Openers: map[core.RefKind]core.Opener{core.RefFile: a, core.RefIssue: a, core.RefCommit: a}}
	runApp(t, with, func(p *pane, ag *agent, c *counting) {
		s := session("a", core.Working)
		s.Folder, s.Last = "/work/a", "See #7."
		ag.say(s)
		c.mu.Lock()
		c.List = append(c.List, core.Pane{ID: "other", Folder: "/work/other"})
		c.mu.Unlock()
		p.wait(22 * time.Second)
		p.tap(openA)
		commit := core.Ref{Kind: core.RefCommit, Name: "8844baeb"}
		for _, r := range []core.Ref{number("#7"), number("#1"), commit, commit, file("a.md"), number("#1")} {
			p.wait(time.Second)
			p.tap(openThis(r))
		}
		p.wait(time.Second)
		var in []string
		for _, r := range a.refs {
			in = append(in, r.In)
		}
		if want := []string{"", "/in/issue", "", "/in/commit", "", ""}; !slices.Equal(in, want) {
			t.Errorf("looked first in %q, want %q", in, want)
		}
		// As in the prototype, only a file is looked for in the folders of the settings too.
		panes := []string{"/work/other"}
		for i, want := range [][]string{{"/work/a", "/work/other"}, panes, panes, panes, {"/work/other", "/notes"}, panes} {
			if !slices.Equal(a.folders[i], want) {
				t.Errorf("%v was looked for in %q, want %q", a.refs[i], a.folders[i], want)
			}
		}
	})
}

// Invariant 5, up to what the terminal gets.
func TestInvariant5AnIssueCannotReachTheTerminal(t *testing.T) {
	t.Parallel()
	w, openers := projects(t)
	const bad = `\u001b[2J\u001b]52;c;aGk=\u0007one\u202etwo\u200f \u009b31m\r\b\u001b[1;1Hthree`
	gh := filepath.Join(w.Home, "bad-gh")
	if err := os.WriteFile(gh, []byte("#!/bin/sh\ncat <<'JSON'\n"+`{"number":7,"title":"`+bad+`","state":"`+bad+`","url":"https://github.com/acme/shop-api/pull/7","body":"`+bad+`","labels":[{"name":"`+bad+`"}],"author":{"login":"`+bad+`"},"comments":[]}`+"\nJSON\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	c := openers[core.RefIssue].(github.Client)
	c.Command = gh
	d, err := c.Open(t.Context(), number("acme/shop-api#7"), nil)
	if err != nil {
		t.Fatal(err)
	}
	out := reference.NewTerminal(50, 40) // it fails on every code that Lens does not write itself
	if err := ttytest.Print(out, screen.Draw(screen.View{Doc: &d}, 50, 40)); err != nil {
		t.Error(err)
	}
	if got := out.Screen().Lines(); !strings.HasPrefix(got[0], " #7 onetwo") || !strings.HasPrefix(got[6], "  onetwo") {
		t.Errorf("the text is gone: %q", got)
	}
}
