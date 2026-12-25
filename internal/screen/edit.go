package screen

import (
	"fmt"
	"strconv"

	"github.com/breferrari/lens/internal/core"
)

// uneditable is why Lens cannot change a task, as the start of a sentence that ends with what it cannot do, or "".
func (v View) uneditable(t core.Task) string {
	switch {
	case t.Path == "":
		return "Its file was not found, so Lens cannot "
	case t.Key != "" && t.Key != t.ID: // Backlog.md is only told the id
		return "Two tasks have this id, so Lens cannot "
	case !v.Edits:
		return "Backlog.md is not installed, so Lens cannot "
	}
	return ""
}

// ticks is what a tap on a line of a list is for: its mark, or taking that away.
func ticks(kind core.EditKind, t core.Task, c core.Check) core.Edit {
	return core.Edit{Kind: kind, Task: t.ID, Path: t.Path, At: c.Place, Text: c.Text, Clear: c.Checked}
}

// answersTo is what the answer to a question changes.
func answersTo(t core.Task, q core.Question) core.Edit {
	return core.Edit{Kind: core.AnswerQuestion, Task: t.ID, Path: t.Path, At: q.Number, Text: q.Text}
}

// box is a line of a list as a card. The first tap marks it, and its lower edge says what a second one does, so that
// nothing moves between them. While something is being changed, no card takes a tap.
func (s *sheet) box(p core.Paragraph, e core.Edit, word string, room, x, w int) {
	from, taps := s.y, len(s.Taps)
	s.grow(1)
	s.y++
	s.wordsAt(x+1, []core.Paragraph{p}, w-2-room)
	s.grow(1)
	s.y++
	s.Taps = s.Taps[:taps] // the whole card is one thing to tap, also where it names a file
	x, w = x+1, w-2
	do, edge, says := Action{Kind: Choose, Edit: e}, rules, ""
	name := "tick"
	if e.Clear {
		name = "untick"
	}
	switch e {
	case s.v.Marked:
		do.Kind, edge, says = Confirm, calm, "tap again to "+name+" it"
	case s.v.Editing:
		edge, says = calm, s.v.busy(name+"ing…")
	}
	inner := s.Rows[from+1 : s.y-1]
	var keep [][]Cell
	for _, r := range inner {
		keep = append(keep, append([]Cell(nil), r[x+1:x+w-1]...))
	}
	s.outline(x, from, w, s.y-from, edge)
	for i, r := range keep {
		copy(inner[i][x+1:], r)
	}
	if word != "" {
		s.put(x+w-2-Width(word), from+1, word, Style{FG: calm})
	}
	if says != "" {
		s.put(x+2, s.y-1, clip(" "+says+" ", w-4), Style{FG: calm, Bold: true})
	}
	if s.v.Editing == (core.Edit{}) {
		s.Taps = append(s.Taps, Tap{X: x, Y: from, W: w, H: s.y - from, Do: do})
	}
	s.blocks = append(s.blocks, block{from: from, to: s.y})
}

// answerActs are the buttons for the open questions of a task. With several, each says which one it answers.
func (v View) answerActs() (out []act) {
	t := *v.Doc.Task
	if !asksNow(*v.Doc.Board, t) || v.uneditable(t) != "" {
		return nil
	}
	for i, q := range t.Asks {
		if q.Number == 0 { // Backlog.md could not be told which one
			continue
		}
		e := answersTo(t, q)
		a := act{name: "Answer the question", do: Action{Kind: Write, Edit: e}, main: i == 0, off: v.Editing.Kind != core.NoEdit}
		if len(t.Asks) > 1 {
			a.name = fmt.Sprintf("Answer Q%d", q.Number)
		}
		if now := v.Editing; now.Kind == e.Kind && now.At == e.At {
			a.name = v.busy("answering…")
		}
		if a.off {
			a.main = false
		}
		out = append(out, a)
	}
	return out
}

// briefRow is how many buttons may stand beside each other below a task. Those for several questions are short.
func (f *Frame) briefRow(v View) int {
	if len(v.Doc.Task.Asks) > 1 {
		return max(2, f.paperRow())
	}
	return f.paperRow()
}

// sends is what the button does that sends what is in the field.
func (v View) sends(do Action) Action {
	if v.Replies != nil {
		do = Action{Kind: Confirm, Edit: *v.Replies}
		do.Edit.Words = v.Writing.Words()
		return do
	}
	do.Answer = v.Writing.Words()
	if v.Answers != nil {
		do.Prompt = v.Answers.Page()
	}
	return do
}

// hint stands in the field while it is empty.
func (v View) hint() string {
	if v.Answers != nil || v.Replies != nil {
		return "write your answer"
	}
	return "write to it"
}

// sender is the name of the button that sends an answer: the exact question that it is for.
func (v View) sender() string {
	if v.Doc != nil && v.Doc.Task != nil && len(v.Doc.Task.Asks) > 1 {
		return "Answer Q" + strconv.Itoa(v.Replies.At) + " of " + v.Replies.Task
	}
	return "Answer " + v.Replies.Task
}
