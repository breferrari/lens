package app

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

// lookups is which repositories GitHub is being asked about, and the numbers and commits that it was asked about before, by
// the folder of the repository, or its name if nobody works there.
type lookups struct {
	runs    map[string]bool
	once    map[string][]int
	commits map[string][]string
	listed  map[string][]int // open pull requests for which the list was asked for again
}

// numbers asks GitHub about the numbers and the commits that the other panes name, while Home is open: one question for each repository.
// Those that are due are asked about all of theirs, which is when their pull requests were asked for, and the others only
// about what is new.
func (l *loop) numbers(due func(core.Repo) bool) {
	if l.Numbers == nil || !l.home {
		return
	}
	m := &l.looked
	if m.runs == nil {
		m.runs, m.once, m.commits, m.listed = map[string]bool{}, map[string][]int{}, map[string][]string{}, map[string][]int{}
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
			m.once[key], m.commits[key] = nil, nil
		}
		q.Numbers = slices.DeleteFunc(q.Numbers, func(n int) bool { return slices.Contains(m.once[key], n) })
		q.Commits = slices.DeleteFunc(q.Commits, func(h string) bool { return slices.Contains(m.commits[key], h) })
		if len(q.Numbers)+len(q.Commits) == 0 {
			continue
		}
		m.runs[key], m.once[key], m.commits[key] = true, slices.Concat(m.once[key], q.Numbers), slices.Concat(m.commits[key], q.Commits)
		l.start(func(ctx context.Context) func() {
			ctx, end := context.WithTimeout(ctx, patience)
			defer end()
			told, err := l.Numbers(ctx, q)
			if err != nil {
				err = errors.New(why(err))
			}
			return func() {
				delete(m.runs, key)
				l.calmly(func() { l.view.Picture.Tell(q, told, err, l.Now()) })
				l.unlisted(r, key, told)
			}
		})
	}
}

// unlisted asks for the list of open pull requests again if GitHub just named one that is not in it, so that its card does
// not come a minute later than its mention. It asks once for each, because the list can be too long to have it.
func (l *loop) unlisted(r core.Repo, key string, told core.Told) {
	i := slices.IndexFunc(l.view.Picture.Repos, r.Same)
	if i < 0 || l.Pulls == nil || r.Dir == "" {
		return
	}
	now, fresh := l.view.Picture.Repos[i], false
	for _, n := range slices.AppendSeq(slices.Clone(told.Numbers), maps.Values(told.Of)) {
		there := slices.ContainsFunc(now.Pulls.Value, func(q core.Pull) bool { return q.Number == n.Number })
		if n.Pull && n.State == "open" && !there && !slices.Contains(l.looked.listed[key], n.Number) {
			l.looked.listed[key], fresh = append(l.looked.listed[key], n.Number), true
		}
	}
	if fresh {
		l.askPulls(now)
	}
}
