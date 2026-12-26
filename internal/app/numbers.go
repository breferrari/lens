package app

import (
	"cmp"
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
	lists   map[string]bool  // the repositories whose list of open pull requests is being asked for
}

// newLookups is before anything was asked.
func newLookups() lookups {
	return lookups{map[string]bool{}, map[string][]int{}, map[string][]string{}, map[string][]int{}, map[string]bool{}}
}

// key says which repository it is about.
func key(r core.Repo) string { return cmp.Or(r.Dir, strings.ToLower(r.Name)) }

// forget drops what nobody asks about any more, so that it does not wait for its turn if it is named again.
func (m *lookups) forget(now []core.Lookup) {
	for k := range m.once {
		var q core.Lookup
		if i := slices.IndexFunc(now, func(q core.Lookup) bool { return key(q.Repo) == k }); i >= 0 {
			q = now[i]
		}
		m.once[k] = slices.DeleteFunc(m.once[k], func(n int) bool { return !slices.Contains(q.Numbers, n) })
		m.commits[k] = slices.DeleteFunc(m.commits[k], func(h string) bool { return !slices.Contains(q.Commits, h) })
	}
}

// numbers asks GitHub about the numbers and the commits that the other panes name, while Home is open: one question for each repository.
// Those that are due are asked about all of theirs, which is when their pull requests were asked for, and the others only
// about what is new.
func (l *loop) numbers(due func(core.Repo) bool) {
	if l.Numbers == nil || !l.home {
		return
	}
	m := &l.looked
	list := l.view.Picture.Lookups()
	m.forget(list)
	for _, q := range list {
		r, key := q.Repo, key(q.Repo)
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
				l.calmly(func() {
					l.view.Picture.Tell(q, told, err, l.Now())
					l.unlisted(r)
				})
			}
		})
	}
}

// unlisted asks for the list of open pull requests again if GitHub named one that is not in it, so that its card does not
// come a minute later than its mention. It asks once for each, because the list can be too long to have it. While the list
// is on its way it asks nothing: when that comes, GitHub is asked about the numbers again, and what it says leads here.
func (l *loop) unlisted(r core.Repo) {
	i := slices.IndexFunc(l.view.Picture.Repos, r.Same)
	if i < 0 || l.Pulls == nil || !l.home || l.looked.lists[r.Dir] {
		return
	}
	now, fresh := l.view.Picture.Repos[i], false
	for _, n := range slices.AppendSeq(slices.Clone(now.Numbers.Value), maps.Values(now.Of)) {
		there := slices.ContainsFunc(now.Pulls.Value, func(q core.Pull) bool { return q.Number == n.Number })
		if n.Pull && n.State == "open" && !there && !slices.Contains(l.looked.listed[r.Dir], n.Number) {
			l.looked.listed[r.Dir], fresh = append(l.looked.listed[r.Dir], n.Number), true
		}
	}
	if fresh {
		l.askPulls(now)
	}
}
