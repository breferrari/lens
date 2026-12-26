package app_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/tty"
)

const beat = time.Second / screen.Beats

// steps gives the screen after each of the next steps.
func (p *pane) steps(n int) (all []string) {
	for range n {
		time.Sleep(beat)
		all = append(all, p.now().String())
	}
	return all
}

// looks is steps with the colours, because a sign that breathes changes nothing else.
func (p *pane) looks(n int) (all []string) {
	for range n {
		time.Sleep(beat)
		all = append(all, fmt.Sprint(p.now().Rows))
	}
	return all
}

func (p *pane) worked() int {
	synctest.Wait()
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.turns
}

func changes(all []string) (n int) {
	for i := range all[1:] {
		if all[i] != all[i+1] {
			n++
		}
	}
	return n
}

func TestAPageComesInAndRests(t *testing.T) {
	t.Parallel()
	runMoving(t, app.App{}, func(p *pane, _ *agent, _ *counting) {
		time.Sleep(2 * time.Second)
		p.tap(openA)
		p.hides("a said this.") // it is still to the right of the pane
		coming := p.steps(screen.Beats)
		if n := changes(coming); n < 5 {
			t.Errorf("the page came in with %d steps:\n%s", n, coming[0])
		}
		p.shows("a said this.")

		// The bar is where it always is, so a tap on it works at once.
		p.tap(home)
		p.shows("SESSIONS")
		time.Sleep(400 * time.Millisecond) // a list that just moved takes no tap
		p.tap(openBB)
		p.tap(screen.Action{Kind: screen.GoBack})
		p.shows("SESSIONS")
	})
}

// Nothing moves on a board where nobody works. A task that is opened from there comes in at once all the same.
func TestAPageComesInFromAPageAtRest(t *testing.T) {
	t.Parallel()
	b := planned("/shop", job("SHOP-1", "Done", "Weigh a parcel"))
	s := &disk{all: map[string][]core.Board{"/shop/.git": {b}}}
	runMoving(t, app.App{Boards: s.boards, Repositories: new(hub).repositories}, func(p *pane, a *agent, _ *counting) {
		a.say(in("/shop", session("a", core.Working)))
		p.wait(35 * time.Second)
		p.tap(openBoard("/shop"))
		p.wait(time.Second)
		p.tap(column(2))
		p.wait(2 * time.Second)
		p.tap(openTask("/shop", "SHOP-1"))
		if n := changes(p.steps(10)); n < 5 {
			t.Errorf("it came in with %d of the first 10 steps", n)
		}
		p.shows("Weigh a parcel")
	})
}

// A card is tapped where it is going to be, also while it comes in.
func TestACardCanBeTappedOnItsWay(t *testing.T) {
	t.Parallel()
	runMoving(t, app.App{}, func(p *pane, _ *agent, _ *counting) {
		p.tap(openA)
		time.Sleep(2 * time.Second)
		p.tap(home)
		time.Sleep(400 * time.Millisecond) // a tap just after a move is refused
		p.tap(openBB)
		time.Sleep(2 * time.Second)
		p.shows("bb said this.")
	})
}

// On a page that rests nothing is counted, and so nothing is drawn: only Home always moves.
func TestNothingMovesOnAPageAtRest(t *testing.T) {
	t.Parallel()
	runMoving(t, app.App{}, func(p *pane, a *agent, _ *counting) {
		if n := changes(p.looks(screen.Beats)); n < 3 {
			t.Errorf("the sign of a working session changed %d times in a second", n)
		}
		a.say(session("a", core.AtRest), session("bb", core.Working))
		time.Sleep(5 * time.Second)
		p.tap(openA)
		time.Sleep(3 * time.Second)
		at := p.worked()
		time.Sleep(time.Minute)
		if n := p.worked() - at; n > 10*screen.Beats { // it still looks at the sessions
			t.Errorf("Lens had something to do %d times in a minute", n)
		}
		p.tap(home)
		time.Sleep(time.Second)
		if n := changes(p.looks(screen.Beats)); n < 3 {
			t.Error("Home does not move again")
		}
	})
}

// The sign of a session moves on its page as it does on Home, and stops when the session does.
func TestTheSignMovesOnThePageOfASession(t *testing.T) {
	t.Parallel()
	runMoving(t, app.App{}, func(p *pane, a *agent, _ *counting) {
		for state, moves := range map[core.State]bool{core.Working: true, core.Asking: true, core.AtRest: false} {
			a.say(session("a", state))
			time.Sleep(5 * time.Second)
			p.tap(openA)
			time.Sleep(3 * time.Second)
			at := p.worked()
			time.Sleep(10 * time.Second)
			if n := p.worked() - at; (n > 200) != moves {
				t.Errorf("%s: in ten seconds the loop worked %d times", state, n)
			}
			p.tap(home)
		}
	})
}

// What was sent is said for three seconds, and goes away by itself.
func TestWhatWasSentIsSaidForAMoment(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		p := &pane{t: t, w: 50, h: 40}
		a := &colours{}
		a.say(session("a", core.Asking))
		term := &asking{id: "1", state: core.Asking}
		term.send = func(x *asking) (core.Outcome, error) {
			x.id, x.state = "2", core.Working
			return core.Sent, nil
		}
		ctx, stop := context.WithCancel(t.Context())
		ended := make(chan error, 1)
		go func() { ended <- app.App{Terminal: term, Agent: a, Options: p.options()}.Run(ctx) }()
		time.Sleep(time.Second)
		p.tap(openA)
		time.Sleep(time.Second)
		p.key("2", "enter")
		time.Sleep(time.Second)
		p.shows("✓ sent to a: Blue")
		time.Sleep(3 * time.Second)
		p.hides("sent to")
		stop()
		if err := <-ended; err != nil {
			t.Error(err)
		}
	})
}

func TestLensAsksBeforeItEnds(t *testing.T) {
	t.Parallel()
	for _, no := range []string{"n", "escape", "h", "x"} {
		runMoving(t, app.App{}, func(p *pane, _ *agent, _ *counting) {
			p.key("q")
			time.Sleep(time.Second)
			p.shows("Quit Lens?")
			p.key(no)
			time.Sleep(time.Second)
			p.hides("Quit Lens?")
			p.shows("SESSIONS")
		})
	}
	runMoving(t, app.App{}, func(p *pane, _ *agent, _ *counting) {
		p.tap(screen.Action{Kind: screen.Quit})
		time.Sleep(time.Second)
		if n := len(p.now().Taps); n != 2 {
			t.Errorf("%d things can be tapped while it asks, want only its two buttons", n)
		}
		p.tap(screen.Action{Kind: screen.Stay})
		time.Sleep(time.Second)
		p.shows("SESSIONS")
		p.hides("Quit Lens?")
	})
	for _, yes := range [][]string{{"q", "q"}, {"q", "enter"}, {"q", "y"}, {"ctrl-c"}} {
		synctest.Test(t, func(t *testing.T) {
			p := &pane{t: t, w: 50, h: 40}
			a := &agent{}
			a.say(session("a", core.Working))
			ended := make(chan error, 1)
			go func() {
				ended <- app.App{Terminal: &counting{}, Agent: a, Options: p.options()}.Run(t.Context())
			}()
			time.Sleep(time.Second)
			synctest.Wait()
			for _, k := range yes {
				p.program.Send(tty.Event{Name: k})
				time.Sleep(50 * time.Millisecond)
			}
			select {
			case err := <-ended:
				if err != nil {
					t.Error(err)
				}
			case <-time.After(time.Minute):
				t.Fatalf("%q does not end it", yes)
			}
		})
	}
}

// The button that sends keeps moving, and stops with what it belongs to.
func TestTheButtonThatSendsPulses(t *testing.T) {
	t.Parallel()
	runOn(t, &counting{knows: true}, app.App{}, func(p *pane, a *agent, c *counting) {
		s := session("a", core.AtRest)
		s.PID = 1
		c.mu.Lock()
		c.List = append(c.List, core.Pane{ID: "p", PIDs: []int{1}, Records: []core.Record{{ID: "1", State: s.State, PID: 1}}})
		c.mu.Unlock()
		a.say(s)
		time.Sleep(5 * time.Second)
		p.tap(openA)
		time.Sleep(2 * time.Second)
		before := p.worked()
		p.steps(screen.Beats)
		if n := p.worked() - before; n > 5 {
			t.Errorf("nothing moves on this page, but it was drawn %d times", n)
		}
		p.tap(p.button(screen.Write, ""))
		p.send(tty.Event{Kind: tty.Paste, Name: "go on"})
		time.Sleep(time.Second)
		before = p.worked()
		p.steps(screen.Beats)
		if n := p.worked() - before; n < screen.Beats/2 {
			t.Errorf("the button was drawn only %d times in a second", n)
		}
	})
}

const busySign = "⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏"

// While GitHub takes long to answer again there is a sign that turns, until the last repository has its answer.
func TestLensShowsThatItAsksGitHubAgain(t *testing.T) {
	t.Parallel()
	h := &hub{errs: map[string]error{}, takes: map[string]time.Duration{}, lists: map[string][]core.Pull{
		"shop": {pull("shop", 42, core.Ready, "can be merged")}, "docs": {pull("docs", 7, core.Draft, "draft")},
	}}
	trees := func(context.Context, core.Repo) ([]core.Tree, error) { return nil, nil }
	with := app.App{Repositories: h.repositories, Pulls: h.pulls, Trees: trees, Now: func() time.Time { return time.Now().UTC() }}
	runMoving(t, with, func(p *pane, a *agent, _ *counting) {
		one, two := session("a", core.Working), session("bb", core.Working)
		one.Folder, two.Folder = "/shop", "/docs"
		a.say(one, two)
		time.Sleep(61 * time.Second)
		// GitHub is asked at every second look at the repositories, so at least every 64 seconds: 70 have one question and its
		// answer in full, and never a third one.
		signs := func() (n int) { // in tenths of the next 70 seconds
			for range 700 {
				time.Sleep(100 * time.Millisecond)
				if strings.ContainsAny(p.now().String(), busySign) {
					n++
				}
			}
			return n
		}
		if n := signs(); n != 0 {
			t.Errorf("GitHub answers at once, and the sign is there %d times", n)
		}
		h.change(func() { h.takes["docs"] = 5 * time.Second })
		if n := signs(); n < 45 || n > 100 { // it is asked once in full in that time, and maybe a second time
			t.Errorf("the sign is there for %d tenths of a second, want 45 to 100", n)
		}
	})
}

// An answer that takes long to arrive: the page of a session moves until it has.
func TestLensShowsThatItSends(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		p := &pane{t: t, w: 50, h: 40}
		a := &colours{}
		a.say(session("a", core.Asking))
		term := &asking{id: "1", state: core.Asking}
		term.send = func(x *asking) (core.Outcome, error) {
			time.Sleep(3 * time.Second)
			x.id, x.state = "2", core.AtRest
			return core.Sent, nil
		}
		ctx, stop := context.WithCancel(t.Context())
		ended := make(chan error, 1)
		go func() { ended <- app.App{Terminal: term, Agent: a, Options: p.options()}.Run(ctx) }()
		time.Sleep(time.Second)
		p.tap(openA)
		time.Sleep(time.Second)
		p.key("2", "enter")
		seen := map[rune]bool{}
		for range 20 {
			time.Sleep(100 * time.Millisecond)
			for _, c := range p.now().String() {
				if strings.ContainsRune(busySign, c) {
					seen[c] = true
				}
			}
		}
		if len(seen) != len([]rune(busySign)) {
			t.Errorf("while it sends, %d signs follow each other", len(seen))
		}
		time.Sleep(3 * time.Second)
		if strings.ContainsAny(p.now().String(), busySign) {
			t.Errorf("it has sent:\n%s", p.now())
		}
		stop()
		if err := <-ended; err != nil {
			t.Error(err)
		}
	})
}
