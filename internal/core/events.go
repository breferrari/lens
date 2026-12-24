package core

import (
	"fmt"
	"unicode/utf8"
)

// Event is something a terminal tells by itself, without being asked.
type Event struct {
	Kind EventKind

	Group string // the session of the terminal it happened in. Empty for StatusChanged

	// Only for what was copied or clicked:
	Pane PaneID
	Text Copied
}

// EventKind says what happened. Those of a text are the words that Lens shows for it.
type EventKind string

const (
	// StatusChanged means that some program is in another state, or asks something new. It does not say which:
	// Lens looks at all of them.
	StatusChanged EventKind = "status changed"
	// LayoutChanged means that a session shows its panes in another way, for example that one was zoomed or restored.
	LayoutChanged EventKind = "layout changed"

	TextCopied   EventKind = "copy"
	TextSelected EventKind = "selection"
	LinkClicked  EventKind = "link"
)

// Copied is a text from another pane. It could be a password, so printing it in any form gives only its length. It is
// behind a pointer, because fmt also prints what is in a private field of something else.
type Copied struct{ text *string }

// NewCopied keeps a text as it came.
func NewCopied(text string) Copied { return Copied{&text} }

// Text is what was copied, to find out what it means. It is not cleaned.
func (c Copied) Text() string {
	if c.text == nil {
		return ""
	}
	return *c.text
}

func (c Copied) String() string {
	n := utf8.RuneCountInString(c.Text())
	if n == 1 {
		return "1 character"
	}
	return fmt.Sprintf("%d characters", n)
}

// Format implements fmt.Formatter, for every verb.
func (c Copied) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(c.String())) } // fmt reports that itself
