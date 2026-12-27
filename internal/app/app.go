// Package app is where the parts meet: it asks the terminal and the agent, keeps the picture the screens show,
// and decides what a tap or a key does.
package app

import (
	"context"
	"reflect"
	"slices"
	"sync"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// Found is what the terminal and the agent said the last time they were asked.
type Found struct {
	Sessions   []core.Session
	Panes      []core.Pane
	NoSessions error // why the agent did not answer, or not in full
	NoPanes    error
	Before     []core.Pane            // the last list that the terminal gave: where to look for things, never where to type
	Prompts    map[string]core.Prompt // by the id of the session
	Open       string                 // the session with a dialog of several questions whose page is open: that is read each time
	asked      bool
}

// Look asks again. The agent's files cost nothing to read, but the terminal takes a command. So the terminal is asked
// only if a session changed since the last time, or if all is set.
func Look(ctx context.Context, term core.Terminal, agent core.Agent, last Found, all bool) (now Found) {
	now = Found{Panes: last.Panes, NoPanes: last.NoPanes, Before: last.Before, Open: last.Open, asked: true}
	defer func() {
		if now.NoPanes == nil {
			now.Before = now.Panes
		}
	}()
	if all || !last.asked {
		var both sync.WaitGroup
		both.Go(func() { now.Panes, now.NoPanes = term.Panes(ctx) })
		now.Sessions, now.NoSessions = agent.Sessions(ctx)
		both.Wait()
		now.Prompts = prompts(ctx, term, agent, now, nil)
		return now
	}
	now.Sessions, now.NoSessions = agent.Sessions(ctx)
	if last.NoPanes != nil || !alike(now.Sessions, last.Sessions) {
		now.Panes, now.NoPanes = term.Panes(ctx)
		last.Prompts = nil
	}
	now.Prompts = prompts(ctx, term, agent, now, last.Prompts)
	return now
}

// alike says whether the sessions are as they were, for what the terminal is asked about. How full a context is changes
// with every step.
func alike(a, b []core.Session) bool {
	return slices.EqualFunc(a, b, func(x, y core.Session) bool {
		x.Full, y.Full = 0, 0
		return reflect.DeepEqual(x, y)
	})
}

// prompts reads what is asked. What could be read stays as it was until something changes, because it is checked again
// before anything is typed. What could not be read is tried again: it may have been only half drawn.
func prompts(ctx context.Context, term core.Terminal, agent core.Agent, now Found, last map[string]core.Prompt) map[string]core.Prompt {
	out := map[string]core.Prompt{}
	for _, s := range core.Place(now.Sessions, now.Panes, term.Abilities()) {
		if s.State != core.Asking || s.Pane == "" {
			continue
		}
		p, known := last[s.ID]
		if !known || p.Refusal != "" || p.At > 0 && s.ID == now.Open {
			p = steady(ctx, term, agent, s, prompt(ctx, term, agent, s), p)
		}
		out[s.ID] = p
	}
	return out
}

// prompt looks at a pane, and once more with the lines above it if the question begins there. If those do not fit, the
// first look is what is shown, with the reason of the second.
func prompt(ctx context.Context, term core.Terminal, agent core.Agent, s core.Session) core.Prompt {
	seen, err := term.Look(ctx, s.Pane, 0)
	if err != nil {
		return core.Prompt{Refusal: "its pane could not be read: " + err.Error()}
	}
	p := agent.Prompt(s, seen)
	if p.Above == 0 {
		return p
	}
	if seen, err = term.Look(ctx, s.Pane, p.Above); err != nil {
		p.Refusal = "what is above in its pane could not be read: " + err.Error()
		return p
	}
	whole := agent.Prompt(s, seen)
	if whole.Refusal == "" {
		return whole
	}
	p.Refusal = whole.Refusal
	return p
}

// places is the panes to look for things in, and which of them is Lens. If the terminal does not answer, they are those
// from before.
func (l *loop) places() ([]core.Pane, core.PaneID) {
	return l.found.Before, core.PaneOf(l.PID, l.found.Before)
}

// nowhere says that the terminal did not answer and that no pane is known to go by.
func (l *loop) nowhere() bool {
	panes, own := l.places()
	return l.found.NoPanes != nil && !slices.ContainsFunc(panes, func(p core.Pane) bool { return p.ID != own })
}

// Update puts what was found into the picture. What failed is in it with its reason.
func Update(p *core.Picture, f Found, can core.Abilities, pid int, now time.Time) {
	p.Now, p.Panes, p.Own = now, f.NoPanes, core.PaneOf(pid, f.Panes)
	if f.NoPanes == nil { // otherwise it stays what it was
		p.Zoomed = slices.ContainsFunc(f.Panes, func(q core.Pane) bool { return q.ID == p.Own && q.Zoomed })
	}
	// Without an answer it is not known, because a pane can have come beside it. Then the bar keeps the button.
	p.Alone = f.NoPanes == nil && slices.ContainsFunc(f.Panes, func(q core.Pane) bool { return q.ID == p.Own && q.Alone })
	p.Prompts = f.Prompts
	placed := core.Place(f.Sessions, f.Panes, can)
	p.Sessions.Set(placed, f.NoSessions, now)
	if f.NoSessions != nil && len(placed) > 0 { // some could be read: show those, and that others could not
		p.Sessions.Value, p.Sessions.At = placed, now
	}
}
