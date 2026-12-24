package app

import (
	"cmp"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

// reading is the text of the task that was drawn last, so that it is made once for each version of it.
type reading struct {
	task core.Task
	text []core.Paragraph
}

// ground is the one that a board is from.
func (l *loop) ground(board string) (core.Ground, bool) {
	for _, g := range l.view.Picture.Grounds {
		if slices.ContainsFunc(g.Boards.Value, func(b core.Board) bool { return b.Dir == board }) {
			return g, true
		}
	}
	return core.Ground{}, false
}

// planned is the page of a board or of a task, from what was read last.
func (l *loop) planned(ref core.Ref) (core.Document, error) {
	dir := cmp.Or(ref.In, ref.Name)
	b, there := l.view.Picture.Board(dir)
	switch {
	case there:
	case l.nowhere():
		return core.Document{}, errors.New("the terminal did not answer")
	default:
		return core.Document{}, errors.New("no session and no pane is in this project any more, or it has no tasks")
	}
	d := core.Document{Ref: ref, Title: b.Name, Board: &b}
	if ref.Kind == core.RefBoard {
		d.Sub = "from its folder · updates by itself"
		if n := len(b.Trees); n > 1 {
			d.Sub = fmt.Sprintf("from %d worktrees · updates by itself", n)
		}
		return d, nil
	}
	t, there := b.Task(ref.Name)
	if !there {
		return core.Document{}, errors.New("it is not on the board any more")
	}
	d.Task, d.Title = &t, t.Title
	says := slices.DeleteFunc([]string{t.ID, t.Status, t.Priority, b.Name}, func(s string) bool { return s == "" })
	d.Sub = strings.Join(says, " · ")
	d.Text = l.details(b, t)
	return d, nil
}

var (
	faint   = core.Style{Dim: true}
	waiting = core.Style{FG: core.Color{Kind: core.Palette, R: 3}}
	met     = core.Style{FG: core.Color{Kind: core.Palette, R: 2}}
)

// details is all that a task says, and before it what it waits for and whose it is.
func (l *loop) details(b core.Board, t core.Task) (out []core.Paragraph) {
	for _, x := range b.Waits(t) {
		text := "waits for " + x.ID + " " + x.Title
		out = append(out, core.Paragraph{Spans: []core.Span{{Text: text, Style: waiting}}, Indent: 2, Open: b.TaskRef(x)})
	}
	var about []string
	add := func(name string, what ...string) {
		if s := strings.Join(what, ", "); s != "" {
			about = append(about, name+s)
		}
	}
	add("for ", t.Assignees...)
	add("milestone ", t.Milestone)
	add("part of ", t.Parent)
	add("labels ", t.Labels...)
	if len(about) > 0 {
		out = append(out, core.Paragraph{Spans: []core.Span{{Text: strings.Join(about, " · "), Style: faint}}})
	}
	if l.tasked.read.text == nil || !reflect.DeepEqual(l.tasked.read.task, t) {
		l.tasked.read = reading{t, l.written(t)}
	}
	text := l.tasked.read.text
	if len(out) > 0 && len(text) > 0 && !empty(text[0]) {
		out = append(out, core.Paragraph{})
	}
	return append(out, text...)
}

func empty(p core.Paragraph) bool { return len(p.Spans) == 0 }

// written is the text of a task: why it exists, how far it is, how it is done, and what else is there.
func (l *loop) written(t core.Task) []core.Paragraph {
	out := []core.Paragraph{}
	part := func(name, text string) {
		if text = strings.Trim(text, "\n"); text == "" {
			return
		}
		if name != "" {
			text = "## " + name + "\n" + text
		}
		if len(out) > 0 && name == "" {
			out = append(out, core.Paragraph{})
		}
		out = append(out, l.marked(text)...)
	}
	boxes := func(name string, list []core.Check) {
		if len(list) == 0 {
			return
		}
		out = append(out, l.marked(fmt.Sprintf("## %s · %d of %d", name, core.Met(list), len(list)))...)
		for _, c := range list {
			mark := core.Span{Text: "○ ", Style: faint}
			if c.Checked {
				mark = core.Span{Text: "✓ ", Style: met}
			}
			p := core.Paragraph{Spans: []core.Span{mark}, Indent: 2}
			for _, m := range l.marked(c.Text) {
				p.Spans = append(p.Spans, m.Spans...)
			}
			out = append(out, p)
		}
	}
	known := []struct{ part, name string }{{"Description", ""}, {"Implementation Plan", "Plan"}, {"Implementation Notes", "Notes"}, {"Final Summary", "Summary"}}
	part("", t.Passage(""))
	for i, k := range known {
		part(k.name, t.Passage(k.part))
		if i == 0 {
			boxes("Acceptance criteria", t.Criteria)
			boxes("Definition of done", t.Finishing)
		}
	}
	for _, p := range t.Parts {
		if p.Name != "" && !slices.ContainsFunc(known, func(k struct{ part, name string }) bool { return strings.EqualFold(k.part, p.Name) }) {
			part(p.Name, p.Text)
		}
	}
	if len(out) > 0 && empty(out[0]) { // the gap above a heading
		out = out[1:]
	}
	if len(out) == 0 {
		out = append(out, core.Paragraph{Spans: []core.Span{{Text: "It has no text yet.", Style: faint}}})
	}
	return out
}

// marked is a text with its marks, or line by line if nobody can read those.
func (l *loop) marked(text string) (out []core.Paragraph) {
	if l.Markdown != nil {
		return l.Markdown("\n" + text)[1:] // the first line keeps a rule from being taken for the front matter of a file
	}
	for s := range strings.SplitSeq(text, "\n") {
		out = append(out, core.Paragraph{Spans: []core.Span{{Text: s}}})
	}
	return out
}

// stands says which column of the open board is shown. The first time that is where somebody works.
func (p *page) stands(b core.Board) int {
	all := b.Columns()
	if p.column < 0 && len(all) > 0 {
		p.column = max(0, slices.IndexFunc(all, func(c core.Column) bool { return c.Phase == core.Doing && len(c.Tasks) > 0 }))
	}
	return max(0, min(p.column, len(all)-1))
}

// homes are the folders that a name in a task is looked for in: those of its worktrees, and then that of its project.
func (l *loop) homes(ref core.Ref) (out []string) {
	b, there := l.view.Picture.Board(cmp.Or(ref.In, ref.Name))
	if !there {
		return nil
	}
	if len(b.Trees) > 0 {
		in, err := filepath.Rel(b.Trees[0].Folder, b.Dir)
		for _, w := range b.Trees {
			if ref.Kind == core.RefTask && slices.Contains(w.Tasks(), ref.Name) && err == nil {
				out = append(out, filepath.Join(w.Folder, in), w.Folder)
			}
		}
		out = append(out, b.Dir, b.Trees[0].Folder)
	}
	return out
}
