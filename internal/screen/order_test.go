package screen

import (
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// oneBelowTheOther says whether these words stand below each other in this order.
func oneBelowTheOther(t *testing.T, f *Frame, words ...string) {
	t.Helper()
	last := -1
	for _, w := range words {
		y := rowWith(f, w)
		if y < 0 || y <= last {
			t.Errorf("%q is in row %d, after row %d: want %q in this order:\n%s", w, y, last, words, f)
			return
		}
		last = y
	}
}

// One order for all of Home: what is the user's move, what moves now, what is quiet. Inside each it is the name, so a card
// changes its place only when its state changes.
func TestTheProjectsOfTheTasksAreInTheOrderOfWhoseMoveItIs(t *testing.T) {
	t.Parallel()
	asked := job("CC-1", "In Progress", "Choose a colour", 0, 1)
	asked.Asks = []core.Question{{Text: "Which one?"}}
	quiet := board("aa-quiet", "", job("AA-1", "In Progress", "Wait", 0, 1))
	also := board("ab-quiet", "", job("AB-1", "To Do", "Wait too", 0, 1))
	moving := board("bb-moving", "bb-1-build", job("BB-1", "In Progress", "Build", 0, 1))
	asking := board("cc-asking", "", asked)
	p := picture(core.Session{ID: "s", Name: "builder", Folder: "/work", State: core.Working, Since: now})
	f := Draw(View{Picture: withBoards(p, quiet, also, moving, asking)}, 46, 200)
	oneBelowTheOther(t, f, "cc-asking ", "bb-moving ", "aa-quiet ", "ab-quiet ")
}

func TestTheProjectsOfTheWorktreesAreInTheOrderOfWhoseMoveItIs(t *testing.T) {
	t.Parallel()
	with := func(name string, trees ...core.Tree) core.Repo {
		r := repo(name)
		r.Trees.Set(append([]core.Tree{{Folder: "/" + name, Branch: "main", Main: true}}, trees...), nil, now)
		return r
	}
	at := func(name, folder string, state core.State) core.Session {
		return core.Session{ID: name, Name: name, Folder: folder, State: state, Since: now, Last: "Half the time."}
	}
	p := picture(at("one", "/bb-moving.x", core.Working), at("two", "/cb-held.x", core.Working), at("three", "/cc-rested.x", core.AtRest))
	p.Repos = []core.Repo{
		with("aa-quiet", core.Tree{Folder: "/aa-quiet.x", Branch: "x"}),
		with("ab-quiet"),
		with("bb-moving", core.Tree{Folder: "/bb-moving.x", Branch: "x", Changed: 2}),
		with("ca-changed", core.Tree{Folder: "/ca-changed.x", Branch: "x", Changed: 38}),
		with("cb-held", core.Tree{Folder: "/cb-held.x", Branch: "x", Changed: 2}, core.Tree{Folder: "/cb-held.y", Branch: "y", Changed: 1}),
		with("cc-rested", core.Tree{Folder: "/cc-rested.x", Branch: "x", Changed: 2}),
	}
	f := Draw(View{Picture: p}, 46, 200)
	from := rowWith(f, "WORKTREES")
	if from < 0 {
		t.Fatalf("there are no worktrees:\n%s", f)
	}
	rows := Draw(View{Picture: p, Scroll: 0}, 46, 200)
	for y := 0; y <= from; y++ { // the sessions above have such names too
		for x := range rows.Rows[y] {
			rows.Rows[y][x].Text = " "
		}
	}
	// Changes that nobody has are the user's move, also beside a worktree in which somebody works. The order follows the
	// sign of the card: a worktree with a session at rest in it has a grey one, so its project is among the quiet ones.
	oneBelowTheOther(t, rows, "ca-changed ", "cb-held ", "bb-moving ", "aa-quiet ", "ab-quiet ", "cc-rested ")
}

// Among those at rest the one that finished last is first: that is the one to look at.
func TestOfTheSessionsAtRestTheOneThatFinishedLastIsFirst(t *testing.T) {
	t.Parallel()
	at := func(name string, state core.State, min int) core.Session {
		return core.Session{ID: name, Name: name, State: state, Since: now.Add(-time.Duration(min) * time.Minute), Last: "Done."}
	}
	list := core.Place([]core.Session{at("a-old", core.AtRest, 90), at("b-new", core.AtRest, 1), at("c-mid", core.AtRest, 20), at("d-works", core.Working, 50)}, nil, core.Abilities{})
	for _, w := range []int{46, 137} {
		var got string
		for _, a := range Draw(View{Picture: picture(list...)}, w, 80).Taps {
			if a.Do.Session != "" {
				got += a.Do.Session + " "
			}
		}
		if got != "d-works b-new c-mid a-old " {
			t.Errorf("at %d columns: got %s", w, got)
		}
	}
}
