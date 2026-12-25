package app

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/breferrari/lens/internal/core"
)

const longWalk = time.Minute // for measuring a folder

// pastAsked is when GitHub was asked for the old pull requests of a repository, and for which branches.
type pastAsked struct {
	at       time.Time
	branches []string
}

// stands finds out more about the worktrees that git has just listed, for their card on Home.
func (l *loop) stands(r core.Repo) {
	if !l.home || r.Trees.Err != nil {
		return
	}
	if l.Stands != nil {
		ask(l, r, l.Stands, func(r *core.Repo) *core.Source[core.Stands] { return &r.Stands }, func(core.Repo) { l.rooms() })
	}
	last, branches := l.past[r.Dir], r.Finished()
	fresh := time.Since(last.at) < repast && !slices.ContainsFunc(branches, func(b string) bool { return !slices.Contains(last.branches, b) })
	if l.Past == nil || len(branches) == 0 || fresh {
		return
	}
	if l.past == nil {
		l.past = map[string]pastAsked{}
	}
	l.past[r.Dir] = pastAsked{time.Now(), branches}
	ask(l, r, l.Past, func(r *core.Repo) *core.Source[[]core.Past] { return &r.Past }, func(r core.Repo) {
		if r.Past.Err != nil {
			l.past[r.Dir] = pastAsked{time.Now().Add(repull - repast), branches} // it is asked again as soon as for the open ones
		} else if l.Stands != nil {
			ask(l, r, l.Stands, func(r *core.Repo) *core.Source[core.Stands] { return &r.Stands }, func(core.Repo) { l.rooms() })
		}
	})
}

// rooms measures what the left-over worktrees take on the disk, one after the other, because it reads all their folders.
func (l *loop) rooms() {
	if l.Room == nil || l.measures || !l.home {
		return
	}
	for _, r := range l.view.Picture.Repos {
		for _, t := range r.Trees.Value {
			if last, ok := r.Rooms[t.Folder]; !r.LeftOver(t) || ok && l.Now().Sub(last.At) < reroom {
				continue
			}
			l.measures = true
			l.start(func(ctx context.Context) func() {
				ctx, end := context.WithTimeout(ctx, longWalk)
				defer end()
				n, err := l.Room(ctx, t.Folder)
				if err != nil {
					n = 0 // left out, as it is only good to know
				}
				return func() {
					l.measures = false
					l.calmly(func() {
						for i := range l.view.Picture.Repos {
							if p := &l.view.Picture.Repos[i]; p.Dir == r.Dir {
								all := maps.Clone(p.Rooms)
								if all == nil {
									all = map[string]core.Room{}
								}
								all[t.Folder] = core.Room{Bytes: n, At: l.Now()}
								p.Rooms = all
							}
						}
						l.rooms()
					})
				}
			})
			return
		}
	}
}
