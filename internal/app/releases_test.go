package app_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/tty"
)

// stock is where a test puts releases.
type stock struct {
	mu    sync.Mutex
	has   core.Update
	err   error
	takes time.Duration
	asked int
}

func (s *stock) newer(ctx context.Context) (core.Update, error) {
	s.mu.Lock()
	has, err, takes := s.has, s.err, s.takes
	s.asked++
	s.mu.Unlock()
	select {
	case <-time.After(takes):
		return has, err
	case <-ctx.Done():
		return core.Update{}, ctx.Err()
	}
}

func (s *stock) set(has core.Update, err error, takes time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.has, s.err, s.takes = has, err, takes
}

func (s *stock) times() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.asked
}

var isOut = core.Update{Version: "v0.2.0", This: "v0.1.0"}

func TestHomeLooksForANewerRelease(t *testing.T) {
	t.Parallel()
	var s stock
	runApp(t, app.App{Newer: s.newer}, func(p *pane, _ *agent, _ *counting) {
		p.wait(50 * time.Minute)
		p.hides("UPDATE")
		if n := s.times(); n != 1 {
			t.Errorf("in 50 minutes it asked %d times", n)
		}
		s.set(isOut, nil, 0)
		p.wait(11 * time.Minute)
		p.shows("Lens v0.2.0 is out")
		if n := s.times(); n != 2 {
			t.Errorf("in an hour it asked %d times", n)
		}

		// Only while Home can be seen.
		p.tap(openA)
		p.wait(3 * time.Hour)
		if n := s.times(); n != 2 {
			t.Errorf("it asked %d times while a session was open", n-2)
		}
		p.tap(home)
		p.wait(3 * time.Second)
		if n := s.times(); n != 3 {
			t.Errorf("back on Home it asked %d times, want once", n-2)
		}
	})
}

// It holds up nothing, also not the first screen.
func TestASilentGitHubDelaysNoScreen(t *testing.T) {
	t.Parallel()
	s := stock{takes: time.Hour}
	runApp(t, app.App{Newer: s.newer}, func(p *pane, _ *agent, _ *counting) {
		p.shows("SESSIONS", "a said this.")
		p.hides("UPDATE")
		p.tap(openA)
		p.wait(time.Second)
		p.shows("a said this.")
		p.tap(home)
		p.wait(20 * time.Second)
		p.shows("Releases not read: it took too long", "SESSIONS")
	})
}

// Invariant 8: a failure is said, what was known stays, and the next try comes sooner.
func TestInvariant8AFailedLookForAReleaseIsSaid(t *testing.T) {
	t.Parallel()
	s := stock{err: errors.New("gh is not signed in to GitHub")}
	runApp(t, app.App{Newer: s.newer}, func(p *pane, _ *agent, _ *counting) {
		p.shows("Releases not read: gh is not signed in", "SESSIONS")
		p.hides("is out")
		s.set(isOut, nil, 0)
		p.wait(11 * time.Minute)
		p.shows("Lens v0.2.0 is out")
		p.hides("not read")
		s.set(core.Update{}, errors.New("GitHub did not answer"), 0)
		p.wait(61 * time.Minute)
		p.shows("Lens v0.2.0 is out", "Releases not read since")
	})
}

func TestARebuiltLensThatCannotTellAsksNobody(t *testing.T) {
	t.Parallel()
	run(t, func(p *pane, _ *agent, _ *counting) {
		p.wait(time.Minute)
		p.hides("UPDATE")
		p.hides("Releases")
	})
}

func TestTheTileWaitsForAFinger(t *testing.T) {
	t.Parallel()
	s := stock{has: isOut, takes: 5 * time.Second}
	runApp(t, app.App{Newer: s.newer}, func(p *pane, _ *agent, _ *counting) {
		x, y := p.find(openA)
		p.send(at(tty.Press, x, y))
		p.wait(6 * time.Second)
		p.hides("is out")
		p.send(at(tty.Release, x, y))
		p.shows("a said this.")
		p.tap(screen.Action{Kind: screen.GoHome})
		p.shows("Lens v0.2.0 is out")
	})
}
