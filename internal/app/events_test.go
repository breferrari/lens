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
	"github.com/breferrari/lens/internal/tty"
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
		p, a := &pane{t: t, events: make(chan tty.Event), w: 50, h: 40}, &agent{}
		a.say(session("a", core.Working))
		s := &telling{news: make(chan core.Event), fail: make(chan error)}
		ctx, stop := context.WithCancel(t.Context())
		ended := make(chan error, 1)
		go func() { ended <- app.App{Terminal: s, Agent: a, Pane: p}.Run(ctx) }()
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
	runTelling(t, func(p *pane, a *agent, s *telling) {
		start := time.Now()
		p.shows("nothing waiting")
		a.say(session("a", core.Asking))
		s.tell()
		p.shows("1 waiting on you")
		if took := time.Since(start); took != 0 {
			t.Errorf("it took %v, want no wait", took)
		}
	})
}

func TestManyChangesCostFewLooks(t *testing.T) {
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
	runTelling(t, func(p *pane, a *agent, s *telling) {
		s.slow.Store(int64(700 * time.Millisecond))
		s.tell()
		time.Sleep(500 * time.Millisecond) // the look has read the sessions, and waits for the terminal
		a.say(session("a", core.Asking))
		s.tell()
		s.slow.Store(0)
		time.Sleep(300 * time.Millisecond) // the look has ended, and the next tick is still to come
		synctest.Wait()
		p.shows("1 waiting on you")
	})
}

func TestLensListensAgainAfterThatEnded(t *testing.T) {
	runTelling(t, func(p *pane, a *agent, s *telling) {
		s.fail <- errors.New("no server")
		a.say(session("a", core.Asking))
		time.Sleep(1500 * time.Millisecond)
		p.shows("1 waiting on you") // found by looking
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
