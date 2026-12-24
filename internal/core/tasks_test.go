package core

import (
	"errors"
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
	given := func(t Task, who string) Task { t.Assignees = []string{who}; return t }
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
	// Who does it belongs to the status, and not to the text.
	b := Join("/a", "a", []Copy{in("/a", "main", given(job("A-1", "To Do", 1, 9), "@ana")), in("/b", "x", given(job("A-1", "Review", 2, 1), "@bo"))})
	if got := b.Tasks[0]; got.Assignees[0] != "@bo" || got.Title != "from 09" {
		t.Errorf("got %+v", got)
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

func TestATaskWaitsForWhatIsNotDone(t *testing.T) {
	t.Parallel()
	k := job("A-1", "To Do", 1, 1)
	k.Needs = []string{"A-2", "A-3", "A-4"} // the last one was moved off the board
	b := Join("/a", "a", []Copy{in("/a", "main", k, job("A-2", "Done", 1, 1), job("A-3", "Review", 1, 1))})
	if got := b.Waits(b.Tasks[0]); len(got) != 1 || got[0].ID != "A-3" {
		t.Errorf("it waits for %+v", got)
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
