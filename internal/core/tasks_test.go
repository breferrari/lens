package core

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

func hour(n int) time.Time { return time.Date(2026, 1, 1, n, 0, 0, 0, time.UTC) }

func job(id, status string, moved, updated int) Task {
	return Task{ID: id, File: strings.ToLower(id) + " - x.md", Title: "from " + hour(updated).Format("15"), Status: status, Moved: hour(moved), Updated: hour(updated)}
}

var usual = []string{"To Do", "In Progress", "Review", "Done"}

func in(folder, branch string, tasks ...Task) Copy {
	return Copy{Tree: Tree{Folder: folder, Branch: branch}, Works: []string{folder}, Statuses: usual, Tasks: tasks}
}

func (b Board) says() (out []string) {
	for _, t := range b.Tasks {
		out = append(out, t.Key+" "+t.Status+" "+t.Title)
	}
	return out
}

func TestTheCopiesOfATaskAreJoined(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		copies []Copy
		want   []string
	}{
		"only in another worktree":        {[]Copy{in("/a", "main"), in("/b", "x", job("A-1", "To Do", 1, 1))}, []string{"A-1 To Do from 01"}},
		"its status changed in another":   {[]Copy{in("/a", "main", job("A-1", "To Do", 1, 1)), in("/b", "x", job("A-1", "Review", 2, 1))}, []string{"A-1 Review from 01"}},
		"its text changed in another":     {[]Copy{in("/a", "main", job("A-1", "Review", 3, 1)), in("/b", "x", job("A-1", "To Do", 1, 2))}, []string{"A-1 Review from 02"}},
		"each changed somewhere else":     {[]Copy{in("/a", "main", job("A-1", "To Do", 1, 1)), in("/b", "x", job("A-1", "Review", 5, 1)), in("/c", "y", job("A-1", "To Do", 1, 6))}, []string{"A-1 Review from 06"}},
		"a tie goes to the main worktree": {[]Copy{in("/a", "main", job("A-1", "Done", 1, 1)), in("/b", "x", job("A-1", "To Do", 1, 1))}, []string{"A-1 Done from 01"}},
		"two of one folder have one id":   {[]Copy{in("/a", "main", job("A-1", "Done", 1, 1), Task{ID: "A-1", File: "a-1 - y.md", Title: "y"}), in("/b", "x", job("A-1", "To Do", 2, 1))}, []string{"A-1 a-1 - x.md To Do from 01", "A-1 a-1 - y.md  y"}},
		"archived in the main worktree":   {[]Copy{{Statuses: usual, Away: []string{"A-1", "A-2"}, Tasks: []Task{job("A-2", "Done", 1, 1)}}, in("/b", "x", job("A-1", "To Do", 2, 2))}, []string{"A-2 Done from 01"}},
		"archived in another":             {[]Copy{in("/a", "main", job("A-1", "Done", 1, 1)), {Statuses: usual, Away: []string{"A-1"}}}, []string{"A-1 Done from 01"}},
		"the main worktree has none yet":  {[]Copy{{Tree: Tree{Folder: "/a"}}, in("/b", "x", job("A-1", "To Do", 2, 2))}, []string{"A-1 To Do from 02"}},
	} {
		b := Join("/a", "a", c.copies)
		if got := b.says(); !slices.Equal(got, c.want) || b.Err != nil || len(b.Trees) != len(c.copies) {
			t.Errorf("%s: got %q in %d, %v; want %q", name, got, len(b.Trees), b.Err, c.want)
		}
	}
}

// Invariant 8: what could not be read is named, once, with where it is.
func TestInvariant8AJoinedBoardSaysWhatIsMissing(t *testing.T) {
	t.Parallel()
	odd, bad := errors.New("odd"), Unread{Name: "a-2 - x.md", Err: errors.New("it has a merge conflict")}
	main, other := in("/dev/a", "main"), in("/dev/a.x", "x", job("A-2", "To Do", 1, 1))
	main.Unread, other.Unread = []Unread{bad}, []Unread{bad, {Name: "a-3 - y.md", Err: odd}}
	third := in("/dev/a.y", "y")
	third.Err = odd
	b := Join("/dev/a", "a", []Copy{main, other, third})
	var got []string
	for _, u := range b.Unread {
		got = append(got, u.Name+": "+u.Err.Error())
	}
	if want := []string{"a-2 - x.md: it has a merge conflict", "a-3 - y.md in a.x: odd", "the tasks in a.y: odd"}; !slices.Equal(got, want) || len(b.Tasks) != 1 {
		t.Errorf("got %q and %q, want %q", got, b.says(), want)
	}
	if b := Join("/a", "a", []Copy{{Err: odd}, other}); b.Err == nil || len(b.Tasks) != 0 || len(b.Columns()) != 0 {
		t.Errorf("without its settings there is %+v", b)
	}
}

func TestWhoseTaskItIs(t *testing.T) {
	t.Parallel()
	before, now := job("A-1", "To Do", 1, 1), job("A-1", "In Progress", 2, 2)
	for name, c := range map[string]struct {
		copies []Copy
		want   string // the tasks of each worktree
	}{
		"the branch names it":                {[]Copy{in("/a", "main", before), in("/b", "a-1-keep", before)}, "|A-1"},
		"in any capitals, after a slash":     {[]Copy{in("/a", "main", before), in("/b", "ana/A-1", before)}, "|A-1"},
		"a longer number is another":         {[]Copy{in("/a", "main", before), in("/b", "a-12-keep", before)}, "|"},
		"a part of it is another":            {[]Copy{in("/a", "main", before), in("/b", "a-1.2-keep", before)}, "|"},
		"a longer word is another":           {[]Copy{in("/a", "main", before), in("/b", "beta-1", before)}, "|"},
		"a commit is no branch":              {[]Copy{in("/a", "main", before), in("/b", "at a-1", before)}, "|"},
		"only here it is in progress":        {[]Copy{in("/a", "main", before), in("/b", "x", now)}, "|A-1"},
		"after a merge everybody has it":     {[]Copy{in("/a", "main", now), in("/b", "x", now)}, "|"},
		"only here it is done":               {[]Copy{in("/a", "main", now), in("/b", "x", job("A-1", "Done", 3, 3))}, "|"},
		"one worktree alone":                 {[]Copy{in("/a", "main", now)}, "A-1"},
		"its text changed somewhere else":    {[]Copy{in("/a", "main", job("A-1", "To Do", 1, 9)), in("/b", "x", now)}, "|A-1"},
		"several, and the branch names none": {[]Copy{in("/a", "main", now, job("A-3", "Review", 2, 2))}, "A-1 A-3"},
	} {
		var got []string
		for _, p := range Join("/a", "a", c.copies).Trees {
			got = append(got, strings.Join(slices.Concat(p.Named, p.Newest), " "))
		}
		if s := strings.Join(got, "|"); s != c.want {
			t.Errorf("%s: got %q, want %q", name, s, c.want)
		}
	}
}

func TestASessionAndItsTask(t *testing.T) {
	t.Parallel()
	a := job("A-1", "In Progress", 2, 2)
	b := Join("/a", "a", []Copy{
		in("/a", "main", job("A-1", "To Do", 1, 1), job("A-2", "In Progress", 3, 3), job("A-3", "In Progress", 3, 3)),
		in("/b", "a-1-keep", a, job("A-4", "Review", 4, 4)), in("/c", "x"),
	})
	var p Picture
	p.Grounds = []Ground{{Boards: Source[[]Board]{Value: []Board{b}}}, {Boards: Source[[]Board]{Value: []Board{b}}}} // found twice
	p.Sessions.Value = []Session{{ID: "one", Folder: "/a"}, {ID: "two", Folder: "/b"}, {ID: "three", Folder: "/c"}, {ID: "four", Folder: "/d"}}
	for i, want := range []string{"A-2 A-3", "A-1", "", ""} {
		_, list := p.TasksOf(p.Sessions.Value[i])
		var got []string
		for _, k := range list {
			got = append(got, k.Key)
		}
		if s := strings.Join(got, " "); s != want {
			t.Errorf("session %d has %q, want %q", i+1, s, want)
		}
	}
	for key, want := range map[string]string{"A-1": "two", "A-2": "one", "A-4": "two"} {
		k, _ := b.Task(key)
		if got := p.At(b, k); len(got) != 1 || got[0].ID != want {
			t.Errorf("%s has %+v, want %s", key, got, want)
		}
	}
	alone := Join("/a", "a", []Copy{{Tree: Tree{Folder: "/a"}, Works: []string{"/e"}, Statuses: usual}})
	p.Grounds = append([]Ground{{Boards: Source[[]Board]{Value: []Board{alone}}}}, p.Grounds...)
	if got := p.Boards(); len(got) != 1 || len(got[0].Trees) != 3 || !slices.Contains(got[0].Trees[0].Works, "/e") {
		t.Errorf("got %+v", got)
	}
}

func TestColumns(t *testing.T) {
	t.Parallel()
	b := Join("/a", "a", []Copy{in("/a", "main",
		job("A-1", "done", 1, 1), job("A-2", " To do", 1, 1), job("A-3", "DONE", 5, 1), job("A-4", "Review", 1, 1), job("A-5", "Somewhere", 1, 1), job("A-6", "In Progress", 1, 1))})
	var got []string
	for _, c := range b.Columns() {
		s := c.Name + " (" + string(c.Phase) + ")"
		for _, t := range c.Tasks {
			s += " " + t.ID
		}
		got = append(got, s)
	}
	if want := []string{"To Do (to do) A-2", "In Progress (in progress) A-6", "Review (in progress) A-4", "Done (done) A-3 A-1", "Other () A-5"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if n := len(b.In(Doing)); n != 2 {
		t.Errorf("%d are in progress", n)
	}
	if one := (Board{Statuses: []string{"Open"}}); one.Phase("open") != ToDo {
		t.Errorf("the only status is %q", one.Phase("open"))
	}
}

// Only a status that is called so, and stands where work is under way, means that a try is all that is missing.
func TestWhichStatusIsToVerify(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		statuses []string
		status   string
		want     Phase
	}{
		"between the first and the last": {[]string{"To Do", "In Progress", "To verify", "Done"}, "To verify", ToVerify},
		"with other capitals":            {[]string{"To Do", "In Progress", "To Verify", "Done"}, " to verify", ToVerify},
		"the others are as they were":    {[]string{"To Do", "In Progress", "To verify", "Done"}, "In Progress", Doing},
		"another name":                   {[]string{"To Do", "In Progress", "Review", "Done"}, "Review", Doing},
		"a name that only has the words": {[]string{"To Do", "Ready to verify", "Done"}, "Ready to verify", Doing},
		"the first one":                  {[]string{"To verify", "Done"}, "To verify", ToDo},
		"the last one":                   {[]string{"To Do", "To verify"}, "To verify", Done},
		"the settings do not have it":    {[]string{"To Do", "In Progress", "Done"}, "To verify", NoPhase},
	} {
		if got := (Board{Statuses: c.statuses}).Phase(c.status); got != c.want {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}

// Nobody builds a task that is to verify, so it does not belong to a worktree only because its status changed there. The
// tasks that need it still wait.
func TestATaskToVerify(t *testing.T) {
	t.Parallel()
	statuses := []string{"To Do", "In Progress", "To verify", "Done"}
	next := job("A-2", "To Do", 1, 1)
	next.Needs = []string{"A-1"}
	b := Join("/a", "a", []Copy{
		{Tree: Tree{Folder: "/a", Branch: "main"}, Statuses: statuses, Tasks: []Task{job("A-1", "In Progress", 1, 1), next}},
		{Tree: Tree{Folder: "/b", Branch: "x"}, Statuses: statuses, Tasks: []Task{job("A-1", "To verify", 2, 2)}},
	})
	if got := b.In(ToVerify); len(got) != 1 || got[0].ID != "A-1" || len(b.In(Doing)) != 0 {
		t.Errorf("to verify are %+v", got)
	}
	if got := b.Trees[1].Tasks(); len(got) != 0 {
		t.Errorf("the worktree has %v", got)
	}
	if got := b.Waits(b.Tasks[1]); len(got) != 1 || got[0].ID != "A-1" {
		t.Errorf("A-2 waits for %+v", got)
	}
}

func TestATaskWaitsForWhatIsNotDone(t *testing.T) {
	t.Parallel()
	k := job("A-1", "To Do", 1, 1)
	k.Needs = []string{"A-2", "A-3", "A-4", "A-5"}
	c := in("/a", "main", k, job("A-2", "Done", 1, 1), job("A-3", "Review", 1, 1))
	c.Away = []string{"A-4"} // it was moved off the board
	b := Join("/a", "a", []Copy{c})
	got := b.Waits(b.Tasks[0])
	if len(got) != 2 || got[0].ID != "A-3" || got[0].Missing || got[1].ID != "A-5" || !got[1].Missing { // of the last one nothing is known
		t.Errorf("it waits for %+v", got)
	}
	// All of them, with what is known of each.
	var all []string
	for _, x := range b.Needed(b.Tasks[0]) {
		all = append(all, fmt.Sprint(x.ID, " ", x.Status, x.Missing, x.Away))
	}
	if want := []string{"A-2 Donefalse false", "A-3 Reviewfalse false", "A-4 false true", "A-5 true false"}; !slices.Equal(all, want) {
		t.Errorf("it needs %q, want %q", all, want)
	}
}

// The order is that of Backlog.md, and not that of the names of the files.
func TestTheOrderOfTheBoard(t *testing.T) {
	t.Parallel()
	place := func(id string, n float64) Task { k := job(id, "To Do", 1, 1); k.Order = &n; return k }
	b := Join("/a", "a", []Copy{in("/a", "main", job("A-10", "To Do", 1, 1), job("A-1", "To Do", 1, 1), job("A-2.1", "To Do", 1, 1), job("A-2", "To Do", 1, 1), place("A-3", 2000), place("A-4", 1000.5))})
	var got []string
	for _, k := range b.Tasks {
		got = append(got, k.ID)
	}
	if want := []string{"A-4", "A-3", "A-1", "A-2", "A-2.1", "A-10"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func born(n int, t Task) Task { t.Created = hour(n); return t }

func file(name string, t Task) Task { t.File = name; return t }

// Two agents can take the same number in two worktrees. Those are two tasks, and nothing of one belongs to the other.
func TestTwoTasksWithOneIdInTwoWorktrees(t *testing.T) {
	t.Parallel()
	login, table := file("a-7 - login.md", born(1, job("A-7", "In Progress", 5, 1))), file("a-7 - table.md", born(2, job("A-7", "Done", 3, 9)))
	renamed := file("a-7 - sign in.md", born(1, job("A-7", "Review", 7, 7)))
	for name, c := range map[string]struct {
		copies []Copy
		want   []string
	}{
		"each in its own":           {[]Copy{in("/a", "main"), in("/b", "x", login), in("/c", "y", table)}, []string{"A-7 a-7 - login.md In Progress from 01", "A-7 a-7 - table.md Done from 09"}},
		"a file that got a name":    {[]Copy{in("/a", "main", login), in("/b", "x", renamed)}, []string{"A-7 Review from 07"}},
		"both after a merge":        {[]Copy{in("/a", "main", table, login), in("/b", "x", renamed)}, []string{"A-7 a-7 - sign in.md Review from 07", "A-7 a-7 - table.md Done from 09"}},
		"one does not say its time": {[]Copy{in("/a", "main", login), in("/b", "x", file("a-7 - login.md", job("A-7", "Review", 7, 1)))}, []string{"A-7 Review from 01"}},
	} {
		if got := Join("/a", "a", c.copies).says(); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
	b := Join("/a", "a", []Copy{in("/a", "main"), in("/b", "x", login), in("/c", "a-7-table", table)})
	if got := b.Trees[1].Newest; !slices.Equal(got, []string{"A-7 a-7 - login.md"}) {
		t.Errorf("the first one belongs to %q", got)
	}
	if got := b.Trees[2].Named; !slices.Equal(got, []string{"A-7 a-7 - table.md"}) { // it has only this one
		t.Errorf("the branch names %q", got)
	}
}

// Who does a task changes on its own, and Backlog.md keeps a time for it.
func TestWhoDoesItHasATimeOfItsOwn(t *testing.T) {
	t.Parallel()
	given := func(t Task, who string, at int) Task { t.Assignees, t.Given = []string{who}, hour(at); return t }
	b := Join("/a", "a", []Copy{in("/a", "main", given(job("A-1", "To Do", 1, 1), "@ana", 9)), in("/b", "x", given(job("A-1", "Review", 5, 5), "@bo", 2))})
	if got := b.Tasks[0]; got.Status != "Review" || got.Title != "from 05" || !slices.Equal(got.Assignees, []string{"@ana"}) {
		t.Errorf("got %+v", got)
	}
}

func TestABranchIsNamedInManyWays(t *testing.T) {
	t.Parallel()
	for branch, want := range map[string]bool{
		"web-12-basket": true, "web-12_basket": true, "ana_web-12": true, "feature/WEB-12": true, "web-12.x": true,
		"web-123": false, "web-12.1": false, "xweb-12": false, "web-12b": false, "web-1.12": false, "": false,
	} {
		if got := names(branch, "WEB-12"); got != want {
			t.Errorf("%q: got %v", branch, got)
		}
	}
}

func TestPartsWithOneNameAreAllThere(t *testing.T) {
	t.Parallel()
	k := Task{Parts: []Passage{{"Notes", "one"}, {"Plan", "x"}, {"notes", "two"}}}
	if got := k.Passage("Notes"); got != "one\n\ntwo" {
		t.Errorf("got %q", got)
	}
}
