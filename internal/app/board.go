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
	core.Brief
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
		if n := b.Looked(); n > 1 {
			d.Sub = fmt.Sprintf("from %d worktrees · updates by itself", n)
		}
		return d, nil
	}
	t, err := l.stillThere(b, ref)
	if err != nil {
		return core.Document{}, err
	}
	d.Ref = b.TaskRef(t)
	d.Task, d.Title = &t, t.Title
	says := slices.DeleteFunc([]string{t.ID, t.Status, t.Priority, b.Name}, func(s string) bool { return s == "" })
	d.Sub = strings.Join(says, " · ")
	d.Text = l.details(b, t)
	brief := l.tasked.read.Brief
	d.Brief = &brief // the other changes with the next task that is read
	return d, nil
}

// stillThere finds a task. If its page is open, that is the one that the page shows, whatever else has its id now.
func (l *loop) stillThere(b core.Board, ref core.Ref) (core.Task, error) {
	t, there := b.Task(ref.Name)
	was := t
	if !there {
		was.ID, was.File, _ = strings.Cut(ref.Name, " ")
	}
	if !l.home && l.pages[l.at].ref == ref && l.pages[l.at].doc != nil && l.pages[l.at].doc.Task != nil {
		was = *l.pages[l.at].doc.Task
	}
	if t, there = b.Again(was); there {
		return t, nil
	}
	if err := b.Lost(was); err != nil {
		return t, fmt.Errorf("it could not be read: %w", err)
	}
	return t, errors.New("it is not on the board any more")
}

var (
	faint   = core.Style{Dim: true}
	waiting = core.Style{FG: core.Color{Kind: core.Palette, R: 3}}
	met     = core.Style{FG: core.Color{Kind: core.Palette, R: 2}}
)

// details is all that a task says, and before it whose try or which task it waits for, and whose it is.
func (l *loop) details(b core.Board, t core.Task) (out []core.Paragraph) {
	if b.Phase(t.Status) == core.ToVerify {
		say := "waits for your try"
		if i := slices.IndexFunc(t.Criteria, func(c core.Check) bool { return !c.Checked }); i >= 0 {
			say += ": " + t.Criteria[i].Text
		}
		out = append(out, core.Paragraph{Spans: []core.Span{{Text: say, Style: waiting}}, Indent: 2})
	}
	for _, x := range b.Waits(t) {
		p := core.Paragraph{Spans: []core.Span{{Text: "waits for " + x.ID + " " + x.Title, Style: waiting}}, Indent: 2, Open: b.TaskRef(x.Task)}
		if x.Missing {
			p.Spans[0].Text, p.Open = "waits for "+x.ID+" (not read)", core.Ref{}
		}
		out = append(out, p)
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
		l.tasked.read = l.written(t)
	}
	text := l.tasked.read.text
	if len(out) > 0 && len(text) > 0 && !empty(text[0]) {
		out = append(out, core.Paragraph{})
	}
	return append(out, text...)
}

func empty(p core.Paragraph) bool { return len(p.Spans) == 0 && p.Table == nil }

// written is the text of a task: why it exists, how far it is, how it is done, and what else is there.
func (l *loop) written(t core.Task) reading {
	items := func(list []core.Check) (out []core.Paragraph) {
		for _, c := range list {
			var p core.Paragraph
			for _, m := range l.marked(c.Text) {
				p.Spans = append(p.Spans, m.Spans...)
			}
			out = append(out, p)
		}
		return out
	}
	r := reading{task: t, Criteria: items(t.Criteria), Finishing: items(t.Finishing)}
	r.text, r.Text = l.parts(r, true), l.parts(r, false)
	return r
}

// parts puts the pieces of that below each other, with the lists or without them.
func (l *loop) parts(r reading, lists bool) []core.Paragraph {
	t, out := r.task, []core.Paragraph{}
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
	boxes := func(name, in string, list []core.Check, says []core.Paragraph) {
		if len(list) == 0 || !lists {
			part(name, t.Passage(in))
			return
		}
		out = append(out, l.marked(fmt.Sprintf("## %s · %d of %d", name, core.Met(list), len(list)))...)
		for i, c := range list {
			mark := core.Span{Text: "○ ", Style: faint}
			if c.Checked {
				mark = core.Span{Text: "✓ ", Style: met}
			}
			out = append(out, core.Paragraph{Spans: append([]core.Span{mark}, says[i].Spans...), Indent: 2})
		}
		part("", t.Passage(in))
	}
	known := []struct{ part, name string }{{"Description", ""}, {"Acceptance Criteria", ""}, {"Definition of Done", ""}, {"Implementation Plan", "Plan"}, {"Implementation Notes", "Notes"}, {"Final Summary", "Summary"}}
	if !lists { // there it does not follow the title
		known[0].name = "Description"
	}
	part("", t.Passage(""))
	for i, k := range known {
		switch i {
		case 1:
			boxes("Acceptance criteria", k.part, t.Criteria, r.Criteria)
		case 2:
			boxes("Definition of done", k.part, t.Finishing, r.Finishing)
		default:
			part(k.name, t.Passage(k.part))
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
	if len(out) == 0 && (lists || len(t.Criteria)+len(t.Finishing) == 0) {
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
