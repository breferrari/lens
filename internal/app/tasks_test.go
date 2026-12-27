package app_test

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/reader"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/tty"
)

// disk is the boards on a disk, by the Dir of their ground, which a test changes.
type disk struct {
	mu    sync.Mutex
	all   map[string][]core.Board
	err   error
	takes map[string]time.Duration
	asked []core.Ground
}

func (s *disk) boards(ctx context.Context, g core.Ground) ([]core.Board, error) {
	s.mu.Lock()
	s.asked = append(s.asked, g)
	list, err, takes := s.all[g.Dir], s.err, s.takes[g.Dir]
	s.mu.Unlock()
	select {
	case <-time.After(takes):
		return list, err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (s *disk) change(f func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f()
}

// times is how often a ground was asked for since the last call.
func (s *disk) times(dir string) (n int) {
	s.change(func() {
		for _, g := range s.asked {
			if g.Dir == dir {
				n++
			}
		}
		s.asked = nil
	})
	return n
}

// planned is a project in one folder, where the session of a test works.
func planned(folder string, list ...core.Task) core.Board {
	return core.Join(folder, filepath.Base(folder), []core.Copy{{
		Tree: core.Tree{Folder: folder, Branch: "main"}, Works: []string{folder}, Statuses: []string{"To Do", "In Progress", "Done"}, Tasks: list,
	}})
}

func job(id, status, title string) core.Task { return core.Task{ID: id, Status: status, Title: title} }

func withTasks(t *testing.T, s *disk, test func(p *pane, a *agent, h *hub)) {
	t.Helper()
	h, wood := &hub{}, &woods{}
	wood.set(nil, core.Tree{Folder: "/shop", Branch: "main", Main: true})
	with := app.App{Repositories: h.repositories, Trees: wood.trees, Boards: s.boards, Now: func() time.Time { return time.Now().UTC() }}
	runApp(t, with, func(p *pane, a *agent, _ *counting) { test(p, a, h) })
}

func in(folder string, s core.Session) core.Session { s.Folder = folder; return s }

func TestHomeFollowsTheTasks(t *testing.T) {
	t.Parallel()
	s := &disk{all: map[string][]core.Board{"/shop/.git": {planned("/shop", job("SHOP-1", "To Do", "Weigh a parcel"))}}}
	withTasks(t, s, func(p *pane, a *agent, _ *hub) {
		a.say(in("/shop", session("a", core.Working)))
		p.wait(35 * time.Second)
		p.shows("TASKS", "shop", "1 to do · 0 in progress")
		if g := s.asked[0]; len(g.Trees) != 1 || !slices.Equal(g.Folders, []string{"/shop"}) {
			t.Errorf("it asked before git had told the worktrees: %+v", g)
		}
		s.change(func() {
			s.all["/shop/.git"] = []core.Board{planned("/shop", job("SHOP-1", "In Progress", "Weigh a parcel"))}
		})
		p.wait(11 * time.Second)
		p.shows("0 to do · 1 in progress", "SHOP-1 Weigh a parcel", " a ")

		// Invariant 8: what was there stays, with its age.
		s.change(func() { s.err = errors.New("its folder does not answer") })
		p.wait(11 * time.Second)
		p.shows("SHOP-1 Weigh a parcel", "Tasks of shop not read since 00:0", "folder does not answer")
		s.change(func() { s.err = nil })
		p.wait(11 * time.Second)
		p.hides("not read since")

		// Every 10 seconds on Home, and never while nobody can see them.
		s.times("/shop/.git")
		p.wait(time.Minute)
		if n := s.times("/shop/.git"); n < 5 || n > 7 {
			t.Errorf("in a minute it read them %d times", n)
		}
		p.tap(openTrees("/shop/.git"))
		p.wait(12 * time.Second)
		s.times("")
		p.wait(time.Minute)
		if n := s.times("/shop/.git"); n != 0 {
			t.Errorf("on another page it read them %d times", n)
		}
	})
}

func TestASlowDiskHoldsUpNoOtherProject(t *testing.T) {
	t.Parallel()
	s := &disk{takes: map[string]time.Duration{"/far/.git": time.Hour}, all: map[string][]core.Board{"/shop/.git": {planned("/shop", job("SHOP-1", "To Do", "x"))}}}
	withTasks(t, s, func(p *pane, a *agent, _ *hub) {
		a.say(in("/shop", session("a", core.Working)), in("/far", session("b", core.Working)))
		p.wait(35 * time.Second)
		p.shows("1 to do")
		p.wait(16 * time.Second)
		p.shows("Tasks of far not read: it took too long")
	})
}

// A workspace says where else tasks are. Its projects are not among the worktrees and the pull requests, because nobody
// works in them.
func TestAWorkspaceLeadsToItsProjects(t *testing.T) {
	t.Parallel()
	all := planned("/all")
	all.Projects = []string{"/all/api", "/all/web"}
	s := &disk{all: map[string][]core.Board{
		"/all/.git": {all}, "/all/api/.git": {planned("/all/api", job("API-1", "To Do", "x"))}, "/all/web/.git": {planned("/all/web", job("WEB-1", "Done", "x"))},
	}}
	withTasks(t, s, func(p *pane, a *agent, _ *hub) {
		a.say(in("/all", session("a", core.Working)))
		p.wait(35 * time.Second)
		p.shows("│ api ", "│ web ", "1 to do · 0 in progress · 0 done", "0 to do · 0 in progress · 1 done")
		if n := strings.Count(p.now().String(), "board ›"); n != 2 { // all has no tasks
			t.Errorf("there are %d boards", n)
		}
		if n := strings.Count(p.now().String(), "worktree"); n != 1 {
			t.Errorf("%d projects have worktrees:\n%s", n, p.now())
		}
	})
}

// Without git, and in a folder that is in no repository, the tasks are there too.
func TestTasksOutsideARepository(t *testing.T) {
	t.Parallel()
	s := &disk{all: map[string][]core.Board{"/shop": {planned("/shop", job("SHOP-1", "To Do", "x"))}}}
	for name, with := range map[string]app.App{
		"no git":        {Boards: s.boards},
		"no repository": {Boards: s.boards, Repositories: func(context.Context, []string) ([]core.Repo, error) { return nil, nil }},
		"git fails":     {Boards: s.boards, Repositories: func(context.Context, []string) ([]core.Repo, error) { return nil, errors.New("git failed: odd") }},
	} {
		t.Run(name, func(t *testing.T) {
			runApp(t, with, func(p *pane, a *agent, _ *counting) {
				a.say(in("/shop", session("a", core.Working)))
				p.wait(35 * time.Second)
				p.shows("TASKS", "1 to do")
			})
		})
	}
}

func openBoard(dir string) screen.Action {
	return screen.Action{Kind: screen.OpenBoard, Ref: core.Ref{Kind: core.RefBoard, Name: dir}}
}

func openTask(dir, key string) screen.Action {
	return screen.Action{Kind: screen.OpenTask, Ref: core.Ref{Kind: core.RefTask, Name: key, In: dir}}
}

func column(n int) screen.Action { return screen.Action{Kind: screen.OpenColumn, Page: n} }

func many(status string, n int) (out []core.Task) {
	for i := range n {
		out = append(out, job("SHOP-"+strconv.Itoa(i+1), status, "A task"))
	}
	return out
}

func TestABoardAndBack(t *testing.T) {
	t.Parallel()
	s := &disk{all: map[string][]core.Board{"/shop/.git": {planned("/shop", append(many("Done", 20), job("SHOP-30", "In Progress", "Now"))...)}}}
	withTasks(t, s, func(p *pane, a *agent, _ *hub) {
		a.say(in("/shop", session("a", core.Working)))
		p.wait(35 * time.Second)
		p.tap(openBoard("/shop"))
		p.wait(time.Second)
		p.shows("shop  from its folder · updates by itself", "To Do 0", "In Progress 1", "Done 20", "SHOP-30")
		p.tap(column(2))
		p.wait(time.Second)
		p.shows("SHOP-1")
		p.hides("SHOP-30")
		p.key("page down")
		p.wait(time.Second)
		was := p.now().String()
		p.tap(openTask("/shop", "SHOP-9"))
		p.wait(time.Second)
		p.shows("SHOP-9 A task", "done", "It has no text yet.")
		p.tap(screen.Action{Kind: screen.GoBack})
		p.wait(time.Second)
		if got := p.now().String(); strings.Split(got, "\n")[8] != strings.Split(was, "\n")[8] {
			t.Errorf("it is at another place:\n%s\nand it was\n%s", got, was)
		}
		p.tap(openTask("/shop", "SHOP-9"))
		p.wait(time.Second)
		p.tap(openBoard("/shop"))
		p.wait(time.Second)
		p.shows("In Progress 1", "SHOP-30") // a new page, where somebody works
		p.tap(home)
		p.wait(time.Second)
		p.key("page down")
		p.wait(time.Second)
		p.shows("· shop board ", "✓ SHOP-9 ", "A task  ")
	})
}

// The line of a task under "Waiting on you" opens its page, wherever on it the finger is.
func TestATaskThatWaitsIsOpenedFromItsLine(t *testing.T) {
	t.Parallel()
	k := job("SHOP-1", "In Progress", "Weigh a parcel")
	k.Asks = []core.Question{{Text: "Grams or ounces?"}}
	s := &disk{all: map[string][]core.Board{"/shop/.git": {planned("/shop", k)}}}
	withTasks(t, s, func(p *pane, a *agent, _ *hub) {
		a.say(in("/shop", session("a", core.Working)))
		p.wait(35 * time.Second)
		y := slices.IndexFunc(strings.Split(p.now().String(), "\n"), func(l string) bool { return strings.Contains(l, "SHOP-1 asks: Grams or ounces?") })
		if y < 0 {
			t.Fatalf("the task has no line:\n%s", p.now())
		}
		for _, x := range []int{2, p.now().W - 4} {
			p.send(at(tty.Press, x, y), at(tty.Release, x, y))
			p.wait(time.Second)
			p.shows("SHOP-1 Weigh a parcel", "Grams or ounces?", "It has no text yet.")
			p.tap(home)
			p.wait(time.Second)
		}
	})
}

func TestAnOpenTaskFollowsItsFile(t *testing.T) {
	t.Parallel()
	k := job("SHOP-1", "In Progress", "Weigh a parcel")
	k.Criteria = []core.Check{{Number: 1, Text: "It says grams"}}
	for i := range 60 {
		k.Parts = append(k.Parts, core.Passage{Name: "Part " + strconv.Itoa(i), Text: "text"})
	}
	s := &disk{all: map[string][]core.Board{"/shop/.git": {planned("/shop", k)}}}
	put := func(list ...core.Task) {
		s.change(func() { s.all["/shop/.git"] = []core.Board{planned("/shop", list...)} })
	}
	withTasks(t, s, func(p *pane, a *agent, _ *hub) {
		a.say(in("/shop", session("a", core.Working)))
		p.wait(35 * time.Second)
		p.tap(openTask("/shop", "SHOP-1"))
		p.wait(time.Second)
		p.shows("0 of 1 checked", "○ It says grams")
		k.Criteria = []core.Check{{Number: 1, Text: "It says grams", Checked: true}}
		put(k)
		p.wait(5 * time.Second)
		p.shows("1 of 1 checked", "✓ It says grams")
		p.key("page down")
		p.wait(time.Second)
		row := strings.Split(p.now().String(), "\n")[6]
		k.Status = "Done"
		put(k)
		p.wait(5 * time.Second)
		if got := strings.Split(p.now().String(), "\n")[6]; got != row || !strings.Contains(row, "text") && !strings.Contains(row, "Part") {
			t.Errorf("the page moved: %q was %q", got, row)
		}

		// Only this project is read, and often.
		s.times("")
		p.wait(time.Minute)
		if n := s.times("/shop/.git"); n < 25 || n > 31 {
			t.Errorf("in a minute it read it %d times", n)
		}

		// Invariant 8: what it showed stays, and it says why it is old.
		s.change(func() { s.err = errors.New("its folder does not answer") })
		p.wait(5 * time.Second)
		p.shows("Not read since 00:0", "folder does not")
		p.key("page up")
		p.wait(time.Second)
		p.shows("Not read since 00:0", "Weigh a parcel", "done")
		s.change(func() { s.err = nil })
		put(job("SHOP-2", "To Do", "Another"))
		p.wait(5 * time.Second)
		p.shows("Weigh a parcel", "it is not on the board any more")
	})
}

// An agent that merges leaves a broken file for a while, and two agents can take one number. The page stays with its file.
func TestAnOpenTaskWhoseFileBreaks(t *testing.T) {
	t.Parallel()
	k := job("SHOP-1", "In Progress", "Weigh a parcel")
	k.File = "shop-1 - Weigh.md"
	other := job("SHOP-1", "To Do", "Print a label")
	other.File = "shop-1 - Print.md"
	s := &disk{all: map[string][]core.Board{"/shop/.git": {planned("/shop", k)}}}
	withTasks(t, s, func(p *pane, a *agent, _ *hub) {
		a.say(in("/shop", session("a", core.Working)))
		p.wait(35 * time.Second)
		p.tap(openTask("/shop", "SHOP-1"))
		p.wait(time.Second)
		b := planned("/shop")
		b.Unread = []core.Unread{{Name: "shop-1 - Weigh.md", File: "shop-1 - Weigh.md", Err: errors.New("it has a merge conflict")}}
		s.change(func() { s.all["/shop/.git"] = []core.Board{b} })
		p.wait(5 * time.Second)
		p.shows("Weigh a parcel", "it could not be read: it has a")
		k.Status = "Done"
		for _, list := range [][]core.Task{{other, k}, {k}, {k, other}} {
			s.change(func() { s.all["/shop/.git"] = []core.Board{planned("/shop", list...)} })
			p.wait(5 * time.Second)
			p.shows("✓ SHOP-1 Weigh a parcel", "done")
			p.hides("Could not")
			p.hides("Print a label")
		}
	})
}

// A board moves for a task that somebody works on, and for one with a question. What is done has a mark that stands still.
func TestABoardOfDoneTasksStandsStill(t *testing.T) {
	t.Parallel()
	for name, status := range map[string]string{"done": "Done", "at work": "In Progress", "a question": "To Do"} {
		t.Run(name, func(t *testing.T) {
			k, does := job("SHOP-1", status, "Weigh a parcel"), core.Working
			if name == "a question" {
				k.Asks, does = []core.Question{{Text: "Now?"}}, core.AtRest
			}
			b := core.Join("/shop", "shop", []core.Copy{{Tree: core.Tree{Folder: "/shop", Branch: "shop-1-weigh"}, Works: []string{"/shop"}, Statuses: []string{"To Do", "In Progress", "Done"}, Tasks: []core.Task{k}}})
			s := &disk{all: map[string][]core.Board{"/shop/.git": {b}}}
			runMoving(t, app.App{Boards: s.boards, Repositories: new(hub).repositories}, func(p *pane, a *agent, _ *counting) {
				a.say(in("/shop", session("a", does)))
				p.wait(35 * time.Second)
				p.tap(openBoard("/shop"))
				p.wait(time.Second)
				p.tap(column(map[string]int{"done": 2, "at work": 1, "a question": 0}[name]))
				p.wait(2 * time.Second)
				p.shows("Weigh a parcel")
				was := p.worked()
				p.wait(10 * time.Second)
				if n := p.worked() - was; (n > 100) != (name != "done") {
					t.Errorf("in ten seconds the loop worked %d times", n)
				}
			})
		})
	}
}

// The page of a task moves for a session that works there and for a question, and stands still without them.
func TestThePageOfATaskMovesOnlyWithAReason(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		status, branch string
		asks           []core.Question
		moves          bool
	}{
		"nothing": {"To Do", "main", nil, false}, "a session works": {"To Do", "shop-1-weigh", nil, true},
		"a question": {"To Do", "main", []core.Question{{Text: "Now?"}}, true}, "a question on what is done": {"Done", "main", []core.Question{{Text: "Now?"}}, false},
	} {
		t.Run(name, func(t *testing.T) {
			k := job("SHOP-1", c.status, "Weigh a parcel")
			k.Asks = c.asks
			b := core.Join("/shop", "shop", []core.Copy{{Tree: core.Tree{Folder: "/shop", Branch: c.branch}, Works: []string{"/shop"}, Statuses: []string{"To Do", "In Progress", "Done"}, Tasks: []core.Task{k}}})
			s := &disk{all: map[string][]core.Board{"/shop/.git": {b}}}
			runMoving(t, app.App{Boards: s.boards, Repositories: new(hub).repositories}, func(p *pane, a *agent, _ *counting) {
				a.say(in("/shop", session("a", core.Working)))
				p.wait(35 * time.Second)
				p.tap(openBoard("/shop"))
				p.wait(time.Second)
				p.tap(column(map[string]int{"To Do": 0, "Done": 2}[c.status]))
				p.wait(time.Second)
				p.tap(openTask("/shop", "SHOP-1"))
				p.wait(4 * time.Second)
				p.shows("SHOP-1 Weigh a parcel")
				was := p.worked()
				p.wait(10 * time.Second)
				if n := p.worked() - was; (n > 100) != c.moves {
					t.Errorf("in ten seconds the loop worked %d times", n)
				}
			})
		})
	}
}

// A board moves by itself. So a tap just after that does nothing, as on every page.
func TestInvariant12ATapOnABoardThatChanged(t *testing.T) {
	t.Parallel()
	s := &disk{all: map[string][]core.Board{"/shop/.git": {planned("/shop", many("In Progress", 3)...)}}}
	withTasks(t, s, func(p *pane, a *agent, _ *hub) {
		a.say(in("/shop", session("a", core.Working)))
		p.wait(35 * time.Second)
		p.tap(openBoard("/shop"))
		p.wait(3 * time.Second)
		x, y := p.find(openTask("/shop", "SHOP-1"))
		s.change(func() { s.all["/shop/.git"] = []core.Board{planned("/shop", many("In Progress", 3)[1:]...)} })
		for strings.Contains(p.now().String(), "SHOP-1") {
			p.wait(50 * time.Millisecond)
		}
		p.send(at(tty.Press, x, y), at(tty.Release, x, y))
		p.wait(100 * time.Millisecond)
		p.shows("In Progress 2", "SHOP-2") // still the board
	})
}

// Its text can begin with a table, on its page and in a pane of a few rows.
func TestATaskThatBeginsWithATable(t *testing.T) {
	t.Parallel()
	k := job("SHOP-1", "To Do", "Weigh a parcel")
	k.Parts = []core.Passage{{Name: "Description", Text: "| Parcel | Grams |\n|---|--:|\n| small | 5 |"}}
	s, h := &disk{all: map[string][]core.Board{"/shop/.git": {planned("/shop", k)}}}, &hub{}
	runApp(t, app.App{Repositories: h.repositories, Boards: s.boards, Markdown: reader.Markdown}, func(p *pane, a *agent, _ *counting) {
		a.say(in("/shop", session("a", core.Working)))
		p.wait(35 * time.Second)
		p.resize(50, 90, 0, 0)
		p.wait(time.Second)
		p.tap(openTask("/shop", "SHOP-1"))
		for _, rows := range []int{90, 17} {
			p.resize(50, rows, 0, 0)
			p.wait(time.Second)
			p.shows("Parcel │ Grams", "small  │     5")
		}
	})
}

func TestWhatATaskSays(t *testing.T) {
	t.Parallel()
	k := core.Task{
		ID: "SHOP-1", Title: "Weigh a parcel", Status: "In Progress", Priority: "high", Milestone: "m-1", Parent: "SHOP-9",
		Assignees: []string{"@ana", "@bo"}, Labels: []string{"mail"}, Needs: []string{"SHOP-2", "SHOP-7"},
		Criteria: []core.Check{{Number: 1, Text: "It says `grams`", Checked: true}, {Number: 2, Text: "It says kilograms, also for one that is very heavy"}}, Finishing: []core.Check{{Number: 1, Text: "The help says it"}},
		Parts: []core.Passage{{Name: "Final Summary", Text: "All done"}, {Name: "Description", Text: "---\nNobody knows"}, {Name: "Implementation Notes", Text: "See src/a.ts"}, {Name: "Acceptance Criteria", Text: "It must be fast"}, {Name: "Implementation Notes", Text: "And again"}, {Name: "Implementation Plan", Text: "1. Buy one"}, {Name: "Comments", Text: "Which one?"}, {Name: "Empty", Text: "\n"}},
	}
	scale := job("SHOP-2", "To Do", "Buy a scale")
	scale.Parts = []core.Passage{{Name: "Definition of Done", Text: "It weighs"}}
	s := &disk{all: map[string][]core.Board{"/shop/.git": {planned("/shop", k, scale)}}}
	for name, md := range map[string]func(string) []core.Paragraph{"with marks": reader.Markdown, "plain": nil} {
		t.Run(name, func(t *testing.T) {
			h := &hub{}
			runApp(t, app.App{Repositories: h.repositories, Boards: s.boards, Markdown: md}, func(p *pane, a *agent, _ *counting) {
				a.say(in("/shop", session("a", core.Working)))
				p.wait(35 * time.Second)
				p.resize(50, 90, 0, 0)
				p.wait(time.Second)
				p.tap(openTask("/shop", "SHOP-1"))
				p.wait(time.Second)
				text, from := p.now().String(), 0
				for _, want := range []string{
					"SHOP-1 Weigh a parcel", "shop · high priority", "milestone m-1", "mail", "given to @ana, @bo", "part of SHOP-9", "○ SHOP-2 Buy a scale", "still holds this task", "SHOP-7", "not read",
					"1 of 2 checked", "✓ It says", "○ It says kilograms", "next", "\n    is very heavy", "DONE MEANS", "0 of 1", "○ The help", "Description", "Nobody knows", "It must be fast", "Plan", "1. Buy one", "Notes", "See src/a.ts", "And again", "Summary", "All done", "Comments", "Which one?",
				} {
					i := strings.Index(text[from:], want)
					if i < 0 {
						t.Errorf("%q is not there, or not in its place:\n%s", want, text)
					}
					from += i + len(want)
				}
				p.hides("Empty")
				p.tap(openTask("/shop", "SHOP-2"))
				p.wait(time.Second)
				p.shows("○ SHOP-2 Buy a scale", " to do ", "Definition of done", "It weighs")
				p.tap(screen.Action{Kind: screen.GoBack})
				p.wait(time.Second)
				p.resize(50, 17, 0, 0) // a pane of a few rows has it as a text
				p.wait(time.Second)
				p.shows("SHOP-1 · In Progress · high · shop", "waits for SHOP-2 Buy a scale", "waits for SHOP-7 (not read)", "for @ana, @bo · milestone m-1 · part of SHOP-9", "Nobody knows")
			})
		})
	}
}
