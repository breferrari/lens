// Package terminaltest holds the tests every terminal has to pass, and an invented terminal with fewer abilities.
// It is for tests only.
package terminaltest

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// Case is one terminal with one program running in it.
type Case struct {
	Terminal core.Terminal
	PID      int           // the program's process
	State    core.State    // what it reported, if the terminal has Status
	Asks     string        // the terminal's own word for core.Asking
	Works    string        // and for core.Working
	Broken   core.Terminal // the same terminal, when it cannot be reached
	Hangs    core.Terminal // the same terminal, when it never answers; it must give up within 5 seconds
	Program  Program       // the program, if the terminal has Status and Send

	// Late has the program draw a screen right after SendIf has read the records, one for each time that it does. "" draws
	// nothing. nil if the terminal cannot be stopped there.
	Late func(screens ...string)
}

// Program is what runs in the pane, steered by the test.
type Program interface {
	Draw(screen string) // clears the screen and draws this. What was there goes to the scrollback
	Ask(screen string)  // the same, and reports that it asks something new
	Works()             // reports anew that it works, and draws nothing
	Typed() string      // everything that has arrived so far

	// Beside reports a second thing under a name, in the terminal's own word for the state, or takes it back with "".
	Beside(name, state string)
}

// Run checks a terminal against the contract. Every one has to pass Events too, and one with
// Status and Send also Invariant1.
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
	t.Run("fills the window with a pane and restores the layout", func(t *testing.T) {
		panes, err := c.Terminal.Panes(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		at := core.PaneOf(c.PID, panes)
		for _, on := range []bool{true, true, false, false} { // it says where to go, and never only the other way
			if err := c.Terminal.Zoom(t.Context(), at, on); (err == nil) != (can.Why(core.Zoom) == "") {
				t.Errorf("zoom gave %v, and the ability says %q", err, can.Why(core.Zoom))
			}
			if can.Why(core.Zoom) != "" {
				continue
			}
			panes, err := c.Terminal.Panes(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range panes {
				if p.ID == at && p.Zoomed != on {
					t.Errorf("after zoom %v the terminal says %v", on, p.Zoomed)
				}
			}
		}
		if err := c.Terminal.Zoom(t.Context(), "", true); err == nil {
			t.Error("it took no pane for a pane")
		}
		if err := c.Broken.Zoom(t.Context(), at, true); err == nil {
			t.Error("it could not be reached, and says it worked")
		}
	})
	t.Run("goes to a pane", func(t *testing.T) {
		panes, err := c.Terminal.Panes(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		at := core.PaneOf(c.PID, panes)
		if err := c.Terminal.Focus(t.Context(), at, at); (err == nil) != (can.Why(core.Focus) == "") {
			t.Errorf("it gave %v, and the ability says %q", err, can.Why(core.Focus))
		}
		if err := c.Terminal.Focus(t.Context(), at, ""); err == nil {
			t.Error("it took no pane for a pane")
		}
		if err := c.Broken.Focus(t.Context(), at, at); err == nil {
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
	looks(t, c)
	reads(t, c)
	if can.Why(core.Status) != "" || can.Why(core.Send) != "" {
		neverTypes(t, c)
		return
	}
	types(t, c)
}

// NoStatus is the reason the invented terminal gives.
const NoStatus = "cannot tell which question is open"

// Plain is an invented terminal that lists panes and little else.
type Plain struct {
	List   []core.Pane
	Screen []string                  // what every pane shows
	Texts  map[core.PaneID]core.Text // what Read gives of a pane, if it is not Screen
	Err    error
	Hang   bool
}

// Abilities leaves out Status, Focus and Follow.
func (Plain) Abilities() core.Abilities {
	return core.Abilities{core.Status: NoStatus, core.Send: "", core.Focus: "this terminal cannot go to a pane", core.Zoom: "", core.Follow: "this terminal does not tell what is copied"}
}

func (p Plain) wait(ctx context.Context) error {
	if p.Hang {
		ctx, stop := context.WithTimeout(ctx, 10*time.Millisecond)
		defer stop()
		<-ctx.Done()
		return ctx.Err()
	}
	return cmp.Or(ctx.Err(), p.Err)
}

// Panes is the list it was made with.
func (p Plain) Panes(ctx context.Context) ([]core.Pane, error) {
	if err := p.wait(ctx); err != nil {
		return nil, err
	}
	return slices.Clone(p.List), nil
}

// Look has the screen and no records.
func (p Plain) Look(ctx context.Context, id core.PaneID, _ int) (core.Seen, error) {
	if err := p.wait(ctx); err != nil {
		return core.Seen{}, err
	}
	if !slices.ContainsFunc(p.List, func(q core.Pane) bool { return q.ID == id }) {
		return core.Seen{}, fmt.Errorf("no pane %q", id)
	}
	s := core.Seen{Pane: id}
	for _, l := range p.Screen {
		s.Lines = append(s.Lines, core.Line{Text: core.Clean(l), Raw: l})
	}
	return s, nil
}

// Read has the screen, or what Texts says.
func (p Plain) Read(ctx context.Context, ids []core.PaneID) (out []core.Text, err error) {
	if err := p.wait(ctx); err != nil {
		return nil, err
	}
	for _, id := range ids {
		x, ok := p.Texts[id]
		if !ok {
			x.Text = core.Readable(strings.Join(p.Screen, "\n"))
		}
		if !slices.ContainsFunc(p.List, func(q core.Pane) bool { return q.ID == id }) {
			x = core.Text{Err: core.ErrGone}
		}
		out = append(out, x)
	}
	return out, nil
}

// SendIf never types, because without Status it cannot know what is open.
func (Plain) SendIf(context.Context, core.PaneID, core.Seen, core.Part, core.Input) (core.Outcome, error) {
	return core.Failed, errors.New(NoStatus)
}

// Zoom only remembers it.
func (p Plain) Zoom(_ context.Context, id core.PaneID, on bool) error {
	if p.Err != nil {
		return p.Err
	}
	i := slices.IndexFunc(p.List, func(q core.Pane) bool { return q.ID == id })
	if i < 0 {
		return errors.New("there is no such pane")
	}
	p.List[i].Zoomed = on
	return nil
}

// Focus is not there.
func (p Plain) Focus(context.Context, core.PaneID, core.PaneID) error {
	return errors.New(p.Abilities().Why(core.Focus))
}

// Events is not there without Status and Follow.
func (Plain) Events(context.Context, func(core.Event)) error { return errors.New(NoStatus) }

var _ core.Terminal = Plain{}
