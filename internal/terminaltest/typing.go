package terminaltest

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// A question as a program might draw it. It stands for no real one: reading a question has its own captures.
const (
	above  = "some talk\n"
	marked = "== \x1b[36mWhich colour?\x1b[0m\n> 1. \x1b[1mRed\x1b[0m\n  2. Blue & <green>\n== end\n"
	below  = "12% used\n"
	height = 4 // lines in marked
)

func pane(t *testing.T, c Case) core.PaneID {
	t.Helper()
	panes, err := c.Terminal.Panes(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range panes {
		if slices.Contains(p.PIDs, c.PID) {
			return p.ID
		}
	}
	t.Fatal("the program is in no pane")
	return ""
}

func looks(t *testing.T, c Case) {
	t.Run("a pane that is gone is an error", func(t *testing.T) {
		id := pane(t, c)
		for _, gone := range []core.PaneID{"", "nowhere", id + "0", "0" + id} {
			if s, err := c.Terminal.Look(t.Context(), gone, 0); err == nil {
				t.Errorf("%q: got %d lines and no error", gone, len(s.Lines))
			}
		}
	})
	t.Run("a look that fails or hangs is an error", func(t *testing.T) {
		id := pane(t, c)
		for name, term := range map[string]core.Terminal{"broken": c.Broken, "hangs": c.Hangs} {
			start := time.Now()
			if _, err := term.Look(t.Context(), id, 0); err == nil || time.Since(start) > 5*time.Second {
				t.Errorf("%s: ended after %v with error %v", name, time.Since(start), err)
			}
		}
	})
}

// neverTypes is for a terminal that cannot tell which question is open, or cannot type.
func neverTypes(t *testing.T, c Case) {
	t.Run("a missing ability does nothing", func(t *testing.T) {
		id := pane(t, c)
		seen, err := c.Terminal.Look(t.Context(), id, 0)
		if err != nil {
			t.Fatal(err)
		}
		if len(seen.Before)+len(seen.After) > 0 && c.Terminal.Abilities().Why(core.Status) != "" {
			t.Error("it gives records, and says that it cannot")
		}
		r := []core.Record{{ID: "1", State: core.Asking}} // even with a record from somewhere
		seen.Before, seen.After = r, r
		if o, err := c.Terminal.SendIf(t.Context(), id, seen, core.Part{To: 1}, core.Input{Text: "1"}); o != core.Failed || err == nil {
			t.Errorf("got %v, %v", o, err)
		}
	})
}

// typing is one steered program and the pane it is in.
type typing struct {
	Case
	id core.PaneID
}

// until waits for a program outside this one, which gives no signal.
func until(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); !ok(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("waited in vain until %s", what)
		}
	}
}

func (c typing) look(t *testing.T) core.Seen {
	t.Helper()
	s, err := c.Terminal.Look(t.Context(), c.id, 0)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// shows waits until the terminal has drawn a screen.
func (c typing) shows(t *testing.T, screen string) (s core.Seen) {
	t.Helper()
	want := strings.Split(strings.TrimRight(screen, "\n"), "\n")
	until(t, "the screen is drawn", func() bool {
		s = c.look(t)
		for i, l := range s.Lines {
			if i < len(want) && l.Text != core.Clean(want[i]) || i >= len(want) && l.Text != "" {
				return false
			}
		}
		return len(s.Lines) >= len(want)
	})
	return s
}

// ask has the program ask something new, and gives what a user would then have seen.
func (c typing) ask(t *testing.T, screen string) (s core.Seen) {
	t.Helper()
	old, _ := c.look(t).Record()
	c.Program.Ask(screen)
	until(t, "the question is reported", func() bool {
		s = c.shows(t, screen)
		r, ok := s.Record()
		return ok && r.ID != old.ID
	})
	return s
}

// draw changes the screen and nothing else.
func (c typing) draw(t *testing.T, screen string) {
	t.Helper()
	end := "\n(drawn)\n" // so that a screen that differs only in its colours is waited for too
	c.Program.Draw(screen + end)
	c.shows(t, screen+end)
}

// beside has the program report something else than what it asks.
func (c typing) beside(t *testing.T, state string) {
	t.Helper()
	c.Program.Beside("other", state)
	until(t, "there are two records", func() bool { return len(c.look(t).After) == 2 })
}

// part finds the marked lines.
func part(t *testing.T, s core.Seen) core.Part {
	t.Helper()
	for i, l := range s.Lines {
		if strings.HasPrefix(l.Text, "== Which") {
			return core.Part{From: i, To: i + height}
		}
	}
	t.Fatal("the marked lines are not there")
	return core.Part{}
}

// arrived gives everything typed after the first n bytes. To be sure that nothing is still on its way, it types
// one more letter and waits for that: whatever was typed before has then arrived.
func (c typing) arrived(t *testing.T, n int) string {
	t.Helper()
	s := c.ask(t, marked)
	if o, err := c.Terminal.SendIf(t.Context(), c.id, s, part(t, s), core.Input{Text: "Z"}); o != core.Sent || err != nil {
		t.Fatalf("the last letter: got %v, %v", o, err)
	}
	got := ""
	until(t, "the last letter arrives", func() bool {
		got = c.Program.Typed()[n:]
		return strings.Contains(got, "Z")
	})
	return strings.TrimSuffix(got, "Z")
}

// after runs f as soon as something has been typed. Call what it returns before the test ends.
func (c typing) after(n int, f func()) (wait func()) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		for end := time.Now().Add(10 * time.Second); len(c.Program.Typed()) == n && time.Now().Before(end); {
			time.Sleep(time.Millisecond)
		}
		f()
	}()
	return func() { <-done }
}

const screen = above + marked + below

// long has marked lines that begin above the visible ones.
func long(line30 string) string {
	var b strings.Builder
	b.WriteString("before\n== Which one?\n")
	for i := range 90 {
		if i == 30 {
			b.WriteString(line30 + "\n")
			continue
		}
		fmt.Fprintf(&b, "\x1b[36mline %d\x1b[0m\n", i)
	}
	return b.String() + "1. Yes"
}

// InvariantAbove is rule 1 for a question that begins above the visible lines.
func InvariantAbove(t *testing.T, whole Case) {
	c := typing{whole, pane(t, whole)}
	// Of the 93 lines the first is not part of it. How many are visible is up to the terminal.
	seen := func(t *testing.T, line30, old string) (s core.Seen) {
		until(t, "all of it is drawn", func() bool {
			look := c.look(t)
			visible, end := len(look.Lines), len(look.Lines)
			for end > 0 && look.Lines[end-1].Text == "" {
				end--
			}
			var err error
			if s, err = c.Terminal.Look(t.Context(), c.id, 92-end); err != nil {
				t.Fatal(err)
			}
			r, ok := s.Record()
			return ok && r.ID != old && s.Above == 92-end && len(s.Lines) == visible+s.Above && s.Lines[0].Text == "== Which one?" && s.Lines[31].Text == line30 && s.Lines[91].Text == "1. Yes"
		})
		return s
	}
	for _, x := range []struct {
		name, line30 string
		again        bool
		want         core.Outcome
	}{
		{"nothing changed", "line 30", false, core.Sent},
		{"a line that is not visible changed", "line 31", false, core.Changed},
		{"the same was asked again", "line 30", true, core.Changed},
	} {
		t.Run(x.name, func(t *testing.T) {
			old, _ := c.look(t).Record()
			c.Program.Ask(long("line 30"))
			s, n := seen(t, "line 30", old.ID), len(c.Program.Typed())
			r, _ := s.Record()
			if x.again {
				c.Program.Ask(long(x.line30))
				seen(t, x.line30, r.ID)
			} else if x.want == core.Changed {
				c.Program.Draw(long(x.line30))
				seen(t, x.line30, "")
			}
			o, err := c.Terminal.SendIf(t.Context(), c.id, s, core.Part{From: 0, To: 92}, core.Input{Text: "1"})
			if o != x.want || err != nil {
				t.Errorf("got %v, %v, want %v", o, err, x.want)
			}
			want := ""
			if x.want == core.Sent {
				want = "1"
			}
			if got := c.arrived(t, n); got != want {
				t.Errorf("%q was typed, want %q", got, want)
			}
		})
	}
	if s, err := c.Terminal.Look(t.Context(), c.id, 1<<20); err != nil || s.Above == 0 || s.Above > 1<<19 {
		t.Errorf("asked for more than there is, it gave %d lines above, %v", s.Above, err)
	}
}

// Invariant1 is rule 1 of the contract. Each terminal calls it from a test that is named after the invariant.
func Invariant1(t *testing.T, whole Case) {
	c := typing{whole, pane(t, whole)}
	line := strings.SplitAfter(marked, "\n")
	for _, x := range []struct {
		name   string
		change func(*testing.T)
		want   core.Outcome
	}{
		{"nothing changed", func(*testing.T) {}, core.Sent},
		{"lines around it changed", func(t *testing.T) { c.draw(t, "other\nthings\n"+marked+"\n99% used\n") }, core.Sent},
		{"the same question asked again", func(t *testing.T) { c.ask(t, screen) }, core.Changed},
		{"it works on something else too", func(t *testing.T) { c.beside(t, c.Works) }, core.Sent},
		{"a second question is open", func(t *testing.T) { c.beside(t, c.Asks) }, core.Changed},
		{"an answer reads differently", func(t *testing.T) { c.draw(t, above+strings.Replace(marked, "Blue", "Blub", 1)+below) }, core.Changed},
		{"only a colour differs", func(t *testing.T) { c.draw(t, above+strings.Replace(marked, "[36m", "[35m", 1)+below) }, core.Changed},
		{"the lines are missing", func(t *testing.T) { c.draw(t, above+below) }, core.Changed},
		{"the first line is cut off", func(t *testing.T) { c.draw(t, strings.Join(line[1:], "")+below) }, core.Changed},
		{"the last line is cut off", func(t *testing.T) { c.draw(t, above+strings.Join(line[:height-1], "")) }, core.Changed},
		{"a line in between is missing", func(t *testing.T) { c.draw(t, above+line[0]+line[1]+line[3]+below) }, core.Changed},
		{"they are there twice", func(t *testing.T) { c.draw(t, marked+above+marked) }, core.Changed},
		{"they are only in the scrollback", func(t *testing.T) { c.draw(t, above) }, core.Changed},
		{"a copy is in the scrollback too", func(t *testing.T) { c.draw(t, above); c.draw(t, screen) }, core.Sent},
	} {
		t.Run(x.name, func(t *testing.T) {
			s, n := c.ask(t, screen), len(c.Program.Typed())
			x.change(t)
			o, err := c.Terminal.SendIf(t.Context(), c.id, s, part(t, s), core.Input{Text: "1"})
			if o != x.want || err != nil {
				t.Errorf("got %v, %v, want %v", o, err, x.want)
			}
			c.Program.Beside("other", "")
			want := ""
			if x.want == core.Sent {
				want = "1"
			}
			if got := c.arrived(t, n); got != want {
				t.Errorf("%q was typed, want %q", got, want)
			}
		})
	}
}

func types(t *testing.T, whole Case) {
	c := typing{whole, pane(t, whole)}

	t.Run("a look has one record, the lines and their colours", func(t *testing.T) {
		s := c.ask(t, screen)
		r, ok := s.Record()
		if !ok || r.State != core.Asking || r.PID != c.PID || s.Pane != c.id {
			t.Errorf("got %+v, %v in %q", r, ok, s.Pane)
		}
		if raw := s.Lines[part(t, s).From].Raw; !strings.Contains(raw, "\x1b[") {
			t.Errorf("no colour in %q", raw)
		}
	})

	// Rule 8, and invariant 5. A program can hide anything in what it draws.
	t.Run("text comes back without control codes", func(t *testing.T) {
		c.Program.Draw("a\x1b]8;;http://example.com\x1b\\link\x1b]8;;\x1b\\ b\x1b[44m c\x1b[0m\n\u202eend\n")
		var s core.Seen
		until(t, "the screen is drawn", func() bool {
			s = c.look(t)
			return len(s.Lines) > 1 && strings.Contains(s.Lines[1].Text, "end")
		})
		if got := s.Lines[0].Text; got != "alink b c" {
			t.Errorf("got %q", got)
		}
		for _, l := range s.Lines {
			if core.Clean(l.Text) != l.Text || strings.Contains(l.Text, "\n") {
				t.Errorf("%q has a code in it", l.Text)
			}
		}
	})

	// Rule 2, and everything else that is wrong before anything is looked at.
	t.Run("types nothing when asked for something unsafe", func(t *testing.T) {
		s, n := c.ask(t, screen), len(c.Program.Typed())
		p, one := part(t, s), core.Input{Text: "1"}
		with := func(f func(*core.Seen)) core.Seen { q := s; f(&q); return q }
		stopped, stop := context.WithCancel(t.Context())
		stop()
		for name, x := range map[string]struct {
			ctx  context.Context
			pane core.PaneID
			seen core.Seen
			part core.Part
			in   core.Input
		}{
			"two different records":  {t.Context(), c.id, with(func(q *core.Seen) { q.After = []core.Record{{ID: "other", State: core.Asking}} }), p, one},
			"no record":              {t.Context(), c.id, with(func(q *core.Seen) { q.Before, q.After = nil, nil }), p, one},
			"seen in another pane":   {t.Context(), c.id, with(func(q *core.Seen) { q.Pane = "other" }), p, one},
			"a pane that is gone":    {t.Context(), c.id + "0", with(func(q *core.Seen) { q.Pane += "0" }), p, one},
			"no part":                {t.Context(), c.id, s, core.Part{}, one},
			"a part too long":        {t.Context(), c.id, s, core.Part{From: p.From, To: len(s.Lines) + 1}, one},
			"nothing to type":        {t.Context(), c.id, s, p, core.Input{}},
			"Enter within the text":  {t.Context(), c.id, s, p, core.Input{Text: "1\r"}},
			"a line end in it":       {t.Context(), c.id, s, p, core.Input{Text: "1\n2"}},
			"an escape code in it":   {t.Context(), c.id, s, p, core.Input{Text: "\x1b[A"}},
			"a key it does not know": {t.Context(), c.id, s, p, core.Input{Press: "up"}},
			"a key after a text":     {t.Context(), c.id, s, p, core.Input{Text: "1", Press: core.Right}},
			"a key and Enter":        {t.Context(), c.id, s, p, core.Input{Press: core.Right, Enter: true}},
			"told to stop already":   {stopped, c.id, s, p, one},
		} {
			if o, err := c.Terminal.SendIf(x.ctx, x.pane, x.seen, x.part, x.in); o != core.Failed || err == nil {
				t.Errorf("%s: got %v, %v", name, o, err)
			}
		}
		if got := c.arrived(t, n); got != "" {
			t.Errorf("%q was typed", got)
		}
	})

	// Rule 16. The keys are a closed list, so that a text never becomes one.
	t.Run("presses left and right, once, under the same checks", func(t *testing.T) {
		for press, want := range map[core.Press]string{core.Left: "\x1b[D", core.Right: "\x1b[C"} {
			for _, x := range []struct {
				name   string
				change func()
				want   core.Outcome
				typed  string
			}{
				{"nothing changed", func() {}, core.Sent, want},
				{"only a colour differs", func() { c.draw(t, above+strings.Replace(marked, "[36m", "[35m", 1)+below) }, core.Changed, ""},
				{"the same was asked again", func() { c.ask(t, screen) }, core.Changed, ""},
			} {
				s, n := c.ask(t, screen), len(c.Program.Typed())
				x.change()
				if o, err := c.Terminal.SendIf(t.Context(), c.id, s, part(t, s), core.Input{Press: press}); o != x.want || err != nil {
					t.Errorf("%s, %s: got %v, %v, want %v", press, x.name, o, err, x.want)
				}
				if got := c.arrived(t, n); got != x.typed {
					t.Errorf("%s, %s: %q was typed, want %q", press, x.name, got, x.typed)
				}
			}
		}
	})

	// Rule 17. The record is the same for all pages of a dialog, so the screen has the last word.
	t.Run("a page of a dialog is looked at once more, right before each key", func(t *testing.T) {
		turned := above + strings.Replace(marked, "colour", "shape", 1) + below
		for _, x := range []struct {
			in    core.Input
			typed string
		}{{core.Input{Text: "1", At: 2}, "1"}, {core.Input{Press: core.Left, At: 2}, "\x1b[D"}} {
			s, n := c.ask(t, screen), len(c.Program.Typed())
			if o, err := c.Terminal.SendIf(t.Context(), c.id, s, part(t, s), x.in); o != core.Sent || err != nil {
				t.Errorf("%+v: got %v, %v", x.in, o, err)
			}
			if got := c.arrived(t, n); got != x.typed {
				t.Errorf("%+v: %q was typed", x.in, got)
			}
			if c.Late == nil {
				continue
			}
			for _, late := range []string{turned, screen + "\x1b[2;3H"} { // another page, or only another place for the cursor
				s, n = c.ask(t, screen), len(c.Program.Typed())
				c.Late(late)
				if o, err := c.Terminal.SendIf(t.Context(), c.id, s, part(t, s), x.in); o != core.Changed || err != nil {
					t.Errorf("%+v: got %v, %v after the page was turned", x.in, o, err)
				}
				if got := c.arrived(t, n); got != "" {
					t.Errorf("%+v: %q was typed on another page", x.in, got)
				}
			}
		}
		const top, bottom = "== box\n", "== end of box\n"
		box := func(text string) string {
			return above + top + "> " + text + "\n" + bottom + below + fmt.Sprintf("\x1b[3;%dH", 3+len(text))
		}
		for _, x := range []struct {
			late  []string
			want  core.Outcome
			typed string
		}{{nil, core.Sent, "yes sir\r"}, {[]string{turned}, core.Changed, ""}, {[]string{"", turned}, core.Unclear, "yes sir"}} {
			if x.late != nil && c.Late == nil {
				continue
			}
			c.ask(t, box(""))
			var s core.Seen
			until(t, "the cursor is there", func() bool { s = c.look(t); return s.Cursor == core.Cell{Row: 3, Col: 3} })
			n, wait := len(c.Program.Typed()), func() {}
			if x.typed != "" {
				wait = c.after(n, func() { c.Program.Draw(box("yes sir")) })
			}
			if x.late != nil {
				c.Late(x.late...)
			}
			o, err := c.Terminal.SendIf(t.Context(), c.id, s, core.Part{From: 1, To: 4}, core.Input{Text: "yes sir", Enter: true, Shows: "> yes sir", At: 2})
			wait()
			if o != x.want || (err != nil) != (x.want == core.Unclear) {
				t.Errorf("own words, turned %d: got %v, %v, want %v", len(x.late), o, err, x.want)
			}
			if got := c.arrived(t, n); got != x.typed {
				t.Errorf("own words, turned %d: %q was typed, want %q", len(x.late), got, x.typed)
			}
		}
	})

	// Rules 3 and 4. The wait before Enter gives the time to read the list of running programs. On a busy computer the
	// list can come too late. Then it proves nothing, so the test sends again until one was read in time.
	t.Run("types the text once, then Enter, and shows it to no other program", func(t *testing.T) {
		for try := range 20 {
			// Of its own each time: whoever works on this test has its words in the commands they run.
			own := fmt.Sprintf("%d-%d-%d", os.Getpid(), time.Now().UnixNano(), try)
			text := own + ` "words" $HOME ` + "`x` & é漢"
			s, n := c.ask(t, screen), len(c.Program.Typed())
			var list []byte
			var failed error
			wait := c.after(n, func() { list, failed = exec.Command("ps", "-axww", "-o", "args=").Output() })
			o, err := c.Terminal.SendIf(t.Context(), c.id, s, part(t, s), core.Input{Text: text, Enter: true})
			wait()
			if o != core.Sent || err != nil || failed != nil {
				t.Fatalf("got %v, %v, and from ps %v", o, err, failed)
			}
			if got := c.arrived(t, n); got != text+"\r" {
				t.Fatalf("%q was typed, want %q", got, text+"\r")
			}
			if strings.Contains(string(list), own) {
				t.Fatal("the text is in the list of running programs")
			}
			if strings.Contains(string(list), "-- send:") {
				return
			}
		}
		t.Error("nothing was being sent whenever the list was read, so it proves nothing")
	})

	t.Run("no Enter if something new is asked after the text", func(t *testing.T) {
		s, n := c.ask(t, screen), len(c.Program.Typed())
		wait := c.after(n, func() { c.Program.Ask(screen) })
		o, err := c.Terminal.SendIf(t.Context(), c.id, s, part(t, s), core.Input{Text: "yes", Enter: true})
		wait()
		if o != core.Unclear || err == nil {
			t.Errorf("got %v, %v, want unclear: the text is there", o, err)
		}
		if got := c.arrived(t, n); got != "yes" {
			t.Errorf("%q was typed, want no Enter", got)
		}
	})

	// Rule 11. Only a message box is looked at again after the text, because only there Enter sends all that is in it.
	t.Run("Enter only if the box has exactly the text", func(t *testing.T) {
		const top, bottom = "== box\n", "== end of box\n"
		box := func(text string, col int) string {
			return above + top + "> " + text + "\n" + bottom + below + fmt.Sprintf("\x1b[3;%dH", col)
		}
		for _, x := range []struct {
			name, then string // what the program draws when the text has come
			col        int    // where the cursor is when Lens types
			want       core.Outcome
			typed      string
		}{
			{"the text", box("yes sir", 10), 3, core.Sent, "yes sir\r"},
			{"the text on two rows", above + top + "> yes\n  sir\n" + bottom + below, 3, core.Sent, "yes sir\r"},
			{"another letter", box("yes sirx", 11), 3, core.Unclear, "yes sir"},
			{"a part of it", box("yes", 6), 3, core.Unclear, "yes sir"},
			{"no box", above + below, 3, core.Unclear, "yes sir"},
			{"a space that cannot be seen", "", 4, core.Changed, ""},
		} {
			c.ask(t, box("", 3))
			var s core.Seen
			until(t, "the cursor is there", func() bool { s = c.look(t); return s.Cursor == core.Cell{Row: 3, Col: 3} })
			if x.col != 3 {
				c.Program.Draw(box("", x.col))
				until(t, "the cursor moved", func() bool { return c.look(t).Cursor.Col == x.col })
			}
			n := len(c.Program.Typed())
			wait := func() {}
			if x.then != "" {
				wait = c.after(n, func() { c.Program.Draw(x.then) })
			}
			o, err := c.Terminal.SendIf(t.Context(), c.id, s, core.Part{From: 1, To: 4}, core.Input{Text: "yes sir", Enter: true, Shows: "> yes sir"})
			wait()
			if o != x.want || (err != nil) != (x.want == core.Unclear) {
				t.Errorf("%s: got %v, %v, want %v", x.name, o, err, x.want)
			}
			if got := c.arrived(t, n); got != x.typed {
				t.Errorf("%s: %q was typed, want %q", x.name, got, x.typed)
			}
		}
	})

	// Rule 14. The record of a program that works changes all the time, so only a question stops a message to it.
	t.Run("a message to one that works, only while nothing is asked", func(t *testing.T) {
		const top, bottom = "== box\n", "== end of box\n"
		box := func(text string) string {
			return above + top + "> " + text + "\n" + bottom + below + fmt.Sprintf("\x1b[3;%dH", 3+len(text))
		}
		for _, x := range []struct {
			name       string
			then, late func() // after the look, and after the text
			want       core.Outcome
			typed      string
		}{
			{"nothing changed", nil, nil, core.Sent, "go on\r"},
			{"it took a step", c.Program.Works, nil, core.Sent, "go on\r"},
			{"it took a step after the text", nil, c.Program.Works, core.Sent, "go on\r"},
			{"a part of it works too", func() { c.Program.Beside("other", c.Works) }, nil, core.Sent, "go on\r"},
			{"it asks", func() { c.Program.Ask(box("")) }, nil, core.Changed, ""},
			{"a part of it asks", func() { c.Program.Beside("other", c.Asks) }, nil, core.Changed, ""},
			{"it asks after the text", nil, func() { c.Program.Ask(box("go on")) }, core.Unclear, "go on"},
			{"there is a draft", func() { c.Program.Draw(box("mine")) }, nil, core.Changed, ""},
		} {
			c.ask(t, box(""))
			c.Program.Works()
			var s core.Seen
			until(t, "it works", func() bool {
				s = c.look(t)
				r, ok := s.Quiet()
				return ok && r.State == core.Working && s.Cursor == core.Cell{Row: 3, Col: 3}
			})
			if x.then != nil {
				old := s
				x.then()
				until(t, "it changed", func() bool {
					now := c.look(t)
					return !slices.Equal(now.After, old.After) || !slices.Equal(now.Lines, old.Lines)
				})
			}
			n := len(c.Program.Typed())
			wait := func() {}
			if x.typed != "" {
				wait = c.after(n, func() {
					c.Program.Draw(box("go on"))
					if x.late != nil {
						x.late()
					}
				})
			}
			o, err := c.Terminal.SendIf(t.Context(), c.id, s, core.Part{From: 1, To: 4}, core.Input{Text: "go on", Enter: true, Shows: "> go on", Working: true})
			wait()
			if o != x.want || (err != nil) != (x.want == core.Unclear) {
				t.Errorf("%s: got %v, %v, want %v", x.name, o, err, x.want)
			}
			c.Program.Beside("other", "")
			until(t, "the other is gone", func() bool { return len(c.look(t).After) == 1 })
			if got := c.arrived(t, n); got != x.typed {
				t.Errorf("%s: %q was typed, want %q", x.name, got, x.typed)
			}
		}
	})

	// Rule 6. The time limit can pass when something has been typed already.
	t.Run("running out of time never looks like nothing was typed", func(t *testing.T) {
		s, n := c.ask(t, screen), len(c.Program.Typed())
		ctx, stop := context.WithCancel(t.Context())
		wait := c.after(n, stop)
		o, err := c.Terminal.SendIf(ctx, c.id, s, part(t, s), core.Input{Text: "yes", Enter: true})
		wait()
		if o != core.Unclear || err == nil {
			t.Errorf("got %v, %v, want unclear", o, err)
		}
		if got := c.arrived(t, n); got != "yes" {
			t.Errorf("%q was typed", got)
		}
		for name, term := range map[string]core.Terminal{"broken": c.Broken, "hangs": c.Hangs} {
			start := time.Now()
			if o, err := term.SendIf(t.Context(), c.id, s, part(t, s), core.Input{Text: "1"}); o != core.Unclear || err == nil || time.Since(start) > 5*time.Second {
				t.Errorf("%s: got %v, %v after %v", name, o, err, time.Since(start))
			}
		}
	})
}
