package app

import (
	"cmp"
	"context"
	"errors"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/record"
)

const editing = time.Minute // for Backlog.md: it may ask a server for other branches first

// task is the one whose page is open.
func (l *loop) task() (t core.Task, open bool) {
	if l.home || l.pages[l.at].doc == nil || l.pages[l.at].doc.Task == nil {
		return t, false
	}
	return *l.pages[l.at].doc.Task, true
}

// still says whether the open page has what a change was meant for.
func (l *loop) still(e core.Edit) bool {
	t, open := l.task()
	there, made := e.Of(t)
	return open && t.ID == e.Task && t.Path == e.Path && there && !made
}

// mark is the first tap on a line of a task.
func (l *loop) mark(e core.Edit) {
	if l.sending || l.editing != nil {
		return
	}
	l.putAway()
	l.picked = &e
}

// answers opens the field for the answer to a question of a task, or for what the user saw when they tried it. The page
// goes to its top, where that question or the try stands.
func (l *loop) answers(e core.Edit) {
	if l.sending || l.editing != nil {
		return
	}
	w := &writing{replies: &e}
	w.text = l.drafts[w.to()]
	l.chosen, l.which, l.picked, l.writing = nil, nil, nil, w
	*l.scroll() = 0
}

// edits is the second tap. What it was drawn for has to be what is marked, or what is in the field.
func (l *loop) edits(e core.Edit) {
	w := l.writing
	switch {
	case l.editing != nil || l.sending:
		return
	case !e.Written():
		if l.picked == nil || *l.picked != e {
			return
		}
	case w == nil || w.replies == nil || e.Words == "" || e.Words != w.text.Words() || l.unwritten(w) != "":
		return
	default:
		l.putAway() // the words are kept until the file has them
	}
	l.picked, l.editing = nil, &e
	board := l.board()
	l.start(func(ctx context.Context) func() {
		ctx, end := context.WithTimeout(ctx, editing)
		defer end()
		err := l.Edit(ctx, e)
		return func() {
			l.edited(e, err)
			l.calmly(func() {
				l.editing = nil
				l.told(e, err)
				if g, there := l.ground(board); there {
					l.tasked.at[g.Dir] = time.Time{} // the file says what became of it
					l.tasks()
				}
			})
		}
	})
}

// told says what went wrong. What went well can be seen on the page of the task.
func (l *loop) told(e core.Edit, err error) {
	t, open := l.task()
	here := open && t.ID == e.Task
	switch {
	case err != nil && here:
		l.view.Note = err.Error()
	case err != nil:
		l.view.Note = e.Task + ": " + err.Error()
	case e.Written():
		w := writing{replies: &e}
		delete(l.drafts, w.to())
		if e.Kind == core.FailedTry {
			l.toast(e.Task + " is back to " + e.To)
			return
		}
		l.toast("answered " + e.Task)
	case e.To != "":
		l.toast(e.Task + " is " + e.To)
	}
}

var (
	outcomes = map[core.Became]record.Word{core.NotTried: "not tried", core.Refused: "refused", core.Uncertain: "not certain"}
	changes  = map[core.EditKind]record.Word{core.TickCriterion: "criterion", core.TickFinishing: "definition of done", core.AnswerQuestion: "answer", core.FinishTask: "finish", core.FailedTry: "failed try"}
)

// edited writes down how a change ended, without a word of the task.
func (l *loop) edited(e core.Edit, err error) {
	var how record.Word = "done"
	if err != nil {
		u, _ := errors.AsType[core.Unmade](err)
		how = cmp.Or(outcomes[u.How], "not certain")
	}
	l.Log.Add("edited", append(about(e), record.Is("outcome", how))...)
}

// about is a change in the words of Lens, with signs for what it is about.
func about(e core.Edit) []record.Fact {
	out := []record.Fact{record.Is("edit", changes[e.Kind]), record.ID("ref", e.Task), record.Count("line", e.At)}
	if !e.Written() {
		return append(out, record.Yes("clear", e.Clear))
	}
	if e.Words != "" {
		out = append(out, record.Text("text", e.Words))
	}
	return out
}

// forgets drops the mark when its line is not there any more as the user read it.
func (l *loop) forgets() {
	if l.picked != nil && !l.still(*l.picked) {
		l.picked, l.view.Note = nil, "this task changed, look again"
	}
}
