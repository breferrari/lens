package screen

import (
	"slices"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
)

// edited is the page of a task that Backlog.md can change, with the places that it knows the lines and questions by.
func edited(change func(*core.Task, *core.Session)) View {
	v := briefly(func(k *core.Task, x *core.Session) {
		if change != nil {
			change(k, x)
		}
		for _, list := range [][]core.Check{k.Criteria, k.Finishing} {
			for i := range list {
				list[i].Place = i + 1
			}
		}
		for i := range k.Asks {
			k.Asks[i].Number = i + 1
		}
	})
	v.Edits = true
	return v
}

const atWeb12 = "/web/backlog/tasks/web-12 - x.md"

func criterion(n int, clear bool) core.Edit {
	return core.Edit{Kind: core.TickCriterion, Task: "WEB-12", Path: atWeb12, At: n, Text: "Criterion " + string(rune('0'+n)), Clear: clear}
}

func TestACriterionIsACardToTap(t *testing.T) {
	t.Parallel()
	merged := core.Edit{Kind: core.TickFinishing, Task: "WEB-12", Path: atWeb12, At: 2, Text: "It is merged"}
	for _, w := range briefWidths {
		v := edited(nil)
		f := Draw(v, w, 120)
		inOrder(t, f, "CRITERIA", "5 of 7 checked", "✓ Criterion 1", "○ Criterion 6", "next", "○ Criterion 7", "DONE MEANS", "✓ All checks pass", "○ It is merged")
		for text, want := range map[string]core.Edit{"✓ Criterion 1": criterion(1, true), "○ Criterion 6": criterion(6, false), "○ It is merged": merged} {
			if got := does1(t, f, text); got != (Action{Kind: Choose, Edit: want}) {
				t.Errorf("at %d columns %q does %+v", w, text, got)
			}
		}
		for _, x := range f.Taps {
			if x.Do.Edit != (core.Edit{}) && (x.H < 3 || x.X < 1 || x.X+x.W > w-1) {
				t.Errorf("at %d columns %+v is no whole card", w, x)
			}
		}

		// The first tap says what the second one does. Nothing moves.
		rows := strings.Count(f.String()[:strings.Index(f.String(), "It is merged")], "\n")
		for _, c := range []struct {
			core.Edit
			text, says string
		}{{criterion(6, false), "○ Criterion 6", "tap again to tick it"}, {criterion(1, true), "✓ Criterion 1", "tap again to untick it"}, {merged, "○ It is merged", "tap again to tick it"}} {
			v.Marked, v.Editing = c.Edit, core.Edit{}
			f = Draw(v, w, 120)
			has(t, f, c.says)
			if got := does1(t, f, c.text); got != (Action{Kind: Confirm, Edit: c.Edit}) {
				t.Errorf("a second tap on %q does %+v", c.text, got)
			}
			if n := strings.Count(f.String()[:strings.Index(f.String(), "It is merged")], "\n"); n != rows {
				t.Errorf("it moved from row %d to %d", rows, n)
			}
			if got := slices.IndexFunc(f.Taps, func(x Tap) bool { return x.Do.Kind == Confirm }); got < 0 || slices.ContainsFunc(f.Taps[got+1:], func(x Tap) bool { return x.Do.Kind == Confirm }) {
				t.Errorf("there is not one that confirms: %+v", f.Taps)
			}

			// While it is made, no tap does it again.
			v.Marked, v.Editing = core.Edit{}, c.Edit
			f = Draw(v, w, 120)
			if has(t, f, strings.TrimSuffix(strings.TrimPrefix(c.says, "tap again to "), " it")+"ing…"); slices.ContainsFunc(f.Taps, func(x Tap) bool { return x.Do.Edit != core.Edit{} }) {
				t.Errorf("something can be changed meanwhile: %+v", f.Taps)
			}
			if n := strings.Count(f.String()[:strings.Index(f.String(), "It is merged")], "\n"); n != rows {
				t.Errorf("it moved from row %d to %d", rows, n)
			}
		}
	}
}

func TestWhatCannotBeTickedIsNoCard(t *testing.T) {
	t.Parallel()
	for _, w := range briefWidths {
		for name, c := range map[string]struct {
			says   string
			change func(*View)
		}{
			"no Backlog.md": {"Backlog.md is not installed, so Lens cannot tick this", func(v *View) { v.Edits = false }},
			"an id twice":   {"Two tasks have this id, so Lens cannot tick this", func(v *View) { v.Doc.Task.Key = "WEB-12 web-12 - x.md" }},
		} {
			v := edited(asksYou)
			c.change(&v)
			f := Draw(v, w, 120)
			text := strings.Join(strings.Fields(strings.NewReplacer("│", " ", "┃", " ").Replace(f.String())), " ")
			if w < 110 && !strings.Contains(text, c.says) || !strings.Contains(text, strings.TrimSuffix(c.says, "tick this")+"answer this") {
				t.Errorf("%s: at %d columns it does not say why:\n%s", name, w, f)
			}
			if slices.ContainsFunc(f.Taps, func(x Tap) bool { return x.Do.Edit != core.Edit{} }) {
				t.Errorf("%s: something can be changed: %+v", name, f.Taps)
			}
			inOrder(t, f, "✓ Criterion 1", "○ Criterion 6", "next")
		}
		v := edited(nil) // a line that Backlog.md does not count stays among those that it does
		v.Doc.Task.Criteria[5].Place = 0
		f := Draw(v, w, 120)
		if got := does1(t, f, "○ Criterion 6"); got != (Action{}) {
			t.Errorf("it does %+v", got)
		}
		if got := does1(t, f, "✓ Criterion 5"); got.Edit != criterion(5, true) {
			t.Errorf("the one before does %+v", got)
		}
	}
	f := Draw(edited(nil), 46, 17) // a few rows have it as a text
	if slices.ContainsFunc(f.Taps, func(x Tap) bool { return x.Do.Edit != core.Edit{} }) {
		t.Errorf("something can be changed: %+v", f.Taps)
	}
}

func TestTheAnswerToAQuestionOfATask(t *testing.T) {
	t.Parallel()
	one := core.Edit{Kind: core.AnswerQuestion, Task: "WEB-12", Path: atWeb12, At: 1, Text: "Should a pickup point show a day too, or only home delivery?"}
	two := core.Edit{Kind: core.AnswerQuestion, Task: "WEB-12", Path: atWeb12, At: 2, Text: "And on a Sunday?"}
	alone := func(k *core.Task, x *core.Session) { asksYou(k, x); k.Asks = k.Asks[:1] }
	for _, w := range briefWidths {
		f := Draw(edited(alone), w, 40)
		inOrder(t, f, "IT ASKS YOU", "Answer the question", "Open its file")
		if got := does1(t, f, "Answer the question"); got != (Action{Kind: Write, Edit: one}) {
			t.Errorf("the button does %+v", got)
		}
		if n := strings.Count(f.String(), "Q1"); n > 0 {
			t.Errorf("it numbers one question:\n%s", f)
		}
		f = Draw(edited(asksYou), w, 40)
		inOrder(t, f, "Q1 Should a pickup", "Q2 And on a Sunday?", "Answer Q1", "Answer Q2", "Open its file")
		if got := does1(t, f, "Answer Q2"); got != (Action{Kind: Write, Edit: two}) {
			t.Errorf("the button does %+v", got)
		}

		// The field is on the page, with the words before they go, and says whose question it is.
		v := edited(asksYou)
		v.Writing, v.Replies = &Field{Before: "Only -- at ", After: "home"}, &two
		f = Draw(v, w, 40)
		inOrder(t, f, "Q2 And on a", "Only -- at home", "Answer Q2 of WEB-12", "Enter sends it")
		said := two
		said.Words = "Only -- at home"
		if got := does1(t, f, "Answer Q2 of WEB-12"); got != (Action{Kind: Confirm, Edit: said}) {
			t.Errorf("the button that sends does %+v", got)
		}
		if n := strings.Count(f.String(), "Answer Q"); n != 1 {
			t.Errorf("there are %d buttons that answer:\n%s", n, f)
		}
		v.Writing = &Field{}
		f = Draw(v, w, 40)
		has(t, f, "write your answer")
		if slices.ContainsFunc(f.Taps, func(x Tap) bool { return x.Do.Kind == Confirm }) {
			t.Error("nothing can be sent")
		}
		v.Writing, v.NotYet = &Field{Before: "Yes"}, "that question is not open any more"
		f = Draw(v, w, 40)
		if has(t, f, v.NotYet); slices.ContainsFunc(f.Taps, func(x Tap) bool { return x.Do.Kind == Confirm }) {
			t.Error("it can be sent")
		}
		v = edited(alone)
		v.Editing = one
		if f = Draw(v, w, 40); slices.ContainsFunc(f.Taps, func(x Tap) bool { return x.Do.Kind == Write }) {
			t.Error("it can be answered twice")
		}
		has(t, f, "answering…")
	}
	v := edited(asksYou) // a pane that got small while the user wrote
	v.Writing, v.Replies = &Field{Before: "Yes"}, &two
	said := two
	said.Words = "Yes"
	if f := Draw(v, 46, 12); !slices.ContainsFunc(f.Taps, func(x Tap) bool { return x.Do == Action{Kind: Confirm, Edit: said} }) {
		t.Errorf("it cannot be sent:\n%s", f)
	}
}
