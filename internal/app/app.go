// Package app is where the parts meet: it asks the terminal and the agent, and keeps the picture the screens show.
package app

import (
	"context"
	"sync"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// Look asks both at the same time and joins what they say. What fails is in the picture, with its reason.
func Look(ctx context.Context, term core.Terminal, agent core.Agent, now time.Time) core.Picture {
	var (
		p        = core.Picture{Now: now}
		panes    []core.Pane
		sessions []core.Session
		failed   error
		both     sync.WaitGroup
	)
	both.Go(func() { panes, p.Panes = term.Panes(ctx) })
	both.Go(func() { sessions, failed = agent.Sessions(ctx) })
	both.Wait()
	placed := core.Place(sessions, panes, term.Abilities())
	p.Sessions.Set(placed, failed, now)
	if failed != nil && len(placed) > 0 { // some could be read: show those, and that others could not
		p.Sessions.Value, p.Sessions.At = placed, now
	}
	return p
}
