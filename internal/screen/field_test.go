package screen_test

import (
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
)

func TestWritingInAField(t *testing.T) {
	var f screen.Field
	f.Put("Fix 👩‍👩‍👧 the")
	f.Put(" cart\r\nnow\x1b[2J\u202e")
	if got := f.Words(); got != "Fix 👩‍👩‍👧 the cart now" {
		t.Errorf("got %q", got)
	}
	for range len(" the cart now") {
		f.Left()
	}
	if f.Delete(); f.Before != "Fix " || f.After != " the cart now" {
		t.Errorf("a family is one character: %q and %q", f.Before, f.After)
	}
	f.Right()
	f.Put("x")
	if got := f.Words(); got != "Fix  xthe cart now" {
		t.Errorf("got %q", got)
	}
	f = screen.Field{}
	f.Delete()
	f.Left()
	f.Right()
	if f.Words() != "" {
		t.Error("something came out of nothing")
	}
}

// writes is a page with a field in which this was written.
func writes(text string, w, h int) (*screen.Frame, bool) {
	v := asks("", core.Prompt{})
	v.Picture.Sessions.Value[0].State = core.AtRest
	v.Writing = &screen.Field{Before: text}
	f := screen.Draw(v, w, h)
	for _, t := range f.Taps {
		if t.Do.Kind == screen.Confirm {
			return f, t.Do.Answer == strings.TrimSpace(text)
		}
	}
	return f, false
}

// Invariant 13: the words are on the screen before they can be sent, all of them.
func TestInvariant13WhatIsSentCanBeRead(t *testing.T) {
	for _, words := range []string{"ok", "please fix the cart page and then look at the search again, it is slow", strings.Repeat("x", 90), strings.Repeat("漢字 and more ", 200), "  "} {
		for _, w := range []int{20, 34, 50, 104} {
			for _, h := range []int{12, 16, 24, 40} {
				f, can := writes(words, w, h)
				screenful := strings.Join(strings.Fields(strings.ReplaceAll(f.String(), "│", "")), "")
				whole := strings.Contains(screenful, strings.Join(strings.Fields(words), ""))
				if can && !whole {
					t.Errorf("%dx%d: %.20q can be sent without being seen:\n%s", w, h, words, f)
				}
				if words == "ok" && !can {
					t.Errorf("%dx%d: a short text cannot be sent:\n%s", w, h, f)
				}
				if strings.TrimSpace(words) == "" && can {
					t.Errorf("%dx%d: nothing can be sent", w, h)
				}
			}
		}
	}
	if _, can := writes(strings.Repeat("漢字 and more ", 200), 50, 24); can {
		t.Error("a text that does not fit can be sent")
	}
}
