package core

// Edit is a change that the user makes to a task: a mark in one of its lists, or the answer to a question. It holds what
// the user read, so that it is only made while that is still there.
type Edit struct {
	Kind  EditKind
	Task  string // its id
	Path  string // of the file with the text that was read
	At    int    // the place in the list, see Check.Place, or the number of the question
	Text  string // that stood there
	Clear bool   // the mark is taken away
	Words string // the answer
}

// EditKind says what is changed.
type EditKind string

// The kinds.
const (
	NoEdit         EditKind = ""
	TickCriterion  EditKind = "criterion"
	TickFinishing  EditKind = "definition of done"
	AnswerQuestion EditKind = "answer"
)

// Of finds it in what a task says now: whether the words that the user read are still there, and whether the
// change has been made already.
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
	}
	for _, x := range list {
		if x.Place == e.At && e.At > 0 {
			return x.Text == e.Text, x.Checked != e.Clear
		}
	}
	return false, false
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
