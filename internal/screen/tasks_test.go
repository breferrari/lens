package screen

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
)

func job(id, status, title string, met, of int) core.Task {
	t := core.Task{ID: id, Title: title, Status: status, Moved: now, Updated: now}
	for i := range of {
		t.Criteria = append(t.Criteria, core.Check{Number: i + 1, Text: fmt.Sprintf("Criterion %d", i+1), Checked: i < met})
	}
	return t
}

func board(name string, branch string, list ...core.Task) core.Board {
	return core.Join("/"+name, name, []core.Copy{
		{Tree: core.Tree{Folder: "/" + name}, Statuses: []string{"To Do", "In Progress", "Done"}, Tasks: list},
		{Tree: core.Tree{Folder: "/" + name + ".x", Branch: branch}, Works: []string{"/work"}, Statuses: []string{"To Do", "In Progress", "Done"}, Tasks: list},
	})
}

func withBoards(p core.Picture, list ...core.Board) core.Picture {
	p.Grounds = []core.Ground{{Name: "shop"}}
	p.Grounds[0].Boards.Set(list, nil, now)
	return p
}

var web = board("web", "web-12-basket",
	job("WEB-1", "To Do", "Weigh a parcel", 0, 0), job("WEB-2", "Done", "Print a label", 1, 1),
	job("WEB-12", "In Progress", "Keep the basket when somebody signs in on another device", 2, 3), job("WEB-15", "In Progress", "Show it", 0, 0))

func does1(t *testing.T, f *Frame, text string) Action {
	t.Helper()
	for y, l := range strings.Split(f.String(), "\n") {
		if before, _, ok := strings.Cut(l, text); ok {
			if a := f.At(len([]rune(before)), y); a != nil {
				return a.Do
			}
			return Action{}
		}
	}
	t.Fatalf("%q is not on the screen:\n%s", text, f)
	return Action{}
}

func TestHomeHasTheTasksOfEachProject(t *testing.T) {
	t.Parallel()
	x := works
	x.Folder = "/work"
	api := board("api", "x", job("API-1", "To Do", "One", 0, 0))
	for _, w := range []int{46, 50, 95, 104} {
		v := View{Picture: withBoards(picture(x), web, api), Beat: 0}
		f := Draw(v, w, 60)
		has(t, f, "TASKS  ─", " 2 in progress", "│ web ", "1 to do · 2 in progress · 1 done", "│ api ", "1 to do · 0 in progress · 0 done",
			"◐ WEB-12 Keep the basket", " ◐ docs ", "2 of 3 checked", "next: Criterion 3", "◐ WEB-15 Show it")
		if n := strings.Count(f.String(), "board ›"); n != 2 {
			t.Errorf("%d buttons lead to a board", n)
		}
		for text, want := range map[string]Action{
			"web ": openBoard(web), "2 in progress · 1 done": openBoard(web), "WEB-12 Keep": openTask(web, web.Tasks[2]), "2 of 3 checked": openTask(web, web.Tasks[2]),
			"WEB-15": openTask(web, web.Tasks[3]), "api ": openBoard(api),
		} {
			if got := does1(t, f, text); got != want {
				t.Errorf("at %d columns %q does %+v, want %+v", w, text, got, want)
			}
		}
		if text := f.String(); strings.Index(text, "SESSIONS") > strings.Index(text, "TASKS") {
			t.Errorf("the tasks are not below the sessions:\n%s", text)
		}
	}
	// The session on it says with its sign who waits, and stands still when nobody works.
	for state, mark := range map[core.State]string{core.Asking: "●", core.AtRest: "○"} {
		x.State = state
		has(t, Draw(View{Picture: withBoards(picture(x), web)}, 50, 60), "◐ WEB-12", "2 of 3 checked · "+mark+" docs")
	}
}

func TestHomeSaysNothingAboutTasksWithoutBacklog(t *testing.T) {
	t.Parallel()
	for _, h := range []int{12, 40} {
		plain, with := picture(asks, works), picture(asks, works)
		with.Grounds = []core.Ground{{Name: "shop"}, {Name: "docs", Boards: core.Source[[]core.Board]{At: now}}}
		if a, b := Draw(View{Picture: plain}, 50, h).String(), Draw(View{Picture: with}, 50, h).String(); a != b {
			t.Errorf("got\n%s\nwant\n%s", b, a)
		}
	}
}

// Invariant 8: what of the tasks could not be read is on Home, with the reason. A pane of a few rows has the way to it.
func TestInvariant8HomeSaysWhichTasksAreMissing(t *testing.T) {
	t.Parallel()
	b := web
	b.Unread = []core.Unread{{Name: "web-3 - x.md", File: "web-3 - x.md", Err: errors.New("it has a merge conflict")}}
	p := withBoards(picture(), b, core.Board{Dir: "/odd", Name: "odd", Err: errors.New("backlog/config.yml: odd")})
	p.Grounds = append(p.Grounds, core.Ground{Name: "far", Boards: core.Source[[]core.Board]{Err: errors.New("it took too long"), At: now}})
	for h, want := range map[int][]string{
		17: {"web: 1 file not read", "odd: tasks not read"}, 60: {"web: web-3 - x.md: it has a merge conflict", "odd: backlog/config.yml: odd", "not read"},
	} {
		f := Draw(View{Picture: p}, 80, h)
		has(t, f, append(want, "Tasks of far not read since 10:00: it took too long")...)
		if strings.Contains(f.String(), "0 to do") {
			t.Errorf("a board that could not be read has numbers:\n%s", f)
		}
	}
}

func TestAPaneOfAFewRowsHasOneRowForEachProject(t *testing.T) {
	t.Parallel()
	f := Draw(View{Picture: withBoards(picture(), web)}, 60, 12)
	has(t, f, "web: 1 to do · 2 in progress · 1 done")
	i := slices.IndexFunc(f.Taps, func(a Tap) bool { return a.Do == openBoard(web) })
	if i < 0 || f.Taps[i].H != 1 {
		t.Errorf("it does not open: %+v", f.Taps)
	}
}

func onBoard(b core.Board, column int) View {
	x := works
	x.Folder = "/work"
	return View{Picture: withBoards(picture(x), b), Doc: &core.Document{Title: b.Name, Sub: "from 2 worktrees · updates by itself", Board: &b, Column: column}, Back: true}
}

func onTask(b core.Board, t core.Task) View {
	v := onBoard(b, 0)
	v.Doc = &core.Document{Title: t.Title, Sub: t.ID + " · " + t.Status, Board: &b, Task: &t, Text: []core.Paragraph{
		{Spans: []core.Span{{Text: "waits for WEB-15 Show it"}}, Indent: 2, Open: b.TaskRef(b.Tasks[3])},
	}}
	for i := range 40 {
		v.Doc.Text = append(v.Doc.Text, core.Paragraph{Spans: []core.Span{{Text: fmt.Sprintf("Line %d of it", i)}}})
	}
	return v
}

func TestABoardShowsOneColumn(t *testing.T) {
	t.Parallel()
	b := board("web", "web-12-basket", web.Tasks...)
	for i, k := range b.Tasks {
		if k.ID == "WEB-15" {
			b.Tasks[i].Needs, b.Tasks[i].Priority = []string{"WEB-12", "WEB-2", "WEB-1", "WEB-9"}, "high"
		}
	}
	for _, w := range []int{40, 46, 50, 95, 104} {
		f := Draw(onBoard(b, 1), w, 40)
		has(t, f, "To Do 1", "In Progress 2", "Done 1", "◐ WEB-12", "Keep the basket", "session docs", "2 of 3 checked", "◐ WEB-15", "high", "waits for WEB-1, WEB-12, WEB-9", "(not", "open ›")
		if text := f.String(); strings.Contains(text, "Weigh") || strings.Contains(text, "Print") || strings.Contains(text, "…") {
			t.Errorf("at %d columns there is more than one column, or something is cut:\n%s", w, text)
		}
		for text, want := range map[string]Action{
			"To Do": {Kind: OpenColumn}, "Done 1": {Kind: OpenColumn, Page: 2}, "◐ WEB-12": openTask(b, b.Tasks[2]), "waits for": openTask(b, b.Tasks[3]),
		} {
			if got := does1(t, f, text); got != want {
				t.Errorf("at %d columns %q does %+v, want %+v", w, text, got, want)
			}
		}
	}
}

// FR-011: the buttons stay while the column scrolls. FR-006: an empty column says whether everything was read.
func TestTheButtonsOfABoardStay(t *testing.T) {
	t.Parallel()
	var list []core.Task
	for i := range 20 {
		list = append(list, job(fmt.Sprintf("A-%d", i), "To Do", "A task", 0, 1))
	}
	for _, h := range []int{12, 30} {
		v := onBoard(board("a", "x", list...), 0)
		v.Scroll = 30
		f := Draw(v, 46, h)
		has(t, f, "To Do 20", "In Progress 0", "Done 0")
		if !f.Up {
			t.Errorf("it did not scroll:\n%s", f)
		}
	}
	v := onBoard(board("a", "x", list...), 1)
	has(t, Draw(v, 46, 30), "No task has this status.")
	v.Doc.Board.Unread = []core.Unread{{Name: "a-3 - x.md", Err: errors.New("it has a merge conflict")}}
	has(t, Draw(v, 46, 30), "✗ a-3 - x.md: it has a merge conflict", "No task that could be read has this")
	v.Doc = &core.Document{Title: "a", Board: &core.Board{Name: "a", Err: errors.New("backlog/config.yml: odd")}}
	has(t, Draw(v, 46, 30), "✗ backlog/config.yml: odd")
}

// More statuses than fit in one row have two or more, and none is cut.
func TestManyStatuses(t *testing.T) {
	t.Parallel()
	b := core.Join("/a", "a", []core.Copy{{Statuses: []string{"Ideas", "To Do", "In Progress", "Waiting for review", "Waiting for a customer", "Tested", "Done"},
		Tasks: []core.Task{job("A-1", "Somewhere", "Lost", 0, 0), job("A-2", "Tested", "x", 0, 0)}}})
	for _, size := range [][2]int{{40, 40}, {46, 40}, {46, 18}, {46, 12}, {95, 40}} {
		v, seen := onBoard(b, 7), map[int]bool{}
		for {
			f := Draw(v, size[0], size[1])
			if strings.Contains(f.String(), "…") {
				t.Errorf("a name is cut at %v:\n%s", size, f)
			}
			for _, a := range f.Taps {
				if a.Do.Kind == OpenColumn {
					seen[a.Do.Page] = true
				}
			}
			if !f.Down {
				break
			}
			v.Scroll = f.Scroll + 1
		}
		if len(seen) != 8 {
			t.Errorf("at %v there are %d buttons", size, len(seen))
		}
	}
	has(t, Draw(onBoard(b, 7), 46, 40), "Other 1", "A-1 · Somewhere", "Lost")
}

func TestTheTextOfATaskInALowPane(t *testing.T) {
	t.Parallel()
	for _, w := range []int{46, 95} {
		f := Draw(onTask(web, web.Tasks[2]), w, 17)
		if got, want := does1(t, f, "WEB-15"), openTask(web, web.Tasks[3]); got != want {
			t.Errorf("the task that comes first does %+v, want %+v", got, want)
		}
		if got := does1(t, f, "Board"); got != openBoard(web) {
			t.Errorf("Board does %+v", got)
		}
		if got := does1(t, f, "Session docs"); got != (Action{Kind: OpenSession, Session: works.ID}) {
			t.Errorf("the session does %+v", got)
		}
	}
}

// In a pane of a few rows, broken files must not hide who waits. The board says which ones they are, and why.
func TestALowPaneNamesBrokenFilesAfterWhoWaits(t *testing.T) {
	t.Parallel()
	broken, one, none, other := board("web", "x", web.Tasks...), board("api", "x"), board("gone", "x"), board("far", "x")
	bad := errors.New("it has a merge conflict")
	for i := range 12 {
		name := fmt.Sprintf("web-%d - x.md", i)
		broken.Unread = append(broken.Unread, core.Unread{Name: name, File: name, Err: bad})
	}
	one.Unread, none.Err = broken.Unread[:1], bad
	other.Unread = []core.Unread{{Name: "the worktree x", Whole: true, Err: bad}}
	v := asking()
	v = View{Picture: withBoards(v.Picture, broken, one, none, other)}
	v.Picture.Grounds = append(v.Picture.Grounds, core.Ground{Name: "odd"})
	v.Picture.Grounds[1].Boards.Err = bad
	waits := "● " + title(v.Picture.Sessions.Value[slices.IndexFunc(v.Picture.Sessions.Value, core.Session.Waiting)]).text
	f := Draw(v, 46, 120)
	v.Scroll = 0
	low := Draw(v, 46, 12)
	has(t, low, waits)
	var all []string
	for v.Scroll = 0; v.Scroll < 30; v.Scroll++ {
		all = append(all, Draw(v, 46, 12).String())
	}
	text := strings.Join(all, "\n")
	at := strings.Index(text, waits)
	for _, want := range []string{"web: 12 files not read", "api: 1 file not read", "gone: tasks not read", "far: some tasks not read", "Tasks of odd not read: it has a merge", "web: 1 to do"} {
		if i := strings.Index(text, want); i < at {
			t.Errorf("%q is at %d, and who waits at %d:\n%s", want, i, at, all[0])
		}
	}
	v.Scroll = 3
	if got := does1(t, Draw(v, 46, 12), "web: 12 files"); got != openBoard(broken) {
		t.Errorf("it does %+v", got)
	}
	has(t, f, "web-11 - x.md") // where there is room each is named
}

// All that Home had before is still there, cell by cell, above and below the new section.
func TestTheTasksChangeNothingElseOnHome(t *testing.T) {
	t.Parallel()
	for _, w := range []int{46, 50, 104} {
		v := likeThePrototype()
		plain, with := Draw(v, w, 90), Draw(View{Picture: withBoards(v.Picture, web), Home: v.Home, Can: v.Can, Earlier: v.Earlier, Follow: v.Follow, Beat: v.Beat}, w, 120)
		row := func(f *Frame, heading string) int {
			return slices.IndexFunc(strings.Split(f.String(), "\n"), func(l string) bool { return strings.HasPrefix(l, " "+heading+"  ─") })
		}
		at, next := row(with, "TASKS"), row(with, "WORKTREES")
		if at < 0 || next < at || row(plain, "WORKTREES") != at {
			t.Fatalf("the section is not between the sessions and the worktrees:\n%s", with)
		}
		rows := slices.Concat(with.Rows[:at], with.Rows[next:])
		if w >= 60 { // the header counts those in progress too
			copy(rows[2][22:], plain.Rows[2][22:])
		}
		for y := range 80 {
			if !slices.Equal(plain.Rows[y], rows[y]) {
				t.Errorf("at %d columns row %d is not as before:\n%s", w, y, with)
				break
			}
		}
	}
}

// FR-016. The way there is on the page of a session in every state, and takes no room from the answers to a question.
func TestASessionLeadsToItsTask(t *testing.T) {
	t.Parallel()
	one, several := web, board("web", "x", web.Tasks...)
	for i, w := range several.Trees { // as if only this worktree had begun them
		if w.Works != nil {
			several.Trees[i].Newest = []string{"WEB-12", "WEB-15"}
		}
	}
	none := board("web", "x", web.Tasks[:2]...)
	for name, c := range map[string]struct {
		b    core.Board
		text string
		does Action
	}{
		"one":     {one, "WEB-12", openTask(one, one.Tasks[2])},
		"several": {several, "2 tasks", openBoard(several)},
		"none":    {none, "", Action{}},
	} {
		for _, state := range []core.State{core.Working, core.AtRest, core.Asking} {
			for _, size := range [][2]int{{46, 40}, {40, 40}, {95, 40}, {46, 12}} {
				v := asking()
				if state != core.Asking {
					v.Picture.Prompts = nil
				}
				v.Picture.Sessions.Value = slices.Clone(v.Picture.Sessions.Value)
				at := slices.IndexFunc(v.Picture.Sessions.Value, func(s core.Session) bool { return s.ID == v.Session })
				v.Picture.Sessions.Value[at].Folder, v.Picture.Sessions.Value[at].State = "/work", state
				plain := v
				v.Picture = withBoards(v.Picture, c.b)
				var got []Action
				text, said := c.text, c.text == ""
				if size[1] >= 18 {
					text = strings.ToUpper(text) // it is the name of a tile
				}
				answers := func(v View) (n int) {
					for v.Scroll = 0; ; v.Scroll++ {
						f := Draw(v, size[0], size[1])
						for _, a := range f.Taps {
							if a.Do.Kind == OpenTask || a.Do.Kind == OpenBoard {
								got = append(got, a.Do)
								said = said || strings.Contains(f.String(), text)
							}
							if a.Do.Kind == Choose && v.Scroll == 0 {
								n++
							}
						}
						if !f.Down {
							return n
						}
					}
				}
				if was, now := answers(plain), answers(v); was != now {
					t.Errorf("%s, %s at %v: %d answers were there at once, and now %d", name, state, size, was, now)
				}
				if !said {
					t.Errorf("%s, %s at %v: it never says %q", name, state, size, text)
				}
				got = slices.Compact(got)
				if c.text == "" && len(got) > 0 || c.text != "" && !slices.Equal(got, []Action{c.does}) {
					t.Errorf("%s, %s at %v: got %+v, want %+v", name, state, size, got, c.does)
				}
			}
		}
	}
}

// In a dialog with several questions the way to the task is there on every page, also on the last and a refused one, and
// takes nothing else away.
func TestADialogLeadsToTheTaskToo(t *testing.T) {
	t.Parallel()
	pages := map[string]core.Prompt{}
	for i, name := range []string{"first", "second", "last"} {
		p := core.Prompt{Steps: []core.Step{{Title: "Pages", Answered: true}, {Title: "Colour", Answered: true}}, At: i + 1, Moves: true}
		if p.Last() {
			p.Review, p.Answers = []string{"Search", "Blue"}, []core.Answer{{Key: "1", Text: "Submit answers"}}
		} else {
			p.Request, p.Answers = "Which one?", []core.Answer{{Key: "1", Text: "Blue"}, {Key: "2", Text: "Green"}}
			p.Blank, p.ByHand = core.Blank{Name: "Type something else", Key: "3"}, []string{"Type something else"}
		}
		pages[name] = p
	}
	pages["refused"] = core.Prompt{Steps: pages["second"].Steps, At: 2, Moves: true, Refusal: "Lens cannot read this"}
	for name, p := range pages {
		for _, size := range [][2]int{{46, 44}, {50, 45}, {95, 44}} {
			v := asking()
			v.Fresh = false
			p.Seen = v.Picture.Prompts[v.Session].Seen
			v.Picture.Prompts = map[string]core.Prompt{v.Session: p}
			v.Picture.Sessions.Value = slices.Clone(v.Picture.Sessions.Value)
			at := slices.IndexFunc(v.Picture.Sessions.Value, func(s core.Session) bool { return s.ID == v.Session })
			v.Picture.Sessions.Value[at].Folder = "/work"
			without := Draw(v, size[0], size[1])
			v.Picture = withBoards(v.Picture, web)
			f := Draw(v, size[0], size[1])
			end := v
			end.Scroll = 1 << 30
			if got := does1(t, Draw(end, size[0], size[1]), "WEB-12"); got != openTask(web, web.Tasks[2]) {
				t.Errorf("%s at %v: the button does %+v\n%s", name, size, got, f)
			}
			for _, b := range without.Taps {
				if !slices.ContainsFunc(f.Taps, func(x Tap) bool { return x.Do == b.Do }) {
					t.Errorf("%s at %v: %+v is gone\n%s", name, size, b.Do, f)
				}
			}
		}
	}
}

// The cards of two projects are taller than what the sessions leave of a page. They are cut where the page ends, also
// inside a task, which is then there down to the last row. So Home has no empty part, and nothing is passed over by a page
// down.
func TestTheTasksAreCutBetweenTwoOfThem(t *testing.T) {
	t.Parallel()
	list := func(id string, titles ...string) (out []core.Task) {
		for i, x := range titles {
			out = append(out, job(fmt.Sprintf("%s-%d", id, i+1), "In Progress", x, i, 9))
		}
		return out
	}
	long := "Keep the basket when somebody signs in on another device, and say so there"
	one := board("one", "x", list("ONE", long, long, "Short", "Short", long, long, "Short")...)
	two := board("two", "x", list("TWO", "Short", long, long, "Short")...)
	for _, w := range []int{46, 106} {
		v := View{Picture: withBoards(picture(works, works, works), one, two)}
		if w > 90 {
			top := strings.Split(Draw(v, w, 38).String(), "\n")
			end := slices.IndexFunc(top, func(l string) bool { return strings.Contains(l, "more ↓") })
			empty := 0
			for end--; end > 0 && strings.Trim(top[end], " │") == ""; end-- {
				empty++
			}
			if !strings.Contains(strings.Join(top, "\n"), "TASKS") || empty > 4 {
				t.Errorf("at %d columns %d rows are empty above the end:\n%s", w, empty, strings.Join(top, "\n"))
			}
		}
		seen := map[Action]bool{}
		for v.Scroll = 0; ; v.Scroll++ {
			f := Draw(v, w, 38)
			for _, b := range []core.Board{one, two} {
				for _, k := range b.Tasks {
					rows := 0
					for _, a := range f.Taps {
						if a.Do == openTask(b, k) {
							rows += a.H
						}
					}
					if whole := len(wrap(k.ID+" "+k.Title, (&sheet{Frame: *f}).inside(1+w/90)-2)) + 2; rows != 0 && rows != whole && !(f.Down && reaches(f, openTask(b, k))) {
						t.Fatalf("%d rows of %s at %d columns, %d down, and it has %d:\n%s", rows, k.ID, w, v.Scroll, whole, f)
					} else if text := f.String(); (rows > 0) != strings.Contains(text, k.ID+" ") {
						t.Fatalf("%s is drawn but cannot be tapped, or the other way round, at %d columns, %d down:\n%s", k.ID, w, v.Scroll, f)
					}
				}
			}
			if !f.Down {
				break
			}
		}
		for v.Scroll = 0; ; {
			f := Draw(v, w, 38)
			for _, a := range f.Taps {
				if a.Do.Kind == OpenTask {
					seen[a.Do] = true
				}
			}
			if !f.Down {
				break
			}
			v.Scroll = f.Scroll + f.Page
		}
		if len(seen) != 11 {
			t.Errorf("at %d columns the pages have %d of 11 tasks", w, len(seen))
		}
	}
}

// A pane is a few columns wide only while it is dragged, and Lens must not end there.
func TestHomeWithTasksIsDrawnInAPaneOfAFewColumns(t *testing.T) {
	t.Parallel()
	b := train("May it?")
	for w := 1; w <= 12; w++ {
		for _, h := range []int{5, 14, 40} {
			if f := Draw(View{Picture: withBoards(picture(asks), b)}, w, h); f.W != w || len(f.Rows) != h {
				t.Fatalf("at %d×%d it drew %d×%d", w, h, f.W, len(f.Rows))
			}
		}
	}
}

// reaches says whether what does something is drawn down to the last row of the page, where it is cut.
func reaches(f *Frame, do Action) bool {
	return slices.ContainsFunc(f.Taps, func(a Tap) bool { return a.Do == do && a.Y+a.H == f.floor() })
}
