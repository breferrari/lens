package screen

import (
	"slices"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
)

// train is a project with a task that waits on the user, and one that does not.
func train(question string) core.Board {
	ask := job("WEB-15", "In Progress", "Load it at once", 0, 2)
	ask.Asks = []core.Question{{Text: question, At: now}}
	return board("web", "x", job("WEB-12", "In Progress", "Keep the basket", 0, 1), ask)
}

// section is the rows of Home under "WAITING ON YOU", with its heading, and the row of that.
func section(t *testing.T, f *Frame) (rows []string, top int) {
	t.Helper()
	all := strings.Split(f.String(), "\n")
	top = slices.IndexFunc(all, func(l string) bool { return strings.Contains(l, "WAITING ON YOU") })
	if top < 0 {
		t.Fatalf("there is no section:\n%s", f)
	}
	for _, l := range all[top:] {
		if strings.TrimSpace(l) == "" {
			break
		}
		rows = append(rows, strings.TrimRight(l, " "))
	}
	return rows, top
}

func TestATaskThatWaitsHasALine(t *testing.T) {
	t.Parallel()
	const short, long = "May the page leave out the pictures on a train?", "May the page leave out the pictures on a train, or do people miss them?"
	for _, c := range []struct {
		w        int
		question string
		want     []string // without the room before the button
	}{
		{46, short, []string{"  WEB-15 asks: May the page leave out the", "    pictures on a train? answer ›"}},
		{47, short, []string{"  WEB-15 asks: May the page leave out the", "    pictures on a train? answer ›"}},
		{47, long, []string{"  WEB-15 asks: May the page leave out the", "    pictures on a train, or do peop… answer ›"}},
		{137, short, []string{"  WEB-15 asks: " + short + " answer ›"}},
		{137, long, []string{"  WEB-15 asks: " + long + " answer ›"}},
		{288, "First\nand " + long, []string{"  WEB-15 asks: First and " + long + " answer ›"}},
	} {
		b := train(c.question)
		f := Draw(View{Picture: withBoards(picture(asks, works), b)}, c.w, 90)
		rows, top := section(t, f)
		if !strings.Contains(rows[0], "WAITING ON YOU 2 ") {
			t.Errorf("%d columns: a session and a task wait, and the heading is %q", c.w, rows[0])
		}
		n := len(rows) - len(c.want)
		if n < 2 || !strings.HasPrefix(rows[n-1], " ╰") {
			t.Fatalf("%d columns: the line is not right under the card of the session:\n%s", c.w, strings.Join(rows, "\n"))
		}
		for i, want := range c.want {
			got := rows[n+i]
			if before, ok := strings.CutSuffix(got, "answer ›"); ok {
				if Width(got) != c.w-2 {
					t.Errorf("%d columns: the button is not at the right: %q", c.w, got)
				}
				got = strings.TrimRight(before, " ") + " answer ›"
			}
			if got != want {
				t.Errorf("%d columns: got %q, want %q", c.w, got, want)
			}
			for x := 1; x < c.w-1; x++ { // all of it
				if a := f.At(x, top+n+i); a == nil || a.Do != openTask(b, b.Tasks[1]) {
					t.Fatalf("%d columns: a tap on column %d of row %d does %+v", c.w, x, i, a)
				}
			}
		}
	}
}

// Whatever fits in two rows is there whole, at any width.
func TestTheLineOfATaskCutsNothingThatFits(t *testing.T) {
	t.Parallel()
	const question = "May the page leave out the pictures on a train?"
	for w := 40; w <= 137; w++ {
		rows, _ := section(t, Draw(View{Picture: withBoards(picture(), train(question))}, w, 90))
		text := strings.Join(strings.Fields(strings.Join(rows[1:], " ")), " ")
		if len(rows) > 3 || text != "WEB-15 asks: "+question+" answer ›" {
			t.Errorf("%d columns:\n%s", w, strings.Join(rows, "\n"))
		}
	}
}

// "Nothing" stands only when neither a session nor a task waits, and the numbers agree.
func TestNothingWaitsOnlyWithoutTasksToo(t *testing.T) {
	t.Parallel()
	quiet := board("web", "x", job("WEB-12", "In Progress", "Keep the basket", 0, 1))
	for _, w := range []int{46, 47, 137, 288} {
		rows, _ := section(t, Draw(View{Picture: withBoards(picture(works), quiet)}, w, 90))
		if len(rows) != 2 || !strings.Contains(rows[1], "✓ Nothing. Questions and prompts") {
			t.Errorf("%d columns, nothing waits:\n%s", w, strings.Join(rows, "\n"))
		}
		f := Draw(View{Picture: withBoards(picture(works), train("May it?"))}, w, 90)
		rows, _ = section(t, f)
		if len(rows) != 2 || !strings.Contains(rows[0], "WAITING ON YOU 1 ") || strings.Contains(f.String(), "Nothing.") {
			t.Errorf("%d columns, a task waits:\n%s", w, f)
		}
		has(t, f, "● 1", "WAITS ON YOU  1") // the header, and its place under Tasks
	}
}

// A pane of a few rows has one row for each that waits, and a task is one of them.
func TestALowPaneNamesTheTaskThatWaits(t *testing.T) {
	t.Parallel()
	b := train("May it?")
	f := Draw(View{Picture: withBoards(picture(works), b)}, 47, 14)
	if has(t, f, "● WEB-15 asks: May it?"); strings.Contains(f.String(), "Nothing.") {
		t.Errorf("it says that nothing waits:\n%s", f)
	}
	if got := does1(t, f, "WEB-15 asks"); got != openTask(b, b.Tasks[1]) {
		t.Errorf("a tap does %+v", got)
	}
}

// The number on the button Home is that of the sessions.
func TestTheButtonHomeCountsSessionsOnly(t *testing.T) {
	t.Parallel()
	for name, x := range map[string]core.Picture{"no task": picture(asks), "a task": withBoards(picture(asks), train("May it?"))} {
		v := View{Picture: x, Home: "/h", Back: true}
		v.Doc = &core.Document{Title: "a page"}
		f := Draw(v, 47, 40)
		all := strings.Split(f.String(), "\n")
		if bar := strings.Join(all[len(all)-4:], "\n"); !strings.Contains(bar, "Home") || !strings.Contains(bar, "1") || strings.Contains(bar, "2") {
			t.Errorf("%s: the bar is\n%s", name, bar)
		}
	}
}

func TestTheLineOfATaskNeverBreaks(t *testing.T) {
	t.Parallel()
	b := train("日本🙂 " + strings.Repeat("長い", 40) + "\x1b[2J")
	for w := 10; w <= 120; w++ {
		for _, h := range []int{5, 14, 40} {
			f := Draw(View{Picture: withBoards(picture(asks), b)}, w, h)
			for y, r := range f.Rows {
				n := 0
				for _, c := range r {
					n += Width(c.Text)
				}
				if n != w {
					t.Fatalf("at %d×%d row %d is %d wide", w, h, y, n)
				}
			}
		}
	}
}
