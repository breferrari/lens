package screen

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// shown is a session with a worktree, a task and a pull request of its own.
func shown(s core.Session, changed int, stage core.Stage) core.Picture {
	s.ID, s.Name, s.Folder = "s", "shop-api", "/shop-api.cart"
	r := repo("shop-api", core.Pull{Number: 42, Title: "Keep the cart", Stage: stage, Branch: "cart"})
	r.Trees.Set([]core.Tree{{Folder: "/shop-api", Branch: "main", Main: true}, {Folder: "/shop-api.cart", Branch: "cart", Changed: changed}}, nil, now)
	p := picture(s)
	p.Repos = []core.Repo{r}
	return p
}

// card is the rows of the first card of a session.
func card(t *testing.T, f *Frame, id string) (rows []string, first Tap) {
	t.Helper()
	i := slices.IndexFunc(f.Taps, func(a Tap) bool { return a.Do == Action{Kind: OpenSession, Session: id} })
	if i < 0 {
		t.Fatalf("there is no card:\n%s", f)
	}
	first = f.Taps[i]
	for _, l := range strings.Split(f.String(), "\n")[first.Y+1 : first.Y+first.H-1] {
		if r := []rune(l); len(r) > first.X+first.W { // the card beside it
			l = string(r[:first.X+first.W])
		}
		rows = append(rows, l)
	}
	return rows, first
}

func TestTheCardOfASession(t *testing.T) {
	t.Parallel()
	ago := func(m int) time.Time { return now.Add(-time.Duration(m) * time.Minute) }
	works := core.Session{State: core.Working, Since: ago(12), Began: ago(12), Last: "The search is quicker now."}
	with := func(s core.Session, change func(*core.Session)) core.Session { change(&s); return s }
	for name, c := range map[string]struct {
		s       core.Session
		changed int
		stage   core.Stage
		sign    string
		edge    Color
		has     []string
		not     []string
	}{
		"works": {with(works, func(s *core.Session) { s.Now, s.Agents, s.Full = "Running the tests", 3, 41 }), 2, core.Running, "◐", calm,
			[]string{"working 12 min", "context 41%", "Running the tests · 3 agents", "The search is quicker now.", " ◐ #42 ", "open ›"}, []string{"last prompt", "not committed"}},
		"one agent":             {with(works, func(s *core.Session) { s.Now, s.Agents = "Waiting", 1 }), 0, core.Ready, "◐", calm, []string{"Waiting · 1 agent ", " ✓ #42 "}, []string{"agents", "context"}},
		"only an agent":         {with(works, func(s *core.Session) { s.Agents = 1 }), 0, core.Ready, "◐", calm, []string{"  1 agent "}, []string{"· 1 agent"}},
		"began by itself":       {with(works, func(s *core.Session) { s.Since = ago(200) }), 0, core.Failing, "◐", calm, []string{"working 12 min", "last prompt 3 h 20 min ago", " ✗ #42 "}, nil},
		"nobody knows how long": {with(works, func(s *core.Session) { s.Began = time.Time{} }), 0, core.Draft, "◐", calm, []string{"working", "last prompt 12 min ago", " ○ #42 "}, []string{"working 12"}},
		"asks":                  {core.Session{State: core.Asking, Want: "has a question", Since: ago(2), Full: 80}, 1, core.Ready, "●", warm, []string{"has a question", "waits 2 min", "context 80%", "answer ›"}, []string{"not committed", "open ›"}},
		"asked in words":        {core.Session{State: core.AtRest, Since: ago(2), Last: "All done.\n\nShall I merge it?"}, 0, core.Ready, "●", warm, []string{"asked you something", "waits 2 min", "Shall I merge it?", "answer ›"}, nil},
		"finished":              {core.Session{State: core.AtRest, Since: ago(14), Last: "Done.", Full: 93}, 3, core.Ready, "○", quiet, []string{"finished 14 min ago", "context 93%", "Done.", "3 changed, not committed", "open ›"}, nil},
		"finished, all kept":    {core.Session{State: core.AtRest, Since: ago(14), Last: "Done."}, 0, core.Ready, "○", quiet, []string{"finished 14 min ago"}, []string{"committed", "context", "%"}},
		"not known":             {core.Session{}, 0, core.Ready, "○", quiet, []string{"not known what it does", "open ›"}, []string{" ago", " min"}},
	} {
		for _, w := range []int{46, 95, 137, 288} {
			f := Draw(View{Picture: shown(c.s, c.changed, c.stage)}, w, 60)
			rows, at := card(t, f, "s")
			text := strings.Join(rows, "\n")
			for _, x := range c.has {
				if !strings.Contains(text, x) {
					t.Errorf("%s at %d: there is no %q:\n%s", name, w, x, text)
				}
			}
			for _, x := range append(c.not, "…") {
				if strings.Contains(text, x) {
					t.Errorf("%s at %d: there is %q:\n%s", name, w, x, text)
				}
			}
			for i, l := range rows {
				begin := "┃   "
				if i == 0 {
					begin = "┃ " + c.sign + " shop-api"
				}
				if !strings.HasPrefix(strings.TrimPrefix(l, " "), begin) || f.Rows[at.Y+1+i][at.X].FG != c.edge {
					t.Errorf("%s at %d: row %d is not in line, or has another edge:\n%s", name, w, i, text)
				}
			}
			if w == 46 { // on a phone
				if i := slices.IndexFunc(rows, func(l string) bool { return strings.Contains(l, "#42") }); i < 0 || strings.Contains(rows[i], "answers") || strings.Contains(rows[i], "committed") {
					t.Errorf("%s: the chips have no row of their own:\n%s", name, text)
				}
			}
		}
	}
}

func TestHowFullAContextIsHasAColour(t *testing.T) {
	t.Parallel()
	for full, want := range map[int]Color{1: quiet, 74: quiet, 75: warn, 89: warn, 90: bad, 100: bad} {
		f := Draw(View{Picture: shown(core.Session{State: core.AtRest, Since: now, Full: full}, 0, core.Ready)}, 95, 60)
		for y, l := range strings.Split(f.String(), "\n") {
			if before, _, ok := strings.Cut(l, "context "); ok {
				if got := f.Rows[y][len([]rune(before))].FG; got != want {
					t.Errorf("%d%%: got %+v, want %+v", full, got, want)
				}
			}
		}
	}
}

func TestACardSaysHowManyAnswersThereAre(t *testing.T) {
	t.Parallel()
	v := asking()
	rows, _ := card(t, Draw(View{Picture: v.Picture}, 46, 60), "a")
	if text := strings.Join(rows, "\n"); !strings.Contains(text, "3 answers") {
		t.Errorf("got\n%s", text)
	}
	q := v.Picture.Prompts["a"]
	q.Refusal = "it is not certain"
	v.Picture.Prompts["a"] = q
	rows, _ = card(t, Draw(View{Picture: v.Picture}, 46, 60), "a")
	if text := strings.Join(rows, "\n"); strings.Contains(text, "3 answers") {
		t.Errorf("they cannot be given here, but it says\n%s", text)
	}
}

func TestTheOrderOfTheSessions(t *testing.T) {
	t.Parallel()
	list := core.Place([]core.Session{{ID: "1", Name: "a", State: core.AtRest}, {ID: "2", Name: "b"}, {ID: "3", Name: "c", State: core.Working}, {ID: "4", Name: "d", State: core.Asking}, {ID: "5", Name: "e", State: core.Working}}, nil, nil)
	for _, w := range []int{46, 137, 288} {
		var got string
		for _, a := range Draw(View{Picture: picture(list...)}, w, 80).Taps {
			got += a.Do.Session
		}
		if got != "43512" {
			t.Errorf("at %d columns: got %s", w, got)
		}
	}
}

// What works and is worth a look breathes more slowly than what waits on the user, and the edge of the card stays as it is.
func TestTheSignOfWhatWaitsBreathesFaster(t *testing.T) {
	t.Parallel()
	p := picture(core.Session{ID: "w", Name: "a", State: core.Asking, Since: now}, core.Session{ID: "b", Name: "b", State: core.Working, Since: now, Full: 92})
	breaths := func(id string) (n int) {
		was, up := -1, false
		for beat := range 12 * Beats {
			f := Draw(View{Picture: p, Beat: beat, Moves: true}, 46, 60)
			_, at := card(t, f, id)
			c := f.Rows[at.Y+1][at.X+2]
			light := int(c.FG.R) + int(c.FG.G) + int(c.FG.B)
			if was >= 0 && light != was {
				if up && light < was {
					n++
				}
				up = light > was
			}
			was = light
		}
		return n
	}
	if works, waits := breaths("b"), breaths("w"); works != 5 || waits != 10 {
		t.Errorf("in 12 seconds one that works breathes %d times and one that waits %d times", works, waits)
	}
}

// On a phone the button stands beside the last line, and has a row of its own only when that one is too long.
func TestTheButtonIsBesideTheLastLine(t *testing.T) {
	t.Parallel()
	said := func(last string) core.Session {
		return core.Session{ID: "s", Name: "shop", State: core.AtRest, Since: now, Last: last}
	}
	for name, c := range map[string]struct {
		p    core.Picture
		want string
		rows int
	}{
		"one row":     {picture(said("Done.")), "Done.", 2},
		"two rows":    {picture(said("The prices have two decimals everywhere now.")), "now.", 3},
		"no room":     {picture(said("The prices have two decimals now yes")), "", 3},
		"chips":       {shown(said("Done."), 0, core.Ready), "#42", 3},
		"uncommitted": {shown(said("Done."), 3, core.Ready), "3 changed", 4},
		"no words":    {picture(said("")), "finished", 1},
	} {
		rows, _ := card(t, Draw(View{Picture: c.p}, 46, 60), "s")
		if end := rows[len(rows)-1]; len(rows) != c.rows || !strings.Contains(end, "open ›") || !strings.Contains(end, c.want) {
			t.Errorf("%s: got\n%s", name, strings.Join(rows, "\n"))
		}
	}
}

// What a card says begins below its title, also when the card beside it is taller.
func TestTheTextOfALowCardIsBelowItsTitle(t *testing.T) {
	t.Parallel()
	tall := core.Session{ID: "1", Name: "a", State: core.AtRest, Since: now, Last: strings.Repeat("All pictures are smaller now. ", 6)}
	low := core.Session{ID: "2", Name: "b", State: core.AtRest, Since: now, Last: "Done."}
	rows, _ := card(t, Draw(View{Picture: picture(tall, low)}, 137, 60), "2")
	if len(rows) < 3 || !strings.Contains(rows[1], "Done.") || !strings.Contains(rows[len(rows)-1], "open ›") {
		t.Errorf("got\n%s", strings.Join(rows, "\n"))
	}
}

// How full the context is stands on the second row, whether something stands before it or not and however wide the card is.
func TestTheContextIsOnTheSecondRow(t *testing.T) {
	t.Parallel()
	for _, w := range []int{46, 47, 137, 288} {
		for name, since := range map[string]time.Time{"with its last prompt": now.Add(-3 * time.Hour), "without": now.Add(-12 * time.Minute)} {
			x := core.Session{ID: "a", Name: "shop", State: core.Working, Since: since, Began: now.Add(-12 * time.Minute), Full: 78}
			rows := strings.Split(Draw(View{Picture: picture(x)}, w, 60).String(), "\n")
			y := slices.IndexFunc(rows, func(l string) bool { return strings.Contains(l, "◐ shop") })
			if y < 0 || strings.Contains(rows[y], "context") || !strings.Contains(rows[y+1], "context 78%") {
				t.Errorf("%s at %d columns:\n%s", name, w, strings.Join(rows, "\n"))
			}
		}
	}
}

// A reply that goes on after an empty line, as a list too, fills the rows of the card: no row is empty while text follows.
func TestTheRowsOfACardCarryTheTextThatFollows(t *testing.T) {
	t.Parallel()
	tall := core.Session{ID: "1", Name: strings.Repeat("a long name of a session ", 9), State: core.AtRest, Since: now, Last: "Done."}
	list := core.Session{ID: "2", Name: "b", State: core.AtRest, Since: now, Last: "Two rules, in this order:\n\n1. The first one.\n2. The second one.\n\n- and a dash\n* and a star\n\nThe end."}
	rows, _ := card(t, Draw(View{Picture: picture(tall, list)}, 137, 60), "2")
	got := strings.Join(rows, "\n")
	for _, x := range []string{"Two rules, in this order:", "1. The first one.", "2. The second one.", "- and a dash"} {
		if !strings.Contains(got, x) {
			t.Errorf("there is no %q:\n%s", x, got)
		}
	}
	for i, r := range rows[1 : len(rows)-1] {
		if strings.TrimSpace(strings.Trim(r, "│┃ ")) == "" {
			t.Errorf("row %d is empty while text follows:\n%s", i+1, got)
		}
	}

	// Alone it has its two rows, and each line of the reply begins a row. A star is a dash.
	list.Last = "Two rules:\n\n* The first one.\n* The second one."
	rows, _ = card(t, Draw(View{Picture: picture(list)}, 46, 60), "2")
	if got := strings.Join(rows, "\n"); !strings.Contains(rows[1], "Two rules:") || !strings.Contains(rows[2], "- The first one.") || strings.Contains(got, "second") {
		t.Errorf("got\n%s", got)
	}
}
