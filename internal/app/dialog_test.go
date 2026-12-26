package app_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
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
	seen   func(core.Seen) (core.Seen, error) // what a look gives instead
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

func (s *steered) Look(ctx context.Context, id core.PaneID, above int) (core.Seen, error) {
	seen, err := s.silent.Look(ctx, id, above)
	if err == nil && s.seen != nil {
		return s.seen(seen)
	}
	return seen, err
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
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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

// Whoever has scrolled down to an answer sees the next question from its beginning, or would answer what was never drawn.
func TestEachPageBeginsAtItsTop(t *testing.T) {
	t.Parallel()
	down := slices.Repeat([]string{"down"}, 30)
	for _, h := range []int{16, 20, 30} {
		inDialog(t, world.RealSeveral, func(p *pane, w *world.World, _ *steered) {
			p.resize(46, h, 0, 0)
			time.Sleep(time.Second)
			for range 30 { // until the last answer is there
				if slices.ContainsFunc(p.now().Taps, func(b screen.Tap) bool { return b.Do.Kind == screen.Choose && b.Do.Answer == "3" }) {
					break
				}
				p.key("down")
				time.Sleep(time.Second)
			}
			p.key("3")
			time.Sleep(time.Second)
			p.key("enter")
			time.Sleep(4 * time.Second)
			want(t, w, "3")
			p.says("Which colour?")
			p.key(down...)
			time.Sleep(time.Second)
			w.Program("storefront").Press(toR)
			time.Sleep(4 * time.Second)
			p.says("What should the shop be called?")
			p.key(down...)
			time.Sleep(time.Second)
			w.Program("storefront").Press("1")
			time.Sleep(4 * time.Second)
			p.says("These answers go to storefront:")
		})
	}
}

// What one look said does not hold any more when a later one fails, or cannot be read.
func TestAnOlderLookDecidesNothing(t *testing.T) {
	t.Parallel()
	fails := func(core.Seen) (core.Seen, error) { return core.Seen{}, errors.New("rex did not answer in time") }
	noTop := func(s core.Seen) (core.Seen, error) {
		if i := slices.IndexFunc(s.Lines, func(l core.Line) bool { return strings.Contains(l.Text, "Ask  ") }); i >= 0 {
			s.Lines = s.Lines[i+1:]
		}
		return s, nil
	}
	for _, x := range []struct {
		name   string
		kind   world.Kind
		first  []string
		choose string
		there  string // what really comes of it, a moment later
		seen   func(core.Seen) (core.Seen, error)
		never  string
		says   string
	}{
		{"submitted", world.RealSeveral, []string{"1", "1", "1"}, "1", "1", fails, "it was not submitted", "not sure whether it was submitted"},
		{"answered", world.RealSeveral, nil, "1", "1", fails, "it did not take the answer", "Lens could not see what became of it"},
		{"answered, and the next page cannot be read", world.RealSeveral, nil, "1", "1", noTop, "it did not take the answer", "Lens could not see what became of it"},
		{"turned", world.RealSeveral, nil, toRight, toR, fails, "the page did not turn", "Lens could not see what became of it"},
		{"ticked", world.RealTicks, nil, "1", "1", fails, "it did not take the answer", "Lens could not see what became of it"},
	} {
		inDialog(t, x.kind, func(p *pane, w *world.World, s *steered) {
			for _, a := range x.first {
				p.step(a)
			}
			p.tap(p.button(screen.Choose, x.choose))
			time.Sleep(time.Second)
			s.result = func(core.Input) (core.Outcome, error, bool) {
				begin := time.Now()
				s.seen = func(seen core.Seen) (core.Seen, error) {
					if time.Since(begin) < 700*time.Millisecond { // it did nothing yet
						return seen, nil
					}
					return x.seen(seen)
				}
				return core.Sent, nil, true
			}
			p.tap(p.confirm())
			time.Sleep(700 * time.Millisecond)
			w.Program("storefront").Press(x.there)
			said := ""
			for range 100 {
				time.Sleep(50 * time.Millisecond)
				p.hides(x.never)
				if now := strings.Join(strings.Fields(p.now().String()), " "); strings.Contains(now, x.says) {
					said = now
				}
			}
			if said == "" {
				t.Errorf("%s: it does not say %q:\n%s", x.name, x.says, p.now())
			}
		})
	}
}

// One look may be at a page that is half drawn, also after a submit that did nothing.
func TestAPageAfterASubmitNeedsTwoLooksToo(t *testing.T) {
	t.Parallel()
	inDialog(t, world.RealSeveral, func(p *pane, _ *world.World, s *steered) {
		p.step("1")
		p.step("1")
		p.step("1")
		p.tap(p.button(screen.Choose, "1"))
		time.Sleep(time.Second)
		var n atomic.Int64
		s.result = func(core.Input) (core.Outcome, error, bool) {
			s.seen = func(seen core.Seen) (core.Seen, error) {
				other := fmt.Sprintf("Draft%d", n.Add(1))
				seen.Lines = slices.Clone(seen.Lines)
				for i, l := range seen.Lines {
					seen.Lines[i] = core.Line{Text: strings.Replace(l.Text, "Search", other, 1), Raw: strings.Replace(l.Raw, "Search", other, 1)}
				}
				return seen, nil
			}
			return core.Sent, nil, true
		}
		p.tap(p.confirm())
		for range 100 {
			time.Sleep(50 * time.Millisecond)
			if now := p.now().String(); strings.Contains(now, "Draft") && !strings.Contains(now, "it keeps changing") {
				t.Fatalf("it takes a page that only one look has seen:\n%s", now)
			}
		}
		if n.Load() < 10 {
			t.Errorf("it looked only %d times", n.Load())
		}
	})
}

func TestOwnWordsAnswerOneQuestion(t *testing.T) {
	t.Parallel()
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
		// The words still stand in their row there. The way to the other questions stays open.
		p.step(toLeft)
		p.says("something has already been typed into the question")
		p.step(toRight)
		p.says("Little shop", "Submit answers")
	})
	// The page is turned while the user writes.
	inDialog(t, world.RealSeveral, func(p *pane, w *world.World, _ *steered) {
		p.key("page down") // the card for the user's own words is the last one
		time.Sleep(time.Second)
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

// The program sends own words that a listed answer replaced as a note with it. So Lens shows them before the submit, and
// says of each, the answer and the note, whether it is from here.
func TestReplacedWordsAreShownBeforeTheSubmit(t *testing.T) {
	t.Parallel()
	inDialog(t, world.RealSeveral, func(p *pane, w *world.World, _ *steered) {
		p.step("1")
		p.step("1")
		p.writes("3", "7 roses")
		p.step(toLeft)
		p.step("2")
		p.says("Name Little shop Note: 7 roses", "Submit answers")
		p.hides("chosen here")
		p.tap(p.button(screen.Choose, "1"))
		p.says("Submit 3 answers")
		time.Sleep(time.Second)
		p.tap(p.confirm())
		time.Sleep(4 * time.Second)
		p.says("submitted to storefront", "SESSIONS")
		want(t, w, "1137 roses\r"+toL+"21")
	})
	for _, x := range []struct {
		name string
		do   func(p *pane, there world.Program)
		says string
	}{
		{"both in the pane", func(_ *pane, there world.Program) { there.Press("3", "7 roses", "\r", toL, "2") },
			"Little shop not chosen here Note: 7 roses not chosen here"},
		{"the words in the pane", func(p *pane, there world.Program) {
			there.Press("3", "7 roses", "\r", toL)
			time.Sleep(3 * time.Second)
			p.step("2")
		}, "Little shop Note: 7 roses not chosen here"},
		{"the answer in the pane", func(p *pane, there world.Program) {
			p.writes("3", "7 roses")
			there.Press(toL, "2")
		}, "Little shop you chose 7 roses here Note: 7 roses"},
		{"more words in the pane", func(p *pane, there world.Program) {
			p.writes("3", "7 roses")
			p.step(toLeft)
			p.step("2")
			there.Press(toL, "3", " or 8", "\r", toL, "2")
		}, "Little shop Note: 7 roses or 8 not chosen here"},
	} {
		inDialog(t, world.RealSeveral, func(p *pane, w *world.World, _ *steered) {
			p.step("1")
			p.step("1")
			x.do(p, w.Program("storefront"))
			time.Sleep(3 * time.Second)
			p.says("Name " + x.says)
			if n := strings.Count(p.now().String(), "chosen here"); n != strings.Count(x.says, "chosen here") {
				t.Errorf("%s: it says %d times that something is not chosen here:\n%s", x.name, n, p.now())
			}
		})
	}
}

// writes answers in own words.
func (p *pane) writes(row, words string) {
	p.t.Helper()
	p.tap(p.button(screen.Write, row))
	time.Sleep(time.Second)
	p.types(words)
	time.Sleep(time.Second)
	p.tap(p.confirm())
	time.Sleep(4 * time.Second)
}

func TestSeveralAnswersToOneQuestion(t *testing.T) {
	t.Parallel()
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
		// Only Search was ticked here.
		p.step(toRight)
		p.step("1")
		p.says("Search, Cart", "you chose Search here")
		p.step(toLeft)
		p.step(toLeft)
		p.step("2")
		p.step(toRight)
		p.step(toRight)
		p.hides("chosen here")
		p.hides("you chose")
	})
	// The last tick is taken away again.
	inDialog(t, world.RealTicks, func(p *pane, w *world.World, _ *steered) {
		p.step("1")
		p.tap(p.button(screen.Choose, "1"))
		time.Sleep(time.Second)
		p.tap(p.confirm())
		for range 60 {
			time.Sleep(50 * time.Millisecond)
			p.hides(": nothing")
		}
		p.says("nothing is ticked there now", "● Pages")
		w.Program("storefront").Press("2", toR, toR)
		time.Sleep(3 * time.Second)
		p.says("Cart", "not chosen here")
	})
}
