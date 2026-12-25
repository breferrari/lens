package screen

import (
	"fmt"
	"path"
	"slices"

	"github.com/breferrari/lens/internal/core"
)

// AllMentions shows also what did not fit into the rows for what other panes mention.
const AllMentions ActionKind = "show all that is mentioned"

const (
	fewMentions = 6 // that have a line of their own, or a row in a pane so small that each takes one
	chipRows    = 3 // of what has only a chip, before the rest is counted
)

// chip is a small button. Several of them share a row.
type chip struct {
	text string
	Style
	do Action
}

func (c chip) width(w int) int { return min(w-4, Width(oneLine(c.text))+2) }

func moreMentions(n int) chip {
	return chip{fmt.Sprintf("%d more", n), Style{FG: softer}, Action{Kind: AllMentions}}
}

func mentionFailures(p core.Picture) []string {
	if p.Mentions.Err == nil {
		return nil
	}
	return []string{"Not all read" + since(p.Mentions.At) + ": " + p.Mentions.Err.Error()}
}

// mentioned sorts what the other panes mention: what Lens can say more about, what has a card further up on this page, and
// the rest, of which it knows nothing but the name.
func mentioned(v View) (lines []row, cards, rest []chip) {
	shown, _ := pulls(v)
	for _, n := range v.Picture.Named() {
		c := chip{n.Text, colour(n), Action{Kind: OpenRef, Ref: n.Ref}}
		switch {
		case n.Pull != nil && slices.ContainsFunc(shown, func(q core.RepoPull) bool { return q.Ref == n.Pull.Ref }):
			c.text, c.do.Ref = mark(n.Pull.Stage)+" "+c.text, n.Pull.Ref
			cards = append(cards, c)
		case n.Listed():
			lines = append(lines, describe(v, n))
		default:
			rest = append(rest, c)
		}
	}
	return lines, cards, rest
}

// describe says all that is known about one.
func describe(v View, n core.Named) row {
	r := row{sign: bit{"·", soft}, name: bit{n.Text, colour(n)}, from: n.From, do: Action{Kind: OpenRef, Ref: n.Ref}}
	r.name.Bold = true
	if !n.Seen.IsZero() {
		r.when = ago(v.Picture.Now, n.Seen)
	}
	changed := Style{FG: warn}
	switch {
	case n.Pull != nil:
		look := Style{FG: tone(n.Pull.Stage).FG}
		r.sign, r.what, r.state, r.do.Ref = bit{mark(n.Pull.Stage), look}, n.Pull.Title, bit{stands(*n.Pull), look}, n.Pull.Ref
	case n.Commit.Subject != "":
		if r.what = n.Commit.Subject; n.Commit.On != "" {
			r.state = bit{"on " + n.Commit.On, soft}
		}
	case n.Tree != nil:
		r.path, r.what = true, "a worktree, "+n.Tree.Branch
		switch {
		case n.Tree.Err != nil: // the section of the worktrees says why
		case n.Tree.Changed > 0:
			r.sign, r.state = bit{"±", changed}, bit{fmt.Sprintf("%d changed", n.Tree.Changed), changed}
		default:
			r.state = bit{"clean", soft}
		}
	default:
		r.path, r.inWhat = true, true
		r.sign, r.state = bit{"±", changed}, bit{string(n.How), changed}
		switch len(n.Trees) {
		case 1:
			r.what = string(n.How) + " in " + path.Base(n.Trees[0].Folder)
		case 2:
			r.what = string(n.How) + " in two worktrees"
		default:
			r.what = fmt.Sprintf("%s in %d worktrees", n.How, len(n.Trees))
		}
	}
	return r
}

// mentions lists what the other panes mention: a line for each thing of which Lens knows more than the name, and chips
// for the others.
func (s *sheet) mentions() {
	p := s.v.Picture
	s.heading("MENTIONED IN YOUR OTHER PANES", 0, "")
	s.warnings(mentionFailures(p))
	s.gap()
	lines, cards, rest := mentioned(s.v)
	switch {
	case len(lines)+len(cards)+len(rest) > 0 || p.Mentions.Err != nil:
	case p.Mentions.Known():
		s.line(2, left(bit{"Nothing recognisable in the other panes yet.", soft}))
	default:
		s.line(2, left(bit{"Not looked yet.", soft}))
	}
	most, few, more := chipRows, fewMentions, 0
	if s.v.AllMentions {
		most, few = len(cards)+len(rest), len(lines)
	}
	if n := len(lines) - few; n > 0 {
		lines, more = lines[:few], n
	}
	if s.rows(lines); len(lines) > 0 && len(cards)+len(rest)+more > 0 {
		s.gap()
	}
	more += s.labelled("has a card", cards, most)
	more += s.labelled("earlier", rest, most)
	if more > 0 {
		s.labelled("", []chip{moreMentions(more)}, 1)
	}
	s.gap()
}

// colour is that of a pull request on Home if it is one of those, cyan for code, and plain for a text to read.
func colour(n core.Named) Style {
	switch n.Ref.Kind {
	case core.RefIssue:
		if n.Pull != nil {
			return Style{FG: tone(n.Pull.Stage).FG}
		}
		return Style{FG: blue}
	case core.RefFile:
		if n.Ref.Line == 0 && slices.Contains([]string{".md", ".txt", ".markdown"}, path.Ext(n.Ref.Name)) {
			return normal
		}
		return Style{FG: calm}
	case core.RefChanges: // of a file that was deleted
		return Style{FG: calm}
	case core.RefCommit:
		return Style{FG: lilac}
	}
	return normal
}

// smallMentions is the same with one row for each.
func smallMentions(v View) (out []chip) {
	lines, cards, rest := mentioned(v)
	for _, r := range lines {
		out = append(out, chip{r.sign.text + " " + r.name.text + ": " + r.what, r.name.Style, r.do})
	}
	out = slices.Concat(out, cards, rest)
	if n := len(out) - fewMentions; n > 0 && !v.AllMentions {
		return append(out[:fewMentions], moreMentions(n))
	}
	return out
}
