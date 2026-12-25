package app

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

// lookups is which repositories GitHub is being asked about, and the numbers that it was asked about before, by the
// folder of the repository, or its name if nobody works there.
type lookups struct {
	runs map[string]bool
	once map[string][]int
}

// numbers asks GitHub about the numbers that the other panes name, while Home is open: one question for each repository.
// Those that are due are asked about all of theirs, which is when their pull requests were asked for, and the others only
// about what is new.
func (l *loop) numbers(due func(core.Repo) bool) {
	if l.Numbers == nil || !l.home {
		return
	}
	m := &l.looked
	if m.runs == nil {
		m.runs, m.once = map[string]bool{}, map[string][]int{}
	}
	for _, q := range l.view.Picture.Lookups() {
		r := q.Repo
		key := r.Dir
		if key == "" {
			key = strings.ToLower(r.Name)
		}
		if m.runs[key] || l.Pulls != nil && r.Dir != "" && !r.Pulls.Known() && r.Pulls.Err == nil { // the list may have them
			continue
		}
		if due(r) {
			m.once[key] = nil
		}
		q.Numbers = slices.DeleteFunc(q.Numbers, func(n int) bool { return slices.Contains(m.once[key], n) })
		if len(q.Numbers) == 0 {
			continue
		}
		m.runs[key], m.once[key] = true, slices.Concat(m.once[key], q.Numbers)
		l.start(func(ctx context.Context) func() {
			ctx, end := context.WithTimeout(ctx, patience)
			defer end()
			told, err := l.Numbers(ctx, r, q.Numbers)
			if err != nil {
				err = errors.New(why(err))
			}
			return func() {
				delete(m.runs, key)
				l.calmly(func() { l.view.Picture.Tell(q, told, err, l.Now()) })
			}
		})
	}
}
