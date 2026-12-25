package app_test

import (
	"context"
	"fmt"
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
	runMoving(t, app.App{}, func(p *pane, _ *agent, _ *counting) {
		if n := changes(p.looks(screen.Beats)); n < 3 {
			t.Errorf("the sign of a working session changed %d times in a second", n)
		}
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
