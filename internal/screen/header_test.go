package screen

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// busy has something of all that the header counts.
func busy() View {
	ends, says := rests, asks
	ends.Folder, says.ID, says.Name, says.Since = "/away", "e", "cart", now.Add(-5*time.Minute)
	b := board("shop", "", job("A-1", "In Progress", "One", 0, 0), job("A-2", "In Progress", "Two", 0, 0), job("A-3", "To Do", "Three", 0, 0))
	p := withBoards(picture(asks, says, works, ends), b)
	r := core.Repo{Name: "shop", Dir: "/shop"}
	r.Pulls.Set([]core.Pull{
		{Number: 1, Stage: core.Failing, Failing: 1, Checks: 3, Done: 2}, {Number: 2, Stage: core.Ready}, {Number: 3, Stage: core.Ready},
		{Number: 4, Stage: core.Running, Checks: 4, Done: 1}, {Number: 5, Stage: core.Draft},
	}, nil, now)
	r.Trees.Set([]core.Tree{{Folder: "/shop", Branch: "main", Main: true}, {Folder: "/old", Branch: "old"}, {Folder: "/new", Branch: "new"}}, nil, now)
	r.Stands.Set(core.Stands{Trees: map[string]core.Standing{"/old": {Left: core.Past{Number: 9, Merged: true}}}}, nil, now)
	p.Repos = append(p.Repos, r)
	return View{Picture: p, Moves: true}
}

func rowsOf(f *Frame, n int) string {
	return strings.Join(strings.Split(f.String(), "\n")[:n], "\n")
}

// Every count has the sign and the colour of its section, and the third row has what is quiet.
func TestTheHeaderCountsEverySection(t *testing.T) {
	t.Parallel()
	for w, want := range map[int][]string{
		288: {
			"● 2 waiting on you  shop 2 min · cart 5 min",
			"✗ 1 failing  ✓ 2 ready to merge  ◐ 1 with checks running  ◐ 1 session working",
			"○ 1 session finished  ◐ 2 tasks in progress  ○ 1 worktree left over",
			"sessions read 10:00",
		},
		137: {"● 2 waiting on you  shop 2 min · cart 5 min", "◐ 1 with checks running  ◐ 1 session working", "○ 1 worktree left over", "sessions read 10:00"},
		84:  {"● 2 waiting on you  shop 2 min · cart 5 min", "✗ 1 failing  ✓ 2 ready  ◐ 1 running  ◐ 1 working"},
		95:  {"✗ 1 failing  ✓ 2 ready to merge  ◐ 1 running  ◐ 1 working"},
		60:  {"● 2 waiting on you  shop 2 min", "✗ 1  ✓ 2  ◐ 1  ◐ 1", "○ 1 finished  ◐ 2 in progress"},
		47:  {"LENS  ● 2  ✗ 1  ✓ 2  ◐ 1  ◐ 1", " quit"},
		46:  {"LENS  ● 2  ✗ 1  ✓ 2  ◐ 1  ◐ 1", " quit"},
	} {
		f := Draw(busy(), w, 60)
		rows := 3
		if w < 60 {
			rows = 1
		}
		for _, x := range want {
			if !strings.Contains(rowsOf(f, rows), x) {
				t.Errorf("%d columns: %q is not in the header:\n%s", w, x, rowsOf(f, 4))
			}
		}
		for sign, look := range map[string]Color{"✗": bad, "✓": good, "◐": calm} {
			y := min(1, rows-1)
			x := slices.IndexFunc(f.Rows[y], func(c Cell) bool { return c.Text == sign })
			if x < 0 || f.Rows[y][x].FG != look || f.Rows[y][x+2].FG != look {
				t.Errorf("%d columns: %s does not have its colour", w, sign)
			}
		}
	}
}

// The first count has all that waits on the user: sessions, and tasks with a question. The section below is for sessions.
func TestTheHeaderCountsTasksThatWaitToo(t *testing.T) {
	t.Parallel()
	asking := func(id, status string, at time.Time) core.Task {
		k := job(id, status, "One", 0, 2)
		k.Asks = []core.Question{{Text: "May it?", At: at}, {Text: "And that?", At: now.Add(-time.Minute)}}
		return k
	}
	b := board("shop", "", asking("A-1", "In Progress", now.Add(-3*time.Hour)), asking("A-2", "To Do", time.Time{}), job("A-3", "In Progress", "Three", 0, 0))
	b.Tasks[1].Asks = b.Tasks[1].Asks[:1]
	for name, c := range map[string]struct {
		p    core.Picture
		want map[int]string
	}{
		"both": {withBoards(picture(asks, works), b), map[int]string{
			288: "● 3 waiting on you  shop 2 min · A-1 3 h 0 min · A-2\n", 137: "● 3 waiting on you  shop 2 min · A-1 3 h 0 min · A-2\n",
			60: "● 3 waiting on you  shop 2 min\n", 47: "LENS  ● 3  ◐ 1", 46: "LENS  ● 3  ◐ 1",
		}},
		"only tasks": {withBoards(picture(works), b), map[int]string{
			288: "● 2 waiting on you  A-1 3 h 0 min · A-2\n", 137: "● 2 waiting on you  A-1 3 h 0 min · A-2\n", 47: "LENS  ● 2  ◐ 1", 46: "LENS  ● 2  ◐ 1",
		}},
	} {
		for w, want := range c.want {
			f := Draw(View{Picture: c.p}, w, 60)
			if head := rowsOf(f, 1) + "\n"; !strings.Contains(head, want) {
				t.Errorf("%s at %d: no %q in %q", name, w, want, head)
			}
			if name == "only tasks" {
				has(t, f, "✓ Nothing.") // no session
			}
		}
	}
	if head := rowsOf(Draw(View{Picture: withBoards(picture(), b)}, 137, 17), 1); !strings.Contains(head, "2 waiting on you") {
		t.Errorf("in a low pane: %q", head)
	}
	if head := rowsOf(Draw(View{Picture: withBoards(core.Picture{}, b)}, 137, 60), 1); !strings.Contains(head, "could not look yet") {
		t.Errorf("before the first look at the sessions: %q", head)
	}
}

// A sign moves as on its card, and the words beside it stand still.
func TestTheHeaderMovesOnlyItsSigns(t *testing.T) {
	t.Parallel()
	v := busy()
	first, moved := Draw(v, 137, 60), map[string]bool{}
	for v.Beat = range 3 * Beats {
		f := Draw(v, 137, 60)
		for y := range 3 {
			for x := 22; x < f.W; x++ {
				if was := first.Rows[y][x]; was.Text != " " && f.Rows[y][x] != was {
					moved[was.Text] = true
				}
			}
		}
	}
	if len(moved) != 2 || !moved["●"] || !moved["◐"] {
		t.Errorf("these move: %v", moved)
	}
}

func TestAWorkingCountIsWorthALookIfOneOfThemIs(t *testing.T) {
	t.Parallel()
	full := works
	full.ID, full.Full = "f", 95
	seen := func(list ...core.Session) (out []Color) {
		v := View{Picture: picture(list...), Moves: true}
		for v.Beat = range 3 * Beats {
			if c := Draw(v, 137, 60).Rows[1][22].FG; !slices.Contains(out, c) {
				out = append(out, c)
			}
		}
		return out
	}
	if n := len(seen(works)); n != 1 {
		t.Errorf("one that works has %d colours", n)
	}
	if n := len(seen(works, full)); n < 2 {
		t.Error("nothing says that the context of one is almost full")
	}
}

// What is zero, and what nobody knows, is not there.
func TestTheHeaderLeavesOutWhatItDoesNotKnow(t *testing.T) {
	t.Parallel()
	text := rowsOf(Draw(View{Picture: picture()}, 137, 60), 3)
	for _, no := range []string{"0", "failing", "ready", "running", "working", "finished", "progress", "left over", "update"} {
		if strings.Contains(strings.ReplaceAll(text, "10:00", ""), no) {
			t.Errorf("%q is in the header:\n%s", no, text)
		}
	}
	if text := rowsOf(Draw(View{}, 137, 60), 3); !strings.Contains(text, "could not look yet") || strings.Contains(text, "read") {
		t.Errorf("it never looked:\n%s", text)
	}
	never := asks
	never.Since = time.Time{}
	if text := rowsOf(Draw(View{Picture: picture(never)}, 137, 60), 1); !strings.Contains(text, "you  shop") || strings.Contains(text, "min") {
		t.Errorf("nobody knows since when it waits:\n%s", text)
	}
}

// Whatever there is to say, the button that quits stays, and no number is cut.
func TestTheHeaderGivesWayToTheButton(t *testing.T) {
	t.Parallel()
	v := busy()
	v.Picture.Sessions.Value[0].Name = strings.Repeat("long", 60)
	for w := noChip; w <= 160; w++ {
		f := Draw(v, w, 60)
		rows, y := 3, 1
		if w < 60 {
			rows, y = 1, 0
		}
		if row := strings.Split(f.String(), "\n")[y]; !strings.HasSuffix(row, " quit") {
			t.Errorf("%d columns: no button in %q", w, row)
		}
		head := rowsOf(f, rows)
		if w < 60 && strings.Contains(head, "…") || rows == 3 && !strings.Contains(head, "2 min") {
			t.Errorf("%d columns: something is cut:\n%s", w, head)
		}
	}
	v.Picture.Sessions.Value = v.Picture.Sessions.Value[2:]
	for _, w := range []int{46, 47} { // the line below the heading says that nothing waits
		if head := rowsOf(Draw(v, w, 60), 1); !strings.Contains(head, "✗ 1  ✓ 2  ◐ 1  ◐ 1") {
			t.Errorf("%d columns: %s", w, head)
		}
	}
	has(t, Draw(View{Picture: picture(works)}, 46, 60), "nothing waiting  ◐ 1")
}

// Below 18 rows it is as it was.
func TestTheHeaderOfALowPaneHasOnlyWhoWaits(t *testing.T) {
	t.Parallel()
	for _, w := range []int{46, 137} {
		if head := rowsOf(Draw(busy(), w, 17), 1); !strings.Contains(head, "LENS  2 waiting on you ") || strings.ContainsAny(head, "●✗✓◐◐") {
			t.Errorf("%d columns: %s", w, head)
		}
	}
}
