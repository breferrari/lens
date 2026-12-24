package app_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/world"
)

const (
	toLeft  = string(core.Left)
	toRight = string(core.Right)
	toL     = "\x1b[D"
	toR     = "\x1b[C"
)

// steered stands between Lens and the terminal: something may happen just before a key is checked, or a key does nothing.
type steered struct {
	silent
	before func(core.Input)
	result func(core.Input) (o core.Outcome, err error, instead bool)
}

func (s *steered) SendIf(ctx context.Context, id core.PaneID, seen core.Seen, part core.Part, in core.Input) (core.Outcome, error) {
	if s.before != nil {
		s.before(in)
	}
	if s.result != nil {
		if o, err, instead := s.result(in); instead {
			return o, err
		}
	}
	return s.silent.SendIf(ctx, id, seen, part, in)
}

func inDialog(t *testing.T, kind world.Kind, test func(p *pane, w *world.World, s *steered)) {
	t.Helper()
	s := &steered{}
	inWorldWith(t, kind, func(term silent) core.Terminal { s.silent = term; return s }, func(p *pane, w *world.World) { test(p, w, s) })
}

// step chooses and confirms, as two taps with time between them.
func (p *pane) step(answer string) {
	p.t.Helper()
	p.tap(p.button(screen.Choose, answer))
	time.Sleep(time.Second)
	p.tap(p.confirm())
	time.Sleep(3 * time.Second)
}

func (p *pane) confirm() screen.Action {
	p.t.Helper()
	for _, b := range p.now().Taps {
		if b.Do.Kind == screen.Confirm {
			return b.Do
		}
	}
	p.t.Fatalf("nothing can be confirmed:\n%s", p.now())
	return screen.Action{}
}

// says is shows for what may go on in the next row.
func (p *pane) says(want ...string) {
	p.t.Helper()
	f := p.now()
	for _, x := range want {
		if !strings.Contains(strings.Join(strings.Fields(f.String()), " "), strings.Join(strings.Fields(x), " ")) {
			p.t.Fatalf("%q is not on the screen:\n%s", x, f)
		}
	}
}

func want(t *testing.T, w *world.World, keys string) {
	t.Helper()
	if got := typed(w); got != keys {
		t.Errorf("typed %q, want %q", got, keys)
	}
}

func TestADialogIsAnsweredOneQuestionAfterTheOther(t *testing.T) {
	inDialog(t, world.RealSeveral, func(p *pane, w *world.World, _ *steered) {
		p.says("● Pages  ○ Colour  ○ Name  ○ Submit", "Which page should be ready first?", "Colour ›")
		p.tap(p.button(screen.Choose, "1"))
		time.Sleep(3 * time.Second)
		want(t, w, "")
		p.tap(p.confirm())
		time.Sleep(3 * time.Second)
		want(t, w, "1")
		p.says("✓ Pages  ● Colour  ○ Name  ○ Submit", "Which colour?", "‹ Pages")
		p.step("2")
		p.step("1")
		p.says("✓ Pages  ✓ Colour  ✓ Name  ● Submit", "These answers go to storefront:", "Search", "Green", "Garden", "Submit answers")
		p.hides("chosen here")
		p.tap(p.button(screen.Choose, toLeft))
		p.says("Open Name again")
		time.Sleep(time.Second)
		p.step(toLeft)
		p.step(toLeft)
		p.step(toLeft)
		p.says("Which page should be ready first?", "✓ your answer")
		p.step("2")
		p.step(toRight)
		p.step(toRight)
		p.says("Cart", "Green", "Garden")
		p.hides("chosen here")
		p.tap(p.button(screen.Choose, "1"))
		p.says("Submit 3 answers")
		time.Sleep(time.Second)
		want(t, w, "121"+toL+toL+toL+"2"+toR+toR)
		p.tap(p.confirm())
		time.Sleep(4 * time.Second)
		want(t, w, "121"+toL+toL+toL+"2"+toR+toR+"1")
		p.says("submitted to storefront", "SESSIONS")
	})
}

// Invariant 1: the record is the same for all questions of a dialog, so the page counts too.
func TestInvariant1AChoiceForAnotherPageSendsNothing(t *testing.T) {
	for name, turned := range map[string]string{"the page is turned": toR, "it is answered there": "2"} {
		inDialog(t, world.RealSeveral, func(p *pane, w *world.World, _ *steered) { // Lens has seen it
			p.tap(p.button(screen.Choose, "1"))
			w.Program("storefront").Press(turned)
			time.Sleep(3 * time.Second)
			p.says("another question of it is open now, nothing was sent", "Which colour?")
			if p.has(screen.Confirm) {
				t.Errorf("%s: it is still chosen", name)
			}
			p.key("enter")
			time.Sleep(time.Second)
			want(t, w, "")
		})
		inDialog(t, world.RealSeveral, func(p *pane, w *world.World, _ *steered) { // or not
			p.tap(p.button(screen.Choose, "1"))
			time.Sleep(400 * time.Millisecond)
			do := p.confirm()
			w.Program("storefront").Press(turned)
			p.tap(do)
			time.Sleep(4 * time.Second)
			want(t, w, "")
			p.says("Which colour?")
			if p.has(screen.Confirm) {
				t.Errorf("%s: it is still chosen", name)
			}
		})
		inDialog(t, world.RealSeveral, func(p *pane, w *world.World, s *steered) { // it happens just before the key
			s.before = func(core.Input) { s.before = nil; w.Program("storefront").Press(turned) }
			p.step("1")
			want(t, w, "")
			p.says("nothing was sent", "Which colour?")
		})
	}
	// The same page of a new dialog that asks the same.
	inDialog(t, world.RealSeveral, func(p *pane, w *world.World, s *steered) {
		s.before = func(core.Input) {
			s.before = nil
			if err := w.Show("storefront", world.RealSeveral); err != nil {
				t.Error(err)
			}
		}
		p.step("1")
		want(t, w, "")
	})
}

// Invariant 10 and 13: a key that did nothing is said, and no key is typed again by itself.
func TestInvariant13NoKeyIsTypedTwice(t *testing.T) {
	for _, x := range []struct {
		name, choose, shows string
		first               []string // steps before
		do                  func(w *world.World, in core.Input) (core.Outcome, error)
	}{
		{"an answer did nothing", "1", "it did not take the answer", nil, func(*world.World, core.Input) (core.Outcome, error) { return core.Sent, nil }},
		{"it is not known whether it arrived", "1", "no luck", nil, func(*world.World, core.Input) (core.Outcome, error) { return core.Unclear, errors.New("no luck") }},
		{"the page was turned at the same time", "1", "that question has no answer yet", nil, func(w *world.World, _ core.Input) (core.Outcome, error) {
			w.Program("storefront").Press(toR)
			return core.Sent, nil
		}},
		{"a move did nothing", toRight, "the page did not turn", nil, func(*world.World, core.Input) (core.Outcome, error) { return core.Sent, nil }},
		{"the submit did nothing", "1", "it was not submitted", []string{"1", "1", "1"}, func(*world.World, core.Input) (core.Outcome, error) { return core.Sent, nil }},
		{"it was closed", "1", "it was closed without answers", []string{"1", "1", "1"}, func(w *world.World, _ core.Input) (core.Outcome, error) {
			w.Program("storefront").Press("2")
			return core.Sent, nil
		}},
		{"it asks again after the submit", "1", "not sure whether it was submitted", []string{"1", "1", "1"}, func(w *world.World, _ core.Input) (core.Outcome, error) {
			return core.Sent, w.Show("storefront", world.RealQuestion)
		}},
	} {
		inDialog(t, world.RealSeveral, func(p *pane, w *world.World, s *steered) {
			for _, a := range x.first {
				p.step(a)
			}
			before, n := typed(w), 0
			s.result = func(in core.Input) (core.Outcome, error, bool) {
				n++
				o, err := x.do(w, in)
				return o, err, true
			}
			p.step(x.choose)
			p.says(x.shows)
			p.key("enter")
			time.Sleep(20 * time.Second)
			want(t, w, before)
			if n != 1 || p.has(screen.Confirm) {
				t.Errorf("%s: typed %d times, and can be confirmed: %v", x.name, n, p.has(screen.Confirm))
			}
			if strings.Contains(p.now().String(), "submitted to") {
				t.Errorf("%s: it says that it was submitted", x.name)
			}
		})
	}
}

// Invariant 12: a second tap at the same place is not for the question that has just come.
func TestInvariant12ATapRightAfterThePageTurnedDoesNothing(t *testing.T) {
	inDialog(t, world.RealSeveral, func(p *pane, w *world.World, _ *steered) {
		do := p.button(screen.Choose, "1")
		p.tap(do)
		time.Sleep(time.Second)
		p.tap(p.confirm())
		for range 40 {
			time.Sleep(100 * time.Millisecond)
			if strings.Contains(p.now().String(), "Which colour?") {
				break
			}
		}
		p.tap(p.button(screen.Choose, "1"))
		p.says("the list moved just then, tap again")
		if p.has(screen.Confirm) {
			t.Error("the tap chose something")
		}
		want(t, w, "1")
	})
}

func TestLensFollowsTheDialogInItsPane(t *testing.T) {
	inDialog(t, world.RealSeveral, func(p *pane, w *world.World, _ *steered) {
		there := w.Program("storefront")
		for _, x := range []struct{ key, shows string }{{"2", "✓ Pages  ● Colour"}, {toL, "✓ your answer"}, {toR, "Which colour?"}, {toR, "Garden"}, {toR, "It can be submitted once Colour and Name have an answer."}} {
			there.Press(x.key)
			time.Sleep(3 * time.Second)
			p.says(x.shows)
		}
		p.says("Cart", "not chosen here", "no answer yet")
		for _, b := range p.now().Taps {
			if b.Do.Kind == screen.Choose && b.Do.Answer != toLeft {
				t.Errorf("there is %+v", b.Do)
			}
		}
		there.Press(toL, "1")
		time.Sleep(3 * time.Second)
		p.says("once Colour has an answer")
		there.Press("2") // closes it
		time.Sleep(3 * time.Second)
		p.hides("Submit")
		want(t, w, "")
	})
}

// What was chosen here and what the dialog has are told apart on the last page.
func TestTheLastPageIsComparedWithWhatWasChosenHere(t *testing.T) {
	inDialog(t, world.RealSeveral, func(p *pane, w *world.World, _ *steered) {
		p.step("1")
		p.step("2")
		p.step("1")
		p.hides("chosen here")
		w.Program("storefront").Press(toL, toL, "1", toR)
		time.Sleep(3 * time.Second)
		p.says("Blue", "you chose Green here")
	})
}

// A regular look can end while Lens still waits to see what became of a key. The page must not come before Lens knows what
// was chosen on the one before, or the last page would say something wrong for a moment.
func TestNoPageComesBeforeItsStepIsOver(t *testing.T) {
	for wait := range 20 {
		inDialog(t, world.RealSeveral, func(p *pane, w *world.World, _ *steered) {
			p.step("1")
			p.step("1")
			time.Sleep(time.Duration(wait) * 100 * time.Millisecond)
			p.tap(p.button(screen.Choose, "2"))
			time.Sleep(time.Second)
			p.tap(p.confirm())
			for range 60 {
				time.Sleep(20 * time.Millisecond)
				p.hides("chosen here")
			}
			p.says("Little shop", "● Submit")
		})
	}
}

func TestOwnWordsAnswerOneQuestion(t *testing.T) {
	inDialog(t, world.RealSeveral, func(p *pane, w *world.World, _ *steered) {
		p.step("1")
		p.step("1")
		p.tap(p.button(screen.Write, "3"))
		time.Sleep(time.Second)
		p.types("7 roses")
		time.Sleep(time.Second)
		p.tap(p.confirm())
		time.Sleep(4 * time.Second)
		want(t, w, "1137 roses\r")
		p.says("● Submit", "7 roses")
		p.hides("chosen here")
		p.step(toLeft)
		p.says("7 roses", "✓ your answer", "goes to that pane")
		p.step("2") // an answer in its place
		p.says("Little shop", "● Submit")
		p.hides("chosen here")
	})
	// The page is turned while the user writes.
	inDialog(t, world.RealSeveral, func(p *pane, w *world.World, _ *steered) {
		p.tap(p.button(screen.Write, "4"))
		time.Sleep(time.Second)
		p.types("2 pages")
		do := p.confirm()
		w.Program("storefront").Press(toR)
		time.Sleep(3 * time.Second)
		p.says("another question of it is open now", "2 pages")
		p.key("enter")
		time.Sleep(time.Second)
		want(t, w, "")
		w.Program("storefront").Press(toL)
		time.Sleep(3 * time.Second)
		p.tap(do)
		time.Sleep(4 * time.Second)
		want(t, w, "42 pages\r")
	})
}

func TestSeveralAnswersToOneQuestion(t *testing.T) {
	inDialog(t, world.RealTicks, func(p *pane, w *world.World, _ *steered) {
		p.tap(p.button(screen.Choose, "3"))
		time.Sleep(time.Second)
		p.tap(p.button(screen.Choose, "1"))
		time.Sleep(time.Second)
		p.says("● Search", "○ Cart", "● Checkout", "Tick Checkout and Search")
		p.tap(p.button(screen.Choose, "2"))
		time.Sleep(time.Second)
		p.tap(p.button(screen.Choose, "2"))
		time.Sleep(time.Second)
		want(t, w, "")
		p.tap(p.confirm())
		time.Sleep(4 * time.Second)
		want(t, w, "31")
		p.says("Pages  ○ Colour", "✓ ticked")
		p.step("3")
		p.step("2")
		p.step(toRight)
		p.says("Which colour?")
		p.step("1")
		p.says("Search, Cart", "Blue")
		p.hides("chosen here")
		p.step("1")
		want(t, w, "3132"+toR+"11")
		p.says("submitted to storefront")
	})
	// Something else changes after the first of two keys.
	inDialog(t, world.RealTicks, func(p *pane, w *world.World, s *steered) {
		n := 0
		s.before = func(core.Input) {
			if n++; n == 2 {
				w.Program("storefront").Press("2")
			}
		}
		p.tap(p.button(screen.Choose, "1"))
		time.Sleep(time.Second)
		p.tap(p.button(screen.Choose, "3"))
		time.Sleep(time.Second)
		p.tap(p.confirm())
		time.Sleep(4 * time.Second)
		want(t, w, "1")
		p.says("something else changed there, so not all of it was done. Ticked there now: Search, Cart")
	})
}
