package app

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
)

const (
	glance  = 200 * time.Millisecond // between looks at what became of an answer
	glances = 10
)

const (
	questionChanged = "that question has changed, nothing was sent"
	saidMore        = "it has said something new: nothing was sent"
	asksNow         = "it is asking now: answer that first"
)

// choice is what the first tap marked.
type choice struct {
	session string
	prompt  core.Prompt  // none for a message
	key     string       // of the answer, or the words of the message
	ask     *screen.Ask  // the question of an agent that it answers. It may be marked before it can be sent
	pull    int          // the number of the pull request that the message is about
	asks    bool         // the message is a question that may go to a session that works
	read    core.Session // as it was when a message was chosen on its page: what the user answers to
}

// choose marks an answer. The tap names the question it was meant for.
func (l *loop) choose(a screen.Action) {
	if l.sending {
		return
	}
	l.putAway() // another answer was tapped while the user wrote one
	s, _ := l.view.Picture.Session(a.Session)
	if a.Prompt == "" {
		if q := l.question(); q != nil {
			if q.Answered != "" {
				l.view.Note = "it has your answer"
				return
			}
			s, _ := l.from(q.Request.Pane)
			l.chosen = &choice{session: s.ID, key: a.Answer, ask: q}
			return
		}
		c, list := choice{session: a.Session, key: a.Answer, read: s}, s.Messages()
		if !l.home {
			if d := l.pages[l.at].doc; d != nil && d.Pull != nil {
				c.pull, list = d.Pull.Number, d.Pull.Messages()
			}
		}
		c.asks = slices.ContainsFunc(list, func(m core.Message) bool { return m.Asks && m.Words == c.key })
		if why := l.unsaid(c); why != "" {
			l.view.Note = why
			return
		}
		l.chosen = &c
		return
	}
	p, why := l.asksFor(s, a.Answer)
	key, c := a.Answer, l.chosen
	switch id, at := core.PageOf(a.Prompt); {
	case p.Page() != a.Prompt && at > 0 && p.ID() == id:
		l.view.Note = pageTurned
	case why != "":
		l.view.Note = "No answers: " + why
	case p.Page() != a.Prompt:
		l.view.Note = questionChanged
	default:
		if l.chosen = nil; p.Many && !turns(key) && c != nil && c.session == a.Session && c.prompt.Same(p) && !turns(c.key) {
			key = toggled(c.key, key)
		}
		if key != "" {
			l.chosen = &choice{session: a.Session, prompt: p, key: key}
		}
	}
}

// unsaid is why a message cannot be sent now, or "". One about a pull request needs that to be as it was, on the page
// that is open.
func (l *loop) unsaid(c choice) string {
	s, _ := l.view.Picture.Session(c.session)
	if c.pull == 0 || l.home {
		if why := s.Not(core.Message{Words: c.key, Asks: c.asks}); why != "" {
			return why
		}
		if c.read.State == core.AtRest && s.State == core.AtRest && !same(s, c.read) { // one that works talks all the time
			return saidMore
		}
		return ""
	}
	d := l.pages[l.at].doc
	if d == nil || d.Pull == nil || d.Pull.Number != c.pull {
		return fmt.Sprintf("#%d is not open any more", c.pull)
	}
	list := d.Pull.Messages()
	i := slices.IndexFunc(list, func(m core.Message) bool { return m.Words == c.key })
	if i < 0 {
		return fmt.Sprintf("#%d: %s", c.pull, d.Pull.State)
	}
	repo, _ := l.view.Picture.Repo(d.Ref.In)
	if !slices.ContainsFunc(l.view.Picture.In(repo), func(x core.Session) bool { return x.ID == c.session }) {
		return "that session is not in its repository now"
	}
	return s.Not(list[i])
}

// same says whether a session at rest has not said anything since. The same words said again are something new.
func same(a, b core.Session) bool { return a.Last == b.Last && a.Since.Equal(b.Since) }

// recheck forgets the choice when something else is asked. While an answer is on its way, that is found out there.
func (l *loop) recheck() {
	c := l.chosen
	if c == nil || l.sending || c.ask != nil {
		return
	}
	s, _ := l.view.Picture.Session(c.session)
	if c.prompt.ID() == "" {
		if why := l.unsaid(*c); why != "" {
			l.chosen, l.view.Note = nil, why
		}
		return
	}
	if p, why := l.asksFor(s, c.key); why != "" || !p.Same(c.prompt) {
		l.chosen = nil
		l.view.Note = other(c.prompt, p)
	}
}

// confirm sends the answer that is marked, once. Whatever comes of it, the choice is gone after that, so nothing is
// ever sent again without two new taps.
func (l *loop) confirm(a screen.Action) {
	c := l.chosen
	if c == nil || l.sending || c.session != a.Session || c.prompt.Page() != a.Prompt || c.key != a.Answer {
		return
	}
	s, _ := l.view.Picture.Session(c.session)
	if c.ask != nil {
		if why := l.unready(c.ask, c.session); why != "" {
			l.view.Note = why
			return
		}
		l.say(s, message{words: c.key, enter: a.Kind == screen.Confirm, about: true}, func() { c.ask.Answered = c.key })
		return
	}
	if a.Prompt == "" {
		if l.recheck(); l.chosen != nil {
			about := !c.asks || s.State != core.Working // one that works talks all the time
			l.say(s, message{words: c.key, enter: a.Kind == screen.Confirm, works: c.asks, about: about}, func() {})
		}
		return
	}
	p, why := l.asksFor(s, c.key)
	if why != "" || !p.Same(c.prompt) {
		l.recheck()
		return
	}
	if p.At > 0 {
		l.sending, l.stepping, l.view.Note = true, s.ID, "sending…"
		l.start(func(ctx context.Context) func() {
			r := l.step(ctx, s, p, c.key)
			return func() { l.calmly(func() { l.arrived(s, p, r) }) }
		})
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
		note, answered := l.send(ctx, s.Pane, p, c.key)
		return func() {
			l.calmly(func() {
				l.sending, l.chosen, l.view.Note, l.news = false, nil, note, true
				if answered {
					l.sent(s, text)
				}
				if answered && !l.home && l.pages[l.at].session == c.session {
					l.leave()
					l.home, l.homeTop = true, 0
				}
				l.catchUp()
			})
		}
	})
}

// message is what goes into a message box.
type message struct {
	words string
	enter bool // send it too
	works bool // it may go to a session that works: the user wrote it, or it is a question that changes nothing
	about bool // it is for what the session said last: not once that has changed
}

// say types a message into the message box of a session, and sends it if asked to. Once it is there, it calls done.
func (l *loop) say(s core.Session, m message, done func()) {
	l.sending, l.view.Note = true, "sending…"
	l.start(func(ctx context.Context) func() {
		note, there := l.typed(ctx, s, m)
		return func() {
			l.calmly(func() {
				l.sending, l.chosen, l.which, l.view.Note, l.news = false, nil, nil, note, true
				if there {
					done()
				}
				if there && m.enter {
					l.sent(s, m.words)
				}
				l.catchUp()
			})
		}
	})
}

// typed looks at everything again before it types: what the session's own file says, the record, and the message box.
func (l *loop) typed(ctx context.Context, s core.Session, m message) (note string, there bool) {
	list, err := l.Agent.Sessions(ctx)
	i := slices.IndexFunc(list, func(x core.Session) bool { return x.ID == s.ID && x.PID == s.PID })
	if i < 0 {
		if err != nil {
			return "nothing was typed: " + err.Error(), false
		}
		return "nothing was typed: this session has ended", false
	}
	works := m.works && list[i].State == core.Working
	if m.about && !works && !same(list[i], s) {
		return saidMore, false
	}
	seen, err := l.Terminal.Look(ctx, s.Pane, 0)
	if err != nil {
		return "nothing was typed: " + err.Error(), false
	}
	if r, sure := seen.Record(); sure && r.State == core.Asking {
		return asksNow, false
	} else if sure && r.State == core.Working {
		works = true // it began just now
	}
	if works && !m.works {
		return "it is working now: nothing was typed", false
	}
	box := l.Agent.Box(list[i], seen)
	switch box.State {
	case core.BoxDraft:
		return "it has an unsent draft: nothing was typed", false
	case core.BoxUnclear:
		return "cannot read its message box: nothing typed", false
	}
	switch o, err := l.Terminal.SendIf(ctx, s.Pane, seen, box.Part, core.Input{Text: m.words, Enter: m.enter, Shows: box.Sign + m.words, Working: m.works && (works || !m.about)}); {
	case o == core.Changed:
		if now, err := l.Terminal.Look(ctx, s.Pane, 0); err == nil {
			if r, sure := now.Record(); sure && r.State == core.Asking {
				return asksNow, false
			}
		}
		return "it changed just then: nothing was typed", false
	case o == core.Sent && m.enter:
		return "", true
	case o == core.Sent:
		return "put in its box, not sent", true
	case err != nil:
		return err.Error(), false
	}
	return "not sure whether it arrived, look in its pane", false
}

// send types the answer and says what became of it. It runs beside the loop.
func (l *loop) send(ctx context.Context, at core.PaneID, p core.Prompt, key string) (note string, answered bool) {
	switch o, err := l.Terminal.SendIf(ctx, at, p.Seen, p.Part, core.Input{Text: key}); {
	case o == core.Changed:
		return questionChanged, false
	case o == core.Sent:
	case err != nil:
		return err.Error(), false
	default:
		return "not sure whether it arrived, look in its pane", false
	}
	return l.became(ctx, at, p)
}

// became looks until the question is gone.
func (l *loop) became(ctx context.Context, at core.PaneID, p core.Prompt) (note string, answered bool) {
	note = "sent, but Lens could not see what became of it"
	for range glances {
		select {
		case <-time.After(glance):
		case <-ctx.Done():
			return note, false
		}
		seen, err := l.Terminal.Look(ctx, at, 0)
		r, sure := seen.Record()
		switch {
		case err != nil || !sure:
		case r.ID == p.ID():
			note = "sent, but the question is still open there"
		case r.State == core.Asking:
			return "sent, but it has another question open now", false // it may have got the key
		default:
			return "", true
		}
	}
	return note, false
}

func (l *loop) goToPane(id string) {
	s, _ := l.view.Picture.Session(id)
	if why := l.can.Why(core.Focus); why != "" || s.Pane == "" {
		return // then there is no button for it
	}
	own := l.view.Picture.Own
	l.start(func(ctx context.Context) func() {
		err := l.Terminal.Focus(ctx, own, s.Pane)
		return func() {
			if err != nil {
				l.view.Note = "not shown: " + err.Error()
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
