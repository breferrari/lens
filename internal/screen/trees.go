package screen

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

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

// trees has a card for each project in a wide pane, and one list of them in a narrow one.
func (s *sheet) trees() {
	list := byName(s.v.Picture)
	if len(list) == 0 {
		return
	}
	s.heading("WORKTREES", 0, "")
	for _, r := range list {
		if err := r.Trees.Err; err != nil {
			s.warnings([]string{r.Name + " not read" + since(r.Trees.At) + ": " + err.Error()})
		}
	}
	var cards []panel
	names := 12
	for _, r := range list {
		names = max(names, Width(oneLine(r.Name))+2)
	}
	names = min(names, max(12, s.W-6-13-17))
	all := panel{edge: rules}
	for _, r := range list {
		many, state := treeCount(r), treeState(r)
		if s.W >= 90 {
			cards = append(cards, panel{edge: rules, lines: []ends{left(bit{r.Name, strong}, bit{"  " + many, soft}), left(state)}, do: openTrees(r)})
			continue
		}
		name := clip(r.Name, names-1)
		name += strings.Repeat(" ", names-Width(name))
		state.text = clip(state.text, max(16, s.W-6-names-13))
		state.text += strings.Repeat(" ", max(0, 16-Width(state.text)))
		all.lines = append(all.lines, ends{left: []bit{{name, strong}, {many, soft}}, right: []bit{state}})
		all.each = append(all.each, openTrees(r))
	}
	if s.W >= 90 {
		s.panels(cards, 3)
	} else {
		s.panels([]panel{all}, 1)
	}
	s.gap()
}

func treeCount(r core.Repo) string {
	switch n := len(r.Trees.Value); {
	case !r.Trees.Known():
		return ""
	case n == 1:
		return "1 worktree"
	default:
		return fmt.Sprintf("%d worktrees", n)
	}
}

func treeState(r core.Repo) bit {
	changed, unread := 0, 0
	for _, t := range r.Trees.Value {
		if t.Changed > 0 {
			changed++
		}
		if t.Err != nil {
			unread++
		}
	}
	switch {
	case r.Trees.Err != nil:
		return bit{"✗ not read", Style{FG: bad}}
	case !r.Trees.Known():
		return bit{"looking…", soft}
	case unread > 0 && changed > 0:
		return bit{fmt.Sprintf("± %d, %d not read", changed, unread), Style{FG: bad}}
	case unread > 0:
		return bit{fmt.Sprintf("✗ %d not read", unread), Style{FG: bad}}
	case changed > 0:
		return bit{fmt.Sprintf("± %d with changes", changed), Style{FG: warn}}
	}
	return bit{"✓ clean", normal}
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
