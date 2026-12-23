package app

import (
	"context"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
)

const (
	glance  = 200 * time.Millisecond // between looks at what became of an answer
	glances = 10
)

const questionChanged = "that question has changed, nothing was sent"

// choice is the answer that the first tap marked.
type choice struct {
	session string
	prompt  core.Prompt
	key     string
}

// choose marks an answer. The tap names the question it was meant for.
func (l *loop) choose(a screen.Action) {
	if l.sending {
		return
	}
	s, _ := l.view.Picture.Session(a.Session)
	p, why := l.view.Picture.Asked(s)
	switch {
	case why != "":
		l.view.Note = "No answers: " + why
	case p.ID() != a.Prompt:
		l.view.Note = questionChanged
	default:
		l.chosen = &choice{a.Session, p, a.Answer}
	}
}

// recheck forgets the choice when something else is asked. While an answer is on its way, that is found out there.
func (l *loop) recheck() {
	c := l.chosen
	if c == nil || l.sending {
		return
	}
	s, _ := l.view.Picture.Session(c.session)
	if p, why := l.view.Picture.Asked(s); why != "" || !p.Same(c.prompt) {
		l.chosen = nil
		l.view.Note = questionChanged
	}
}

// confirm sends the answer that is marked, once. Whatever comes of it, the choice is gone after that, so nothing is
// ever sent again without two new taps.
func (l *loop) confirm(a screen.Action) {
	c := l.chosen
	if c == nil || l.sending || c.session != a.Session || c.prompt.ID() != a.Prompt || c.key != a.Answer {
		return
	}
	s, _ := l.view.Picture.Session(c.session)
	p, why := l.view.Picture.Asked(s)
	if why != "" || !p.Same(c.prompt) {
		l.recheck()
		return
	}
	text := ""
	for _, x := range p.Answers {
		if x.Key == c.key {
			text = x.Text
		}
	}
	l.sending, l.view.Note = true, "sending…"
	l.start(func(ctx context.Context) func() {
		note, answered := l.send(ctx, s.Pane, p, c.key, text)
		return func() {
			l.calmly(func() {
				l.sending, l.chosen, l.view.Note, l.news = false, nil, note, true
				if answered && !l.home && l.pages[l.at].session == c.session {
					l.leave()
					l.home, l.homeTop = true, 0
				}
				l.catchUp()
			})
		}
	})
}

// send types the answer and says what became of it. It runs beside the loop.
func (l *loop) send(ctx context.Context, at core.PaneID, p core.Prompt, key, text string) (note string, answered bool) {
	switch o, err := l.Terminal.SendIf(ctx, at, p.Seen, p.Part, core.Input{Text: key}); {
	case o == core.Changed:
		return questionChanged, false
	case o == core.Sent:
	case err != nil:
		return err.Error(), false
	default:
		return "not sure whether it arrived, look in its pane", false
	}
	note = "sent, but Lens could not see what became of it"
	for range glances {
		select {
		case <-time.After(glance):
		case <-ctx.Done():
			return note, false
		}
		seen, err := l.Terminal.Look(ctx, at)
		r, sure := seen.Record()
		switch {
		case err != nil || !sure:
		case r.ID == p.ID():
			note = "sent, but the question is still open there"
		case r.State == core.Asking:
			return "chosen, and it has another question", false
		default:
			return "chosen: " + text, true
		}
	}
	return note, false
}

func (l *loop) goToPane(id string) {
	s, _ := l.view.Picture.Session(id)
	if why := l.can.Why(core.Focus); why != "" || s.Pane == "" {
		return // then there is no button for it
	}
	l.start(func(ctx context.Context) func() {
		err := l.Terminal.Focus(ctx, s.Pane)
		return func() {
			if err != nil {
				l.view.Note = "Could not go there: " + err.Error()
			}
		}
	})
}

// press does what a button on the screen does, for a key. What cannot be seen cannot be chosen.
func (l *loop) press(is func(screen.Action) bool) bool {
	for _, t := range l.frame.Taps {
		if is(t.Do) {
			l.do(t.Do)
			return true
		}
	}
	return false
}
