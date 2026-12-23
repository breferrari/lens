package app

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// pulls asks for the pull requests of every repository that somebody works in, while Home can be seen. Each one is asked
// for itself, so that a slow one holds up nobody.
func (l *loop) pulls() {
	if l.Repositories == nil || l.Pulls == nil || l.pulling > 0 || !l.home || !l.found.asked || !l.pulled.IsZero() && time.Since(l.pulled) < repull {
		return
	}
	l.pulling, l.pulled = 1, time.Now()
	folders := l.works()
	l.start(func(ctx context.Context) func() {
		ctx, end := context.WithTimeout(ctx, patience)
		defer end()
		repos, err := l.Repositories(ctx, folders)
		return func() {
			l.pulling--
			l.calmly(func() { l.meet(repos, err) })
			for _, r := range repos {
				l.pullsOf(r)
			}
		}
	})
}

func (l *loop) pullsOf(r core.Repo) {
	l.pulling++
	l.start(func(ctx context.Context) func() {
		ctx, end := context.WithTimeout(ctx, patience)
		defer end()
		list, err := l.Pulls(ctx, r)
		if err != nil {
			err = errors.New(why(err))
		}
		return func() {
			l.pulling--
			l.calmly(func() {
				for i := range l.view.Picture.Repos {
					if p := &l.view.Picture.Repos[i]; p.Dir == r.Dir {
						p.Pulls.Set(list, err, l.Now())
					}
				}
			})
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
			now[i].Pulls = old.Pulls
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
	for _, p := range l.found.Panes {
		if p.ID != l.view.Picture.Own {
			out = append(out, p.Folder)
		}
	}
	slices.Sort(out)
	return slices.DeleteFunc(slices.Compact(out), func(d string) bool { return d == "" })
}
