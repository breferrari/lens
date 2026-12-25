package core

import (
	"errors"
	"testing"
)

// What it does and how many agents it has comes from its own pane, and only while it works.
func TestWhatASessionDoesRightNow(t *testing.T) {
	t.Parallel()
	can := Abilities{Status: "", Send: ""}
	own := func(s State, msg string) Record { return Record{ID: "1", State: s, Msg: msg, PID: 7} }
	part := func(name string, s State) Record {
		return Record{ID: "2", State: s, Part: name, PID: 7, Msg: "its own"}
	}
	for name, c := range map[string]struct {
		state   State
		pid     int
		records []Record
		now     string
		agents  int
	}{
		"a step":                      {Working, 7, []Record{own(Working, "Running the tests")}, "Running the tests", 0},
		"two agents and a command":    {Working, 7, []Record{own(Working, "x"), part("a1", Working), part("b2", Working), part("shell-1", Working)}, "x", 2},
		"an agent that is done":       {Working, 7, []Record{own(Working, "x"), part("a1", AtRest)}, "x", 0},
		"only an agent works":         {Working, 7, []Record{own(AtRest, "Done"), part("a1", Working)}, "", 1},
		"at rest":                     {AtRest, 7, []Record{own(AtRest, "Done")}, "", 0},
		"another program in the pane": {Working, 7, []Record{own(Working, "x"), {ID: "3", State: Working, Part: "a1", PID: 8}}, "x", 0},
		"in no pane":                  {Working, 9, []Record{own(Working, "x")}, "", 0},
	} {
		s := Session{ID: "s", PID: c.pid, State: c.state, Helpers: []string{"a1", "b2"}}
		got := Place([]Session{s}, []Pane{{ID: "p", PIDs: []int{7, 8}, Records: c.records}}, can)[0]
		if got.Now != c.now || got.Agents != c.agents {
			t.Errorf("%s: got %q and %d agents, want %q and %d", name, got.Now, got.Agents, c.now, c.agents)
		}
	}
	got := Place([]Session{{PID: 7, State: Working, Helpers: []string{"a1"}}}, []Pane{{ID: "p", PIDs: []int{7}, Records: []Record{own(Working, "x")}, Err: errors.New("no")}}, can)[0]
	if got.Now != "" {
		t.Error("it says what it does, but its records could not be read")
	}
}

func TestTheWorktreeAndThePullRequestOfASession(t *testing.T) {
	t.Parallel()
	r := Repo{Dir: "/shop/.git", Name: "shop"}
	r.Trees.Value = []Tree{{Folder: "/shop", Branch: "main", Main: true}, {Folder: "/shop/.trees/cart", Branch: "cart", Changed: 3}, {Folder: "/shop.gone", Branch: "gone", Gone: true}}
	r.Pulls.Value = []Pull{{Number: 4, Branch: "cart"}, {Number: 5}}
	p := Picture{Repos: []Repo{{Name: "other"}, r}}
	for folder, want := range map[string]struct {
		branch string
		pull   int
	}{
		"/shop": {"main", 0}, "/shop/src": {"main", 0}, "/shop/.trees/cart": {"cart", 4}, "/shop/.trees/cart/src": {"cart", 4},
		"/shopping": {}, "/": {}, "/shop.gone": {}, "": {},
	} {
		s := Session{Folder: folder}
		tree, known := p.TreeOf(s)
		if tree.Branch != want.branch || known != (want.branch != "") {
			t.Errorf("%q: got the worktree %+v, %v", folder, tree, known)
		}
		q, there := p.PullOf(s)
		if q.Number != want.pull || there != (want.pull != 0) {
			t.Errorf("%q: got the pull request %+v, %v", folder, q, there)
		}
	}
}
