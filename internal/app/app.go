// Package app is where the parts meet: it asks the terminal and the agent, keeps the picture the screens show,
// and decides what a tap or a key does.
package app

import (
	"context"
	"reflect"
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
	Prompts    map[string]core.Prompt // by the id of the session
	asked      bool
}

// Look asks again. The agent's files cost nothing to read, but the terminal takes a command. So the terminal is asked
// only if a session changed since the last time, or if all is set.
func Look(ctx context.Context, term core.Terminal, agent core.Agent, last Found, all bool) Found {
	now := Found{Panes: last.Panes, NoPanes: last.NoPanes, asked: true}
	if all || !last.asked {
		var both sync.WaitGroup
		both.Go(func() { now.Panes, now.NoPanes = term.Panes(ctx) })
		now.Sessions, now.NoSessions = agent.Sessions(ctx)
		both.Wait()
		now.Prompts = prompts(ctx, term, agent, now, nil)
		return now
	}
	now.Sessions, now.NoSessions = agent.Sessions(ctx)
	if last.NoPanes != nil || !reflect.DeepEqual(now.Sessions, last.Sessions) {
		now.Panes, now.NoPanes = term.Panes(ctx)
		last.Prompts = nil
	}
	now.Prompts = prompts(ctx, term, agent, now, last.Prompts)
	return now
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
		if !known || p.Refusal != "" {
			if seen, err := term.Look(ctx, s.Pane); err != nil {
				p = core.Prompt{Refusal: "its pane could not be read: " + err.Error()}
			} else {
				p = agent.Prompt(s, seen)
			}
		}
		out[s.ID] = p
	}
	return out
}

// Update puts what was found into the picture. What failed is in it with its reason.
func Update(p *core.Picture, f Found, can core.Abilities, pid int, now time.Time) {
	p.Now, p.Panes, p.Own = now, f.NoPanes, core.PaneOf(pid, f.Panes)
	p.Prompts = f.Prompts
	placed := core.Place(f.Sessions, f.Panes, can)
	p.Sessions.Set(placed, f.NoSessions, now)
	if f.NoSessions != nil && len(placed) > 0 { // some could be read: show those, and that others could not
		p.Sessions.Value, p.Sessions.At = placed, now
	}
}
