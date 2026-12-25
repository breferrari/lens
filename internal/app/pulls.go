package app

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// repos asks for the worktrees and the pull requests of every repository that somebody works in, while they can be
// seen. Each one is asked for itself, so that a slow one holds up nobody.
func (l *loop) repos() {
	pulls := l.home || l.pages[l.at].ref.Kind == core.RefTrees
	seen := pulls || l.board() != ""
	if l.Repositories == nil || l.asking > 0 || !seen || !l.found.asked || !l.asked.IsZero() && time.Since(l.asked) < retree {
		return
	}
	l.asking, l.asked = 1, time.Now()
	pulls = pulls && (l.pulled.IsZero() || time.Since(l.pulled) > repull-retree/2) // every second time
	if pulls {
		l.pulled = l.asked
	}
	folders := l.works()
	l.start(func(ctx context.Context) func() {
		ctx, end := context.WithTimeout(ctx, patience)
		defer end()
		repos, err := l.Repositories(ctx, folders)
		return func() {
			l.asking--
			before := l.view.Picture.Repos
			l.calmly(func() { l.meet(repos, err) })
			if pulls && l.home {
				l.calmly(l.view.Picture.Forget)
				l.numbers(func(r core.Repo) bool { return r.Dir == "" || l.Pulls == nil }) // the others come after their pull requests
			}
			l.tasked.asked = folders
			for _, r := range repos {
				if l.Trees != nil {
					ask(l, r, l.Trees, func(r *core.Repo) *core.Source[[]core.Tree] { return &r.Trees }, l.stands)
				}
				is := func(b core.Repo) bool { return b.Dir == r.Dir }
				if l.Pulls != nil && (pulls || !slices.ContainsFunc(before, is)) { // a new one does not wait for its turn
					l.askPulls(r)
				}
			}
		}
	})
}

// askPulls asks GitHub for the open pull requests of a repository, unless it is being asked: of two answers the older one
// could come last.
func (l *loop) askPulls(r core.Repo) {
	if l.looked.lists[r.Dir] {
		return
	}
	l.looked.lists[r.Dir] = true
	if l.hub++; l.hub == 1 {
		l.view.Asking = l.view.Beat
	}
	ask(l, r, l.Pulls, func(r *core.Repo) *core.Source[[]core.Pull] { return &r.Pulls }, func(r core.Repo) {
		l.noticePulls(r)
		l.numbers(r.Same)
	}, func() {
		delete(l.looked.lists, r.Dir)
		if l.hub--; l.hub == 0 {
			l.view.Asking = 0
		}
	})
}

// ask fills one source of a repository, and then goes on with it. ended hears of the answer also if the repository is gone.
func ask[T any](l *loop, r core.Repo, get func(context.Context, core.Repo) (T, error), source func(*core.Repo) *core.Source[T], then func(core.Repo), ended ...func()) {
	l.asking++
	l.start(func(ctx context.Context) func() {
		ctx, end := context.WithTimeout(ctx, patience)
		defer end()
		list, err := get(ctx, r)
		if err != nil {
			err = errors.New(why(err))
		}
		return func() {
			l.asking--
			for _, f := range ended {
				f()
			}
			l.calmly(func() {
				for i := range l.view.Picture.Repos {
					if p := &l.view.Picture.Repos[i]; p.Dir == r.Dir {
						source(p).Set(list, err, l.Now())
						if then != nil {
							then(*p)
						}
					}
				}
			})
			l.tasks()
		}
	})
}

// meet takes the repositories that are there now, with what is known of each. One that nobody works in any more goes,
// but not if git could not tell.
func (l *loop) meet(repos []core.Repo, err error) {
	p := &l.view.Picture
	now := slices.Clone(repos)
	for _, old := range p.Repos {
		i := slices.IndexFunc(now, func(r core.Repo) bool { return r.Dir == old.Dir })
		if i >= 0 {
			now[i].Pulls, now[i].On, now[i].Numbers, now[i].Of = old.Pulls, old.On, old.Numbers, old.Of
			now[i].Trees, now[i].Stands, now[i].Past, now[i].Rooms = old.Trees, old.Stands, old.Past, old.Rooms
		} else if err != nil {
			now = append(now, old)
		}
	}
	p.Repos, p.NoRepos = now, err
}

// works is the folders of the sessions and of the other panes.
func (l *loop) works() (out []string) {
	for _, s := range l.view.Picture.Sessions.Value {
		out = append(out, s.Folder)
	}
	panes, own := l.places()
	for _, p := range panes {
		if p.ID != own {
			out = append(out, p.Folder)
		}
	}
	slices.Sort(out)
	return slices.DeleteFunc(slices.Compact(out), func(d string) bool { return d == "" })
}
