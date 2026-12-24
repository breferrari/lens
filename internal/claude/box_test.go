package claude

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
)

const boxes = "../world/testdata/claude-code-2.1.357/message-box"

var words = map[string]core.BoxState{"empty": core.BoxEmpty, "draft": core.BoxDraft, "unclear": core.BoxUnclear}

// loadBoxes gives each capture with what it leads to. They were taken without the cursor, so it is put where it was seen
// later in the same states: behind the sign, and after a space one further. Everywhere else it is where it does the
// most harm, as if nothing was typed.
func loadBoxes(t testing.TB) (map[string]core.Seen, map[string]core.BoxState) {
	t.Helper()
	read := func(name string, into any) {
		b, err := os.ReadFile(filepath.Join(boxes, name+".json"))
		if err == nil {
			err = json.Unmarshal(b, into)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	index, seen, want := map[string]string{}, map[string]core.Seen{}, map[string]core.BoxState{}
	read("index", &index)
	for name, w := range index {
		var s core.Seen
		read(name, &s)
		col := 3
		if strings.HasSuffix(name, "one-space") {
			col = 4
		}
		for i, l := range s.Lines {
			if strings.HasPrefix(l.Text, "❯") {
				s.Cursor = core.Cell{Row: i + 1, Col: col}
			}
		}
		seen[name], want[name] = s, words[w]
	}
	return seen, want
}

func resting(s core.Seen) core.Session {
	r, _ := s.Record()
	return core.Session{PID: r.PID, State: core.AtRest}
}

func TestInvariant2OnlyAnEmptyBoxIsEmpty(t *testing.T) {
	seen, want := loadBoxes(t)
	for name, s := range seen {
		b := Agent{}.Box(resting(s), s)
		if b.State != want[name] {
			t.Errorf("%s: got %v, want %v", name, b.State, want[name])
		}
		if lines, ok := b.Part.Of(s); (b.State == core.BoxEmpty) != ok || ok && (len(lines) != 3 || !strings.HasPrefix(lines[1].Text, b.Sign) || b.Sign == "") {
			t.Errorf("%s: the part is %+v", name, b)
		}
	}
}

func TestInvariant2TheBoxOfASessionThatAsksIsUnclear(t *testing.T) {
	all, _ := loadBoxes(t)
	s := all["rested"]
	if b := (Agent{}).Box(resting(s), s); b.State != core.BoxEmpty {
		t.Fatalf("got %v", b.State)
	}
	for name, change := range map[string]func(*core.Session, *core.Seen){
		"the session file says that it waits": func(x *core.Session, _ *core.Seen) { x.State = core.Asking },
		"the record says that it asks":        func(_ *core.Session, y *core.Seen) { y.After[0].State, y.Before[0].State = core.Asking, core.Asking },
		"it asked during the look":            func(_ *core.Session, y *core.Seen) { y.After[0].State = core.Asking },
		"nobody knows what it does":           func(x *core.Session, _ *core.Seen) { x.State = core.Unknown },
		"another program reports":             func(x *core.Session, _ *core.Seen) { x.PID++ },
		"the terminal says nothing":           func(_ *core.Session, y *core.Seen) { y.Before, y.After = nil, nil },
	} {
		x, y := resting(s), s
		y.Before, y.After = slices.Clone(s.Before), slices.Clone(s.After)
		if change(&x, &y); (Agent{}).Box(x, y).State != core.BoxUnclear {
			t.Errorf("%s: it can be typed into", name)
		}
	}
	busy := s
	busy.Before, busy.After = slices.Clone(s.Before), slices.Clone(s.After)
	busy.Before[0].State, busy.After[0].State, busy.After[0].ID = core.Working, core.Working, "the next step"
	if b := (Agent{}).Box(core.Session{PID: s.After[0].PID, State: core.Working}, busy); b.State != core.BoxEmpty {
		t.Errorf("it works, and its empty box is %v", b.State)
	}
	far := s
	far.Cursor = core.Cell{}
	if b := (Agent{}).Box(resting(s), far); b.State == core.BoxEmpty {
		t.Error("nobody knows where the cursor is, and the box is empty")
	}
}

// withName draws the name of a session into the line above its box, as Claude Code does once it has one.
func withName(s core.Seen, name string) core.Seen {
	s.Lines = slices.Clone(s.Lines)
	l := &s.Lines[s.Cursor.Row-2]
	w := len([]rune(strings.TrimRight(l.Text, " ")))
	text := strings.Repeat("─", max(3, w-len([]rune(name))-3)) + " " + name + " ─"
	l.Raw, l.Text = strings.Replace(l.Raw, strings.TrimRight(l.Text, " "), text, 1), text
	return s
}

func TestTheBoxOfASessionWithAName(t *testing.T) {
	all, want := loadBoxes(t)
	for _, box := range []string{"empty", "rested", "narrow", "stashed", "draft", "one-space", "pasted"} {
		for _, name := range []string{"shop", "fix the cart-page 2", strings.Repeat("long name ", 4) + "…"} {
			s := withName(all[box], name)
			if got := (Agent{}).Box(resting(s), s); got.State != want[box] {
				t.Errorf("%s, named %q: got %v, want %v", box, name, got.State, want[box])
			}
		}
	}
}

// FuzzMessageBox puts something into the row of an empty box. Unless it is faint or cannot be seen, that is a draft.
func FuzzMessageBox(f *testing.F) {
	seen, _ := loadBoxes(f)
	for _, x := range []string{"", "a", " ", "\x1b[2mfaint", "\x1b[38;2;1;2;3mcolour", "\x1b[2m\x1b[0mx", "\x1b[22mx", "\x1b[38;5;2mx", "\x1b[0;2;1mx", "!", "\u200b"} {
		for _, name := range []string{"empty", "rested", "narrow", "stashed"} {
			f.Add(name, x, 3)
		}
	}
	f.Fuzz(func(t *testing.T, name, typed string, col int) {
		s, ok := seen[name]
		if !ok || strings.ContainsAny(typed, "\n\r\x1b") {
			return // a line from a terminal has only codes for its looks, and those are in the cases above
		}
		s.Lines = slices.Clone(s.Lines)
		row := s.Cursor.Row - 1
		s.Lines[row] = core.Line{Text: "❯\u00a0" + core.Clean(typed), Raw: "❯\u00a0" + typed}
		s.Cursor.Col = col
		b := Agent{}.Box(resting(s), s)
		if b.State == core.BoxEmpty && (strings.TrimSpace(typed) != "" || col != 3) {
			t.Errorf("%q with the cursor in column %d is taken for an empty box", typed, col)
		}
	})
}

func TestOnlyFaintTextIsASuggestion(t *testing.T) {
	for raw, want := range map[string]string{
		"❯ \x1b[0m\x1b[2mTry this\x1b[0m":              "❯",
		"❯ \x1b[2mTry\x1b[22m x":                       "❯x",
		"❯ \x1b[38;2;2;2;2mtyped":                      "❯typed",
		"❯ \x1b[38;5;2mtyped":                          "❯typed",
		"❯ \x1b[2;38;2;1;0;1mfaint":                    "❯",
		"❯ \x1b[0;2mfaint\x1b[48;2;0;0;0m\x1b[mtyped":  "❯typed",
		"❯ \x1b[2mfaint\x1b[3Cfaint\x1b[1;0mt\x1b[0my": "❯ty",
	} {
		if got := squash(loud(raw)); got != want {
			t.Errorf("%q: got %q, want %q", raw, got, want)
		}
	}
}
