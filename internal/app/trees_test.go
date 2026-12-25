package app_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/git"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/world/reference"
)

func openTrees(dir string) screen.Action {
	return openThis(core.Ref{Kind: core.RefTrees, Name: dir})
}

func openChanges(dir string) screen.Action {
	return openThis(core.Ref{Kind: core.RefChanges, Name: dir})
}

// The page of a project, and the changes of its worktrees, by taps from Home.
func TestWorktreesLookLikeThePrototype(t *testing.T) {
	t.Parallel()
	w, openers := projects(t)
	dev := func(n string) string { return filepath.Join(w.Home, "dev", n) }
	known := invented(t, w, filepath.Join(w.Bin, "gh")) // the saved list is from before the next line changes a file
	if err := errors.Join(
		os.WriteFile(dev("storefront.empty-cart/src/search.ts"), []byte("// Finds products by name.\nexport const search = 2\n"), 0o600),
		os.WriteFile(filepath.Join(w.Home, "colours"), []byte(reference.ChangesColours), 0o600),
	); err != nil {
		t.Fatal(err)
	}
	of := func(r core.Repo) core.Repo {
		return known.Repos[slices.IndexFunc(known.Repos, func(k core.Repo) bool { return k.Dir == r.Dir })]
	}
	with := app.App{
		Openers: openers, Home: w.Home, Repositories: git.Repos{Env: w.Env()}.Repositories,
		Trees: func(_ context.Context, r core.Repo) ([]core.Tree, error) { return of(r).Trees.Value, of(r).Trees.Err },
		Pulls: func(_ context.Context, r core.Repo) ([]core.Pull, error) { return of(r).Pulls.Value, of(r).Pulls.Err },
	}
	runApp(t, with, func(p *pane, a *agent, _ *counting) {
		one, two := session("a", core.Working), session("bb", core.Working)
		one.Folder, two.Folder = dev("shop-api"), dev("storefront")
		a.say(one, two)
		p.wait(35 * time.Second)
		for _, size := range [][2]int{{50, 40}, {104, 44}} {
			for _, c := range []struct{ project, name, tree string }{
				{"storefront", "worktrees", ""}, {"storefront", "changes", "storefront.empty-cart"},
				{"shop-api", "changes-untracked", "shop-api.orders-table"}, {"shop-api", "changes-none", "shop-api.keep-cart"},
			} {
				p.resize(size[0], 100, cellW, cellH) // so tall that all of Home shows
				p.wait(3 * time.Second)
				p.tap(openTrees(dev(c.project + "/.git")))
				p.wait(time.Second)
				if c.tree != "" {
					p.tap(openChanges(dev(c.tree)))
					p.wait(time.Second)
				}
				p.resize(size[0], taller(size[0], size[1]), cellW, cellH)
				p.wait(3 * time.Second)
				check(t, c.name, cut(p.now(), size[1]))
				p.tap(home)
			}
		}
	})
}

// A file named in the changes is the one of that worktree, although each of them has it.
func TestAFileInTheChangesIsTheOneOfThatWorktree(t *testing.T) {
	t.Parallel()
	w, openers := projects(t)
	at := filepath.Join(w.Home, "dev/shop-api.orders-table")
	if err := os.WriteFile(filepath.Join(at, "src/search.ts"), []byte("of this one\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	repos := git.Repos{Env: w.Env()}
	runApp(t, app.App{Openers: openers, Home: w.Home, Repositories: repos.Repositories, Trees: repos.Trees}, func(p *pane, a *agent, _ *counting) {
		s := session("a", core.Working)
		s.Folder = filepath.Join(w.Home, "dev/shop-api")
		a.say(s)
		p.wait(35 * time.Second)
		p.tap(openTrees(filepath.Join(s.Folder, ".git")))
		p.wait(time.Second)
		p.tap(openThis(core.Ref{Kind: core.RefFile, Name: s.Folder})) // Browse the files
		p.wait(time.Second)
		p.shows("shop-api/", "~/dev/shop-api", "src")
		p.tap(screen.Action{Kind: screen.GoBack})
		p.wait(time.Second)
		p.tap(openChanges(at))
		p.wait(time.Second)
		p.tap(openThis(core.Ref{Kind: core.RefFile, Name: "src/search.ts"}))
		p.wait(time.Second)
		p.shows("~/dev/shop-api.orders-table/src/search.ts")
	})
}

// woods is the worktrees of one project, which a test changes.
type woods struct {
	mu    sync.Mutex
	list  []core.Tree
	err   error
	asked int
}

func (w *woods) trees(context.Context, core.Repo) ([]core.Tree, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.asked++
	return w.list, w.err
}

func (w *woods) set(err error, list ...core.Tree) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.list, w.err = list, err
}

func TestThePageOfAProjectUpdatesByItself(t *testing.T) {
	t.Parallel()
	h, wood := &hub{lists: map[string][]core.Pull{"shop": {{Number: 7, Stage: core.Draft, State: "draft", Branch: "icons"}}}}, &woods{}
	trunk, icons := core.Tree{Folder: "/shop", Branch: "main", Main: true}, core.Tree{Folder: "/shop.icons", Branch: "icons"}
	wood.set(nil, trunk, icons)
	with := app.App{Repositories: h.repositories, Pulls: h.pulls, Trees: wood.trees, Now: func() time.Time { return time.Now().UTC() }}
	runApp(t, with, func(p *pane, a *agent, _ *counting) {
		s := session("a", core.Working)
		s.Folder = "/shop"
		a.say(s)
		p.wait(65 * time.Second)
		p.shows("WORKTREES", "2 worktrees ", "1 more, nothing changed")
		p.tap(openTrees("/shop/.git"))
		p.shows("shop worktrees", "Browse the files", "clean · shop ", "clean · #7 draft · shop.icons")

		icons.Changed = 2
		wood.set(nil, trunk, icons)
		p.wait(35 * time.Second)
		p.shows("2 changed · #7 draft · shop.icons")
		if text := p.now().String(); !strings.Contains(text, "│ icons ") || strings.Index(text, "│ icons ") > strings.Index(text, "│ main ") {
			t.Errorf("the changed one is not first:\n%s", text)
		}

		// FR-025, and invariant 8: what is missing or cannot be read is not clean.
		icons.Changed, icons.Gone = 0, true
		trunk.Err = errors.New("git failed: odd")
		wood.set(nil, trunk, icons)
		p.wait(35 * time.Second)
		p.shows("folder is missing · #7 draft · shop.icons", "not read: git failed: odd · shop")
		p.hides("clean")

		// The list stays when git does not answer, with its age.
		wood.set(errors.New("git did not answer in time"))
		p.wait(35 * time.Second)
		p.shows("Not read since 00:0", "folder is missing")

		// Nobody works there any more.
		a.say(session("a", core.Working))
		p.wait(35 * time.Second)
		p.shows("no session and no pane is in this project", "folder is missing")
	})
}

// The worktrees are looked at twice as often as the pull requests.
func TestHowOftenItLooks(t *testing.T) {
	t.Parallel()
	h, wood := &hub{}, &woods{}
	pulls := &woods{}
	with := app.App{Repositories: h.repositories, Trees: wood.trees, Pulls: func(ctx context.Context, r core.Repo) ([]core.Pull, error) {
		_, err := pulls.trees(ctx, r)
		return nil, err
	}}
	runApp(t, with, func(p *pane, a *agent, _ *counting) {
		s := session("a", core.Working)
		s.Folder = "/shop"
		a.say(s)
		p.wait(10*time.Minute + 5*time.Second)
		if wood.asked < 18 || wood.asked > 21 || pulls.asked < 9 || pulls.asked > 11 {
			t.Errorf("in ten minutes it asked %d times for the worktrees and %d times for the pull requests", wood.asked, pulls.asked)
		}
	})
}
