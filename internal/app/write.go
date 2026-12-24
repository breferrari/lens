package app

import (
	"unicode/utf8"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
)

// writing is the field in which the user writes to a session. While it is open every key belongs to it, whatever the
// session does, so no letter can become an answer.
type writing struct {
	session string
	text    screen.Field
	read    core.Session // as the user saw it: what they answer to
}

// write opens the field, with what was written before.
func (l *loop) write(session string) {
	if why := l.can.Why(core.Send); why != "" {
		l.view.Note = why
		return
	}
	if l.sending {
		return
	}
	l.chosen, l.which = nil, nil
	s, _ := l.view.Picture.Session(session)
	l.writing = &writing{session: session, text: l.drafts[session], read: s}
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
	if l.drafts[w.session] = w.text; w.text.Words() == "" {
		delete(l.drafts, w.session)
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
		*l.scroll() -= l.frame.Page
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
	if l.sending || a.Kind != screen.Confirm || a.Session != w.session || a.Answer == "" || a.Answer != w.text.Words() {
		return
	}
	s, _ := l.view.Picture.Session(w.session)
	if why := s.NoMessage(); why != "" {
		l.view.Note = why
		return
	}
	if !same(s, w.read) {
		w.read, l.view.Note = s, "it has said something new: read it, then send"
		return
	}
	l.say(s, a.Answer, true, func() {
		delete(l.drafts, w.session)
		l.writing = nil
	})
}
