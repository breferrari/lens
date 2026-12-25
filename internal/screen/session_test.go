package screen_test

import (
	"cmp"
	"fmt"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/reader"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/tty/ttytest"
	"github.com/breferrari/lens/internal/world/reference"
)

var all = core.Abilities{core.Status: "", core.Send: "", core.Focus: "", core.Zoom: "", core.Follow: ""}

// asks is a view of one session that asks, beside a second one that waits.
func asks(want string, p core.Prompt) screen.View {
	r := []core.Record{{ID: "1", State: core.Asking, PID: 1}}
	p.Seen.Before, p.Seen.After = r, r
	list := core.Place([]core.Session{
		{ID: "s", Name: "storefront", Folder: "/h/dev/storefront", PID: 1, State: core.Asking, Want: want},
		{ID: "o", Name: "shop-api", PID: 2, State: core.Asking},
	}, []core.Pane{{ID: "p", PIDs: []int{1}, Records: r}}, all)
	v := screen.View{Can: all, Session: "s", Home: "/h", Back: true, Follow: true, Fresh: true}
	v.Picture.Sessions.Value, v.Picture.Prompts = list, map[string]core.Prompt{"s": p}
	return v
}

func question() core.Prompt {
	return core.Prompt{
		Request: "  Ask · Empty cart\n  What should the empty cart show?",
		Answers: []core.Answer{
			{Key: "1", Text: "Products they might like", More: "Based on what they looked at last."},
			{Key: "2", Text: "Their last order", More: "One tap to buy it again."},
			{Key: "3", Text: "Just a friendly message", More: "Quickest to build."},
		},
		ByHand: []string{"Type something"},
	}
}

func TestQuestionsLookLikeThePrototype(t *testing.T) {
	permission := core.Prompt{
		Request: " Bash command\n Apply the new orders table\n npm run migrate\n Do you want to proceed?",
		Answers: []core.Answer{{Key: "1", Text: "Yes"}, {Key: "2", Text: "Yes, and don't ask again for npm run", Lasting: true, Rule: "and don't ask again for npm run"}, {Key: "3", Text: "No"}},
	}
	permission.Answers[1].Rule = strings.TrimPrefix(permission.Answers[1].Text, "Yes, ")
	chosen := asks("has a question", question())
	chosen.Chosen = "2"
	for name, v := range map[string]screen.View{
		"session-question":   asks("has a question", question()),
		"question-chosen":    chosen,
		"session-permission": asks("wants permission", permission),
	} {
		for _, w := range reference.Widths {
			var h int
			for _, l := range reference.Screens {
				if l.Name == name {
					h = l.Rows(w)
				}
			}
			out := reference.NewTerminal(w, h+16)
			if err := ttytest.Print(out, screen.Draw(v, w, h+16)); err != nil {
				t.Fatal(err)
			}
			var bar []reference.Area
			bar = append(bar, reference.Area{Row: h - 3, Col: 1, Rows: 4, Cols: w}) // the bar has the new look
			if name == "session-permission" {                                       // it says "it wants to run"
				want, err := reference.Load(name, w)
				if err != nil {
					t.Fatal(err)
				}
				for y, l := range want.Lines() {
					if strings.Contains(l, "Bash command") {
						bar = append(bar, reference.Area{Row: y + 1, Col: 1, Rows: 1, Cols: w})
					}
				}
			}
			reference.Says(t, name, out.Screen(), bar...)
		}
	}
}

func choices(f *screen.Frame) (n int) {
	for _, b := range f.Taps {
		if b.Do.Kind == screen.Choose || b.Do.Kind == screen.Confirm {
			n++
		}
	}
	return n
}

func TestInvariant3NoAnswersWhenThePaneIsNotCertain(t *testing.T) {
	v := asks("has a question", question())
	if n := choices(screen.Draw(v, 50, 40)); n != 3 {
		t.Fatalf("got %d answers, want 3", n)
	}
	r := v.Picture.Prompts["s"].Seen.Before
	for reason, panes := range map[string][]core.Pane{
		"its pane is not certain":       {{ID: "p", PIDs: []int{1}, Records: r}, {ID: "q", PIDs: []int{1}, Records: r}},
		"its state could not be read":   {{ID: "p", PIDs: []int{1}, Err: fmt.Errorf("made up")}},
		"its state is not known yet":    {{ID: "p", PIDs: []int{1}}},
		"No answers: its pane is not c": nil,
	} {
		v.Picture.Sessions.Value = core.Place(v.Picture.Sessions.Value, panes, all)
		f := screen.Draw(v, 50, 40)
		if choices(f) != 0 || !strings.Contains(f.String(), reason) || !strings.Contains(f.String(), "What should the empty cart show?") {
			t.Errorf("%s: %d answers in\n%s", reason, choices(f), f)
		}
	}
}

// At any size, a lasting answer that can be tapped shows all that it grants. If there is no room for that, none can be.
func TestInvariant4ALastingAnswerShowsItsWholeRule(t *testing.T) {
	rule := "don't ask again for warehouse-of-the-north - set_the_price_of_a_product (MCP) in this project"
	p := core.Prompt{Request: strings.Repeat("a line of the request\n", 12) + "Do you want to proceed?", Answers: []core.Answer{
		{Key: "1", Text: "Yes"}, {Key: "2", Text: "Yes, and don't ask again for this tool in this project", Lasting: true, Rule: rule}, {Key: "3", Text: "No"},
	}}
	squash := func(s string) string { return strings.Join(strings.Fields(strings.ReplaceAll(s, "│", "")), "") }
	for _, w := range []int{20, 35, 50, 104} {
		for h := 6; h < 45; h++ {
			found := map[string]bool{}
			for scroll := range 60 {
				v := asks("wants permission", p)
				v.Fresh, v.Scroll = false, scroll
				f := screen.Draw(v, w, h)
				for _, b := range f.Taps {
					if b.Do.Kind != screen.Choose {
						continue
					}
					found[b.Do.Answer] = true
					var text strings.Builder
					for y := b.Y; y < b.Y+b.H; y++ {
						for x := b.X; x < b.X+b.W; x++ {
							text.WriteString(f.Rows[y][x].Text)
						}
					}
					if b.Do.Answer == "2" && !strings.Contains(squash(text.String()), squash(rule)) {
						t.Fatalf("%dx%d: the button says only %q", w, h, text.String())
					}
				}
			}
			if len(found) != 0 && len(found) != 3 {
				t.Errorf("%dx%d: only %v can be chosen", w, h, found)
			}
			if w == 50 && h >= 20 && len(found) != 3 {
				t.Errorf("%dx%d: nothing can be chosen", w, h)
			}
		}
	}
}

func TestWhatCannotBeAnsweredShowsThePromptAndTheReason(t *testing.T) {
	v := asks("has a question", core.Prompt{Refusal: "it takes several answers at once", Seen: core.Seen{Lines: []core.Line{{Text: "Which pages?"}, {Text: "1. [ ] Cart"}}}})
	f := screen.Draw(v, 50, 40)
	for _, want := range []string{"Which pages?", "[ ] Cart", "No answers: it takes several answers at once", "Go to its pane"} {
		if !strings.Contains(f.String(), want) {
			t.Errorf("%q is not there:\n%s", want, f)
		}
	}
	if choices(f) != 0 {
		t.Error("it has answers")
	}
}

// A line that only separates is as wide as the pane it was drawn in. Broken, it would look like two.
func TestARuleIsCutAndNotBroken(t *testing.T) {
	count := func(l, of string, w int) (n int) {
		v := asks("has a question", core.Prompt{Refusal: "made up", Seen: core.Seen{Lines: []core.Line{{Text: "before"}, {Text: l}, {Text: "Which pages?"}}}})
		page, _, _ := strings.Cut(screen.Draw(v, w, 40).String(), "Which pages?")
		for r := range strings.SplitSeq(page, "\n") {
			if x := strings.TrimSpace(r); x != "" && strings.HasPrefix(of, x) {
				n++
			}
		}
		return n
	}
	rows := func(l string, w int) int { return count(l, l, w) - count("", l, w) } // the page has a rule of its own
	for _, sign := range []string{"─", "╌", "━"} {
		for _, w := range []int{20, 46, 95, 160} {
			if n := rows(strings.Repeat(sign, 200), w); n != 1 {
				t.Errorf("%s at %d columns: %d rows, want 1", sign, w, n)
			}
		}
	}
	if n := rows(strings.Repeat("ab", 60), 46); n < 2 {
		t.Errorf("a long word has %d rows: it was cut", n)
	}
}

func TestSessionsAtRestLookLikeThePrototype(t *testing.T) {
	for name, s := range map[string]core.Session{
		"session-finished": {State: core.AtRest, Last: "The cart page is done."},
		"session-draft":    {State: core.AtRest, Last: "The cart page is done."},
		"session-busy":     {State: core.Working, Last: "The search page now loads in half the time. Checking it on a slow connection next."},
		"session-no-pane":  {State: core.AtRest, Last: "The cart page is done.", PID: 2},
		"session-asked":    {State: core.AtRest, Last: "The cart page is done. This is what changed:\n\n" + strings.Repeat("- One more part of the page loads only when somebody looks at it\n", 40) + "\nShould I open a pull request?"},
	} {
		s.ID, s.Name, s.Folder, s.PID = "s", "storefront", "/h/dev/storefront", cmp.Or(s.PID, 1)
		for _, w := range reference.Widths {
			h := 0
			for _, l := range reference.Screens {
				if l.Name == name {
					h = l.Rows(w)
				}
			}
			v := screen.View{Can: all, Session: "s", Home: "/h", Fresh: true, Said: reader.Markdown(s.Last)}
			v.Picture.Sessions.Value = core.Place([]core.Session{s}, []core.Pane{{ID: "p", PIDs: []int{1}, Records: []core.Record{{ID: "1", State: s.State, PID: 1}}}}, all)
			out := reference.NewTerminal(w, h+16)
			if err := ttytest.Print(out, screen.Draw(v, w, h+16)); err != nil {
				t.Fatal(err)
			}
			leave := []reference.Area{{Row: h - 3, Col: 1, Rows: 4, Cols: w}} // Next is in the bar
			if name != "session-no-pane" {
				leave = append(leave, reference.Area{Row: h - 8, Col: 1, Rows: 4, Cols: w}) // Write is beside the others
			}
			if name == "session-asked" {
				leave = append(leave, reference.Area{Row: 1, Col: 1, Rows: 2, Cols: w}) // it begins with the question, and the head is above
			}
			if s.State == core.Working {
				leave = append(leave, reference.Area{Row: h - 4, Col: 1, Rows: 1, Cols: w}) // why "Status?" was off
			}
			if name == "session-no-pane" {
				leave = append(leave, reference.Area{Row: 2, Col: 32, Rows: 1, Cols: w - 31}) // it does not name Rex
			}
			reference.Says(t, name, out.Screen(), leave...)
		}
	}
}
