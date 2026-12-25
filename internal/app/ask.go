package app

import (
	"cmp"
	"context"
	"errors"
	"path/filepath"
	"slices"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
)

// serve takes the requests of agents for as long as Lens runs.
func (l *loop) serve() {
	if l.Requests == nil {
		return
	}
	l.start(func(ctx context.Context) func() {
		err := l.Requests(ctx, func(r core.Request) error {
			if r.Start {
				return l.another(ctx)
			}
			l.tell(r)
			return ctx.Err()
		})
		return func() {
			if err != nil {
				l.view.Note = "agents cannot reach Lens any more: " + err.Error()
			}
		}
	})
}

// take opens what an agent sent. While the user answers something, it only waits on Home.
func (l *loop) take(r core.Request) {
	if r.Reload {
		if !l.updates() { // it restarts Lens by itself
			l.restart()
		}
		return
	}
	who := "an agent"
	if s, ok := l.from(r.Pane); ok {
		who = s.Name
	}
	p, says := l.newPage(), " shows something: it waits on Home"
	if r.Ask != "" {
		says = " asks something: it waits on Home"
		p.title = core.Readable(r.Ask)
		p.ask = &screen.Ask{Request: r, Pictures: make([]screen.Shown, len(r.Options))}
		l.pictures(p.ask)
	} else {
		p.name = core.Readable(r.Title)
		p.title = cmp.Or(p.name, core.Readable(filepath.Base(r.Show)))
		p.ref = core.Ref{Kind: core.RefFile, Name: r.Show}
	}
	if l.answering() {
		l.offer(p)
		l.view.Note = who + says
		return
	}
	l.open(p)
	l.refresh()
}

// restart ends this Lens for the installed version, once that has shown that it can start. An answer on its way is
// finished first, so it can neither get lost nor be sent again.
func (l *loop) restart() {
	switch {
	case l.Try == nil:
		l.view.Note = "this Lens cannot restart by itself"
		return
	case l.trying || l.reload:
		return
	}
	l.trying, l.view.Note = true, "trying the new version…"
	l.start(func(ctx context.Context) func() {
		err := l.Try(ctx)
		return func() {
			l.trying, l.reload = false, err == nil
			switch u := l.update; {
			case err == nil:
			case u.back != "":
				l.update = updating{}
				l.failed(u.version + " is installed, but it cannot start: " + why(err) + ". This is still the old one. " + u.back)
			default:
				l.view.Note = "the new version cannot start: " + why(err)
			}
		}
	})
}

// answering says whether something is open that nothing may replace.
func (l *loop) answering() bool {
	if l.chosen != nil || l.sending || l.which != nil || l.writing != nil || l.picked != nil || l.editing != nil || l.update.chosen != "" {
		return true
	}
	if l.home {
		return false
	}
	p := l.pages[l.at]
	s, _ := l.view.Picture.Session(p.session)
	return s.State == core.Asking || p.ask != nil && p.ask.Answered == ""
}

// from finds the session in a pane. Nothing else that a request says about where it came from is believed.
func (l *loop) from(inside string) (core.Session, bool) {
	for _, p := range l.found.Panes {
		if inside == "" || p.Inside != inside {
			continue
		}
		for _, s := range l.view.Picture.Sessions.Value {
			if s.Pane == p.ID {
				return s, true
			}
		}
	}
	return core.Session{}, false
}

// pictures reads those to choose from, beside the loop.
func (l *loop) pictures(a *screen.Ask) {
	opener := l.Openers[core.RefFile]
	for i, o := range a.Request.Options {
		if o.Picture == "" || opener == nil {
			continue
		}
		l.start(func(ctx context.Context) func() {
			ctx, end := context.WithTimeout(ctx, patience)
			defer end()
			d, err := opener.Open(ctx, core.Ref{Kind: core.RefFile, Name: o.Picture}, nil)
			shown := screen.Shown{Image: d.Image}
			switch {
			case err != nil:
				shown.Why = "could not be read: " + why(err)
			case d.Image == nil:
				shown.Why = "cannot be drawn"
			}
			return func() { l.calmly(func() { a.Pictures[i] = shown }) }
		})
	}
}

// question is the question of an agent whose page is open, or nil.
func (l *loop) question() *screen.Ask {
	if l.home {
		return nil
	}
	return l.pages[l.at].ask
}

// unready is why an answer cannot be sent to the agent yet, or "".
func (l *loop) unready(a *screen.Ask, session string) string {
	switch s, there := l.from(a.Request.Pane); {
	case !there:
		return "the session that asked is not there"
	case s.ID != session:
		return "another session is in that pane now: choose again"
	case s.State == core.Working: // it waits for the command to end, and then for the user
		return "still working: it can be sent after that"
	default:
		return s.NoMessage()
	}
}

const (
	pause  = time.Second     // between two lists of the panes
	decide = 6 * time.Second // for all of another: less than the second Lens waits for the answer
)

// another is asked when a second Lens starts. This one ends if its pane was closed: a terminal can hold that for a while,
// so that closing it can be undone. A list can lack a pane that is there, so two of them and the terminal's own word about
// this pane have to agree. When in doubt Lens stays.
func (l *loop) another(ctx context.Context) error {
	ctx, end := context.WithTimeout(ctx, decide)
	defer end()
	known := make(chan core.PaneID, 1)
	l.tell(done(func() {
		l.room = false // what was found the last time does not count any more
		known <- l.placed
	}))
	var own core.PaneID
	select {
	case <-ctx.Done():
		return core.Elsewhere{}
	case own = <-known:
	}
	for i := range 2 {
		if i > 0 {
			select {
			case <-ctx.Done():
				return core.Elsewhere{}
			case <-time.After(pause):
			}
		}
		panes, err := l.Terminal.Panes(ctx)
		if err != nil {
			return core.Elsewhere{}
		}
		for _, p := range panes {
			if slices.Contains(p.PIDs, l.PID) {
				return core.Elsewhere{Pane: p.ID, Label: p.Label}
			}
		}
		if own == "" || len(panes) == 0 {
			return core.Elsewhere{}
		}
	}
	got, err := l.Terminal.Read(ctx, []core.PaneID{own})
	if err != nil || ctx.Err() != nil || len(got) != 1 || !errors.Is(got[0].Err, core.ErrGone) {
		return core.Elsewhere{}
	}
	l.tell(done(func() { l.room = true }))
	return nil
}
