package app

import (
	"cmp"
	"context"
	"path/filepath"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
)

// serve takes the requests of agents for as long as Lens runs.
func (l *loop) serve(requests chan<- core.Request) {
	if l.Requests == nil {
		return
	}
	l.start(func(ctx context.Context) func() {
		err := l.Requests(ctx, func(r core.Request) error {
			select {
			case requests <- r:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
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
		l.restart()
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
			if l.trying, l.reload = false, err == nil; err != nil {
				l.view.Note = "the new version cannot start: " + why(err)
			}
		}
	})
}

// answering says whether something is open that nothing may replace.
func (l *loop) answering() bool {
	if l.chosen != nil || l.sending || l.which != nil || l.writing != nil {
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
