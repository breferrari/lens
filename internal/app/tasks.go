package app

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"time"

	"github.com/breferrari/lens/internal/core"
)

const retask = 10 * time.Second // between looks at the tasks of a project, on Home

// tasked is when the grounds were looked at, by their Dir, and what git said about folders.
type tasked struct {
	at    map[string]time.Time
	runs  map[string]bool
	asked []string // the folders of sessions and panes that git was asked about last

	inner    []string    // the projects that workspaces name, when git was asked about them
	repos    []core.Repo // what it said, with the worktrees of each
	failed   error
	innerAt  time.Time
	innerRun bool
	read     reading
}

// tasks reads the tasks of the projects that somebody works in, while they can be seen. Each ground is read for itself,
// so that a slow one holds up nobody.
func (l *loop) tasks() {
	open := l.board()
	if l.Boards == nil || !l.home && open == "" || l.down != nil || !l.found.asked {
		return
	}
	t := &l.tasked
	if t.at == nil {
		t.at, t.runs = map[string]time.Time{}, map[string]bool{}
	}
	l.inner()
	l.view.Picture.Grounds = l.grounds()
	wait := retask
	of, known := l.ground(open)
	if known {
		wait = again - again/10 // or a look that came a moment early would count for nothing
	}
	for _, g := range l.view.Picture.Grounds {
		if t.runs[g.Dir] || known && g.Dir != of.Dir || !t.at[g.Dir].IsZero() && time.Since(t.at[g.Dir]) < wait {
			continue
		}
		t.runs[g.Dir], t.at[g.Dir] = true, time.Now()
		l.start(func(ctx context.Context) func() {
			ctx, end := context.WithTimeout(ctx, patience)
			defer end()
			list, err := l.Boards(ctx, g)
			if err != nil {
				err = errors.New(why(err))
			}
			can := l.Edit != nil && l.Edits != nil && l.Edits()
			return func() {
				delete(t.runs, g.Dir)
				l.calmly(func() {
					l.view.Edits = can
					for i := range l.view.Picture.Grounds {
						if at := &l.view.Picture.Grounds[i]; at.Dir == g.Dir {
							at.Boards.Set(list, err, l.Now())
							if err == nil {
								l.noticeTasks(list)
							}
						}
					}
				})
				l.tasks() // one may name others
			}
		})
	}
}

// board is the project whose board or task is open, or "".
func (l *loop) board() string {
	if l.home {
		return ""
	}
	switch r := l.pages[l.at].ref; r.Kind {
	case core.RefBoard:
		return r.Name
	case core.RefTask:
		return r.In
	}
	return ""
}

// grounds are the repositories that somebody works in, the folders that are in none, and what the workspaces among them
// name. One whose worktrees git has not told yet waits for that, or its tasks would change right after they came.
func (l *loop) grounds() (out []core.Ground) {
	p, t := l.view.Picture, l.tasked
	add := func(g core.Ground) {
		if i := slices.IndexFunc(out, func(o core.Ground) bool { return o.Dir == g.Dir }); i >= 0 {
			for _, f := range g.Folders {
				if !slices.Contains(out[i].Folders, f) {
					out[i].Folders = append(slices.Clone(out[i].Folders), f)
				}
			}
			return
		}
		if i := slices.IndexFunc(p.Grounds, func(o core.Ground) bool { return o.Dir == g.Dir }); i >= 0 {
			g.Boards = p.Grounds[i].Boards
		}
		out = append(out, g)
	}
	repos := func(list []core.Repo) {
		for _, r := range list {
			if r.Trees.Known() || r.Trees.Err != nil || l.Trees == nil {
				add(core.Ground{Dir: r.Dir, Name: r.Name, Folders: r.Folders, Trees: r.Trees.Value, Err: r.Trees.Err})
			}
		}
	}
	alone := func(folders []string, known []core.Repo, err error) {
		for _, f := range folders {
			if !slices.ContainsFunc(known, func(r core.Repo) bool { return slices.Contains(r.Folders, f) }) {
				add(core.Ground{Dir: f, Name: core.Readable(filepath.Base(f)), Folders: []string{f}, Err: err})
			}
		}
	}
	asked := t.asked
	if l.Repositories == nil {
		asked = l.works()
	}
	repos(p.Repos)
	alone(asked, p.Repos, p.NoRepos)
	repos(t.repos)
	alone(t.inner, t.repos, t.failed)
	return out
}

// inner asks git about the projects that workspaces name, as if somebody worked there.
func (l *loop) inner() {
	t := &l.tasked
	var names []string
	for _, g := range l.view.Picture.Grounds {
		for _, b := range g.Boards.Value {
			names = append(names, b.Projects...)
		}
	}
	slices.Sort(names)
	names = slices.Compact(names)
	if l.Repositories == nil || len(names) == 0 {
		t.inner, t.repos = names, nil
		return
	}
	if t.innerRun || slices.Equal(names, t.inner) && time.Since(t.innerAt) < retree {
		return
	}
	t.innerRun = true
	l.start(func(ctx context.Context) func() {
		ctx, end := context.WithTimeout(ctx, patience)
		defer end()
		repos, err := l.Repositories(ctx, names)
		if err != nil {
			err = errors.New(why(err))
		}
		for i := range repos {
			if l.Trees != nil {
				trees, err := l.Trees(ctx, repos[i])
				repos[i].Trees.Set(trees, err, time.Now())
			}
		}
		return func() {
			t.innerRun, t.innerAt = false, time.Now()
			t.inner, t.repos, t.failed = names, repos, err
			l.tasks()
		}
	})
}
