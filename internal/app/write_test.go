package app_test

import (
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/tty"
	"github.com/breferrari/lens/internal/world"
)

// types presses a key for each character.
func (p *pane) types(text string) {
	for _, r := range text {
		name := string(r)
		if r == ' ' {
			name = "space"
		}
		p.key(name)
	}
}

func openField(p *pane) {
	p.t.Helper()
	p.tap(p.button(screen.Write, ""))
	time.Sleep(time.Second)
	p.shows("write to it")
}

func TestWritingToASession(t *testing.T) {
	t.Parallel()
	inWorld(t, world.RealRest, func(p *pane, w *world.World) {
		openField(p)
		p.types("1 quick") // these are keys of their own elsewhere
		p.send(tty.Event{Kind: tty.Paste, Name: " fix,\nthe carp"})
		p.key("backspace", "t")
		time.Sleep(time.Second)
		p.shows("1 quick fix, the cart", "Send it")
		if got := typed(w); got != "" {
			t.Errorf("%q was typed before it was sent", got)
		}
		p.key("enter")
		time.Sleep(3 * time.Second)
		if got := typed(w); got != "1 quick fix, the cart\r" {
			t.Errorf("typed %q", got)
		}
		p.shows("sent", "working")
		p.shows("sent to")
		p.hides("Enter sends it")
	})
}

func TestWhatWasWrittenIsKept(t *testing.T) {
	t.Parallel()
	inWorld(t, world.RealRest, func(p *pane, w *world.World) {
		openField(p)
		p.types("later")
		time.Sleep(time.Second)
		p.tap(p.button(screen.GoBack, ""))
		time.Sleep(time.Second)
		p.shows("Write to it", "Go to its pane")
		p.key("w")
		time.Sleep(time.Second)
		p.shows("later", "Send it")
		w.Program("storefront").Draw("no box at all")
		p.key("enter")
		time.Sleep(3 * time.Second)
		p.shows("cannot read its message box: nothing typed", "later")
		if got := typed(w); got != "" {
			t.Errorf("%q was typed", got)
		}
	})
}

// Invariant 1: while the user writes, the session may ask something. No key may answer that.
func TestInvariant1WritingAnswersNoQuestion(t *testing.T) {
	t.Parallel()
	inWorld(t, world.RealRest, func(p *pane, w *world.World) {
		openField(p)
		if err := w.Show("storefront", world.RealQuestion); err != nil {
			t.Fatal(err)
		}
		time.Sleep(5 * time.Second)
		p.types("1 2")
		p.key("enter", "enter")
		time.Sleep(5 * time.Second)
		p.shows("1 2", "it has a question open: answer that first")
		if got := typed(w); got != "" || p.has(screen.Choose) || p.has(screen.Confirm) {
			t.Errorf("%q was typed, or it can be answered from the field", got)
		}
		p.tap(p.button(screen.GoBack, ""))
		time.Sleep(time.Second)
		if !p.has(screen.Choose) {
			t.Errorf("the question cannot be answered after that:\n%s", p.now())
		}
	})
}

// Invariant 1: what was written is for what the user read. After something new, one more look is needed.
func TestInvariant1WrittenWordsAreForWhatWasSaid(t *testing.T) {
	t.Parallel()
	inWorld(t, world.RealRest, func(p *pane, w *world.World) {
		openField(p)
		p.types("go on")
		asksAgain(t, w, "Should I delete the database?")
		time.Sleep(5 * time.Second)
		p.key("enter")
		time.Sleep(3 * time.Second)
		if got := typed(w); got != "" {
			t.Errorf("%q was typed", got)
		}
		p.shows("delete the database?", "it has said something new: read it, then send", "go on")
		p.key("enter")
		time.Sleep(3 * time.Second)
		if got := typed(w); !strings.HasSuffix(got, "go on\r") {
			t.Errorf("typed %q the second time", got)
		}
	})
}

func openAnswer(p *pane) {
	p.t.Helper()
	p.tap(p.button(screen.Write, "4"))
	time.Sleep(time.Second)
	p.shows("write it here", "What should the empty cart show?", "Their last order")
}

// Invariant 1: the 2 is part of the words and chooses nothing.
func TestInvariant1OwnWordsAnswerAQuestion(t *testing.T) {
	t.Parallel()
	inWorld(t, world.RealQuestion, func(p *pane, w *world.World) {
		openAnswer(p)
		p.types("2 of them, please")
		time.Sleep(time.Second)
		if got := typed(w); got != "" {
			t.Errorf("%q was typed before it was sent", got)
		}
		p.key("enter")
		time.Sleep(5 * time.Second)
		if got := typed(w); got != "42 of them, please\r" { // the key of the row, then the words
			t.Errorf("typed %q", got)
		}
		p.shows(": 2 of them, please")
	})
}

// Another answer can be tapped while the user writes. That puts the words away, and they are not sent with it.
func TestAnotherAnswerPutsTheWordsAway(t *testing.T) {
	t.Parallel()
	inWorld(t, world.RealQuestion, func(p *pane, w *world.World) {
		openAnswer(p)
		p.types("both")
		time.Sleep(time.Second)
		p.tap(p.button(screen.Choose, "2"))
		time.Sleep(time.Second)
		p.shows("● Their last order", "✎ Type something else")
		p.tap(p.button(screen.Confirm, "2"))
		time.Sleep(5 * time.Second)
		if got := typed(w); got != "2" {
			t.Errorf("typed %q", got)
		}
	})
}

func TestInvariant1OwnWordsAreForOneQuestion(t *testing.T) {
	t.Parallel()
	inWorld(t, world.RealQuestion, func(p *pane, w *world.World) {
		openAnswer(p)
		p.types("2 of them, please")
		if err := w.Show("storefront", world.RealQuestion); err != nil { // the same again is another question
			t.Fatal(err)
		}
		p.key("enter")
		time.Sleep(5 * time.Second)
		p.shows("2 of them, please")
		p.key("enter")
		time.Sleep(5 * time.Second)
		if got := typed(w); got != "" {
			t.Errorf("typed %q", got)
		}
		p.shows("that question is not open any more")
	})
}

// If the row does not open, the words must not be typed: a digit in them would choose.
func TestInvariant1OwnWordsNeedTheOpenRow(t *testing.T) {
	t.Parallel()
	inWorld(t, world.RealQuestion, func(p *pane, w *world.World) {
		openAnswer(p)
		p.types("1 of them") // the row opens, but the stand-in does not know these words
		p.key("enter")
		time.Sleep(9 * time.Second)
		if got := typed(w); strings.Contains(got, "\r") {
			t.Errorf("typed %q, and Enter without seeing the words", got)
		}
		p.shows("typed, but not sent")
	})
}

func TestABackslashAtTheEndIsNotSent(t *testing.T) {
	t.Parallel()
	inWorld(t, world.RealRest, func(p *pane, w *world.World) {
		openField(p)
		p.types(`go on\`)
		p.key("enter")
		time.Sleep(2 * time.Second)
		p.shows("at the end makes Enter start a new line")
		if got := typed(w); got != "" {
			t.Errorf("typed %q", got)
		}
	})
}

// A session that works takes a message and reads it when it can. Its record changes with each step.
func TestWritingToASessionThatWorks(t *testing.T) {
	t.Parallel()
	inWorld(t, world.RealWork, func(p *pane, w *world.World) {
		p.shows("The cart page is next.", "working: it reads what you write when it can")
		p.hides("No answers")
		p.hides("Nothing can be sent")
		w.Program("storefront").Beside("a subagent", "working")
		time.Sleep(5 * time.Second)
		p.hides("not known")
		openField(p)
		p.types("go on")
		p.hides("at rest")
		w.Program("storefront").Works()
		p.key("enter")
		time.Sleep(3 * time.Second)
		if got := typed(w); got != "go on\r" {
			t.Errorf("typed %q\n%s", got, p.now())
		}
		p.shows("sent to")
	})
}

// Invariants 1 and 2: a prompt that opens between the tap and the typing gets nothing, and a draft is left alone.
func TestInvariant1NothingIsTypedIntoAWorkingSessionThatAsks(t *testing.T) {
	t.Parallel()
	inWorld(t, world.RealWork, func(p *pane, w *world.World) {
		openField(p)
		p.types("2 now")
		time.Sleep(time.Second)
		if err := w.Show("storefront", world.RealQuestion); err != nil {
			t.Fatal(err)
		}
		p.key("enter")
		time.Sleep(3 * time.Second)
		p.shows(asksNow, "2 now", "What should the empty cart show?")
		if got := typed(w); got != "" || p.has(screen.Choose) {
			t.Errorf("%q was typed, or the field can answer", got)
		}
		p.tap(p.button(screen.GoBack, ""))
		time.Sleep(time.Second)
		if !p.has(screen.Choose) {
			t.Errorf("the question cannot be answered:\n%s", p.now())
		}
	})
}

func TestInvariant2NothingIsTypedOverADraftWhileItWorks(t *testing.T) {
	t.Parallel()
	inWorld(t, world.RealWork, func(p *pane, w *world.World) {
		openField(p)
		p.types("go on")
		w.Program("storefront").Draw(strings.Repeat("─", 40) + "\n❯\u00a0hello\n" + strings.Repeat("─", 40) + "\x1b[2;8H")
		p.key("enter")
		time.Sleep(3 * time.Second)
		p.shows("it has an unsent draft: nothing was typed", "go on")
		if got := typed(w); got != "" {
			t.Errorf("%q was typed", got)
		}
	})
}
