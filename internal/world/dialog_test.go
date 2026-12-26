package world_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/claude"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/rex/rextest"
	"github.com/breferrari/lens/internal/world"
)

// The invented dialog shows the same as the real one after each key, in words and in what the colours mean.
func TestTheDialogBehavesAsCaptured(t *testing.T) {
	t.Parallel()
	const left, right = "\x1b[D", "\x1b[C"
	type step struct{ key, shows string }
	for kind, chains := range map[world.Kind][][]step{
		world.RealSeveral: {
			{{"", "first"}, {right, "second"}, {left, ""}, {"2", "chosen"}, {left, "first-again"}, {"1", ""}, {"1", "third"}, {"3", "own-row"}, {"7 roses", "own-text"}, {"\r", "last"}, {left, "own-again"}, {right, "last"}, {"1", "submitted"}},
			{{right, ""}, {right, ""}, {right, "last-none"}, {left, ""}, {left, ""}, {left, ""}, {"2", "chosen"}, {right, ""}, {right, "last-one"}, {"2", "declined"}},
		},
		world.RealTicks:    {{{"", "many"}, {"2", "many-one"}, {"3", "many-two"}, {"2", "many-less"}, {"2", ""}, {"4", "many-own-row"}, {"roses", "many-own-text"}, {"\r", "many-next"}, {"\r", "many-second"}, {"1", "many-last"}}},
		world.RealReplaced: {{{"", ""}, {"4", ""}, {"only in May", ""}, {"\r", ""}, {left, ""}, {"3", ""}, {"1", ""}, {"1", "note-sent-last"}}},
		world.RealAlone:    {{{"", "alone"}, {"2", "alone-one"}, {"3", "alone-two"}, {right, "alone-submit"}}},
	} {
		for _, chain := range chains {
			w, err := world.New(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer w.Close()
			if err := w.Show("storefront", kind); err != nil {
				t.Fatal(err)
			}
			term := rex.Terminal{Command: filepath.Join(w.Bin, rextest.Name), Env: w.Env()}
			for i, s := range chain {
				if s.key != "" {
					w.Program("storefront").Press(s.key)
				}
				if s.shows == "" {
					continue
				}
				var want core.Seen
				b, err := os.ReadFile(filepath.Join("testdata/claude-code-2.1.357/several-questions", s.shows+".json"))
				if err == nil {
					err = json.Unmarshal(b, &want)
				}
				if err != nil {
					t.Fatal(err)
				}
				panes, err := term.Panes(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				at := slices.IndexFunc(panes, func(p core.Pane) bool { return p.Inside == w.Block("storefront") })
				got, err := term.Look(t.Context(), panes[at].ID, 0)
				if err != nil {
					t.Fatal(err)
				}
				if a, b := core.Clean(dialogLines(got)), core.Clean(dialogLines(want)); a != b {
					t.Errorf("%s, step %d, %s: it shows\n%s\nand the real one\n%s", kind, i, s.shows, a, b)
				}
				p, q := (claude.Agent{}).Prompt(core.Session{PID: panes[at].PIDs[0]}, got), (claude.Agent{}).Prompt(core.Session{PID: want.Before[0].PID}, want)
				p.Seen.Before, p.Seen.After = want.Before, want.After
				if p.ID() != "" && !p.Same(q) || p.Blank.Same(q.Blank) != (q.Blank.Name != "") || p.Blank.Ready != q.Blank.Ready || !slices.Equal(p.Ends, q.Ends) {
					t.Errorf("%s, step %d, %s: Lens reads\n%+v\nand in the capture\n%+v", kind, i, s.shows, p, q)
				}
				if a, b := place(got), place(want); q.Blank.Ready && a != b {
					t.Errorf("%s, %s: the cursor is at %v, want %v", kind, s.shows, a, b)
				}
			}
			if got := w.Typed(); len(got) > 0 {
				t.Errorf("what is pressed in the pane counts as typed: %v", got)
			}
		}
	}
}

var spaces = regexp.MustCompile(` +\n`)

// dialogLines is the dialog on a screen, or what is left of it, without the empty lines below it.
func dialogLines(s core.Seen) string {
	var all []string
	for _, l := range s.Lines {
		all = append(all, l.Text)
	}
	text := spaces.ReplaceAllString(strings.Join(all, "\n")+"\n", "\n")
	if i := strings.Index(text, "⏺ "); i >= 0 {
		return text[i : strings.Index(text[i:], "\n\n")+i]
	}
	text = strings.TrimLeft(strings.TrimSpace(text), "─")         // as wide as the pane was
	return regexp.MustCompile(`\n+`).ReplaceAllString(text, "\n") // how many empty lines there are differs with the height of the page before
}

// place is where the cursor is, from the first line of the dialog on.
func place(s core.Seen) core.Cell {
	top := slices.IndexFunc(s.Lines, func(l core.Line) bool { return strings.HasPrefix(l.Text, "──") })
	return core.Cell{Row: s.Cursor.Row - top, Col: s.Cursor.Col}
}
