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
		return now
	}
	now.Sessions, now.NoSessions = agent.Sessions(ctx)
	if last.NoPanes != nil || !reflect.DeepEqual(now.Sessions, last.Sessions) {
		now.Panes, now.NoPanes = term.Panes(ctx)
	}
	return now
}

// Update puts what was found into the picture. What failed is in it with its reason.
func Update(p *core.Picture, f Found, can core.Abilities, pid int, now time.Time) {
	p.Now, p.Panes, p.Own = now, f.NoPanes, core.PaneOf(pid, f.Panes)
	placed := core.Place(f.Sessions, f.Panes, can)
	p.Sessions.Set(placed, f.NoSessions, now)
	if f.NoSessions != nil && len(placed) > 0 { // some could be read: show those, and that others could not
		p.Sessions.Value, p.Sessions.At = placed, now
	}
}
