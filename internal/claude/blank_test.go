package claude

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
)

func ownWords(t *testing.T, name string) (core.Session, core.Seen) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(captures, "own-words", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var seen core.Seen
	if err := json.Unmarshal(b, &seen); err != nil {
		t.Fatal(err)
	}
	return core.Session{PID: seen.Before[0].PID, State: core.Asking}, seen
}

func between(seen core.Seen, p core.Part) string {
	var b strings.Builder
	for _, l := range seen.Lines[p.From+1 : p.To-1] {
		b.WriteString(squash(l.Text))
	}
	return b.String()
}

func TestTheRowForOwnWords(t *testing.T) {
	t.Parallel()
	for _, wide := range []string{"", "-50"} {
		s, seen := ownWords(t, "open"+wide)
		open := Agent{}.Prompt(s, seen)
		if open.Refusal != "" || open.Blank.Name != "Type something else" || open.Blank.Key != "3" || open.Blank.Ready {
			t.Errorf("open%s: got %+v, %q", wide, open.Blank, open.Refusal)
		}
		s, seen = ownWords(t, "row"+wide)
		row := Agent{}.Prompt(s, seen)
		if row.Refusal != onFreeText || !row.Blank.Ready || !row.Blank.Same(open.Blank) || row.ID() != open.ID() {
			t.Errorf("row%s: got %+v, %q", wide, row.Blank, row.Refusal)
		}
		// What Lens expects before it presses Enter is what the real program draws.
		s, seen = ownWords(t, "text"+wide)
		full := Agent{}.Prompt(s, seen)
		d, why := find(seen.Lines, true)
		if want := row.Blank.Before + squash("2 of them, please, but not on the same wall") + row.Blank.After; why != "" || between(seen, d.part) != want {
			t.Errorf("text%s: %q, it shows\n%s\nand not\n%s", wide, why, between(seen, d.part), want)
		}
		if full.Refusal != typed || full.Blank != (core.Blank{}) {
			t.Errorf("text%s: a row with text in it is offered: %+v, %q", wide, full.Blank, full.Refusal)
		}
	}
}

// Invariant 2: a row is ready only if nothing is in it.
func TestInvariant2OnlyAnEmptyRowIsReady(t *testing.T) {
	t.Parallel()
	change := map[string]func(*core.Seen, *core.Line){
		"the cursor is elsewhere": func(s *core.Seen, _ *core.Line) { s.Cursor.Col++ },
		"no cursor":               func(s *core.Seen, _ *core.Line) { s.Cursor = core.Cell{} },
		"the same words, typed":   func(_ *core.Seen, l *core.Line) { l.Raw = l.Text },
		"another question": func(s *core.Seen, _ *core.Line) {
			s.Before[0].Msg, s.After[0].Msg = "answer: Why? (A · B)", "answer: Why? (A · B)"
		},
		"another program": func(s *core.Seen, _ *core.Line) { s.Before[0].PID, s.After[0].PID = 1, 1 },
	}
	for name, f := range change {
		s, seen := ownWords(t, "row")
		f(&seen, &seen.Lines[seen.Cursor.Row-1])
		if p := (Agent{}).Prompt(s, seen); p.Blank.Ready || p.Refusal == "" {
			t.Errorf("%s: got %+v, %q", name, p.Blank, p.Refusal)
		}
	}
}
