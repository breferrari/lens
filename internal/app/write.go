package app

import (
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/record"
	"github.com/breferrari/lens/internal/screen"
)

// writing is the field in which the user writes to a session. While it is open every key belongs to it, whatever the
// session does, so no letter can become an answer.
type writing struct {
	session string
	text    screen.Field
	read    core.Session // as the user saw it: what they answer to
	prompt  *core.Prompt // the question that it answers, or nil for a message
	replies *core.Edit   // or the question of a task, or what came of a try. Then there is no session
}

// to says what the words are for, to keep them.
func (w *writing) to() string {
	if w.replies != nil {
		return w.replies.Task + "\n" + w.replies.Text
	}
	return w.session
}

// write opens the field, with what was written before.
func (l *loop) write(a screen.Action) {
	if why := l.can.Why(core.Send); why != "" {
		l.view.Note = why
		return
	}
	if l.sending {
		return
	}
	s, _ := l.view.Picture.Session(a.Session)
	w := &writing{session: a.Session, text: l.drafts[a.Session], read: s}
	if a.Prompt != "" {
		p := l.view.Picture.Prompts[a.Session]
		if p.Page() != a.Prompt || p.Blank.Name == "" {
			l.view.Note = questionChanged
			return
		}
		w.prompt = &p
	}
	l.chosen, l.which, l.writing = nil, nil, w
}

// unwritten is why what is in the field cannot be sent now, or "".
func (l *loop) unwritten(w *writing) string {
	if w.replies != nil {
		if t, open := l.task(); open { // the newest text may be in another worktree by now
			w.replies.Path = t.Path
		}
		if !l.still(*w.replies) {
			if w.replies.Kind == core.FailedTry {
				return "this task changed, look again"
			}
			return "that question is not open any more"
		}
		return ""
	}
	if strings.HasSuffix(w.text.Words(), `\`) {
		return `a \ at the end makes Enter start a new line`
	}
	if w.prompt == nil {
		return l.view.Picture.NoWordsTo(w.session)
	}
	s, _ := l.view.Picture.Session(w.session)
	p := l.view.Picture.Prompts[w.session]
	switch {
	case s.State == core.Asking && p.ID() == w.prompt.ID() && p.Page() != w.prompt.Page():
		return "another question of it is open now"
	case s.State != core.Asking || p.ID() != w.prompt.ID():
		return "that question is not open any more"
	case !s.MayType():
		return s.NoTyping
	case p.Blank.Same(w.prompt.Blank):
		return ""
	case p.Refusal != "":
		return p.Refusal
	}
	return questionChanged
}

// putAway closes the field. What is in it is kept until it is sent.
func (l *loop) putAway() {
	w := l.writing
	if w == nil || l.sending {
		return
	}
	if l.drafts == nil {
		l.drafts = map[string]screen.Field{}
	}
	if l.drafts[w.to()] = w.text; w.text.Words() == "" {
		delete(l.drafts, w.to())
	}
	l.writing = nil
}

func (l *loop) edit(key string) {
	if l.sending {
		return
	}
	l.view.Note = ""
	switch t := &l.writing.text; key {
	case "enter":
		l.press(func(a screen.Action) bool { return a.Kind == screen.Confirm })
	case "ctrl-c":
		l.putAway()
	case "backspace":
		t.Delete()
	case "space":
		t.Put(" ")
	case "left":
		t.Left()
	case "right":
		t.Right()
	case "up":
		*l.scroll() -= l.frame.Step
	case "down":
		*l.scroll() += l.frame.Step
	case "page up":
		*l.scroll() -= l.frame.Back
	case "page down":
		*l.scroll() += l.frame.Page
	default:
		if utf8.RuneCountInString(key) == 1 {
			t.Put(key)
		}
	}
}

func (l *loop) paste(text string) {
	switch {
	case l.writing == nil || l.sending:
	case text == "":
		l.view.Note = "that is too long to paste here"
	default:
		l.view.Note = ""
		l.writing.text.Put(text)
	}
}

// sendWritten sends what is in the field, if that is what the button was drawn for. If it could not be sent, the text
// stays in the field.
func (l *loop) sendWritten(a screen.Action) {
	w := l.writing
	if l.sending || a.Kind != screen.Confirm || a.Session != w.session || a.Answer == "" || a.Answer != w.text.Words() || (w.prompt == nil) != (a.Prompt == "") {
		return
	}
	s, _ := l.view.Picture.Session(w.session)
	if why := l.unwritten(w); why != "" {
		l.view.Note = why
		return
	}
	if w.prompt != nil {
		l.reply(s, *w.prompt, a.Answer)
		return
	}
	about := w.read.State == core.AtRest && s.State == core.AtRest // one that works talks all the time
	if about && !same(s, w.read) {
		w.read, l.view.Note = s, "it has said something new: read it, then send"
		return
	}
	l.say(s, message{words: a.Answer, enter: true, works: true, about: about}, func() {
		delete(l.drafts, w.session)
		l.writing = nil
	})
}

// reply sends the user's own words as the answer to a question. If they could not be sent, they stay in the field.
func (l *loop) reply(s core.Session, p core.Prompt, words string) {
	l.sending, l.view.Note = true, "sending…"
	if p.At > 0 {
		l.stepping = s.ID
		l.start(func(ctx context.Context) func() {
			note, sent, _ := l.replied(ctx, s, p, words)
			r := stepped{note: note}
			if sent {
				r = l.answered(ctx, s, p, words)
				r.own = true
			}
			return func() {
				l.calmly(func() {
					if sent {
						delete(l.drafts, s.ID)
						l.writing = nil
					}
					l.arrived(s, p, r)
				})
			}
		})
		return
	}
	l.start(func(ctx context.Context) func() {
		note, sent, answered := l.replied(ctx, s, p, words)
		return func() {
			l.calmly(func() {
				if sent {
					delete(l.drafts, s.ID)
					l.writing = nil
				}
				l.sending, l.view.Note, l.news = false, note, true
				if answered {
					l.sent(s, words)
				}
				if answered && !l.home && l.pages[l.at].session == s.ID {
					l.leave()
					l.home, l.homeTop = true, 0
				}
				l.catchUp()
			})
		}
	})
}

// replied moves the cursor to the row for own words, waits until that can be seen, and only then types. Before that a
// digit in the words would choose an answer.
func (l *loop) replied(ctx context.Context, s core.Session, p core.Prompt, words string) (note string, sent, answered bool) {
	now, why := l.blank(ctx, s, p)
	if why != "" {
		return why, false, false
	}
	if !now.Blank.Ready {
		if why := l.typeFor(ctx, s.Pane, p.Request, now, core.Input{Text: now.Blank.Key}); why != "" {
			return why, false, false
		}
		for try := 0; !now.Blank.Ready; try++ {
			if try == glances {
				return "the row for your words did not open: they were not sent", false, false
			}
			select {
			case <-time.After(glance):
			case <-ctx.Done():
				return "they were not sent", false, false
			}
			if now, why = l.blank(ctx, s, p); why != "" {
				return why, false, false
			}
		}
	}
	if why := l.typeFor(ctx, s.Pane, p.Request, now, core.Input{Text: words, Enter: true, Shows: now.Blank.Before + words + now.Blank.After}); why != "" {
		return why, false, false
	}
	if p.At > 0 { // what became of it is seen in another way
		return "", true, false
	}
	note, answered = l.became(ctx, s.Pane, p)
	return note, true, answered
}

// blank looks again, and says why the words cannot be typed if it is not the same question with an empty row.
func (l *loop) blank(ctx context.Context, s core.Session, p core.Prompt) (now core.Prompt, why string) {
	seen, err := l.Terminal.Look(ctx, s.Pane, 0)
	if err != nil {
		return now, "your words were not sent: " + err.Error()
	}
	now = l.Agent.Prompt(s, seen)
	if now.Page() != p.Page() {
		return now, other(p, now)
	}
	if !slices.Equal(now.Steps, p.Steps) || !now.Blank.Same(p.Blank) {
		return now, questionChanged
	}
	return now, ""
}

// typeFor types own words for a question, or the key of their row, and says why if that is not sure to have arrived. The
// question comes from the first look: once the cursor is in the row, the page is one that Lens offers no answers for.
func (l *loop) typeFor(ctx context.Context, at core.PaneID, question string, p core.Prompt, in core.Input) (why string) {
	if in.At, in.Ask = p.At, question; p.At > 0 {
		what := record.Text("text", in.Text)
		if !in.Enter {
			what = record.Counts("key", digits(in.Text))
		}
		l.Log.Add("chose", record.ID("id", p.ID()), record.Count("at", p.At), record.ID("sign", question), record.Is("answer", "own"), what)
	}
	switch o, err := l.Terminal.SendIf(ctx, at, p.Seen, p.Blank.Part, in); {
	case o == core.Changed:
		return questionChanged
	case o == core.Sent:
		return ""
	case err != nil:
		return err.Error()
	}
	return "not sure whether it arrived, look in its pane"
}
