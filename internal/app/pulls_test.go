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
	"github.com/breferrari/lens/internal/world/reference"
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
	withPulls(t, func(p *pane, a *agent, h *hub) {
		p.shows("1 ready to merge", "● #42 can be merged", "About shop", "shop · its session is still working", "● #7 draft")
		h.change(func() { h.lists["docs"] = []core.Pull{pull("docs", 7, core.Ready, "can be merged")} })
		p.wait(61 * time.Second)
		p.shows("2 ready to merge", "● #7 can be merged")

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
		p.shows("1 ready to merge")
		p.hides("#7")
	})
}

// Invariant 8, FR-004: what GitHub said last stays, with the time of that answer, and it says who did not answer.
func TestInvariant8TheLastListStaysWithItsAge(t *testing.T) {
	withPulls(t, func(p *pane, _ *agent, h *hub) {
		last := func() string { // the time in the heading
			_, after, _ := strings.Cut(p.now().String(), "as of ")
			return after[:5]
		}
		at := last()
		h.change(func() { h.errs["shop"] = errors.New("GitHub did not answer: no network") })
		p.wait(5 * time.Minute)
		p.shows("PULL REQUESTS · GitHub did not answer", "shop since "+at+": no network", "● #42 can be merged", "● #7 draft", "1 ready to merge")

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
		p.shows("● #7 has conflicts", "● #42 can be merged")
		p.wait(15 * time.Second)
		p.shows("shop since "+at+": it took too long", "● #42 can be merged")

		// Git cannot tell where somebody works: nothing goes.
		h.change(func() { h.git = errors.New("git did not answer in time") })
		p.wait(2 * time.Minute)
		p.shows("Some repositories may be missing: git", "● #42 can be merged", "● #7 has conflicts")
	})
}

// The list does not change under a finger.
func TestPullRequestsWaitForAFinger(t *testing.T) {
	withPulls(t, func(p *pane, _ *agent, h *hub) {
		x, y := p.find(screen.Action{Kind: screen.OpenRef, Ref: core.Ref{Kind: core.RefIssue, Name: "shop", In: "shop"}})
		h.change(func() { h.lists["docs"] = []core.Pull{pull("docs", 7, core.Ready, "can be merged")} })
		p.send(at(tty.Press, x, y))
		for range 13 { // a finger that stays reports itself
			p.wait(5 * time.Second)
			p.send(at(tty.Drag, x, y))
		}
		p.shows("● #7 draft")
		p.send(at(tty.Drag, x, y+3), at(tty.Release, x, y+3))
		p.shows("● #7 can be merged")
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

// The sessions of the saved pages are at rest here: a message can only go to one that is.
func TestPullRequestsLookLikeThePrototype(t *testing.T) {
	t.Parallel()
	w, openers := projects(t)
	p := invented(t, w, filepath.Join(w.Bin, "gh"))
	for i := range p.Sessions.Value {
		p.Sessions.Value[i].State = core.AtRest
	}
	for name, c := range map[string]struct{ ref, says string }{
		"pull-request":         {"acme/shop-api#42", "can be merged · its session is shop-api"},
		"pull-request-chosen":  {"acme/shop-api#42", "types: Merge #42."},
		"pull-request-blocked": {"acme/storefront#87", "2 checks running · its session is storefront"},
	} {
		d, err := openers[core.RefIssue].Open(t.Context(), number(c.ref), nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, size := range [][2]int{{50, 40}, {104, 44}} {
			w, h := size[0], size[1]
			v := screen.View{Picture: p, Doc: &d, Fresh: true, Can: able{}.Abilities()}
			if name == "pull-request-chosen" {
				v.Chosen, v.For = "Merge #42.", "shop-api-0000"
			}
			f := screen.Draw(v, w, h)
			if !strings.Contains(f.String(), c.says) {
				t.Errorf("%q is not there:\n%s", c.says, f)
			}
			row := below(h, w).Row
			leave := []reference.Area{{Row: 2, Col: 1, Rows: 1, Cols: w}, {Row: row - 1, Col: 1, Rows: 1, Cols: w}} // the words stand above the bar once chosen
			if name != "pull-request-blocked" {
				leave = append(leave, reference.Area{Row: row - 4, Col: 1, Rows: 1, Cols: w / 3}) // "Merge it" there
			}
			check(t, name, f, leave...)
		}
	}
	// Without a session there is nobody to ask.
	p.Sessions.Value = nil
	d, err := openers[core.RefIssue].Open(t.Context(), number("acme/shop-api#42"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if f := screen.Draw(screen.View{Picture: p, Doc: &d}, 50, 40).String(); !strings.Contains(f, "can be merged · no session open for it") {
		t.Errorf("it does not say that nobody is there:\n%s", f)
	}
}
