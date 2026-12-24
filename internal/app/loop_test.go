package app_test

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/terminaltest"
	"github.com/breferrari/lens/internal/tty"
)

// agent is one whose sessions a test can change while Lens runs.
type agent struct {
	mu    sync.Mutex
	list  []core.Session
	crash bool
}

func (a *agent) Sessions(context.Context) ([]core.Session, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.crash {
		panic("made up")
	}
	return a.list, nil
}

// Prompt is not asked for by the loop yet.
func (*agent) Prompt(core.Session, core.Seen) core.Prompt { return core.Prompt{} }

func (*agent) Box(core.Session, core.Seen) core.Box { return core.Box{} }

func (a *agent) say(list ...core.Session) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.list = list
}

// counting is a terminal that counts how often it is asked.
type counting struct {
	terminaltest.Plain
	mu     sync.Mutex
	asked  int
	zoomed []core.PaneID
	read   int
}

// Abilities copies nothing that a test changes.
func (*counting) Abilities() core.Abilities { return terminaltest.Plain{}.Abilities() }

func (c *counting) Read(ctx context.Context, ids []core.PaneID) ([]core.Text, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.read++
	return c.Plain.Read(ctx, ids)
}

func (c *counting) Panes(ctx context.Context) ([]core.Pane, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.asked++
	return c.Plain.Panes(ctx)
}

func (c *counting) times() int {
	synctest.Wait()
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.asked
}

func (c *counting) Zoom(ctx context.Context, p core.PaneID) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.zoomed = append(c.zoomed, p)
	return c.Plain.Zoom(ctx, p)
}

// pane is one that a test touches and looks at.
type pane struct {
	t      *testing.T
	events chan tty.Event
	w, h   int

	cellW, cellH int
	mu           sync.Mutex
	last         *screen.Frame
}

func (p *pane) Draw(f *screen.Frame) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.last = f
	return nil
}

// now is what the pane shows once Lens has nothing left to do.
func (p *pane) now() *screen.Frame {
	synctest.Wait()
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.last
}

func (p *pane) Size() (int, int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.w, p.h, nil
}

func (p *pane) Cell() (int, int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.cellW, p.cellH
}

// resize gives it another size, in cells and in pixels for each.
func (p *pane) resize(w, h, cellW, cellH int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.w, p.h, p.cellW, p.cellH = w, h, cellW, cellH
}

func (p *pane) Forget() {}

func (p *pane) Read(ctx context.Context, to func(tty.Event)) error {
	for {
		select {
		case e, ok := <-p.events:
			if !ok {
				return io.EOF
			}
			to(e)
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (p *pane) send(e ...tty.Event) {
	for _, x := range e {
		p.events <- x
		synctest.Wait()
	}
}

func (p *pane) key(names ...string) {
	for _, n := range names {
		p.send(tty.Event{Name: n})
	}
}

// find gives the middle of the button that does something.
func (p *pane) find(a screen.Action) (x, y int) {
	p.t.Helper()
	for _, b := range p.now().Taps {
		if b.Do == a {
			return b.X + b.W/2, b.Y + b.H/2
		}
	}
	p.t.Fatalf("there is no button for %+v:\n%s", a, p.now())
	return 0, 0
}

func at(k tty.Kind, x, y int) tty.Event { return tty.Event{Kind: k, X: x, Y: y} }

func (p *pane) tap(a screen.Action) {
	p.t.Helper()
	x, y := p.find(a)
	p.send(at(tty.Press, x, y), at(tty.Release, x, y))
}

func (p *pane) shows(want ...string) {
	p.t.Helper()
	for _, w := range want {
		if !strings.Contains(p.now().String(), w) {
			p.t.Errorf("%q is not on the screen:\n%s", w, p.now())
		}
	}
}

func (p *pane) hides(what string) {
	p.t.Helper()
	if strings.Contains(p.now().String(), what) {
		p.t.Errorf("%q is on the screen:\n%s", what, p.now())
	}
}

func session(id string, state core.State) core.Session {
	return core.Session{ID: id, Name: id, State: state, Want: "has a question", Last: id + " said this.", Since: time.Now(), PID: len(id)}
}

var (
	openA, openBB = screen.Action{Kind: screen.OpenSession, Session: "a"}, screen.Action{Kind: screen.OpenSession, Session: "bb"}
	home          = screen.Action{Kind: screen.GoHome}
)

// run starts Lens with two sessions that work, and waits for its first look. The clock is not the real one.
func run(t *testing.T, test func(p *pane, a *agent, c *counting)) {
	t.Helper()
	runApp(t, app.App{}, test)
}

func runApp(t *testing.T, with app.App, test func(p *pane, a *agent, c *counting)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		p := &pane{t: t, events: make(chan tty.Event), w: 50, h: 40}
		a := &agent{}
		a.say(session("a", core.Working), session("bb", core.Working))
		c := &counting{List: []core.Pane{{ID: "mine", PIDs: []int{99}}}}
		ctx, stop := context.WithCancel(t.Context())
		ended := make(chan error, 1)
		with.Terminal, with.Agent, with.Pane, with.PID = c, a, p, 99
		go func() { ended <- with.Run(ctx) }()
		time.Sleep(time.Second) // past the first drawing, which is a move too
		synctest.Wait()
		test(p, a, c)
		stop()
		if err := <-ended; err != nil {
			t.Error(err)
		}
	})
}

func TestEveryButtonOfTheBar(t *testing.T) {
	run(t, func(p *pane, a *agent, c *counting) {
		later := func() { time.Sleep(400 * time.Millisecond); synctest.Wait() }
		p.tap(openA)
		p.shows("a said this.")
		later()
		p.tap(home)
		later()
		p.tap(openBB)
		p.shows("bb said this.")
		later()
		p.tap(screen.Action{Kind: screen.GoBack})
		p.shows("SESSIONS")
		later()
		p.tap(screen.Action{Kind: screen.GoNext})
		p.shows("bb said this.")
		later()
		p.key("h", "right", "left", "backspace")
		p.shows("SESSIONS")

		p.tap(screen.Action{Kind: screen.FillWindow})
		p.now()
		if len(c.zoomed) != 1 || c.zoomed[0] != "mine" {
			t.Errorf("Full went to %v, want its own pane", c.zoomed)
		}
		p.tap(screen.Action{Kind: screen.ToggleFollow})
		p.shows("Follow:")
	})
}

func TestScrolling(t *testing.T) {
	run(t, func(p *pane, a *agent, _ *counting) {
		long := session("a", core.Working)
		for _, r := range "abcdefghijklmnopqrstuvwxyz" {
			long.Last += "\nline " + string(r) + "\n"
		}
		a.say(long)
		time.Sleep(3 * time.Second)
		p.tap(openA)
		p.shows("a said this.", "line b")
		p.hides("line z")
		p.tap(screen.Action{Kind: screen.PageDown})
		p.hides("a said this.")
		p.tap(screen.Action{Kind: screen.PageUp})
		p.shows("a said this.")
		p.key("down")
		p.hides("a said this.")
		p.key("k")
		p.shows("a said this.")
		p.key("space", "page down", "space", "space")
		p.shows("line z")
		p.key("page up", "page up", "page up")
		p.shows("a said this.")
		p.send(tty.Event{Kind: tty.Wheel, By: 3})
		p.hides("a said this.")

		// A finger takes the text along, and is no tap.
		p.send(at(tty.Press, 9, 20), at(tty.Drag, 9, 21), at(tty.Drag, 9, 25), at(tty.Release, 9, 25))
		p.shows("a said this.")

		p.key("j", "j", "h", "right")
		p.hides("a said this.") // the same place as before
	})
}

func TestADragIsNotATap(t *testing.T) {
	run(t, func(p *pane, _ *agent, _ *counting) {
		x, y := p.find(openA)
		p.send(at(tty.Press, x, y), at(tty.Drag, x, y+2), at(tty.Release, x, y+2))
		p.shows("SESSIONS")
		// The same when the finger comes back to where it began.
		p.send(at(tty.Press, x, y), at(tty.Drag, x, y-2), at(tty.Drag, x, y), at(tty.Release, x, y))
		p.shows("SESSIONS")
		// A thumb is never quite still: one row is a tap.
		p.send(at(tty.Press, x, y), at(tty.Drag, x, y+1), at(tty.Release, x, y+1))
		p.shows("a said this.")
		p.hides("SESSIONS")
	})
}

func TestInvariant12ATapJustAfterAMoveDoesNothing(t *testing.T) {
	const said = "the list moved just then"
	for _, c := range []struct {
		wait time.Duration
		acts bool
	}{{0, false}, {349 * time.Millisecond, false}, {350 * time.Millisecond, true}} {
		run(t, func(p *pane, a *agent, _ *counting) {
			x, y := p.find(openA)
			y--                                                           // a row that belongs to the other session afterwards
			a.say(session("bb", core.Asking), session("a", core.Working)) // bb now waits, so it is above
			for !strings.Contains(p.now().String(), "1 waiting on you") {
				time.Sleep(time.Millisecond)
				synctest.Wait()
			}
			if now := p.now().At(x, y); now == nil || now.Do != openBB {
				t.Fatalf("the test needs a tap that means another session now, and it is on %+v", now)
			}
			time.Sleep(c.wait)
			p.send(at(tty.Press, x, y), at(tty.Release, x, y))
			if c.acts {
				p.hides("SESSIONS")
				p.shows("bb said this.")
				p.hides(said)
				return
			}
			p.shows("SESSIONS", said)

			// The bar did not move, so it still works.
			p.tap(screen.Action{Kind: screen.Quit})
			p.shows("SESSIONS", said)
		})
	}
}

func TestInvariant12TheBarStaysUsable(t *testing.T) {
	run(t, func(p *pane, _ *agent, _ *counting) {
		p.tap(openA)
		p.tap(home) // at once
		p.shows("SESSIONS")
		p.hides("moved just then")
	})
}

func TestNothingMovesUnderAFinger(t *testing.T) {
	run(t, func(p *pane, a *agent, _ *counting) {
		x, y := p.find(openA)
		p.send(at(tty.Press, x, y))
		before := p.now().String()
		a.say(session("bb", core.Asking), session("a", core.Working))
		time.Sleep(6 * time.Second)
		synctest.Wait()
		if p.now().String() != before {
			t.Errorf("it moved:\n%s", p.now())
		}
		p.send(at(tty.Release, x, y))
		p.shows("a said this.") // what the finger was on
		p.key("h")
		p.shows("1 waiting on you")

		// The end of a touch that nobody saw does not stop Lens.
		p.send(at(tty.Press, x, y))
		a.say(session("a", core.Working))
		time.Sleep(15 * time.Second)
		synctest.Wait()
		p.shows("nothing waiting")
	})
}

func TestTheTerminalIsAskedOnlyWhenSomethingChanged(t *testing.T) {
	run(t, func(p *pane, a *agent, c *counting) {
		time.Sleep(15 * time.Second)
		synctest.Wait()
		if c.times() != 1 {
			t.Errorf("asked %d times in 16 quiet seconds, want 1", c.times())
		}
		a.say(session("a", core.Asking))
		time.Sleep(2 * time.Second)
		synctest.Wait()
		p.shows("1 waiting on you")
		if c.times() != 2 {
			t.Errorf("asked %d times after a change, want 2", c.times())
		}
	})
}

func TestTheWaysToEnd(t *testing.T) {
	made := errors.New("made up")
	for name, end := range map[string]struct {
		do   func(p *pane, a *agent)
		want error
	}{
		"the button":      {func(p *pane, _ *agent) { p.tap(screen.Action{Kind: screen.Quit}) }, nil},
		"q":               {func(p *pane, _ *agent) { p.key("q") }, nil},
		"Ctrl-C":          {func(p *pane, _ *agent) { p.key("ctrl-c") }, nil},
		"the pane closed": {func(p *pane, _ *agent) { close(p.events) }, nil},
		"a crash":         {func(_ *pane, a *agent) { a.mu.Lock(); a.crash = true; a.mu.Unlock() }, made},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p, a := &pane{t: t, events: make(chan tty.Event), w: 50, h: 40}, &agent{}
				ended := make(chan error, 1)
				go func() {
					defer func() { // a crash beside the loop arrives in the goroutine that can give the pane back
						if r := recover(); r != nil && strings.Contains(r.(string), "made up") {
							ended <- made
						}
					}()
					ended <- app.App{Terminal: terminaltest.Plain{}, Agent: a, Pane: p, Resized: make(chan os.Signal)}.Run(t.Context())
				}()
				time.Sleep(time.Second)
				synctest.Wait()
				end.do(p, a)
				select {
				case err := <-ended:
					if !errors.Is(err, end.want) {
						t.Errorf("got %v, want %v", err, end.want)
					}
				case <-time.After(5 * time.Second):
					t.Error("it goes on")
				}
			})
		})
	}
}
