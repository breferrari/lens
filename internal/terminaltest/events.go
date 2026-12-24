package terminaltest

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// listener is a terminal that tells what happens, until stop.
type listener struct {
	events chan core.Event
	ended  chan error
	stop   context.CancelFunc
}

func listen(t *testing.T, term core.Terminal) *listener {
	t.Helper()
	ctx, stop := context.WithCancel(t.Context())
	l := &listener{events: make(chan core.Event, 1000), ended: make(chan error, 1), stop: stop}
	go func() { l.ended <- term.Events(ctx, func(e core.Event) { l.events <- e }) }()
	t.Cleanup(stop)
	return l
}

func (l *listener) end(t *testing.T) error {
	t.Helper()
	select {
	case err := <-l.ended:
		return err
	case <-time.After(5 * time.Second):
		t.Fatal("it is still listening")
		return nil
	}
}

// change changes the status, and waits until the terminal tells it. It tries more than once if the terminal has only
// just begun to listen.
func (l *listener) change(t *testing.T, c Told) {
	t.Helper()
	for range 10 {
		if err := c.Change(); err != nil {
			t.Fatal(err)
		}
		select {
		case e := <-l.events:
			if e.Kind != core.StatusChanged {
				t.Errorf("it told %q", e.Kind)
			}
			return
		case err := <-l.ended:
			t.Fatalf("it stopped listening: %v", err)
		case <-time.After(time.Second):
		}
	}
	t.Fatal("a status changed, and it told nothing")
}

func (l *listener) quiet(t *testing.T, after string) {
	t.Helper()
	select {
	case e := <-l.events:
		t.Errorf("it told %q after %s", e.Kind, after)
	case <-time.After(300 * time.Millisecond):
	}
}

// Told is a terminal that may tell what happens in it.
type Told struct {
	Terminal, Broken, Hangs core.Terminal // as in Case

	// Only for a terminal with Status:
	Change    func() error // makes a program ask something new
	Listening func() int   // how many processes run for Events

	Zoom func(on bool) error // fills the window with a pane, or restores the layout, not through Lens. For a terminal with Zoom

	Copy func(text string) error // copies a text out of a pane, for a terminal with Follow
}

// Events checks that a terminal tells what changed, and ends when it is told to.
func Events(t *testing.T, c Told) {
	t.Helper()
	if c.Terminal.Abilities().Why(core.Status) != "" {
		t.Run("says that it cannot tell what changed", func(t *testing.T) {
			l := listen(t, c.Terminal)
			if err := l.end(t); err == nil || len(l.events) > 0 {
				t.Errorf("it cannot, and gave the error %v and %d events", err, len(l.events))
			}
		})
		return
	}
	t.Run("tells when a status changed, and not when Lens looked", func(t *testing.T) {
		l := listen(t, c.Terminal)
		l.change(t, c)
		l.quiet(t, "one change")
		for range 3 { // Lens looks after an event: if that made another one, it would never rest
			if _, err := c.Terminal.Panes(t.Context()); err != nil {
				t.Fatal(err)
			}
		}
		l.quiet(t, "a look")
		l.change(t, c)
	})
	if c.Zoom != nil {
		t.Run("tells when a pane was zoomed or restored elsewhere", func(t *testing.T) {
			l := listen(t, c.Terminal)
			l.change(t, c)
			for _, on := range []bool{true, false} {
				if err := c.Zoom(on); err != nil {
					t.Fatal(err)
				}
				var e core.Event
				for late := time.After(10 * time.Second); e.Kind != core.LayoutChanged; {
					select {
					case e = <-l.events:
					case <-late:
						t.Fatalf("zoom %v, and it told nothing", on)
					}
				}
				panes, err := c.Terminal.Panes(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				if got := slices.ContainsFunc(panes, func(p core.Pane) bool { return p.Zoomed && p.Group == e.Group }); got != on {
					t.Errorf("zoom %v, and in the session %q that it told of a pane is zoomed: %v", on, e.Group, got)
				}
			}
		})
	}
	if (c.Copy != nil) != (c.Terminal.Abilities().Why(core.Follow) == "") {
		t.Error("whether it tells what is copied is not what it says")
	}
	if c.Copy != nil {
		t.Run("tells what was copied, and where", func(t *testing.T) {
			l := listen(t, c.Terminal)
			l.change(t, c)
			const text = "See #42 \"now\",\nand é."
			if err := c.Copy(text); err != nil {
				t.Fatal(err)
			}
			for late := time.After(10 * time.Second); ; {
				select {
				case e := <-l.events:
					if e.Kind == core.StatusChanged {
						continue
					}
					panes, err := c.Terminal.Panes(t.Context())
					if err != nil {
						t.Fatal(err)
					}
					in := slices.IndexFunc(panes, func(p core.Pane) bool { return p.ID == e.Pane && p.Group == e.Group })
					if e.Text.Text() != text || in < 0 {
						t.Errorf("it told %q of pane %q in %q, which is number %d", e.Text.Text(), e.Pane, e.Group, in)
					}
				case <-late:
					t.Error("a text was copied, and it told nothing")
				}
				return
			}
		})
	}
	t.Run("stops listening when told to, and leaves no process", func(t *testing.T) {
		l := listen(t, c.Terminal)
		l.change(t, c)
		if n := c.Listening(); n != 1 {
			t.Errorf("%d processes listen, want 1 for all sessions", n)
		}
		l.stop()
		if err := l.end(t); !errors.Is(err, context.Canceled) {
			t.Errorf("got the error %v", err)
		}
		if n := c.Listening(); n != 0 {
			t.Errorf("%d processes still listen", n)
		}
		l = listen(t, c.Hangs)
		l.stop()
		if err := l.end(t); err == nil {
			t.Error("one that never answers gave no error")
		}
	})
	t.Run("says when it cannot listen", func(t *testing.T) {
		if err := listen(t, c.Broken).end(t); err == nil {
			t.Error("it could not be reached, and gave no error")
		}
	})
}
