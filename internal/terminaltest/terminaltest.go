// Package terminaltest holds the tests every terminal has to pass, and an invented terminal with fewer abilities.
// It is for tests only.
package terminaltest

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// Case is one terminal with one program running in it.
type Case struct {
	Terminal core.Terminal
	PID      int           // the program's process
	State    core.State    // what it reported, if the terminal has Status
	Broken   core.Terminal // the same terminal, when it cannot be reached
	Hangs    core.Terminal // the same terminal, when it never answers; it must give up within 5 seconds
}

// Run checks a terminal against the contract.
func Run(t *testing.T, c Case) {
	t.Helper()
	can := c.Terminal.Abilities()
	t.Run("says what it can do", func(t *testing.T) {
		for _, a := range []core.Ability{core.Status, core.Send, core.Focus, core.Zoom, core.Follow} {
			if _, said := can[a]; !said {
				t.Errorf("it does not say whether it has %q", a)
			}
		}
	})
	t.Run("lists the pane of a program", func(t *testing.T) {
		panes, err := c.Terminal.Panes(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		var at []core.Pane
		for _, p := range panes {
			if p.ID == "" {
				t.Error("a pane has no name")
			}
			if slices.Contains(p.PIDs, c.PID) {
				at = append(at, p)
			}
		}
		if len(at) != 1 {
			t.Fatalf("process %d is in %d panes, want 1", c.PID, len(at))
		}
		if can.Why(core.Status) != "" {
			if len(at[0].Records) > 0 {
				t.Error("it gives records, and says that it cannot")
			}
			return
		}
		r := at[0].Records
		if len(r) != 1 || r[0].ID == "" || r[0].PID != c.PID || r[0].State != c.State {
			t.Errorf("got records %+v, want one from process %d that says %q", r, c.PID, c.State)
		}
	})
	t.Run("fills the window with a pane and puts it back", func(t *testing.T) {
		panes, err := c.Terminal.Panes(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		at := core.PaneOf(c.PID, panes)
		for range 2 {
			if err := c.Terminal.Zoom(t.Context(), at); (err == nil) != (can.Why(core.Zoom) == "") {
				t.Errorf("zoom gave %v, and the ability says %q", err, can.Why(core.Zoom))
			}
		}
		if err := c.Terminal.Zoom(t.Context(), ""); err == nil {
			t.Error("it took no pane for a pane")
		}
		if err := c.Broken.Zoom(t.Context(), at); err == nil {
			t.Error("it could not be reached, and says it worked")
		}
	})
	t.Run("a failure is not an empty list", func(t *testing.T) {
		if panes, err := c.Broken.Panes(t.Context()); err == nil {
			t.Errorf("it could not be reached, and answered %v", panes)
		}
	})
	t.Run("does not hang", func(t *testing.T) {
		start := time.Now()
		if _, err := c.Hangs.Panes(t.Context()); err == nil || time.Since(start) > 5*time.Second {
			t.Errorf("gave up after %v with error %v", time.Since(start), err)
		}
	})
	t.Run("stops when told to", func(t *testing.T) {
		ctx, stop := context.WithCancel(t.Context())
		stop()
		if _, err := c.Terminal.Panes(ctx); err == nil {
			t.Error("it went on after it was told to stop")
		}
	})
}

// NoStatus is the reason the invented terminal gives.
const NoStatus = "cannot tell which question is open"

// Plain is an invented terminal that lists panes and little else.
type Plain struct {
	List []core.Pane
	Err  error
	Hang bool
}

// Abilities leaves out Status and Focus.
func (Plain) Abilities() core.Abilities {
	return core.Abilities{core.Status: NoStatus, core.Send: "", core.Focus: "this terminal cannot go to a pane", core.Zoom: "", core.Follow: ""}
}

// Panes is the list it was made with.
func (p Plain) Panes(ctx context.Context) ([]core.Pane, error) {
	if p.Hang {
		ctx, stop := context.WithTimeout(ctx, 10*time.Millisecond)
		defer stop()
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return slices.Clone(p.List), p.Err
}

// Zoom only checks that the pane is there.
func (p Plain) Zoom(_ context.Context, id core.PaneID) error {
	if p.Err != nil {
		return p.Err
	}
	if !slices.ContainsFunc(p.List, func(q core.Pane) bool { return q.ID == id }) {
		return errors.New("there is no such pane")
	}
	return nil
}

var _ core.Terminal = Plain{}
