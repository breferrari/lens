package terminaltest

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

func reads(t *testing.T, c Case) {
	t.Run("reads several panes, also when one is gone", func(t *testing.T) {
		id := pane(t, c)
		gone := id[:len(id)-1] + "e" // looks like one that could be there
		if gone == id {
			gone = id[:len(id)-1] + "f"
		}
		got, err := c.Terminal.Read(t.Context(), []core.PaneID{gone, id, "nowhere", id})
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 4 || !errors.Is(got[0].Err, core.ErrGone) || got[1].Err != nil || got[2].Err == nil || got[3] != got[1] {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("reading that fails, hangs or is told to stop is an error", func(t *testing.T) {
		id := pane(t, c)
		stopped, stop := context.WithCancel(t.Context())
		stop()
		for name, r := range map[string]struct {
			ctx  context.Context
			term core.Terminal
		}{"broken": {t.Context(), c.Broken}, "hangs": {t.Context(), c.Hangs}, "stopped": {stopped, c.Terminal}} {
			start := time.Now()
			if got, err := r.term.Read(r.ctx, []core.PaneID{id}); err == nil || time.Since(start) > 5*time.Second {
				t.Errorf("%s: ended after %v with %v, %v", name, time.Since(start), got, err)
			}
		}
	})
	if c.Program == nil {
		return
	}
	t.Run("reads the end of the scrollback too, and types nothing", func(t *testing.T) {
		id, before := pane(t, c), c.Program.Typed()
		var b strings.Builder
		for i := range 3000 { // more than one piece of the real one
			fmt.Fprintf(&b, "line %d with some more words after it\n", i)
		}
		c.Program.Draw(b.String())
		c.Program.Draw("\x1b[31mthe\x1b[0m end é")
		for end := time.Now().Add(20 * time.Second); ; time.Sleep(20 * time.Millisecond) {
			got, err := c.Terminal.Read(t.Context(), []core.PaneID{id})
			if err != nil || got[0].Err != nil {
				t.Fatal(err, got)
			}
			lines := strings.Split(got[0].Text, "\n")
			if lines[len(lines)-1] == "the end é" {
				if len(lines) != core.LinesRead || !strings.Contains(got[0].Text, "line 2999 with some more words after it\n") {
					t.Errorf("got %d lines, want %d with the scrollback:\n%s", len(lines), core.LinesRead, got[0].Text)
				}
				break
			}
			if time.Now().After(end) {
				t.Fatalf("it was never drawn: %q", lines[len(lines)-1])
			}
		}
		if got := c.Program.Typed(); got != before {
			t.Errorf("%q was typed", got[len(before):])
		}
	})
}
