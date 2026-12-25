package app_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/git"
	"github.com/breferrari/lens/internal/github"
	"github.com/breferrari/lens/internal/reader"
)

// The card of the worktrees with the real git, from an invented project to the screen.
func TestTheCardOfTheWorktreesOnHome(t *testing.T) {
	t.Parallel()
	w, _ := projects(t)
	dir := filepath.Join(w.Home, "dev/storefront")
	x := exec.Command("git", "worktree", "add", "-q", "-b", "old-banner", dir+".old-banner")
	x.Dir, x.Env = dir, w.Env()
	if o, err := x.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, o)
	}
	if err := os.WriteFile(dir+".icons/src/cart1.ts", []byte("other\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	repos := git.Repos{Env: w.Env()}
	hub := github.Client{Command: filepath.Join(w.Bin, "gh"), Env: w.Env()}
	with := app.App{Home: w.Home, Repositories: repos.Repositories, Trees: repos.Trees, Pulls: hub.Pulls, Past: hub.Past,
		Stands: (&git.Stander{Repos: repos}).Stands, Room: reader.Room}
	runApp(t, with, func(p *pane, a *agent, _ *counting) {
		s := session("a", core.Working)
		s.Folder = dir + ".icons"
		a.say(s)
		p.resize(46, 200, cellW, cellH)
		p.wait(65 * time.Second)
		p.shows("storefront  5 worktrees", "1 left over · less than 1 MB", "main  where you work", "nothing changed",
			"storefront.empty-cart", "3 files  +3 −0", "also changed in storefront.icons:", "src/cart1.ts", "no session, no task",
			"storefront.icons", "1 file  +1 −0", "✗ #81", "storefront.old-banner", "left over: #79 is merged", "1 more, nothing changed")
		for _, not := range []string{"not read", "not pushed", "with origin"} {
			p.hides(not)
		}
	})
}

// rest counts what was asked, and answers with what a test gives.
type rest struct {
	mu                    sync.Mutex
	stands, past, rooms   int
	branches              []string
	pastFails, roomsFails error
}

func (k *rest) count(n *int) { k.mu.Lock(); defer k.mu.Unlock(); *n++ }

// Old pull requests are asked for rarely, but at once for a new branch, and the room is measured only of what is left over.
func TestHowOftenItAsksAboutTheRest(t *testing.T) {
	t.Parallel()
	h, wood, k := &hub{}, &woods{}, &rest{}
	trunk, one := core.Tree{Folder: "/shop", Branch: "main", Main: true}, core.Tree{Folder: "/shop.one", Branch: "one"}
	wood.set(nil, trunk, one)
	with := app.App{
		Repositories: h.repositories, Trees: wood.trees,
		Stands: func(_ context.Context, r core.Repo) (out core.Stands, _ error) {
			k.count(&k.stands)
			out.Trees = map[string]core.Standing{}
			for _, x := range r.Trees.Value {
				for _, q := range r.Past.Value {
					if q.Branch == x.Branch {
						out.Trees[x.Folder] = core.Standing{Left: q}
					}
				}
			}
			return out, nil
		},
		Past: func(_ context.Context, r core.Repo) (out []core.Past, _ error) {
			k.count(&k.past)
			k.mu.Lock()
			defer k.mu.Unlock()
			if k.branches = r.Finished(); k.pastFails != nil {
				return nil, k.pastFails
			}
			for i, b := range k.branches {
				out = append(out, core.Past{Number: i + 7, Branch: b, Merged: true})
			}
			return out, nil
		},
		Room: func(_ context.Context, folder string) (int64, error) {
			k.count(&k.rooms)
			if !strings.HasPrefix(folder, "/shop.") {
				t.Errorf("it measured %s", folder)
			}
			k.mu.Lock()
			defer k.mu.Unlock()
			return 2_000_000_000, k.roomsFails
		},
	}
	seen := func(past, rooms int, branches ...string) {
		t.Helper()
		k.mu.Lock()
		defer k.mu.Unlock()
		if k.past != past || k.rooms != rooms || !slices.Equal(k.branches, branches) {
			t.Errorf("it asked %d times for pull requests, the last time for %v, and measured %d times, want %d, %v and %d", k.past, k.branches, k.rooms, past, branches, rooms)
		}
	}
	runApp(t, with, func(p *pane, a *agent, _ *counting) {
		s := session("a", core.Working)
		s.Folder = "/shop"
		a.say(s)
		p.wait(5 * time.Minute)
		seen(1, 1, "one")
		p.shows("1 left over · about 2.0 GB", "left over: #7 is merged")

		two := core.Tree{Folder: "/shop.two", Branch: "two"}
		wood.set(nil, trunk, one, two)
		p.wait(time.Minute)
		seen(2, 2, "one", "two")
		p.shows("2 left over · about 4.0 GB")

		one.Changed = 1 // somebody works in it again, and what was found out before says nothing about that
		wood.set(nil, trunk, one, two)
		k.mu.Lock()
		k.pastFails = errors.New("GitHub did not answer in time")
		k.mu.Unlock()
		p.wait(12 * time.Minute)
		p.shows("1 left over · about 2.0 GB", "old pull requests not read since", "GitHub did not answer in time")
		k.mu.Lock()
		if k.past < 4 || k.past > 7 || k.rooms != 2 || k.stands < 30 {
			t.Errorf("it asked %d times for pull requests and %d times how they stand, and measured %d times", k.past, k.stands, k.rooms)
		}
		k.pastFails, k.roomsFails = nil, errors.New("odd")
		k.mu.Unlock()
		p.wait(time.Hour)
		p.shows("1 left over ")
		p.hides("about 2")
		p.hides("odd")
	})
}
