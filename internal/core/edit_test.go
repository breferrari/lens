package core

import (
	"testing"
	"time"
)

func TestAnEditIsForWhatTheUserRead(t *testing.T) {
	t.Parallel()
	k := Task{
		Criteria:  []Check{{Number: 7, Place: 1, Text: "one"}, {Number: 1, Text: "moved in"}, {Number: 2, Place: 2, Text: "two", Checked: true}},
		Finishing: []Check{{Place: 1, Text: "merged"}},
		Asks:      []Question{{Number: 2, Text: "Which?"}, {Text: "No number"}},
	}
	for name, c := range map[string]struct {
		Edit
		there, made bool
	}{
		"open":                          {Edit{Kind: TickCriterion, At: 1, Text: "one"}, true, false},
		"already ticked":                {Edit{Kind: TickCriterion, At: 2, Text: "two"}, true, true},
		"take it away":                  {Edit{Kind: TickCriterion, At: 2, Text: "two", Clear: true}, true, false},
		"already taken away":            {Edit{Kind: TickCriterion, At: 1, Text: "one", Clear: true}, true, true},
		"other words":                   {Edit{Kind: TickCriterion, At: 1, Text: "uno"}, false, false},
		"its number, not its place":     {Edit{Kind: TickCriterion, At: 7, Text: "one"}, false, false},
		"not in the list of Backlog.md": {Edit{Kind: TickCriterion, Text: "moved in"}, false, false},
		"the other list":                {Edit{Kind: TickFinishing, At: 1, Text: "merged"}, true, false},
		"past the end":                  {Edit{Kind: TickFinishing, At: 2, Text: "merged"}, false, false},
		"a question":                    {Edit{Kind: AnswerQuestion, At: 2, Text: "Which?"}, true, false},
		"another question":              {Edit{Kind: AnswerQuestion, At: 2, Text: "What?"}, false, false},
		"one that has an answer":        {Edit{Kind: AnswerQuestion, At: 1, Text: "Which?"}, false, false},
		"nothing":                       {Edit{At: 1, Text: "one"}, false, false},
	} {
		if there, made := c.Of(k); there != c.there || made != c.made && there {
			t.Errorf("%s: %v, %v", name, there, made)
		}
	}
}

// What came of a try changes the status too, so it is for the status that the user read as well as for the words.
func TestATryIsForWhatTheUserRead(t *testing.T) {
	t.Parallel()
	read := time.Date(2026, 12, 27, 9, 0, 0, 0, time.UTC)
	k := func(status string, moved time.Time, ticked ...bool) Task {
		out := Task{ID: "A-1", Status: status, Moved: moved, Parts: []Passage{{"Implementation Notes", "Before\n\nThe label is blank"}}}
		for i, x := range ticked {
			out.Criteria = append(out.Criteria, Check{Number: i + 1, Place: i + 1, Text: []string{"one", "two"}[i], Checked: x})
		}
		return out
	}
	works := Edit{Kind: TickCriterion, At: 2, Text: "two", To: "Done", From: "To verify", Since: read}
	finish := Edit{Kind: FinishTask, To: "Done", From: "To verify", Since: read}
	failed := Edit{Kind: FailedTry, At: 2, Text: "two", Words: "The label is blank", To: "In Progress", From: "To verify", Since: read}
	other, unread := failed, failed
	other.Words, unread.At, unread.Text = "It is upside down", 0, ""
	for name, c := range map[string]struct {
		Edit
		Task
		there, made bool
	}{
		"the last one":                 {works, k("To verify", read, true, false), true, false},
		"in other capitals":            {works, k(" to verify", read, true, false), true, false},
		"it is not the last any more":  {works, k("To verify", read, false, false), false, false},
		"ticked, and not done":         {works, k("To verify", read, true, true), true, false},
		"done":                         {works, k("Done", read.Add(1), true, true), false, true},
		"somebody moved it":            {works, k("In Progress", read.Add(1), true, false), false, false},
		"an older copy says otherwise": {works, k("In Progress", read.Add(-1), true, false), true, false},
		"nothing to tick":              {finish, k("To verify", read, true), true, false},
		"no criteria at all":           {finish, k("To verify", read), true, false},
		"one is open again":            {finish, k("To verify", read, false), false, false},
		"finished":                     {finish, k("Done", read.Add(1), true), false, true},
		"it failed":                    {failed, k("To verify", read, true, false), true, false},
		"the note is there":            {failed, k("In Progress", read.Add(1), true, false), false, true},
		"back without the note":        {other, k("In Progress", read.Add(1), true, false), false, false},
		"ticked meanwhile":             {failed, k("To verify", read, true, true), false, false},
		"with nothing open":            {unread, k("To verify", read, true), true, false},
		"and one is open now":          {unread, k("To verify", read, false), false, false},
	} {
		if there, made := c.Edit.Of(c.Task); there != c.there || made != c.made {
			t.Errorf("%s: got %v, %v, want %v, %v", name, there, made, c.there, c.made)
		}
	}
}

// Backlog.md has a status for work. If it has another name, it is the one before "to verify".
func TestWhereATaskGoesAfterATry(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		statuses   []string
		back, done string
	}{
		"as usual":          {[]string{"To Do", "In Progress", "To verify", "Done"}, "In Progress", "Done"},
		"with one between":  {[]string{"To Do", "in progress", "Review", "To Verify", "Finished"}, "in progress", "Finished"},
		"with its own name": {[]string{"New", "Building", "To verify", "Done"}, "Building", "Done"},
		"without one":       {[]string{"To Do", "To verify", "Done"}, "To Do", "Done"},
	} {
		b := Board{Statuses: c.statuses}
		if back, done := b.AfterTry(); back != c.back || done != c.done {
			t.Errorf("%s: got %q and %q, want %q and %q", name, back, done, c.back, c.done)
		}
	}
}
