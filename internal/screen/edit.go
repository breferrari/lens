package screen

import (
	"fmt"
	"slices"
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

// trial is what a task to verify waits for, and what the user can say of it.
type trial struct {
	at            int       // the first criterion that is not met, or -1
	works, failed core.Edit // the two answers
	why           string    // why Lens cannot take one, or ""
}

// tryOf gives that, or false if nobody has to try the task.
func (v View) tryOf(b core.Board, t core.Task) (out trial, waits bool) {
	if b.Phase(t.Status) != core.ToVerify {
		return out, false
	}
	back, done := b.AfterTry()
	e := core.Edit{Task: t.ID, Path: t.Path, From: t.Status, Since: t.Moved.UTC()}
	out = trial{works: e, failed: e, why: v.uneditable(t)}
	out.works.Kind, out.works.To = core.FinishTask, done
	out.failed.Kind, out.failed.To = core.FailedTry, back
	if out.at = slices.IndexFunc(t.Criteria, func(c core.Check) bool { return !c.Checked }); out.at < 0 {
		return out, true
	}
	c := t.Criteria[out.at]
	out.failed.At, out.failed.Text = c.Place, c.Text
	if out.works = ticks(core.TickCriterion, t, c); t.Met() == len(t.Criteria)-1 {
		out.works.To, out.works.From, out.works.Since = done, e.From, e.Since
	}
	if c.Place == 0 && out.why == "" {
		out.why = "Backlog.md does not count this one, so Lens cannot "
	}
	return out, true
}

// tryActs are the two answers to a try. The first tap on "It works" says what the second one does. "It does not" opens
// the field for what the user saw.
func (v View) tryActs() []act {
	x, waits := v.tryOf(*v.Doc.Board, *v.Doc.Task)
	if !waits || x.why != "" {
		return nil
	}
	busy := v.Editing.Kind != core.NoEdit
	yes := act{name: "It works", do: Action{Kind: Choose, Edit: x.works}, main: !busy && !hasQuestion(*v.Doc.Task), off: busy}
	no := act{name: "It does not", do: Action{Kind: Write, Edit: x.failed}, off: busy}
	switch {
	case v.Marked == x.works:
		yes.name, yes.do.Kind, yes.picked = "Tap again: tick", Confirm, true
		if x.works.To != "" {
			yes.name = "Tap again: " + oneLine(x.works.To)
		}
		if Width(yes.name) > againRoom { // it stays where it is, and the page says what the button does
			yes.name = "Tap again"
		}
	case v.Editing == x.works && x.works.Kind == core.TickCriterion:
		yes.name = v.busy("ticking…")
	case v.Editing == x.works:
		yes.name = v.busy("finishing…")
	case v.Editing.Kind == core.FailedTry:
		no.name = v.busy("noting…")
	}
	return []act{yes, no}
}

// againRoom is how wide the name of a button may be that stands beside another one in the narrowest pane that has room
// for two: the longest name that Lens gives one of them.
const againRoom = len("Tap again: tick")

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
		if e.To != "" {
			says += ", then " + oneLine(e.To)
		}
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
		_, a.alone = v.tryOf(*v.Doc.Board, t) // the two answers to a try stay beside each other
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

// briefRow is how many buttons may stand beside each other below a task. Those for several questions and for a try are
// short. Those for a try stay below each other where the longest name of one has no room.
func (f *Frame) briefRow(v View) int {
	_, waits := v.tryOf(*v.Doc.Board, *v.Doc.Task)
	if waits && (f.W-3)/2-4 < againRoom {
		return 1
	}
	if waits || len(v.Doc.Task.Asks) > 1 {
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
	if v.Replies != nil && v.Replies.Kind == core.FailedTry {
		return "what did you see?"
	}
	if v.Answers != nil || v.Replies != nil {
		return "write your answer"
	}
	return "write to it"
}

// sender is the name of the button that sends an answer: the exact question that it is for, or the task that gets a note.
func (v View) sender() string {
	if e := v.Replies; e.Kind == core.FailedTry {
		return "Note it on " + e.Task + ", back to " + e.To
	}
	if v.Doc != nil && v.Doc.Task != nil && len(v.Doc.Task.Asks) > 1 {
		return "Answer Q" + strconv.Itoa(v.Replies.At) + " of " + v.Replies.Task
	}
	return "Answer " + v.Replies.Task
}
