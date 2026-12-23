package screen

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/breferrari/lens/internal/core"
)

// byName is the repositories in an order that does not change with who works.
func byName(p core.Picture) []core.Repo {
	return slices.SortedStableFunc(slices.Values(p.Repos), func(a, b core.Repo) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Dir, b.Dir))
	})
}

func openTrees(r core.Repo) Action {
	return Action{Kind: OpenRef, Ref: core.Ref{Kind: core.RefTrees, Name: r.Dir}}
}

// treeRows has a tile for each project.
func treeRows(p core.Picture, w int) []row {
	var c []card
	for _, r := range byName(p) {
		l := []line{{r.Name, Style{Bold: true}}, {counts(r), dim}}
		if err := r.Trees.Err; err != nil {
			since := ""
			if r.Trees.Known() {
				since = " since " + r.Trees.At.Format("15:04")
			}
			l = append(l, line{"not read" + since + ": " + err.Error(), Style{FG: bad}})
		}
		c = append(c, card{tileBG, l, openTrees(r)})
	}
	if len(c) == 0 {
		return nil
	}
	return append([]row{heading("WORKTREES")}, tiles(c, w, 2)...)
}

// counts says how many worktrees there are and how many of them have changes.
func counts(r core.Repo) string {
	switch {
	case r.Trees.Known():
	case r.Trees.Err != nil:
		return "its worktrees are not known"
	default:
		return "looking…"
	}
	changed, unread := 0, 0
	for _, t := range r.Trees.Value {
		if t.Changed > 0 {
			changed++
		}
		if t.Err != nil {
			unread++
		}
	}
	said := fmt.Sprintf("%d worktrees", len(r.Trees.Value))
	if len(r.Trees.Value) == 1 {
		said = "1 worktree"
	}
	if said += fmt.Sprintf(" · %d with uncommitted changes", changed); unread > 0 {
		said += fmt.Sprintf(", %d not read", unread)
	}
	return said
}
