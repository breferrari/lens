package app_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
)

// telling is a terminal with Status that tells what the test wants.
type telling struct {
	counting
	news   chan core.Event
	fail   chan error
	starts atomic.Int32
	slow   atomic.Int64 // how long a look takes
}

func (*telling) Abilities() core.Abilities {
	return core.Abilities{core.Status: "", core.Send: "", core.Focus: "", core.Zoom: "", core.Follow: ""}
}

func (s *telling) Panes(ctx context.Context) ([]core.Pane, error) {
	time.Sleep(time.Duration(s.slow.Load()))
	return s.counting.Panes(ctx)
}

func (s *telling) Events(ctx context.Context, to func(core.Event)) error {
	s.starts.Add(1)
	for {
		select {
		case e := <-s.news:
			to(e)
		case err := <-s.fail:
			return err
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (s *telling) tell() {
	s.news <- core.Event{Kind: core.StatusChanged}
	synctest.Wait()
}

func runTelling(t *testing.T, test func(p *pane, a *agent, s *telling)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		p, a := &pane{t: t, w: 50, h: 40}, &agent{}
		a.say(session("a", core.Working))
		s := &telling{news: make(chan core.Event), fail: make(chan error)}
		s.List = []core.Pane{{ID: "mine", PIDs: []int{99}, Group: "s1"}}
		ctx, stop := context.WithCancel(t.Context())
		ended := make(chan error, 1)
		go func() { ended <- app.App{Terminal: s, Agent: a, Options: p.options(), Still: true, PID: 99}.Run(ctx) }()
		time.Sleep(time.Second)
		synctest.Wait()
		test(p, a, s)
		stop()
		if err := <-ended; err != nil {
			t.Error(err)
		}
	})
}

func TestAChangeIsShownAtOnce(t *testing.T) {
	t.Parallel()
	runTelling(t, func(p *pane, a *agent, s *telling) {
		start := time.Now()
		p.shows("nothing waiting")
		a.say(session("a", core.Asking))
		s.tell()
		p.shows("LENS  ● 1")
		if took := time.Since(start); took != 0 {
			t.Errorf("it took %v, want no wait", took)
		}
	})
}

func TestManyChangesCostFewLooks(t *testing.T) {
	t.Parallel()
	runTelling(t, func(_ *pane, _ *agent, s *telling) {
		before := s.times()
		for range 100 {
			s.tell()
			time.Sleep(10 * time.Millisecond)
		}
		time.Sleep(600 * time.Millisecond)
		if n := s.times() - before; n < 2 || n > 4 {
			t.Errorf("looked %d times after 100 changes in a second, want 2 to 4", n)
		}
		before = s.times()
		time.Sleep(10 * time.Second)
		if n := s.times() - before; n != 0 {
			t.Errorf("looked %d times although nothing changed any more", n)
		}
	})
}

func TestAChangeDuringALookIsNotLost(t *testing.T) {
	t.Parallel()
	runTelling(t, func(p *pane, a *agent, s *telling) {
		s.slow.Store(int64(700 * time.Millisecond))
		s.tell()
		time.Sleep(500 * time.Millisecond) // the look has read the sessions, and waits for the terminal
		a.say(session("a", core.Asking))
		s.tell()
		s.slow.Store(0)
		time.Sleep(300 * time.Millisecond) // the look has ended, and the next tick is still to come
		synctest.Wait()
		p.shows("LENS  ● 1")
	})
}

func TestLensListensAgainAfterThatEnded(t *testing.T) {
	t.Parallel()
	runTelling(t, func(p *pane, a *agent, s *telling) {
		s.fail <- errors.New("no server")
		a.say(session("a", core.Asking))
		time.Sleep(1500 * time.Millisecond)
		p.shows("LENS  ● 1") // found by looking
		if s.starts.Load() != 1 {
			t.Errorf("listened again at once, %d times", s.starts.Load())
		}
		before := s.times()
		time.Sleep(9 * time.Second)
		if n := s.times(); s.starts.Load() != 2 || n == before {
			t.Errorf("listened %d times, want 2; looked %d times since, want at least 1: something may have changed in between", s.starts.Load(), n-before)
		}
		a.say(session("a", core.Working))
		time.Sleep(time.Second)
		s.tell()
		p.shows("nothing waiting")
	})
}

// Whoever zooms Lens or restores the layout, and wherever, the button says what is true.
func TestAZoomFromElsewhereIsShownAtOnce(t *testing.T) {
	t.Parallel()
	runTelling(t, func(p *pane, _ *agent, s *telling) {
		set := func(on bool, group string) {
			s.mu.Lock()
			s.List = []core.Pane{{ID: "mine", PIDs: []int{99}, Group: "s1", Zoomed: on}, {ID: "beside", Group: "s1", Zoomed: !on}}
			s.mu.Unlock()
			s.news <- core.Event{Kind: core.LayoutChanged, Group: group}
			synctest.Wait()
		}
		p.shows("Zoom")
		p.hides("Restore")
		set(true, "s2")
		p.hides("Restore") // that was about another session
		set(true, "s1")
		p.shows("Restore")
		p.hides("Zoom")

		s.mu.Lock()
		s.Err = errors.New("no server")
		s.mu.Unlock()
		s.tell()
		p.wait(time.Second)
		p.shows("Restore") // nobody said otherwise

		s.mu.Lock()
		s.Err = nil
		s.mu.Unlock()
		p.wait(time.Second)
		set(false, "s1")
		p.shows("Zoom")
		p.hides("Restore")
	})
}

// Zoom can change nothing while Lens has its window to itself, so the button comes and goes with the other panes.
func TestZoomIsThereOnlyBesideAnotherPane(t *testing.T) {
	t.Parallel()
	runTelling(t, func(p *pane, _ *agent, s *telling) {
		p.shows("Zoom") // the terminal has not said that Lens is alone
		set := func(alone bool, err error) {
			s.mu.Lock()
			s.List, s.Err = []core.Pane{{ID: "mine", PIDs: []int{99}, Group: "s1", Alone: alone}, {ID: "elsewhere", Group: "s1", Alone: !alone}}, err
			s.mu.Unlock()
			s.news <- core.Event{Kind: core.LayoutChanged, Group: "s1"}
			p.wait(time.Second)
		}
		for range 2 {
			set(true, nil)
			p.hides("Zoom")
			p.shows("Back", "Next", "Home", "Follow")
			set(false, nil)
			p.shows("Zoom")
		}
		set(true, nil)
		p.hides("Zoom")
		set(true, errors.New("no server"))
		p.shows("Zoom") // nobody knows whether it still is
		set(true, nil)
		p.hides("Zoom")
	})
}

// Without events Lens still learns it, a little later.
func TestZoomGoesAndComesWithoutEvents(t *testing.T) {
	t.Parallel()
	run(t, func(p *pane, _ *agent, c *counting) {
		for _, alone := range []bool{true, false, true} {
			c.mu.Lock()
			c.List = []core.Pane{{ID: "mine", PIDs: []int{99}, Alone: alone}}
			c.mu.Unlock()
			p.wait(30 * time.Second)
			if alone {
				p.hides("Zoom")
			} else {
				p.shows("Zoom")
			}
		}
	})
}

// If Lens is not certain which pane is its own, it knows nothing about that one either.
func TestZoomStaysWhenLensCannotFindItsPane(t *testing.T) {
	t.Parallel()
	run(t, func(p *pane, _ *agent, c *counting) {
		c.mu.Lock()
		c.List = []core.Pane{{ID: "mine", PIDs: []int{99}, Alone: true}, {ID: "too", PIDs: []int{99}, Alone: true}}
		c.mu.Unlock()
		p.wait(30 * time.Second)
		p.shows("Zoom")
	})
}

// The tap goes where the button says, also when somebody else was faster.
func TestATapRestoresOnlyWhenTheButtonSaysSo(t *testing.T) {
	t.Parallel()
	runTelling(t, func(p *pane, _ *agent, s *telling) {
		zoomed := func() bool {
			synctest.Wait()
			s.mu.Lock()
			defer s.mu.Unlock()
			return s.List[0].Zoomed
		}
		s.mu.Lock()
		s.List[0].Zoomed = true // and nothing told it
		s.mu.Unlock()
		p.tap(screen.Action{Kind: screen.FillWindow})
		if !zoomed() {
			t.Error("a tap on Zoom restored the layout")
		}
		p.wait(time.Second)
		p.tap(screen.Action{Kind: screen.Restore})
		if zoomed() {
			t.Error("a tap on Restore did not restore the layout")
		}
	})
}
