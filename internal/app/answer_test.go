package app_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/claude"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/rex/rextest"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/terminaltest"
	"github.com/breferrari/lens/internal/world"
)

const asker = "storefront-0000"

// silent is Rex without its events: a command that listens would hold the clock of the test.
type silent struct{ rex.Terminal }

func (silent) Events(ctx context.Context, _ func(core.Event)) error {
	<-ctx.Done()
	return ctx.Err()
}

// inWorld runs Lens with its real parts, on the page of a session that shows a capture of the real program.
func inWorld(t *testing.T, kind world.Kind, test func(p *pane, w *world.World)) {
	t.Helper()
	inWorldWith(t, kind, func(term silent) core.Terminal { return term }, test)
}

// inWorldWith can stand between Lens and the terminal.
func inWorldWith(t *testing.T, kind world.Kind, with func(silent) core.Terminal, test func(p *pane, w *world.World)) {
	t.Helper()
	inWorldAs(t, kind, app.App{}, with, test)
}

// inWorldAs is for a Lens that has more parts.
func inWorldAs(t *testing.T, kind world.Kind, lens app.App, with func(silent) core.Terminal, test func(p *pane, w *world.World)) {
	t.Helper()
	w, err := world.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if err := w.Show("storefront", kind); err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		p := &pane{t: t, w: 50, h: 40}
		ctx, stop := context.WithCancel(t.Context())
		ended := make(chan error, 1)
		lens.Terminal = with(silent{rex.Terminal{Command: filepath.Join(w.Bin, rextest.Name), Env: w.Env()}})
		lens.Agent, lens.Options, lens.Still, lens.Home = claude.New(filepath.Join(w.Home, ".claude")), p.options(), true, w.Home
		go func() { ended <- lens.Run(ctx) }()
		time.Sleep(time.Second)
		p.tap(screen.Action{Kind: screen.OpenSession, Session: asker})
		time.Sleep(time.Second)
		test(p, w)
		stop()
		if err := <-ended; err != nil {
			t.Error(err)
		}
	})
}

// button finds one by what it does.
func (p *pane) button(kind screen.ActionKind, answer string) screen.Action {
	p.t.Helper()
	for _, b := range p.now().Taps {
		if b.Do.Kind == kind && b.Do.Answer == answer {
			return b.Do
		}
	}
	p.t.Fatalf("nothing does %q %s:\n%s", kind, answer, p.now())
	return screen.Action{}
}

func (p *pane) has(kind screen.ActionKind) bool {
	return slices.ContainsFunc(p.now().Taps, func(b screen.Tap) bool { return b.Do.Kind == kind })
}

func typed(w *world.World) string {
	synctest.Wait()
	return w.Program("storefront").Typed()
}

func TestAQuestionIsAnsweredWithTwoTaps(t *testing.T) {
	t.Parallel()
	inWorld(t, world.RealQuestion, func(p *pane, w *world.World) {
		p.shows("~/dev/storefront", "What should the empty cart show?", "○ Their last order", "One tap to buy it again", "Type something else")
		p.tap(p.button(screen.Choose, "2"))
		p.shows("● Their last order", "Choose “Their last order”")
		if got := typed(w); got != "" {
			t.Errorf("one tap typed %q", got)
		}
		time.Sleep(time.Second)
		p.tap(p.button(screen.Confirm, "2"))
		time.Sleep(3 * time.Second)
		if got := typed(w); got != "2" {
			t.Errorf("typed %q, want 2", got)
		}
		p.shows(": Their last order", "SESSIONS")
	})
}

func TestInvariant13OneTapOrKeyNeverSends(t *testing.T) {
	t.Parallel()
	inWorld(t, world.RealPermission, func(p *pane, w *world.World) {
		for _, b := range p.now().Taps {
			if b.Do.Kind == screen.Choose {
				p.tap(b.Do)
				time.Sleep(time.Second)
			}
		}
		p.tap(p.button(screen.Choose, "1"))
		p.tap(p.button(screen.Choose, "1")) // twice on the same one is still only a choice
		p.tap(screen.Action{Kind: screen.GoBack})
		p.key("enter")
		time.Sleep(3 * time.Second)
		if got := typed(w); got != "" {
			t.Errorf("%q was typed without a second tap", got)
		}
	})
	inWorld(t, world.RealPermission, func(p *pane, w *world.World) {
		p.key("enter")
		p.key("3")
		time.Sleep(3 * time.Second)
		if got := typed(w); got != "" {
			t.Errorf("%q was typed without a second key", got)
		}
		p.key("enter")
		time.Sleep(3 * time.Second)
		if got := typed(w); got != "3" {
			t.Errorf("typed %q, want 3", got)
		}
	})
}

func TestInvariant1AQuestionThatChangedSendsNothing(t *testing.T) {
	t.Parallel()
	// Lens has not looked again when the second tap comes.
	inWorld(t, world.RealQuestion, func(p *pane, w *world.World) {
		p.tap(p.button(screen.Choose, "2"))
		time.Sleep(400 * time.Millisecond)
		do := p.button(screen.Confirm, "2")
		if err := w.Show("storefront", world.RealPermission); err != nil {
			t.Fatal(err)
		}
		p.tap(do)
		time.Sleep(400 * time.Millisecond)
		p.shows("that question has changed, nothing was sent")
		time.Sleep(3 * time.Second)
		if got := typed(w); got != "" || p.has(screen.Confirm) {
			t.Errorf("typed %q, and something is still chosen: %v", got, p.has(screen.Confirm))
		}
		p.shows("Set Price")
	})
	// Lens has looked again.
	inWorld(t, world.RealQuestion, func(p *pane, w *world.World) {
		p.tap(p.button(screen.Choose, "2"))
		if err := w.Show("storefront", world.RealPermission); err != nil {
			t.Fatal(err)
		}
		time.Sleep(4 * time.Second)
		p.shows("that question has changed, nothing was sent", "Set Price")
		p.key("enter")
		time.Sleep(3 * time.Second)
		if got := typed(w); got != "" || p.has(screen.Confirm) {
			t.Errorf("typed %q, and something is still chosen: %v", got, p.has(screen.Confirm))
		}
	})
}

// asking is a terminal whose one pane asks, and that does with an answer what the test says.
type asking struct {
	terminaltest.Plain
	mu    sync.Mutex
	id    string
	state core.State
	sent  int
	send  func(*asking) (core.Outcome, error)
	went  []core.PaneID
	lost  error // why the pane that it went to is not seen
}

func (*asking) Abilities() core.Abilities {
	return core.Abilities{core.Status: "", core.Send: "", core.Focus: "", core.Zoom: "", core.Follow: ""}
}

func (a *asking) records() []core.Record {
	return []core.Record{{ID: a.id, State: a.state, PID: 1}}
}

func (a *asking) Panes(context.Context) ([]core.Pane, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return []core.Pane{{ID: "p", PIDs: []int{1}, Records: a.records()}}, nil
}

func (a *asking) Look(context.Context, core.PaneID, int) (core.Seen, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return core.Seen{Pane: "p", Before: a.records(), After: a.records(), Lines: []core.Line{{Text: "Colour?", Raw: "Colour?"}}}, nil
}

func (a *asking) SendIf(context.Context, core.PaneID, core.Seen, core.Part, core.Input) (core.Outcome, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.sent++
	return a.send(a)
}

func (a *asking) Focus(_ context.Context, _, p core.PaneID) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.went = append(a.went, p)
	return a.lost
}

func (*asking) Events(ctx context.Context, _ func(core.Event)) error {
	<-ctx.Done()
	return ctx.Err()
}

type colours struct{ agent }

func (*colours) Prompt(_ core.Session, s core.Seen) core.Prompt {
	if _, sure := s.Record(); !sure {
		return core.Prompt{Seen: s, Refusal: "nobody says that it asks"}
	}
	return core.Prompt{Seen: s, Part: core.Part{To: 1}, Request: "Colour?", ByHand: []string{"Another"}, Answers: []core.Answer{{Key: "1", Text: "Red"}, {Key: "2", Text: "Blue"}}}
}

// Whatever comes of an answer, Lens says it, and sends nothing again by itself.
func TestLensSaysWhatBecameOfAnAnswer(t *testing.T) {
	t.Parallel()
	for want, send := range map[string]func(*asking) (core.Outcome, error){
		": Blue": func(a *asking) (core.Outcome, error) {
			a.id, a.state = "2", core.Working
			return core.Sent, nil
		},
		"sent, but it has another question open now": func(a *asking) (core.Outcome, error) {
			a.id = "2"
			return core.Sent, nil
		},
		"sent, but the question is still open there":  func(*asking) (core.Outcome, error) { return core.Sent, nil },
		"that question has changed, nothing was sent": func(*asking) (core.Outcome, error) { return core.Changed, nil },
		"nothing was typed: no luck": func(*asking) (core.Outcome, error) {
			return core.Failed, errors.New("nothing was typed: no luck")
		},
		"not sure whether it arrived: no luck": func(*asking) (core.Outcome, error) {
			return core.Unclear, errors.New("not sure whether it arrived: no luck")
		},
		"not sure whether it arrived, look in its pane": func(*asking) (core.Outcome, error) { return core.Unclear, nil },
	} {
		synctest.Test(t, func(t *testing.T) {
			p := &pane{t: t, w: 50, h: 40}
			term, a := &asking{id: "1", state: core.Asking, send: send}, &colours{}
			a.say(session("a", core.Asking))
			ctx, stop := context.WithCancel(t.Context())
			ended := make(chan error, 1)
			go func() { ended <- app.App{Terminal: term, Agent: a, Options: p.options(), Still: true}.Run(ctx) }()
			time.Sleep(time.Second)
			p.tap(openA)
			time.Sleep(time.Second)
			p.tap(p.button(screen.GoToPane, ""))
			p.key("2", "enter", "enter", "enter")
			time.Sleep(30 * time.Second)
			p.shows(want)
			if p.has(screen.Confirm) {
				t.Errorf("%s: it is still chosen, so one more tap would send it again", want)
			}
			stop()
			if err := <-ended; err != nil {
				t.Error(err)
			}
			if term.sent != 1 || !slices.Equal(term.went, []core.PaneID{"p"}) {
				t.Errorf("%s: sent %d times and went to %q", want, term.sent, term.went)
			}
		})
	}
}

// Without Status nobody can know which question is open. It is shown with what is on the screen, and that is all.
func TestATerminalWithoutStatusGetsNoAnswers(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		p := &pane{t: t, w: 50, h: 40}
		term := terminaltest.Plain{List: []core.Pane{{ID: "p", PIDs: []int{1}}}, Screen: []string{"Which colour?", "1. Red"}}
		a := &colours{}
		a.say(session("a", core.Asking), session("bb", core.Working))
		ctx, stop := context.WithCancel(t.Context())
		ended := make(chan error, 1)
		go func() { ended <- app.App{Terminal: term, Agent: a, Options: p.options(), Still: true}.Run(ctx) }()
		time.Sleep(time.Second)
		if home := p.now().String(); strings.Index(home, "a: has a question") > strings.Index(home, "SESSIONS") {
			t.Errorf("who asks is not first:\n%s", home)
		}
		p.tap(openA)
		time.Sleep(time.Second)
		p.shows("Which colour?", "1. Red", "No answers: "+terminaltest.NoStatus)
		p.key("1", "enter")
		if p.has(screen.Choose) || p.has(screen.Confirm) || p.has(screen.GoToPane) {
			t.Errorf("there is a button that it cannot have:\n%s", p.now())
		}
		stop()
		if err := <-ended; err != nil {
			t.Error(err)
		}
	})
}

func TestAMessageIsSentWithTwoTaps(t *testing.T) {
	t.Parallel()
	inWorld(t, world.RealRest, func(p *pane, w *world.World) {
		p.shows("Should I open a pull request?", "Yes", "No")
		p.tap(p.button(screen.Choose, "yes"))
		p.shows("Yes", "types: yes", "Send it")
		if p.has(screen.TypeOnly) {
			t.Error("the words can go into its box unsent, which is only for lens ask")
		}
		time.Sleep(3 * time.Second)
		if got := typed(w); got != "" {
			t.Errorf("one tap typed %q", got)
		}
		p.tap(p.button(screen.Confirm, "yes"))
		time.Sleep(3 * time.Second)
		if got := typed(w); got != "yes\r" {
			t.Errorf("typed %q, want yes and Enter", got)
		}
		p.shows("sent", "working")
	})
	inWorld(t, world.RealRest, func(p *pane, w *world.World) {
		p.key("2", "enter") // the second one
		time.Sleep(3 * time.Second)
		if got := typed(w); got != "no\r" {
			t.Errorf("typed %q, want no and Enter", got)
		}
	})
}

// asksAgain lets a session at rest end another turn, which Lens did not see begin.
// says that a session has a question open that came between two looks of Lens.
const asksNow = "it is asking now: answer that first"

func asksAgain(t *testing.T, w *world.World, says string) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(w.Home, ".claude/sessions/*.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var s map[string]any
		if err := json.Unmarshal(b, &s); err != nil {
			t.Fatal(err)
		}
		if s["sessionId"] != "storefront-0000" {
			continue
		}
		s["statusUpdatedAt"] = s["statusUpdatedAt"].(float64) + 60_000
		if b, err = json.Marshal(s); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if says == "" {
		return
	}
	logs, err := filepath.Glob(filepath.Join(w.Home, ".claude/projects/*/storefront-0000.jsonl"))
	if err != nil || len(logs) != 1 {
		t.Fatal(logs, err)
	}
	b, err := os.ReadFile(logs[0])
	if err != nil {
		t.Fatal(err)
	}
	line := `{"type":"assistant","message":{"role":"assistant","content":[{"type":"text","text":"` + says + `"}]}}` + "\n"
	if err := os.WriteFile(logs[0], append(b, line...), 0o600); err != nil {
		t.Fatal(err)
	}
}

// Invariant 1: "Yes" is for the question that the user read. The same words asked once more are another question.
func TestInvariant1AMessageIsForWhatWasSaid(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		says  string
		sleep time.Duration // between that and the second tap
	}{
		"another question, seen in time": {"Should I delete the database?", 5 * time.Second},
		"another question, just then":    {"Should I delete the database?", 0},
		"the same again, seen in time":   {"", 5 * time.Second},
		"the same again, just then":      {"", 0},
	} {
		t.Run(name, func(t *testing.T) {
			inWorld(t, world.RealRest, func(p *pane, w *world.World) {
				p.tap(p.button(screen.Choose, "yes"))
				time.Sleep(time.Second)
				do := p.button(screen.Confirm, "yes")
				asksAgain(t, w, c.says)
				if time.Sleep(c.sleep); c.sleep > 0 {
					p.shows("it has said something new: nothing was sent")
					p.key("enter")
				} else {
					p.tap(do)
				}
				time.Sleep(5 * time.Second)
				if got := typed(w); got != "" || p.has(screen.Confirm) {
					t.Errorf("%q was typed, and it is still chosen: %v", got, p.has(screen.Confirm))
				}
				if c.says != "" {
					p.shows("delete the database?")
				}
			})
		})
	}
}

func TestInvariant2NoMessageOverADraft(t *testing.T) {
	t.Parallel()
	inWorld(t, world.RealRest, func(p *pane, w *world.World) {
		for draft, want := range map[string]string{
			"hello": "it has an unsent draft: nothing was typed", "": "cannot read its message box: nothing typed",
		} {
			screenful := strings.Repeat("─", 40) + "\n❯\u00a0" + draft + "\n" + strings.Repeat("─", 40) + "\x1b[2;8H"
			if draft == "" {
				screenful = "no box at all"
			}
			w.Program("storefront").Draw(screenful)
			p.tap(p.button(screen.Choose, "yes"))
			time.Sleep(time.Second)
			p.tap(p.button(screen.Confirm, "yes"))
			time.Sleep(3 * time.Second)
			p.shows(want)
			if got := typed(w); got != "" || p.has(screen.Confirm) {
				t.Errorf("%q was typed, and it is still chosen: %v", got, p.has(screen.Confirm))
			}
		}
	})
}

func TestInvariant13NoMessageWhileItWorks(t *testing.T) {
	t.Parallel()
	// It started to work just before the first tap: Yes and No are for one at rest.
	for _, words := range []string{"yes", "no"} {
		inWorld(t, world.RealRest, func(p *pane, w *world.World) {
			do := p.button(screen.Choose, words)
			if err := w.Show("storefront", world.RealWork); err != nil {
				t.Fatal(err)
			}
			p.tap(do)
			time.Sleep(3 * time.Second)
			p.shows("working: this comes back when it is at rest")
			for _, b := range p.now().Taps {
				if b.Do.Answer == words {
					t.Errorf("there is a button for %q:\n%s", words, p.now())
				}
			}
			p.key("enter")
			time.Sleep(3 * time.Second)
			if got := typed(w); got != "" || p.has(screen.Confirm) {
				t.Errorf("%q was typed, and it can be sent: %v", got, p.has(screen.Confirm))
			}
		})
	}
	// It starts to work between the two taps.
	inWorld(t, world.RealRest, func(p *pane, w *world.World) {
		p.tap(p.button(screen.Choose, "yes"))
		time.Sleep(400 * time.Millisecond)
		do := p.button(screen.Confirm, "yes")
		if err := w.Show("storefront", world.Busy); err != nil {
			t.Fatal(err)
		}
		p.tap(do)
		time.Sleep(3 * time.Second)
		if got := typed(w); got != "" || p.has(screen.Confirm) {
			t.Errorf("%q was typed, and it is still chosen: %v", got, p.has(screen.Confirm))
		}
	})
}

// "Status?" changes nothing, so it may go to a session that works, as "What's left?" may. Not to one that asks.
func TestStatusReachesASessionThatWorks(t *testing.T) {
	t.Parallel()
	const status = "Where are we? Short answer."
	for name, first := range map[string]func(p *pane){
		"a tap": func(p *pane) { p.tap(p.button(screen.Choose, status)) },
		"a key": func(p *pane) { p.key("1") },
	} {
		t.Run(name, func(t *testing.T) {
			inWorld(t, world.RealWork, func(p *pane, w *world.World) {
				first(p)
				p.shows("types: "+status, "Send it")
				p.hides("at rest")
				time.Sleep(3 * time.Second)
				if got := typed(w); got != "" {
					t.Errorf("one tap typed %q", got)
				}
				w.Program("storefront").Works() // its record changes with each step
				p.tap(p.button(screen.Confirm, status))
				time.Sleep(3 * time.Second)
				if got := typed(w); got != status+"\r" {
					t.Errorf("typed %q\n%s", got, p.now())
				}
				p.shows("sent to")
			})
		})
	}
	// It is done between the two taps, and has said something: that is no reason to choose again.
	inWorld(t, world.RealWork, func(p *pane, w *world.World) {
		p.tap(p.button(screen.Choose, status))
		if err := w.Show("storefront", world.RealRest); err != nil {
			t.Fatal(err)
		}
		time.Sleep(5 * time.Second)
		p.tap(p.button(screen.Confirm, status))
		time.Sleep(3 * time.Second)
		if got := typed(w); got != status+"\r" {
			t.Errorf("typed %q\n%s", got, p.now())
		}
	})
	for name, c := range map[string]struct {
		then func(w *world.World) error
		says string
	}{
		"it asks now": {func(w *world.World) error { return w.Show("storefront", world.RealQuestion) }, asksNow},
		"a draft": {func(w *world.World) error {
			w.Program("storefront").Draw(strings.Repeat("─", 40) + "\n❯\u00a0hello\n" + strings.Repeat("─", 40) + "\x1b[2;8H")
			return nil
		}, "it has an unsent draft: nothing was typed"},
	} {
		t.Run(name, func(t *testing.T) {
			inWorld(t, world.RealWork, func(p *pane, w *world.World) {
				p.tap(p.button(screen.Choose, status))
				time.Sleep(time.Second)
				do := p.button(screen.Confirm, status)
				if err := c.then(w); err != nil {
					t.Fatal(err)
				}
				p.tap(do)
				time.Sleep(3 * time.Second)
				p.shows(c.says)
				if got := typed(w); got != "" || p.has(screen.Confirm) {
					t.Errorf("%q was typed, and it is still chosen: %v", got, p.has(screen.Confirm))
				}
			})
		})
	}
}

// A tap on Go to pane that shows nothing says why.
func TestGoToPaneSaysWhyNothingIsSeen(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		p := &pane{t: t, w: 50, h: 40}
		term, a := &asking{id: "1", state: core.Asking, lost: errors.New("the Rex app did not answer")}, &colours{}
		a.say(session("a", core.Asking))
		ctx, stop := context.WithCancel(t.Context())
		ended := make(chan error, 1)
		go func() { ended <- app.App{Terminal: term, Agent: a, Options: p.options(), Still: true}.Run(ctx) }()
		time.Sleep(time.Second)
		p.tap(openA)
		time.Sleep(time.Second)
		p.tap(p.button(screen.GoToPane, ""))
		time.Sleep(time.Second)
		p.shows("not shown: the Rex app did not answer")
		stop()
		if err := <-ended; err != nil {
			t.Error(err)
		}
	})
}

// A subagent and a command in the background have records of their own beside the question.
func TestAQuestionIsAnsweredWhileMoreRunsInItsSession(t *testing.T) {
	t.Parallel()
	inWorld(t, world.RealQuestion, func(p *pane, w *world.World) {
		w.Program("storefront").Beside("a subagent", "working")
		w.Program("storefront").Beside("a command", "working")
		time.Sleep(5 * time.Second)
		p.hides("No answers")
		p.tap(p.button(screen.Choose, "2"))
		time.Sleep(time.Second)
		p.tap(p.button(screen.Confirm, "2"))
		time.Sleep(3 * time.Second)
		if got := typed(w); got != "2" {
			t.Errorf("typed %q, want the second answer\n%s", got, p.now())
		}
	})
}
