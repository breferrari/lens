package app_test

import (
	"context"
	"errors"
	"io"
	"os"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/record"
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
	knows  bool // which question is open, or nothing can be written to a session
}

// Abilities copies nothing that a test changes.
func (c *counting) Abilities() core.Abilities {
	can := terminaltest.Plain{}.Abilities()
	if c.knows {
		can[core.Status] = ""
	}
	return can
}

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

// Events copies nothing that a test changes either.
func (*counting) Events(ctx context.Context, tell func(core.Event)) error {
	return terminaltest.Plain{}.Events(ctx, tell)
}

func (c *counting) times() int {
	synctest.Wait()
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.asked
}

func (c *counting) Zoom(ctx context.Context, p core.PaneID, on bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.zoomed = append(c.zoomed, p)
	return c.Plain.Zoom(ctx, p, on)
}

// pane is one that a test touches and looks at.
type pane struct {
	t       *testing.T
	w, h    int
	program *tea.Program

	cellW, cellH int
	mu           sync.Mutex
	lens         interface{ Frame() *screen.Frame }
	turns        int  // how often Lens had something to do
	sizeless     bool // the terminal has not said how large the pane is
}

// options let Bubble Tea run without a terminal.
func (p *pane) options() []tea.ProgramOption {
	return []tea.ProgramOption{
		tea.WithInput(nil), tea.WithOutput(io.Discard), tea.WithoutRenderer(), tea.WithWindowSize(p.w, p.h),
		func(program *tea.Program) { p.program = program },
		tea.WithFilter(func(m tea.Model, msg tea.Msg) tea.Msg {
			p.mu.Lock()
			defer p.mu.Unlock()
			p.turns++
			p.lens = m.(interface{ Frame() *screen.Frame })
			if _, size := msg.(tea.WindowSizeMsg); size && p.sizeless {
				return nil
			}
			if s, ok := msg.(tea.ImageSupportMsg); ok && p.cellW > 0 {
				s.Protocol, s.CellWidth, s.CellHeight = tea.ImageProtocolKitty, p.cellW, p.cellH
				return s
			}
			return msg
		}),
	}
}

// now is what the pane shows once Lens has nothing left to do.
func (p *pane) now() *screen.Frame {
	synctest.Wait()
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.lens.Frame()
}

// resize gives it another size, in cells and in pixels for each.
func (p *pane) resize(w, h, cellW, cellH int) {
	p.mu.Lock()
	p.w, p.h, p.cellW, p.cellH = w, h, cellW, cellH
	p.mu.Unlock()
	p.program.Send(tea.WindowSizeMsg{Width: w, Height: h})
	if cellW > 0 {
		p.program.Send(tea.ImageSupportMsg{})
	}
	synctest.Wait()
}

func (p *pane) send(e ...tty.Event) {
	for _, x := range e {
		p.program.Send(x)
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

// runApp runs Lens with nothing on the move, so that a test sees each page as it is going to be. runMoving is the other one.
func runApp(t *testing.T, with app.App, test func(p *pane, a *agent, c *counting)) {
	t.Helper()
	with.Still = true
	runMoving(t, with, test)
}

func runMoving(t *testing.T, with app.App, test func(p *pane, a *agent, c *counting)) {
	t.Helper()
	runOn(t, &counting{}, with, test)
}

func runOn(t *testing.T, c *counting, with app.App, test func(p *pane, a *agent, c *counting)) {
	t.Helper()
	runToEnd(t, c, with, test, func(t *testing.T, err error) {
		if err != nil {
			t.Error(err)
		}
	})
}

// runToEnd is for a Lens that ends by itself. ended gets what it ended with.
func runToEnd(t *testing.T, c *counting, with app.App, test func(p *pane, a *agent, c *counting), ended func(t *testing.T, err error)) {
	t.Helper()
	runIn(t, &pane{w: 50, h: 40}, c, with, test, ended)
}

// runIn is for a pane that is not like the others at the start.
func runIn(t *testing.T, p *pane, c *counting, with app.App, test func(p *pane, a *agent, c *counting), ended func(t *testing.T, err error)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		p.t = t
		a := &agent{}
		a.say(session("a", core.Working), session("bb", core.Working))
		c.List = []core.Pane{{ID: "mine", PIDs: []int{99}}}
		ctx, stop := context.WithCancel(t.Context())
		end := make(chan error, 1)
		with.Terminal, with.Agent, with.Options, with.PID = c, a, p.options(), 99
		go func() { end <- with.Run(ctx) }()
		time.Sleep(time.Second) // past the first drawing, which is a move too
		synctest.Wait()
		test(p, a, c)
		stop()
		ended(t, <-end)
	})
}

func TestEveryButtonOfTheBar(t *testing.T) {
	t.Parallel()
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
			t.Errorf("Zoom went to %v, want its own pane", c.zoomed)
		}
		p.wait(2 * time.Second)
		p.shows("Zoom: this pane is as large as before", "Restore")
		p.tap(screen.Action{Kind: screen.Restore})
		p.resize(60, 40, 0, 0)
		p.wait(2 * time.Second)
		p.hides("as large as before")
		p.hides("Restore")
		p.shows("Zoom")
		p.tap(screen.Action{Kind: screen.ToggleFollow})
		p.shows("Follow:")
	})
}

func TestScrolling(t *testing.T) {
	t.Parallel()
	run(t, func(p *pane, a *agent, _ *counting) {
		long := session("a", core.Working)
		for _, r := range "abcdefghijklmnopqrstuvwxyz" {
			long.Last += "\nline " + string(r) + "\n"
		}
		a.say(long)
		time.Sleep(3 * time.Second)
		p.tap(openA)
		p.shows("last prompt", "a said this.", "line b")
		p.hides("line z")
		p.key("page down")
		p.hides("last prompt")
		p.key("page up")
		p.shows("last prompt")
		for range 4 { // a card is there until more than half of it is gone
			p.key("down")
		}
		p.hides("last prompt")
		for range 4 {
			p.key("k")
		}
		p.shows("last prompt")
		p.key("space", "page down", "space", "space")
		p.shows("line z")
		p.key("page up", "page up", "page up")
		p.shows("last prompt")
		p.send(tty.Event{Kind: tty.Wheel, By: 3})
		p.hides("last prompt")

		// A finger takes the text along, and is no tap.
		p.send(at(tty.Press, 9, 20), at(tty.Drag, 9, 21), at(tty.Drag, 9, 25), at(tty.Release, 9, 25))
		p.shows("last prompt")

		p.key("j", "j", "h", "right")
		p.hides("last prompt") // the same place as before
	})
}

func TestADragIsNotATap(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
	const said = "the list moved just then"
	for _, c := range []struct {
		wait time.Duration
		acts bool
	}{{0, false}, {349 * time.Millisecond, false}, {350 * time.Millisecond, true}} {
		run(t, func(p *pane, a *agent, _ *counting) {
			x, y := p.find(openA)
			y--                                                           // a row that belongs to the other session afterwards
			a.say(session("bb", core.Asking), session("a", core.Working)) // bb now waits, so it is above
			for !strings.Contains(p.now().String(), "LENS  ● 1") {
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
	t.Parallel()
	run(t, func(p *pane, _ *agent, _ *counting) {
		p.tap(openA)
		p.tap(home) // at once
		p.shows("SESSIONS")
		p.hides("moved just then")
	})
}

func TestNothingMovesUnderAFinger(t *testing.T) {
	t.Parallel()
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
		p.shows("LENS  ● 1")

		// The end of a touch that nobody saw does not stop Lens.
		p.send(at(tty.Press, x, y))
		a.say(session("a", core.Working))
		time.Sleep(15 * time.Second)
		synctest.Wait()
		p.shows("nothing waiting")
	})
}

func TestTheTerminalIsAskedOnlyWhenSomethingChanged(t *testing.T) {
	t.Parallel()
	run(t, func(p *pane, a *agent, c *counting) {
		time.Sleep(15 * time.Second)
		synctest.Wait()
		if c.times() != 1 {
			t.Errorf("asked %d times in 16 quiet seconds, want 1", c.times())
		}
		a.say(session("a", core.Asking))
		time.Sleep(2 * time.Second)
		synctest.Wait()
		p.shows("LENS  ● 1")
		if c.times() != 2 {
			t.Errorf("asked %d times after a change, want 2", c.times())
		}
	})
}

func TestTheWaysToEnd(t *testing.T) {
	t.Parallel()
	for name, end := range map[string]struct {
		do   func(p *pane, a *agent)
		want error
	}{
		"the button": {func(p *pane, _ *agent) {
			p.tap(screen.Action{Kind: screen.Quit})
			time.Sleep(time.Second)
			p.tap(screen.Action{Kind: screen.Quit})
		}, nil},
		"q":       {func(p *pane, _ *agent) { p.key("q"); p.key("q") }, nil},
		"Enter":   {func(p *pane, _ *agent) { p.key("q"); p.key("enter") }, nil},
		"Ctrl-C":  {func(p *pane, _ *agent) { p.key("ctrl-c") }, nil},
		"a crash": {func(_ *pane, a *agent) { a.mu.Lock(); a.crash = true; a.mu.Unlock() }, tea.ErrProgramPanic},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p, a := &pane{t: t, w: 50, h: 40}, &agent{}
				ended := make(chan error, 1)
				go func() {
					ended <- app.App{Terminal: terminaltest.Plain{}, Agent: a, Options: p.options(), Still: true}.Run(t.Context())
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

// A crash ends Lens, and what Go prints about it is gone with the pane. The log says what it was and where, and nothing
// that may be from outside.
func TestTheLogHasACrash(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		fall func(a *agent, late *atomic.Bool)
		want string
	}{
		"inside the loop": {func(_ *agent, late *atomic.Bool) { late.Store(true) }, `crash what="index out of range \[7\] with length 0" at=internal/app_test/loop_test\.go:\d+`},
		"beside the loop": {func(a *agent, _ *atomic.Bool) { a.crash = true }, `crash what="something else" at=internal/app_test/loop_test\.go:\d+`},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p, a := &pane{t: t, w: 50, h: 40}, &agent{}
				var late atomic.Bool
				now := func() time.Time {
					if late.Load() {
						return []time.Time{}[len("made up")]
					}
					return time.Now()
				}
				log := &record.Log{Dir: t.TempDir()}
				ended := make(chan error, 1)
				go func() {
					ended <- app.App{Terminal: terminaltest.Plain{}, Agent: a, Options: p.options(), Still: true, Log: log, Record: true, Now: now}.Run(t.Context())
				}()
				time.Sleep(time.Second)
				synctest.Wait()
				a.mu.Lock()
				c.fall(a, &late)
				a.mu.Unlock()
				if err := <-ended; !errors.Is(err, tea.ErrProgramPanic) {
					t.Fatalf("got %v", err)
				}
				text, err := os.ReadFile(log.Path())
				if err != nil {
					t.Fatal(err)
				}
				if !regexp.MustCompile(` `+c.want+`\n`).Match(text) || strings.Contains(string(text), "made up") {
					t.Errorf("the log has\n%s", text)
				}
			})
		})
	}
}
