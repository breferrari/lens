package app_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/claude"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/git"
	"github.com/breferrari/lens/internal/github"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/rex/rextest"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/tty"
	"github.com/breferrari/lens/internal/world"
)

// hub is a GitHub that a test changes, for the repositories "shop" and "docs".
type hub struct {
	mu    sync.Mutex
	lists map[string][]core.Pull
	errs  map[string]error
	takes map[string]time.Duration
	git   error
	asked int
}

func (h *hub) repositories(_ context.Context, folders []string) (out []core.Repo, err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.asked++
	if h.git != nil {
		return nil, h.git
	}
	for _, f := range folders {
		out = append(out, core.Repo{Dir: f + "/.git", Name: filepath.Base(f), Folders: []string{f}})
	}
	return out, nil
}

func (h *hub) pulls(ctx context.Context, r core.Repo) ([]core.Pull, error) {
	h.mu.Lock()
	list, err, takes := h.lists[r.Name], h.errs[r.Name], h.takes[r.Name]
	h.mu.Unlock()
	select {
	case <-time.After(takes):
		return list, err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (h *hub) change(f func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	f()
}

func pull(repo string, n int, stage core.Stage, state string) core.Pull {
	return core.Pull{Ref: core.Ref{Kind: core.RefIssue, Name: repo, In: repo}, Number: n, Title: "About " + repo, Stage: stage, State: state}
}

func withPulls(t *testing.T, test func(p *pane, a *agent, h *hub)) {
	t.Helper()
	h := &hub{errs: map[string]error{}, takes: map[string]time.Duration{}, lists: map[string][]core.Pull{
		"shop": {pull("shop", 42, core.Ready, "can be merged")},
		"docs": {pull("docs", 7, core.Draft, "draft")},
	}}
	with := app.App{Repositories: h.repositories, Pulls: h.pulls, Now: func() time.Time { return time.Now().UTC() }}
	runApp(t, with, func(p *pane, a *agent, _ *counting) {
		one, two := session("a", core.Working), session("bb", core.Working)
		one.Folder, two.Folder = "/shop", "/docs"
		a.say(one, two)
		p.wait(61 * time.Second)
		test(p, a, h)
	})
}

func TestHomeAsksForPullRequestsByItself(t *testing.T) {
	t.Parallel()
	withPulls(t, func(p *pane, a *agent, h *hub) {
		p.shows("About shop", "shop #42", " ready ", "its session is still working", "docs #7", " draft ")
		h.change(func() { h.lists["docs"] = []core.Pull{pull("docs", 7, core.Ready, "can be merged")} })
		p.wait(61 * time.Second)
		p.shows("docs #7", " ready ")

		// Only while Home can be seen.
		p.tap(openA)
		before := h.asked
		p.wait(5 * time.Minute)
		if h.asked != before {
			t.Errorf("it asked %d times while a session was open", h.asked-before)
		}
		p.tap(home)
		p.wait(3 * time.Second)
		if h.asked != before+1 {
			t.Errorf("back on Home it asked %d times, want once", h.asked-before)
		}

		// Nobody works in one of them any more.
		one := session("a", core.Working)
		one.Folder = "/shop"
		a.say(one)
		p.wait(65 * time.Second)
		p.shows("#42")
		p.hides("#7")
	})
}

// Invariant 8, FR-004: what GitHub said last stays, with the time of that answer, and it says who did not answer.
func TestInvariant8TheLastListStaysWithItsAge(t *testing.T) {
	t.Parallel()
	withPulls(t, func(p *pane, _ *agent, h *hub) {
		last := func() string { // the time in the heading
			_, after, _ := strings.Cut(p.now().String(), "as of ")
			return after[:5]
		}
		at := last()
		h.change(func() { h.errs["shop"] = errors.New("GitHub did not answer: no network") })
		p.wait(5 * time.Minute)
		p.shows("GitHub did not answer", "shop since "+at+": no network", "shop #42", "docs #7", " draft ")

		h.change(func() { delete(h.errs, "shop") })
		p.wait(61 * time.Second)
		p.hides("did not answer")
		if last() == at {
			t.Errorf("it answered again, and the list is still as of %s", at)
		}

		// One that is silent is late once its time is over, and holds up nobody.
		at = last()
		h.change(func() {
			h.takes["shop"] = time.Hour
			h.lists["docs"] = []core.Pull{pull("docs", 7, core.Conflicts, "has conflicts")}
		})
		p.wait(65 * time.Second)
		p.shows("docs #7", " conflicts ", "shop #42")
		p.wait(15 * time.Second)
		p.shows("shop since "+at+": it took too long", "shop #42")

		// Git cannot tell where somebody works: nothing goes.
		h.change(func() { h.git = errors.New("git did not answer in time") })
		p.wait(2 * time.Minute)
		p.shows("Some repositories may be missing: git", "shop #42", "docs #7", " conflicts ")
	})
}

// The list does not change under a finger.
func TestPullRequestsWaitForAFinger(t *testing.T) {
	t.Parallel()
	withPulls(t, func(p *pane, _ *agent, h *hub) {
		x, y := p.find(screen.Action{Kind: screen.OpenRef, Ref: core.Ref{Kind: core.RefIssue, Name: "shop", In: "shop"}})
		h.change(func() { h.lists["docs"] = []core.Pull{pull("docs", 7, core.Ready, "can be merged")} })
		p.send(at(tty.Press, x, y))
		for range 13 { // a finger that stays reports itself
			p.wait(5 * time.Second)
			p.send(at(tty.Drag, x, y))
		}
		p.shows("docs #7", " draft ")
		p.send(at(tty.Drag, x, y+3), at(tty.Release, x, y+3))
		p.shows("docs #7", " ready ")
	})
}

// invented asks the invented GitHub, as the loop does it, and gives what Home shows.
func invented(t *testing.T, wd *world.World, gh string) core.Picture {
	t.Helper()
	term := able{rex.Terminal{Command: filepath.Join(wd.Bin, rextest.Name), Env: wd.Env()}}
	p := picture(t, term, claude.Agent{Dir: filepath.Join(wd.Home, ".claude")})
	var err error
	if p.Repos, err = (git.Repos{Env: wd.Env()}).Repositories(t.Context(), folders(wd, "shop-api", "storefront", "docs-site")); err != nil {
		t.Fatal(err)
	}
	for i, r := range p.Repos {
		list, err := github.Client{Command: gh, Env: wd.Env()}.Pulls(t.Context(), r)
		p.Repos[i].Pulls.Set(list, err, world.Now)
		trees, err := git.Repos{Env: wd.Env()}.Trees(t.Context(), r)
		p.Repos[i].Trees.Set(trees, err, world.Now)
	}
	return p
}

// The page of a pull request is not the one of the prototype: it is the card from Home, with tiles, cards and buttons.
func TestThePageOfAPullRequest(t *testing.T) {
	t.Parallel()
	w, openers := projects(t)
	p := invented(t, w, filepath.Join(w.Bin, "gh"))
	for i := range p.Sessions.Value {
		p.Sessions.Value[i].State = core.AtRest
	}
	page := func(name string) core.Document {
		t.Helper()
		d, err := openers[core.RefIssue].Open(t.Context(), number(name), nil)
		if err != nil {
			t.Fatal(err)
		}
		if d.Paper == nil {
			t.Fatalf("%s has no facts for its page", name)
		}
		return d
	}
	for _, c := range []struct {
		ref, chosen string
		says        []string
	}{
		{"acme/shop-api#42", "", []string{"can be merged", "acme/shop-api #42", "SESSION", "shop-api", "CHECKS", "FILES", "Merge #42", "What's left?", "Open on GitHub"}},
		{"acme/shop-api#42", "Merge #42.", []string{"types: Merge #42.", "Merge #42 in shop-api"}},
		{"acme/storefront#87", "", []string{"2 checks running", "Merge #87: not yet, 2 checks run", "What's left?", "Open on GitHub"}},
	} {
		d := page(c.ref)
		for _, size := range [][2]int{{46, 90}, {137, 70}, {288, 60}} {
			v := screen.View{Picture: p, Doc: &d, Fresh: true, Can: able{}.Abilities()}
			if c.chosen != "" {
				v.Chosen, v.For = c.chosen, "shop-api-0000"
			}
			f := drawn(v, size[0], size[1])
			for _, want := range c.says {
				if !strings.Contains(f.String(), want) {
					t.Errorf("%s at %d columns: %q is not there:\n%s", c.ref, size[0], want, f)
				}
			}
		}
	}
	// Without a session there is nobody to ask, and no tile for one.
	p.Sessions.Value = nil
	d := page("acme/shop-api#42")
	f := screen.Draw(screen.View{Picture: p, Doc: &d}, 50, 80)
	if s := f.String(); !strings.Contains(s, "Open on GitHub") || strings.Contains(s, "What's left?") || strings.Contains(s, "SESSION") {
		t.Errorf("without a session it offers something else:\n%s", f)
	}
}

// Open on GitHub asks the computer Lens runs on for the address, and says so with the address beside it.
func TestOpenOnGitHub(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		err  error
		says string
	}{
		{nil, "opened on this computer"},
		{errors.New("no browser"), "could not be opened"},
	} {
		w, openers := projects(t)
		var asked []string
		with := app.App{Openers: openers, Folders: []string{filepath.Join(w.Home, "notes")}, Browse: func(_ context.Context, at string) error {
			asked = append(asked, at)
			return c.err
		}}
		runApp(t, with, func(p *pane, a *agent, count *counting) {
			said := session("a", core.Working)
			said.Last = "See acme/shop-api#42."
			a.say(said)
			count.mu.Lock()
			count.List = append(count.List, core.Pane{ID: "0", Folder: folders(w, "shop-api")[0]})
			count.mu.Unlock()
			p.wait(22 * time.Second)
			p.tap(openA)
			p.wait(time.Second)
			p.tap(openThis(number("acme/shop-api#42")))
			p.wait(time.Second)
			p.tap(screen.Action{Kind: screen.OpenWeb})
			p.wait(time.Second)
			p.shows(c.says)
		})
		if len(asked) != 1 || !strings.HasSuffix(asked[0], "/acme/shop-api/pull/42") {
			t.Errorf("the browser was asked for %q", asked)
		}
	}
}

// addressed gives a pull request another address than the one GitHub has for it.
type addressed struct {
	core.Opener
	at string
}

func (a addressed) Open(ctx context.Context, r core.Ref, folders []string) (core.Document, error) {
	d, err := a.Opener.Open(ctx, r, folders)
	if d.Paper != nil {
		d.Paper.URL = a.at
	}
	return d, err
}

// The program that opens an address takes a path or an option too, so nothing but an https address reaches it.
func TestOnlyAnHTTPSAddressIsOpened(t *testing.T) {
	t.Parallel()
	for _, at := range []string{"-a", "/bin/ls", "file:///bin/ls", "http://github.com/x", ""} {
		w, openers := projects(t)
		openers[core.RefIssue] = addressed{openers[core.RefIssue], at}
		with := app.App{Openers: openers, Browse: func(_ context.Context, at string) error {
			t.Errorf("%q was opened", at)
			return nil
		}}
		runApp(t, with, func(p *pane, a *agent, count *counting) {
			said := session("a", core.Working)
			said.Last = "See acme/shop-api#42."
			a.say(said)
			count.mu.Lock()
			count.List = append(count.List, core.Pane{ID: "0", Folder: folders(w, "shop-api")[0]})
			count.mu.Unlock()
			p.wait(22 * time.Second)
			p.tap(openA)
			p.wait(time.Second)
			p.tap(openThis(number("acme/shop-api#42")))
			p.wait(time.Second)
			p.tap(screen.Action{Kind: screen.OpenWeb})
			p.wait(time.Second)
			p.shows("could not be opened", at)
		})
	}
}
