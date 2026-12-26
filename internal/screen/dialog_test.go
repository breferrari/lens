package screen_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
)

// several is a page of a dialog with three questions.
func several(at int, answered ...int) core.Prompt {
	p := core.Prompt{Steps: []core.Step{{Title: "Pages"}, {Title: "Colour"}, {Title: "Name"}}, At: at, Moves: true}
	for _, i := range answered {
		p.Steps[i-1].Answered = true
	}
	if p.Last() {
		p.Review = []string{"Search", "Blue", "7 roses"}
		p.Answers = []core.Answer{{Key: "1", Text: "Submit answers"}}
		for i, s := range p.Steps {
			if !s.Answered {
				p.Review[i], p.Answers, p.Refusal = "", nil, "not every question has an answer yet"
			}
		}
		return p
	}
	p.Request, p.ByHand = "Which colour?", []string{"Type something else"}
	p.Blank = core.Blank{Name: "Type something else", Key: "3"}
	p.Answers = []core.Answer{{Key: "1", Text: "Blue", More: "A cool, calm blue theme."}, {Key: "2", Text: "Green", More: "A fresh, natural green theme."}}
	return p
}

func confirms(f *screen.Frame) (out []screen.Tap) {
	return slices.DeleteFunc(slices.Clone(f.Taps), func(t screen.Tap) bool { return t.Do.Kind != screen.Confirm })
}

func TestTheConfirmingButtonSaysWhatHappens(t *testing.T) {
	ticks := several(1, 1)
	ticks.Many, ticks.Blank = true, core.Blank{}
	ticks.Answers = []core.Answer{{Key: "1", Text: "Search"}, {Key: "2", Text: "Cart", Given: true}, {Key: "3", Text: "Checkout"}}
	refused := several(2, 1)
	refused.Refusal, refused.Answers, refused.Request = "Lens cannot read this", nil, ""
	for _, x := range []struct {
		p            core.Prompt
		chosen, want string
	}{
		{several(2, 1), "2", "Choose it"},
		{several(2, 1), "left", "Open Pages again"},
		{several(2, 1), "right", "Open Name"},
		{several(3, 1, 2), "right", "Open the last step"},
		{several(4, 1, 2, 3), "1", "Submit 3 answers"},
		{several(4, 1, 2, 3), "left", "Open Name again"},
		{several(4, 1), "left", "Open Name"},
		{ticks, "3", "Tick Checkout"},
		{ticks, "3 1", "Tick Checkout and Search"},
		{ticks, "2", "Untick Cart"},
		{ticks, "1 2", "Tick Search, untick Cart"},
		{refused, "right", "Open Name"},
	} {
		for _, size := range [][2]int{{46, 44}, {50, 20}, {95, 44}, {46, 14}, {66, 14}} {
			v := asks("has a question", x.p)
			v.Fresh, v.Chosen = false, x.chosen
			f := screen.Draw(v, size[0], size[1])
			send := confirms(f)
			if len(send) != 1 || send[0].Do != (screen.Action{Kind: screen.Confirm, Session: "s", Prompt: "1#" + fmt.Sprint(x.p.At), Answer: x.chosen}) {
				t.Errorf("%v, %s: it confirms with %+v", size, x.want, send)
			}
			want := x.want
			if want == "Choose it" && size[1] >= 18 {
				want = "Choose “Green”"
			}
			if !strings.Contains(strings.Join(strings.Fields(f.String()), " "), want) {
				t.Errorf("%v: it does not say %q:\n%s", size, want, f)
			}
		}
	}
}

// Every title, answer and button can be read whole, also at 46 columns with four titles of 12 letters.
func TestADialogAtEveryWidth(t *testing.T) {
	long := core.Prompt{At: 2, Moves: true, Steps: []core.Step{{Title: "First pages.", Answered: true}, {Title: "Main colour."}, {Title: "Name of shop"}, {Title: "Opening day."}},
		Request: "Which one do you prefer?", ByHand: []string{"Type something else"}, Answers: []core.Answer{{Key: "1", Text: "One"}, {Key: "2", Text: "Two", Given: true}}}
	last := long
	last.At, last.Request, last.ByHand = 5, "", nil
	last.Steps = []core.Step{{Title: "First pages.", Answered: true}, {Title: "Main colour.", Answered: true}, {Title: "Name of shop", Answered: true}, {Title: "Opening day.", Answered: true}}
	last.Review, last.Answers = []string{"One", "Two", "Garden", "Friday"}, []core.Answer{{Key: "1", Text: "Submit answers"}}
	for _, w := range []int{46, 50, 66, 95, 104} {
		for _, x := range []struct {
			p    core.Prompt
			want []string
		}{
			{several(1), []string{"question 1 of 3", "● Pages  ○ Colour  ○ Name  ○ Submit", "Which colour?", "Blue", "Type something else", "write it here", "Colour ›", "Go to its pane", "Pick an answer"}},
			{several(2, 1), []string{"✓ Pages  ● Colour  ○ Name  ○ Submit", "‹ Pages", "Name ›", "Go to its pane"}},
			{several(4, 1, 2, 3), []string{"✓ Pages  ✓ Colour  ✓ Name  ● Submit", "These answers go to storefront:", "Search", "Blue", "7 roses", "Submit answers", "‹ Name"}},
			{several(4, 1), []string{"no answer yet", "It can be submitted once Colour and Name have an answer.", "‹ Name"}},
			{long, []string{"✓ First pages.  ● Main colour.", "○ Name of shop", "○ Opening day.", "○ Submit", "✓ your answer", "‹ First pages.", "Name of shop ›", "Go to its pane"}},
			{last, []string{"● Submit", "First pages.", "One", "Friday", "‹ Opening day."}},
		} {
			v := asks("has a question", x.p)
			v.Fresh = false
			f := screen.Draw(v, w, 48)
			got := strings.Join(strings.Fields(f.String()), " ")
			for _, want := range x.want {
				if !strings.Contains(got, strings.Join(strings.Fields(want), " ")) {
					t.Errorf("%d columns: there is no %q:\n%s", w, want, f)
				}
			}
			for _, b := range f.Taps {
				if !b.Bar && (b.H < 3 || b.W < 8) {
					t.Errorf("%d columns: a finger cannot hit %+v", w, b)
				}
			}
		}
	}
}

// Invariant 13: a page that cannot be submitted has no button for that.
func TestInvariant13NoSubmitWhileAnAnswerIsMissing(t *testing.T) {
	v := asks("has a question", several(4, 1, 3))
	v.Chosen = "" // nothing can be chosen but the way back
	for _, h := range []int{12, 16, 20, 44} {
		for _, b := range screen.Draw(v, 50, h).Taps {
			if b.Do.Kind == screen.Confirm || b.Do.Kind == screen.Choose && b.Do.Answer != "left" {
				t.Errorf("%d rows: there is %+v", h, b.Do)
			}
		}
	}
}

// Every answer has been on the screen before it can be submitted: the button stands below the last one and scrolls with it.
func TestInvariant13SubmitStandsBelowTheLastAnswer(t *testing.T) {
	for _, w := range []int{46, 66, 95} {
		for h := 10; h <= 44; h++ {
			p := several(4, 1, 2, 3)
			p.Notes = []string{"", "", "only in May"}
			v := asks("has a question", p)
			v.Fresh, v.Elsewhere = false, []string{"not chosen here", "", "you chose Garden here"}
			offered := false
			for v.Scroll = 0; v.Scroll < 40; v.Scroll++ {
				f := screen.Draw(v, w, h)
				lines, at, end := strings.Split(f.String(), "\n"), -1, -1
				for _, b := range f.Taps {
					if b.Do.Kind == screen.Choose && b.Do.Answer == "1" {
						at, offered = b.Y, true
					}
				}
				for y, l := range lines {
					if strings.Contains(l, "Note: only in May") { // the last of all
						end = y
					}
				}
				if at < 0 {
					continue
				}
				if end > at || v.Scroll == 0 && (end < 0 || !strings.Contains(f.String(), "not chosen here")) {
					t.Fatalf("%dx%d, scrolled by %d: it can be submitted before all is there:\n%s", w, h, v.Scroll, f)
				}
			}
			if !offered {
				t.Errorf("%dx%d: it can never be submitted", w, h)
			}
		}
	}
}

func TestTheLastPageSaysWhatIsNotFromHere(t *testing.T) {
	v := asks("has a question", several(4, 1, 2, 3))
	v.Elsewhere = []string{"", "not chosen here", "you chose Garden here"}
	got := screen.Draw(v, 46, 44).String()
	if strings.Count(got, "chosen here") != 1 || !strings.Contains(got, "you chose Garden here") {
		t.Errorf("it shows\n%s", got)
	}
}

// Own words that a listed answer replaced are sent with it, so they stand below it, and whether they are from here is said
// for them alone.
func TestTheLastPageShowsTheNoteOfAnAnswer(t *testing.T) {
	p := several(4, 1, 2, 3)
	p.Notes = []string{"only in May", "", "7 red roses, and tulips from the garden behind the shop"}
	v := asks("has a question", p)
	v.Fresh = false
	for _, x := range []struct{ answers, notes, want []string }{
		{nil, nil, []string{"Pages Search Note: only in May Colour Blue Name 7 roses Note: 7 red roses, and tulips from the garden behind the shop"}},
		{[]string{"", "", "not chosen here"}, []string{"not chosen here", "", ""}, []string{"Search Note: only in May not chosen here Colour Blue Name 7 roses not chosen here Note: 7 red"}},
	} {
		v.Elsewhere, v.OtherNotes = x.answers, x.notes
		for _, w := range []int{46, 50, 66, 95, 104, 142} {
			f := screen.Draw(v, w, 60)
			got := strings.Join(strings.Fields(f.String()), " ")
			for _, want := range append(x.want, "Submit answers") {
				if !strings.Contains(got, want) {
					t.Errorf("%d columns: there is no %q:\n%s", w, want, f)
				}
			}
		}
	}
}
