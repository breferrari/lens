package app_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/world"
)

// fails makes the terminal of a test answer with an error, or answer again.
func (c *counting) fails(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Err = err
}

// Invariant 8, SC-007: a terminal that does not answer takes nothing away that Lens found through it.
func TestInvariant8WhatThePanesLedToStaysWhenTheTerminalFails(t *testing.T) {
	t.Parallel()
	beside(t, nil, [3]string{"", "", "#42"}, func(p *pane, w *world.World, c *counting) {
		c.fails(errors.New("no server"))
		p.wait(25 * time.Second)
		p.shows("The terminal did not answer: no server")
		for range 2 { // from Home, and from the page
			p.tap(openThis(core.Ref{Kind: core.RefIssue, Name: "#42", In: folders(w, "shop-api")[0]}))
			p.wait(time.Second)
			p.shows("fix: keep the cart")
			p.key("h")
			p.wait(time.Second)
		}
	})

	draft := pull("shop", 7, core.Draft, "draft")
	draft.Branch = "main"
	h, wood := &hub{lists: map[string][]core.Pull{"shop": {draft}}}, &woods{}
	wood.set(nil, core.Tree{Folder: "/shop", Branch: "main", Main: true})
	runApp(t, app.App{Repositories: h.repositories, Pulls: h.pulls, Trees: wood.trees}, func(p *pane, _ *agent, c *counting) {
		c.mu.Lock()
		c.List = append(c.List, core.Pane{ID: "other", Folder: "/shop"})
		c.mu.Unlock()
		p.resize(50, 70, 0, 0)
		p.wait(65 * time.Second)
		p.shows("○ About shop", "shop #7", "1 worktree")
		c.fails(errors.New("no server"))
		p.wait(3 * time.Minute)
		p.shows("○ About shop", "shop #7", "1 worktree", "The terminal did not answer")
		p.tap(openTrees("/shop/.git"))
		p.wait(65 * time.Second)
		p.shows("clean · #7 draft · shop")
		p.hides("any more")

		// Once it answers, it is believed again.
		c.fails(nil)
		c.mu.Lock()
		c.List = c.List[:1]
		c.mu.Unlock()
		p.wait(65 * time.Second)
		p.shows("no session and no pane is in this project")
	})
}

// Without any pane to go by, Lens cannot know that a number or a file is nowhere.
func TestInvariant8NowhereToLookIsNotNothingFound(t *testing.T) {
	t.Parallel()
	_, openers := projects(t)
	runApp(t, app.App{Openers: openers}, func(p *pane, a *agent, c *counting) {
		s := session("a", core.Working)
		s.Last = "See #42, src/none.ts, abcdef0123, acme/shop-api#4711 and /nowhere/x.ts"
		a.say(s)
		p.wait(3 * time.Second)
		p.tap(openA)
		commit := core.Ref{Kind: core.RefCommit, Name: "abcdef0123"}
		look := func(want map[core.Ref]string) {
			t.Helper()
			for r, says := range want {
				p.wait(time.Second)
				p.tap(openThis(r))
				p.wait(2 * time.Second)
				p.shows(says)
			}
		}
		look(map[core.Ref]string{number("#42"): "nothing found for #42", file("src/none.ts"): "nothing found for src/none.ts", commit: "nothing found for abcdef0123"})
		c.fails(errors.New("no server"))
		p.wait(25 * time.Second)
		look(map[core.Ref]string{
			number("#42"):                "could not open #42: the terminal did not answer",
			file("src/none.ts"):          "could not open src/none.ts: the terminal did n",
			commit:                       "could not open abcdef0123: the terminal did not",
			number("acme/shop-api#4711"): "nothing found for acme/shop-api#4711", // these say where they are
			file("/nowhere/x.ts"):        "nothing found for x.ts",
		})
	})
}

// Invariant 3: what is kept to look for things is never enough to type.
func TestInvariant3PanesFromBeforeAreNotTypedInto(t *testing.T) {
	t.Parallel()
	c, a := &counting{}, &agent{}
	s := session("a", core.AtRest)
	a.say(s)
	c.List = []core.Pane{{ID: "p", Folder: "/shop", PIDs: []int{s.PID}, Records: []core.Record{{ID: "1", State: core.AtRest, PID: s.PID}}}}
	term := complete{c}
	first := app.Look(t.Context(), term, a, app.Found{}, true)
	c.fails(errors.New("no server"))
	for name, all := range map[string]bool{"a look at all": true, "a look because a session changed": false} {
		var p core.Picture
		app.Update(&p, first, term.Abilities(), 0, time.Now())
		if !p.Sessions.Value[0].MayType() {
			t.Fatalf("it may not type at first: %q", p.Sessions.Value[0].NoTyping)
		}
		s.Last += "."
		a.say(s)
		app.Update(&p, app.Look(t.Context(), term, a, first, all), term.Abilities(), 0, time.Now())
		if got := p.Sessions.Value[0]; got.MayType() || got.Pane != "" {
			t.Errorf("%s: it may type into %q", name, got.Pane)
		}
	}
}

// complete is a terminal that can do everything.
type complete struct{ *counting }

func (complete) Abilities() core.Abilities {
	return core.Abilities{core.Status: "", core.Send: "", core.Focus: "", core.Zoom: "", core.Follow: ""}
}

// Invariant 8: Follow that hears nothing says so, but not for one break that heals at once.
func TestInvariant8FollowSaysThatItDoesNotListen(t *testing.T) {
	t.Parallel()
	const deaf = "Follow: not listening, no server"
	runTelling(t, func(p *pane, _ *agent, s *telling) {
		s.fail <- errors.New("no server")
		for range 30 {
			p.hides("not listening")
			time.Sleep(time.Second)
		}
		if s.starts.Load() != 2 {
			t.Fatalf("listened %d times, want 2", s.starts.Load())
		}

		s.fail <- errors.New("no server")
		time.Sleep(3 * time.Second)
		s.fail <- errors.New("no server") // and so did the next try
		p.shows(deaf)
		p.tap(screen.Action{Kind: screen.ToggleFollow})
		p.shows("Follow is off")
		p.key("h")
		p.hides("not listening")
		p.key("p")
		p.shows(deaf)
		p.key("h")
		p.shows(deaf)

		time.Sleep(11 * time.Second) // it listens again, and nobody can say yet whether it hears
		p.shows(deaf)
		s.tell()
		p.hides("not listening")

		// Also if nothing happens that it could tell.
		s.fail <- errors.New("no server")
		time.Sleep(3 * time.Second)
		s.fail <- errors.New("no server")
		p.shows(deaf)
		time.Sleep(30 * time.Second)
		p.hides("not listening")
	})
}

// Invariant 8, FR-025: the page of a project says which of its two sources did not answer.
func TestInvariant8APageOfAProjectSaysThatGitHubFailed(t *testing.T) {
	t.Parallel()
	h, wood := &hub{lists: map[string][]core.Pull{"shop": {pull("shop", 7, core.Draft, "draft")}}, errs: map[string]error{}}, &woods{}
	wood.set(nil, core.Tree{Folder: "/shop", Branch: "main", Main: true})
	h.errs["shop"] = errors.New("GitHub did not answer: no network")
	with := app.App{Repositories: h.repositories, Pulls: h.pulls, Trees: wood.trees, Now: func() time.Time { return time.Now().UTC() }}
	runApp(t, with, func(p *pane, a *agent, _ *counting) {
		s := session("a", core.Working)
		s.Folder = "/shop"
		a.say(s)
		p.wait(65 * time.Second)
		p.tap(openTrees("/shop/.git"))
		p.shows("Pull requests not read: no network", "clean · shop")
		h.change(func() { delete(h.errs, "shop") })
		p.wait(65 * time.Second)
		p.shows("updates by itself")
		h.change(func() { h.errs["shop"] = errors.New("GitHub did not answer: no network") })
		p.wait(65 * time.Second)
		p.shows("Pull requests not read since 00:0")
		p.shows(": no network\n")
		wood.set(errors.New("git did not answer in time"))
		p.wait(65 * time.Second)
		p.shows("Git and GitHub did not answer since 00:0")
	})
}

// FR-004: a look that failed in part is not a fresh one.
func TestInvariant8MentionsKeepTheTimeOfTheLastWholeLook(t *testing.T) {
	t.Parallel()
	change := func(a *app.App, _ *world.World) { a.Now = func() time.Time { return time.Now().UTC() } }
	beside(t, change, [3]string{"#11", "#12"}, func(p *pane, _ *world.World, c *counting) {
		c.mu.Lock()
		c.Texts["0"], c.Texts["1"] = core.Text{Err: errors.New("made up")}, core.Text{Text: "#14"}
		c.mu.Unlock()
		p.wait(22 * time.Second)
		since := func() string {
			_, after, _ := strings.Cut(p.now().String(), "Not all read since ")
			return after[:min(len(after), len("00:01: made up"))]
		}
		first := since()
		if !strings.HasSuffix(first, ": made up") {
			t.Fatalf("got %q:\n%s", first, p.now())
		}
		p.shows("#11", "#14")
		p.wait(5 * time.Minute)
		if got := since(); got != first {
			t.Errorf("five minutes later it says %q, and said %q", got, first)
		}
	})
}
