package app

import (
	"cmp"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// renew makes the page of a project again, if it is the open one, so it always shows what is known now.
func (l *loop) renew() {
	p := l.pages[l.at].page
	if p.ref.Kind != core.RefTrees {
		return
	}
	d, err := l.trees(p.ref)
	if err != nil {
		p.failed = err.Error()
		return
	}
	p.doc, p.failed = &d, ""
	for _, r := range l.view.Picture.Repos {
		if r.Dir == p.ref.Name {
			p.failed = unread(r)
		}
	}
}

// unread says which source of a project did not answer, since when and why, on one line. For two there is no room to say
// why, but Home does.
func unread(r core.Repo) string {
	since := func(at time.Time) string {
		if at.IsZero() {
			return ""
		}
		return " since " + at.Format("15:04")
	}
	trees, pulls := r.Trees.Err, r.Pulls.Err
	switch {
	case trees != nil && pulls != nil:
		first := r.Trees.At
		if r.Pulls.At.Before(first) {
			first = r.Pulls.At
		}
		return "Git and GitHub did not answer" + since(first)
	case trees != nil:
		return "Not read" + since(r.Trees.At) + ": " + trees.Error()
	case pulls != nil:
		return "Pull requests not read" + since(r.Pulls.At) + ": " + strings.TrimPrefix(pulls.Error(), "GitHub did not answer: ")
	}
	return ""
}

// trees is the page of a project: its worktrees, the changed ones first.
func (l *loop) trees(ref core.Ref) (core.Document, error) {
	i := slices.IndexFunc(l.view.Picture.Repos, func(r core.Repo) bool { return r.Dir == ref.Name })
	if i < 0 && l.nowhere() {
		return core.Document{}, errors.New("the terminal did not answer")
	}
	if i < 0 {
		return core.Document{}, errors.New("no session and no pane is in this project any more")
	}
	r := l.view.Picture.Repos[i]
	if !r.Trees.Known() {
		return core.Document{}, cmp.Or(r.Trees.Err, errors.New("git has not answered yet"))
	}
	d := core.Document{Ref: ref, Title: r.Name + " worktrees", Sub: "updates by itself · tap one for its changes"}
	list := slices.Clone(r.Trees.Value)
	for _, t := range list {
		if t.Main && !t.Gone {
			d.Items = append(d.Items, core.Item{Title: "Browse the files", Sub: core.Short(t.Folder, l.Home), Open: core.Ref{Kind: core.RefFile, Name: t.Folder}})
		}
	}
	slices.SortStableFunc(list, func(a, b core.Tree) int { return cmp.Compare(b.Changed, a.Changed) })
	for _, t := range list {
		says := []string{"clean"}
		switch {
		case t.Gone:
			says[0] = "folder is missing"
		case t.Err != nil:
			says[0] = "not read: " + t.Err.Error()
		case t.Changed > 0:
			says[0] = fmt.Sprintf("%d changed", t.Changed)
		}
		if q, ok := r.Pull(t.Branch); ok {
			says = append(says, fmt.Sprintf("#%d %s", q.Number, q.State))
		}
		says = append(says, filepath.Base(t.Folder))
		d.Items = append(d.Items, core.Item{Title: t.Branch, Sub: strings.Join(says, " · "), Open: core.Ref{Kind: core.RefChanges, Name: t.Folder}})
	}
	return d, nil
}
