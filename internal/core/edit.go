package core

import (
	"slices"
	"strings"
	"time"
)

// Edit is a change that the user makes to a task: a mark in one of its lists, the answer to a question, or what came of
// their own try. It holds what the user read, so that it is only made while that is still there.
type Edit struct {
	Kind  EditKind
	Task  string // its id
	Path  string // of the file with the text that was read
	At    int    // the place in the list, see Check.Place, or the number of the question
	Text  string // that stood there
	Clear bool   // the mark is taken away
	Words string // the answer, or what the user saw

	To    string    // the status that the task gets with it, or "" if it keeps its own
	From  string    // then: the status that the user read
	Since time.Time // and since when it had that
}

// EditKind says what is changed.
type EditKind string

// The kinds.
const (
	NoEdit         EditKind = ""
	TickCriterion  EditKind = "criterion"
	TickFinishing  EditKind = "definition of done"
	AnswerQuestion EditKind = "answer"
	FinishTask     EditKind = "finish"     // a try that went well, with no criterion left to tick
	FailedTry      EditKind = "failed try" // a note with what the user saw
)

// Written says whether it needs words of the user.
func (e Edit) Written() bool { return e.Kind == AnswerQuestion || e.Kind == FailedTry }

// Of finds it in what a task says now: whether what the user read is still there, and whether the change has been made
// already. An answer is made when its question is not there any more, and nobody else can tell.
func (e Edit) Of(t Task) (there, made bool) {
	var list []Check
	switch e.Kind {
	case TickCriterion:
		list = t.Criteria
	case TickFinishing:
		list = t.Finishing
	case AnswerQuestion:
		for _, q := range t.Asks { // one that has an answer is not among them
			if e.At > 0 && q.Number == e.At && q.Text == e.Text {
				return true, false
			}
		}
		return false, false
	case FinishTask:
		return e.stands(t) && Met(t.Criteria) == len(t.Criteria), isStatus(t.Status, e.To)
	case FailedTry:
		made = isStatus(t.Status, e.To) && t.has(e.Words)
		if e.At == 0 {
			return e.stands(t) && Met(t.Criteria) == len(t.Criteria), made
		}
		return e.stands(t) && slices.ContainsFunc(t.Criteria, func(x Check) bool {
			return x.Place == e.At && x.Text == e.Text && !x.Checked
		}), made
	}
	for _, x := range list {
		if x.Place != e.At || e.At == 0 {
			continue
		}
		there, made = x.Text == e.Text, x.Checked != e.Clear
		if e.To != "" { // it was the last one, and ends the task
			others := slices.DeleteFunc(slices.Clone(t.Criteria), func(o Check) bool { return o.Place == e.At })
			there, made = there && e.stands(t) && Met(others) == len(others), made && isStatus(t.Status, e.To)
		}
		return there, made
	}
	return false, false
}

// has says whether a line of the text is this one. Which part it is in does not matter: Backlog.md writes a note to the
// end of the file if somebody else wrote the first ones.
func (t Task) has(words string) bool {
	return slices.ContainsFunc(t.Parts, func(p Passage) bool {
		return slices.ContainsFunc(strings.Split(p.Text, "\n"), func(l string) bool { return strings.TrimSpace(l) == Readable(words) })
	})
}

// stands says whether the task has the status that the user read. A copy in another worktree may have an older one.
func (e Edit) stands(t Task) bool { return isStatus(t.Status, e.From) || t.Moved.Before(e.Since) }

// isStatus says whether a status has this name. Backlog.md does not care about its capitals.
func isStatus(status, name string) bool {
	return strings.EqualFold(strings.TrimSpace(status), strings.TrimSpace(name))
}

// Unmade is why a change was not made, or is not certain to be.
type Unmade struct {
	How Became
	Why string // for the user, safe to show
}

func (u Unmade) Error() string { return u.Why }

// Became is how a change ended that is not certain to be made.
type Became string

// How it can end.
const (
	NotTried  Became = "not tried"
	Refused   Became = "refused"
	Uncertain Became = "not certain"
)
