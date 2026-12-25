package screen

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

func say1(text string) core.Paragraph { return core.Paragraph{Spans: []core.Span{{Text: text}}} }

// briefly is the page of WEB-12, which has all that a task can have: a session, a pull request, tasks that it needs
// first, lists and text. Its status changed two days ago.
func briefly(change func(*core.Task, *core.Session)) View {
	k := job("WEB-12", "In Progress", "Show delivery dates at checkout", 5, 7)
	k.Priority, k.Milestone, k.Parent, k.Labels, k.Assignees = "high", "m-4", "WEB-10", []string{"checkout", "carrier"}, []string{"@ada"}
	k.Needs, k.Path = []string{"WEB-2", "WEB-15"}, "/web/backlog/tasks/web-12 - x.md"
	k.Finishing = []core.Check{{Number: 1, Text: "All checks pass", Checked: true}, {Number: 2, Text: "It is merged"}}
	k.Created, k.Moved, k.Updated = now.Add(-120*time.Hour), now.Add(-48*time.Hour), now.Add(-20*time.Minute)
	x := works
	x.Folder, x.Now = "/work", "Writing the help page"
	if change != nil {
		change(&k, &x)
	}
	first := job("WEB-2", "Done", "Answer quickly", 1, 1)
	first.Moved = now.Add(-30 * time.Hour)
	b := board("web", "web-12-dates", first, k, job("WEB-15", "To Do", "Store an answer", 0, 1))
	b.Away = []string{"WEB-3"}
	p := withBoards(picture(x), b)
	r := repo("web", core.Pull{Ref: core.Ref{Kind: core.RefIssue, Name: "acme/web#87"}, Number: 87, Title: "Show dates", Stage: core.Running, Checks: 9, Done: 6, Branch: "web-12-dates"})
	r.Trees.Set([]core.Tree{{Folder: "/web", Branch: "main", Main: true}, {Folder: "/web.x", Branch: "web-12-dates"}}, nil, now)
	p.Repos = []core.Repo{r}
	k, _ = b.Task("WEB-12")
	brief := core.Brief{Text: []core.Paragraph{say1("Description"), say1("People ask when it comes."), say1("Plan"), say1("Ask the carrier")}}
	for _, c := range k.Criteria {
		brief.Criteria = append(brief.Criteria, say1(c.Text))
	}
	for _, c := range k.Finishing {
		brief.Finishing = append(brief.Finishing, say1(c.Text))
	}
	return View{Picture: p, Can: core.Abilities{core.Focus: ""}, Back: true, Doc: &core.Document{
		Title: k.Title, Sub: "WEB-12 · In Progress · high · web", Board: &b, Task: &k, Brief: &brief, Text: []core.Paragraph{say1("waits for WEB-15 Store an answer"), say1("All of it")}}}
}

func asksYou(k *core.Task, _ *core.Session) {
	k.Asks = []core.Question{{Text: "Should a pickup point show a day too, or only home delivery?", By: "@sam", At: now.Add(-20 * time.Minute)}, {Text: "And on a Sunday?"}}
}

var briefWidths = []int{46, 47, 137, 288}

// inOrder wants these on the screen, one after the other.
func inOrder(t *testing.T, f *Frame, want ...string) {
	t.Helper()
	text, at := f.String(), 0
	for _, x := range want {
		i := strings.Index(text[at:], x)
		if i < 0 {
			t.Fatalf("at %d columns there is no %q, or not at its place:\n%s", f.W, x, text)
		}
		at += i + len(x)
	}
}

func TestTheHeadOfATask(t *testing.T) {
	t.Parallel()
	for _, w := range briefWidths {
		f := Draw(briefly(nil), w, 120)
		inOrder(t, f, "┃ ◐ WEB-12 Show delivery", "┃   web · high priority", "board ›", "╰")
		has(t, f, " in progress 2 d ", "milestone m-4", "checkout, carrier", "given to @ada", "part of WEB-10")
		if got := does1(t, f, "WEB-12 Show"); got.Kind != OpenBoard {
			t.Errorf("the head does %+v", got)
		}
		f = Draw(briefly(func(k *core.Task, x *core.Session) { asksYou(k, x); k.Asks = k.Asks[:1] }), w, 120)
		has(t, f, "┃ ● WEB-12", " waits on you 20 min ", "web · in progress 2 d") // where it stands is not lost
		f = Draw(briefly(func(k *core.Task, _ *core.Session) { k.Status = "Done" }), w, 120)
		has(t, f, "┃ ✓ WEB-12", " done 2 d ago ")
		f = Draw(briefly(func(k *core.Task, _ *core.Session) {
			k.Status, k.Priority, k.Milestone, k.Parent, k.Labels, k.Assignees = "Ready for QA", "", "", "", nil, nil
		}), w, 120)
		has(t, f, " Ready for QA ")
		for _, not := range []string{"priority", "milestone", "given", "part of", " · board"} {
			if strings.Contains(f.String(), not) {
				t.Errorf("it says %q of a task that has none:\n%s", not, f)
			}
		}
	}
}

// FR-002: Lens cannot write the answer, so nothing here says that it does.
func TestAQuestionOfATaskIsInABox(t *testing.T) {
	t.Parallel()
	for _, w := range briefWidths {
		f := Draw(briefly(asksYou), w, 120)
		inOrder(t, f, "IT ASKS YOU", "Should a pickup point", "asked by @sam 20 min ago", "And on a Sunday?", "SESSION")
		if strings.Count(f.String(), "asked") != 1 {
			t.Errorf("it says when or by whom of a question that does not:\n%s", f)
		}
		y := slices.IndexFunc(strings.Split(f.String(), "\n"), func(l string) bool { return strings.Contains(l, "IT ASKS YOU") })
		if f.Rows[y][1].FG != warm || f.Rows[y][w-2].FG != warm {
			t.Errorf("its edge is not yellow")
		}
		for _, text := range []string{"IT ASKS YOU", "Should a pickup", "And on a Sunday"} {
			if got := does1(t, f, text); got != (Action{}) {
				t.Errorf("the box does %+v", got)
			}
		}
		for _, v := range []View{briefly(nil), briefly(func(k *core.Task, x *core.Session) { asksYou(k, x); k.Status = "Done" })} {
			if f := Draw(v, w, 120); strings.Contains(f.String(), "IT ASKS YOU") || strings.Contains(f.String(), "waits on you") {
				t.Errorf("it asks nothing any more:\n%s", f)
			}
		}
	}
}

func TestTheTilesOfATask(t *testing.T) {
	t.Parallel()
	all := func(k *core.Task, _ *core.Session) { k.Needs = []string{"WEB-2", "WEB-15", "WEB-3", "WEB-9"} }
	for _, w := range briefWidths {
		v := briefly(all)
		f := Draw(v, w, 120)
		b := *v.Doc.Board
		first, _ := b.Task("WEB-2")
		second, _ := b.Task("WEB-15")
		has(t, f, "◐ docs", "Writing the help page", "◌ #87 Show dates", "6 of 9", "✓ WEB-2 Answer quickly", "○ WEB-15 Store an answer", "still holds this task", "WEB-3", "off the board", "WEB-9", "not read")
		if n := strings.Count(f.String(), "NEEDS FIRST"); n != 4 {
			t.Errorf("%d tiles for 4 tasks:\n%s", n, f)
		}
		for text, want := range map[string]Action{
			"◐ docs": {Kind: OpenSession, Session: works.ID}, "◌ #87": {Kind: OpenRef, Ref: core.Ref{Kind: core.RefIssue, Name: "acme/web#87"}},
			"✓ WEB-2": openTask(b, first), "○ WEB-15": openTask(b, second), "WEB-3": {}, "WEB-9": {},
		} {
			if got := does1(t, f, text); got != want {
				t.Errorf("at %d columns %q does %+v, want %+v", w, text, got, want)
			}
		}
		for _, x := range f.Taps {
			if x.H < 3 && !x.Bar && !x.Text {
				t.Errorf("%+v is not of full height", x)
			}
			if n := len(slices.DeleteFunc(slices.Clone(f.Taps), func(o Tap) bool { return o.Do != x.Do })); n != 1 {
				t.Errorf("%+v is offered %d times:\n%s", x.Do, n, f)
			}
		}
		f = Draw(briefly(func(k *core.Task, _ *core.Session) { k.Needs = []string{"WEB-2"} }), w, 120)
		has(t, f, "nothing holds this task")
		f = Draw(briefly(func(k *core.Task, _ *core.Session) { k.Status = "Done" }), w, 120) // so nothing can hold it
		if strings.Contains(f.String(), "hold") {
			t.Errorf("something holds a task that is done:\n%s", f)
		}
		v = briefly(func(k *core.Task, x *core.Session) { k.Needs, x.Folder = nil, "/elsewhere" })
		v.Picture.Repos = nil
		f = Draw(v, w, 120)
		for _, not := range []string{"SESSION", "PULL REQUEST", "NEEDS FIRST"} {
			if strings.Contains(f.String(), not) {
				t.Errorf("there is a tile %q for nothing:\n%s", not, f)
			}
		}
	}
	// The way to the pane, where the terminal can show it.
	v := briefly(nil)
	v.Picture.Sessions.Value[0].Pane = "p"
	if got := does1(t, Draw(v, 137, 60), "◐ docs"); got != (Action{Kind: GoToPane, Session: works.ID}) {
		t.Errorf("the session does %+v", got)
	}
}

func TestTheCriteriaOfATask(t *testing.T) {
	t.Parallel()
	for _, w := range briefWidths {
		f := Draw(briefly(nil), w, 120)
		inOrder(t, f, "CRITERIA", "5 of 7 checked", "▄", "✓ Criterion 1", "✓ Criterion 5", "○ Criterion 6", "next", "○ Criterion 7", "DONE MEANS", "1 of 2", "✓ All checks pass", "○ It is merged")
		rows := strings.Split(f.String(), "\n")
		at := func(text string) (x, y int) {
			y = slices.IndexFunc(rows, func(l string) bool { return strings.Contains(l, text) })
			return len([]rune(rows[y][:strings.Index(rows[y], text)])), y
		}
		x, y := at("CRITERIA")
		tx, ty := at("Description")
		if w >= 110 && (y != ty || x < w/2-2 || tx != 2) || w < 110 && (y > ty || x != tx) {
			t.Errorf("at %d columns the criteria are at %d, %d, and the text at %d, %d:\n%s", w, x, y, tx, ty, f)
		}
		pieces := map[Color]int{}
		for _, c := range f.Rows[y+1][x:] {
			if c.Text == "▄" {
				pieces[c.FG]++
			}
		}
		if pieces[calm]*2 != pieces[track]*5 || pieces[calm] < 5 {
			t.Errorf("the pieces of the bar are %v", pieces)
		}
		for text, want := range map[string]Style{"Criterion 5": {FG: softer}, "Criterion 6": {FG: textFG, Bold: true}, "Criterion 7": {FG: quiet}, "It is merged": {FG: quiet}} {
			if x, y := at(text); f.Rows[y][x].Style != want {
				t.Errorf("%q looks like %+v, want %+v", text, f.Rows[y][x].Style, want)
			}
		}
		// When all are met the gaps close, and nothing is next.
		v := briefly(func(k *core.Task, _ *core.Session) {
			for i := range k.Criteria {
				k.Criteria[i].Checked = true
			}
		})
		f = Draw(v, w, 120)
		has(t, f, "all 7 checked")
		rows = strings.Split(f.String(), "\n")
		x, y = at("CRITERIA")
		if bar := strings.Fields(string([]rune(rows[y+1])[x:])); len(bar) != 1 || f.Rows[y+1][x].FG != good || strings.Contains(f.String(), "next") {
			t.Errorf("not all of the bar is green, or something is next:\n%s", f)
		}
		// A task without lists has no names for them, and its text is there.
		v = briefly(func(k *core.Task, _ *core.Session) { k.Criteria, k.Finishing = nil, nil })
		f = Draw(v, w, 120)
		has(t, f, "People ask when it comes.")
		if strings.Contains(f.String(), "CRITERIA") || strings.Contains(f.String(), "DONE MEANS") {
			t.Errorf("it names a list that is not there:\n%s", f)
		}
	}
}

// FR-014: when a criterion is met, what stands below it stays where it is, also if its text is as long as a row.
func TestAMetCriterionMovesNothing(t *testing.T) {
	t.Parallel()
	for _, w := range briefWidths {
		for long := 1; long < 60; long++ {
			at := -1
			for met := range 3 {
				f := Draw(briefly(func(k *core.Task, _ *core.Session) {
					k.Criteria = k.Criteria[:2]
					for i := range k.Criteria {
						k.Criteria[i] = core.Check{Number: i + 1, Text: strings.Repeat("ab ", long), Checked: i < met}
					}
				}), w, 120)
				y := slices.IndexFunc(strings.Split(f.String(), "\n"), func(l string) bool { return strings.Contains(l, "DONE MEANS") })
				if at >= 0 && y != at {
					t.Fatalf("at %d columns it moved from row %d to %d:\n%s", w, at, y, f)
				}
				at = y
			}
		}
	}
}

func TestTheEndOfATask(t *testing.T) {
	t.Parallel()
	for _, w := range briefWidths {
		f := Draw(briefly(nil), w, 120)
		inOrder(t, f, "Description", "People ask when it comes.", "Ask the carrier", "made 5 d ago", "moved to in progress 2 d ago", "text changed 20 min ago", "Open its file")
		if got := does1(t, f, "Open its file"); got != (Action{Kind: OpenRef, Ref: core.Ref{Kind: core.RefFile, Name: "/web/backlog/tasks/web-12 - x.md"}}) {
			t.Errorf("the button does %+v", got)
		}
		v := briefly(nil)
		at := tapFor(Draw(v, w, 40), OpenRef, "").Y
		v.Scroll = 5
		if y := slices.IndexFunc(Draw(v, w, 40).Taps, func(x Tap) bool { return x.Bar && x.Do.Ref.Kind == core.RefFile }); y < 0 || at < 0 {
			t.Error("the button does not stay")
		}
		for name, c := range map[string]struct {
			change func(*core.Task, *core.Session)
			want   string
			not    []string
		}{
			"never moved": {func(k *core.Task, _ *core.Session) { k.Moved, k.Updated = k.Created, k.Created }, "made 5 d ago", []string{"moved", "changed"}},
			"one time":    {func(k *core.Task, _ *core.Session) { k.Updated = k.Moved }, "changed 2 d ago", []string{"moved", "text changed"}}, // it does not say of what
			"put back":    {func(k *core.Task, _ *core.Session) { k.Status = "To Do" }, "moved to “to do” 2 d ago", nil},
			"no times": {func(k *core.Task, _ *core.Session) {
				k.Created, k.Moved, k.Updated = time.Time{}, time.Time{}, time.Time{}
			}, "in progress", []string{"made", "moved", "changed"}},
			"no file": {func(k *core.Task, _ *core.Session) { k.Path = "" }, "made 5 d ago", []string{"Open its file"}},
		} {
			f := Draw(briefly(c.change), w, 120)
			has(t, f, c.want)
			for _, not := range c.not {
				if strings.Contains(f.String(), not) {
					t.Errorf("%s: it says %q:\n%s", name, not, f)
				}
			}
		}
	}
}

// Whatever a task says, all of it can be read at every width, and what failed stands first.
func TestNothingOfATaskIsCut(t *testing.T) {
	t.Parallel()
	v := briefly(func(k *core.Task, x *core.Session) {
		asksYou(k, x)
		k.Title = strings.TrimSpace(strings.Repeat("a long title ", 9)) + " END1"
		k.Labels = []string{strings.TrimSpace(strings.Repeat("label ", 12)) + " END2"}
		k.Asks[0].Text = strings.TrimSpace(strings.Repeat("why ", 60)) + " END3"
		k.Criteria[5].Text = strings.TrimSpace(strings.Repeat("must ", 60)) + " END4"
		k.Criteria = append(k.Criteria, slices.Repeat(k.Criteria[6:], 80)...)
		x.Name = strings.TrimSpace(strings.Repeat("name ", 12)) + " END5"
	})
	v.Failed = "it is not on the board any more"
	for w := 40; w <= 288; w++ {
		f := Draw(v, w, 330)
		has(t, f, "✗ it is not on the board any more", "END1", "END2", "END3", "END4", "END5")
		if strings.Contains(f.String(), "…") || f.Down {
			t.Fatalf("something is cut at %d columns:\n%s", w, f)
		}
	}
}

// FR-014: a tile or a question that comes or goes above what the user reads does not move it.
func TestWhatComesAboveTheTextMovesNothing(t *testing.T) {
	t.Parallel()
	for _, w := range briefWidths {
		plain := func(k *core.Task, x *core.Session) { x.Folder = "/elsewhere" }
		row := func(f *Frame) int {
			return slices.IndexFunc(strings.Split(f.String(), "\n"), func(l string) bool { return strings.Contains(l, "CRITERIA") })
		}
		v := briefly(plain)
		v.Scroll = 9
		was := Draw(v, w, 30)
		for name, change := range map[string]func(*core.Task, *core.Session){
			"a question": func(k *core.Task, x *core.Session) { plain(k, x); asksYou(k, x) }, "a session": nil,
			"it is done": func(k *core.Task, x *core.Session) { plain(k, x); k.Status = "Done" },
		} {
			v := briefly(change)
			v.Scroll, v.Above = was.Scroll, was.Above
			if f := Draw(v, w, 30); row(was) < 0 || row(f) != row(was) {
				t.Errorf("%s at %d columns: the text is in row %d and was in %d:\n%s\n%s", name, w, row(f), row(was), was, f)
			}
			if v.Scroll = 0; Draw(v, w, 30).Up {
				t.Errorf("%s: it does not stay at its beginning", name)
			}
		}
	}
}

// Invariant 8: why the page is old can be read wherever it is scrolled to.
func TestInvariant8WhyATaskIsOldStays(t *testing.T) {
	t.Parallel()
	for _, w := range briefWidths {
		v := briefly(nil)
		v.Failed, v.Scroll = "it is not on the board any more", 6
		f := Draw(v, w, 24)
		if !f.Up || !strings.Contains(strings.Split(f.String(), "\n")[0], "✗ it is not on the board") {
			t.Errorf("got\n%s", f)
		}
	}
}

// A pane of a few rows keeps the text as it was.
func TestATaskInALowPane(t *testing.T) {
	t.Parallel()
	v := briefly(asksYou)
	f := Draw(v, 46, 17)
	has(t, f, "Show delivery dates", "waits for WEB-15", "Board")
	v.Doc.Brief = nil
	if was := Draw(v, 46, 17).String(); was != f.String() {
		t.Errorf("got\n%s\nwant\n%s", f, was)
	}
	if strings.Contains(Draw(briefly(asksYou), 46, 18).String(), "waits for") {
		t.Error("a pane of 18 rows has no cards")
	}
}
