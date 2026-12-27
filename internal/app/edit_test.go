package app_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/tty"
)

// editor is a Backlog.md that takes a second, and writes on the disk of a test.
type editor struct {
	mu    sync.Mutex
	disk  *disk
	gone  bool
	err   error
	more  time.Duration // than a second
	asked []core.Edit
	take  func(core.Request) error // what "lens" calls, through the socket
}

func (e *editor) there() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return !e.gone
}

func (e *editor) edit(ctx context.Context, x core.Edit) error {
	e.mu.Lock()
	e.asked = append(e.asked, x)
	err, takes := e.err, time.Second+e.more
	e.mu.Unlock()
	select {
	case <-time.After(takes):
	case <-ctx.Done():
		return ctx.Err()
	}
	if err != nil {
		return err
	}
	e.disk.change(func() {
		k := e.disk.all["/shop/.git"][0].Tasks[0]
		k.Criteria, k.Asks = slices.Clone(k.Criteria), slices.Clone(k.Asks)
		switch x.Kind {
		case core.AnswerQuestion:
			k.Asks = slices.DeleteFunc(k.Asks, func(q core.Question) bool { return q.Number == x.At })
		case core.FailedTry:
			k.Parts = append(slices.Clone(k.Parts), core.Passage{Name: "Implementation Notes", Text: x.Words})
		case core.TickCriterion:
			k.Criteria[x.At-1].Checked = !x.Clear
		}
		if x.To != "" {
			k.Status, k.Moved = x.To, time.Now()
		}
		e.disk.all["/shop/.git"] = []core.Board{withTask(e.disk.all["/shop/.git"][0], k)}
	})
	return nil
}

// withTask is a board whose only task is another one now.
func withTask(b core.Board, k core.Task) core.Board {
	return core.Join(b.Dir, b.Name, []core.Copy{{Tree: core.Tree{Folder: b.Dir, Branch: "main"}, Works: []string{b.Dir}, Statuses: b.Statuses, Tasks: []core.Task{k}}})
}

func (e *editor) requests(ctx context.Context, take func(core.Request) error) error {
	e.change(func() { e.take = take })
	<-ctx.Done()
	return nil
}

func (e *editor) change(f func()) {
	e.mu.Lock()
	defer e.mu.Unlock()
	f()
}

// onATask opens the page of a task that can be changed.
func onATask(t *testing.T, test func(p *pane, a *agent, e *editor)) {
	t.Helper()
	onATaskIn(t, func(p *pane, a *agent, e *editor, _ *counting) { test(p, a, e) })
}

// onATaskIn gives the terminal too.
func onATaskIn(t *testing.T, test func(p *pane, a *agent, e *editor, c *counting)) {
	t.Helper()
	k := job("SHOP-1", "In Progress", "Weigh a parcel")
	k.Path = "/shop/backlog/tasks/shop-1 - x.md"
	k.Criteria = []core.Check{{Number: 1, Place: 1, Text: "It says grams", Checked: true}, {Number: 2, Place: 2, Text: "It says pounds"}}
	k.Asks = []core.Question{{Number: 3, Text: "Which scale?"}}
	e := &editor{disk: &disk{all: map[string][]core.Board{"/shop/.git": {planned("/shop", k)}}}}
	runApp(t, app.App{Repositories: new(hub).repositories, Boards: e.disk.boards, Edit: e.edit, Edits: e.there, Requests: e.requests}, func(p *pane, a *agent, c *counting) {
		a.say(in("/shop", session("a", core.Working)))
		p.wait(35 * time.Second)
		p.resize(50, 60, 0, 0)
		p.wait(time.Second)
		p.tap(openTask("/shop", "SHOP-1"))
		p.wait(time.Second)
		test(p, a, e, c)
	})
}

var (
	pounds = core.Edit{Kind: core.TickCriterion, Task: "SHOP-1", Path: "/shop/backlog/tasks/shop-1 - x.md", At: 2, Text: "It says pounds"}
	scale  = core.Edit{Kind: core.AnswerQuestion, Task: "SHOP-1", Path: "/shop/backlog/tasks/shop-1 - x.md", At: 3, Text: "Which scale?"}
)

func chooses(e core.Edit) screen.Action  { return screen.Action{Kind: screen.Choose, Edit: e} }
func confirms(e core.Edit) screen.Action { return screen.Action{Kind: screen.Confirm, Edit: e} }

func (e *editor) times(t *testing.T, want ...core.Edit) {
	t.Helper()
	e.change(func() {
		if !slices.Equal(e.asked, want) {
			t.Errorf("Backlog.md was asked for %+v, want %+v", e.asked, want)
		}
	})
}

func TestTwoTapsTickACriterion(t *testing.T) {
	t.Parallel()
	onATask(t, func(p *pane, _ *agent, e *editor) {
		p.tap(chooses(pounds))
		p.shows("tap again to tick it")
		x, y := p.find(confirms(pounds))
		p.wait(100 * time.Millisecond)
		p.tap(confirms(pounds)) // invariant 12: a finger that came down twice
		p.wait(time.Second)
		e.times(t)
		p.shows("tap again to tick it")

		p.tap(confirms(pounds))
		p.shows("ticking…")
		p.send(at(tty.Press, x, y), at(tty.Release, x, y))
		p.key("enter")
		p.wait(400 * time.Millisecond)
		p.shows("ticking…", "1 of 2 checked")
		p.key("enter")
		p.wait(time.Second)
		p.shows("all 2 checked", "✓ It says pounds")
		p.hides("ticking")
		e.times(t, pounds)

		back := pounds
		back.Clear = true
		p.wait(time.Second)
		p.tap(chooses(back))
		p.wait(time.Second)
		p.shows("tap again to untick it")
		p.key("enter")
		p.wait(2 * time.Second)
		p.shows("1 of 2 checked", "○ It says pounds")
		e.times(t, pounds, back)
	})
}

func TestWhyACriterionWasNotTicked(t *testing.T) {
	t.Parallel()
	onATask(t, func(p *pane, _ *agent, e *editor) {
		e.change(func() {
			e.err = core.Unmade{How: core.Refused, Why: "Backlog.md refused: Task SHOP-1 has different text here."}
		})
		p.tap(chooses(pounds))
		p.wait(time.Second)
		p.tap(confirms(pounds))
		p.wait(2 * time.Second)
		p.shows("Backlog.md refused: Task SHOP-1 has", "○ It says pounds", "1 of 2 checked")
		p.hides("tap again to tick it") // it takes two new taps
		e.times(t, pounds)

		// It ends somewhere else, so it says of which task.
		p.tap(chooses(pounds))
		p.wait(time.Second)
		p.tap(confirms(pounds))
		p.key("h")
		p.wait(3 * time.Second)
		p.shows("SESSIONS", "SHOP-1: Backlog.md refused")
	})
}

// While a line is marked, somebody else writes the task.
func TestAMarkIsGoneWhenTheTaskChanges(t *testing.T) {
	t.Parallel()
	onATask(t, func(p *pane, _ *agent, e *editor) {
		p.tap(chooses(pounds))
		p.wait(time.Second)
		e.disk.change(func() {
			k := e.disk.all["/shop/.git"][0].Tasks[0]
			k.Criteria = slices.Clone(k.Criteria)
			k.Criteria[1].Text = "It says stones"
			e.disk.all["/shop/.git"] = []core.Board{planned("/shop", k)}
		})
		p.wait(3 * time.Second)
		p.shows("this task changed, look again", "It says stones")
		p.hides("tap again")
		p.key("enter")
		p.wait(2 * time.Second)
		e.times(t)
	})
}

func TestWithoutBacklogNothingCanBeTicked(t *testing.T) {
	t.Parallel()
	onATask(t, func(p *pane, _ *agent, e *editor) {
		e.change(func() { e.gone = true })
		p.wait(3 * time.Second)
		p.shows("Backlog.md is not installed, so Lens cannot", "○ It says pounds", "Which scale?")
		if p.has(screen.Choose) || p.has(screen.Write) {
			t.Errorf("something can be changed:\n%s", p.now())
		}
	})
}

func TestTheAnswerGoesToTheQuestionOfTheTask(t *testing.T) {
	t.Parallel()
	onATask(t, func(p *pane, _ *agent, e *editor) {
		write := screen.Action{Kind: screen.Write, Edit: scale}
		p.tap(write)
		p.wait(time.Second)
		p.shows("write your answer", "Answer SHOP-1", "Which scale?")
		p.types("2 -h") // these are keys of their own elsewhere
		p.wait(time.Second)
		p.shows("2 -h", "Enter sends it")
		e.times(t)
		p.tap(p.button(screen.GoBack, "")) // what was written is kept
		p.wait(time.Second)
		p.hides("2 -h")
		p.key("w")
		p.wait(time.Second)
		p.shows("2 -h")

		e.change(func() { e.err = errors.New("no") })
		p.key("enter")
		p.shows("answering…")
		p.key("enter")
		p.wait(2 * time.Second)
		p.shows("no", "Answer the question")
		e.change(func() { e.err = nil })
		p.tap(write)
		p.wait(time.Second)
		said := scale
		said.Words = "2 -h"
		p.tap(confirms(said))
		p.wait(2 * time.Second)
		p.hides("IT ASKS YOU")
		p.hides("Answer the question")
		e.times(t, said, said)
	})
}

// The question gets its answer elsewhere while the user writes one.
func TestAnAnswerIsNotSentOnceTheQuestionIsGone(t *testing.T) {
	t.Parallel()
	onATask(t, func(p *pane, _ *agent, e *editor) {
		p.key("w")
		p.wait(time.Second)
		p.types("mine")
		e.disk.change(func() {
			k := e.disk.all["/shop/.git"][0].Tasks[0]
			k.Asks = nil
			e.disk.all["/shop/.git"] = []core.Board{planned("/shop", k)}
		})
		p.wait(3 * time.Second)
		p.shows("that question is not open any more", "mine")
		p.key("enter")
		p.wait(2 * time.Second)
		e.times(t)
		if !strings.Contains(p.now().String(), "mine") {
			t.Errorf("the words are gone:\n%s", p.now())
		}
	})
}

// A Lens without a pane that makes room for another one first lets the change end that Backlog.md is making.
func TestAChangeIsNotCutOffForAnotherStart(t *testing.T) {
	t.Parallel()
	for name, back := range map[string]bool{"the pane stays closed": false, "the closing is undone": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var e *editor
			onATaskIn(t, func(p *pane, _ *agent, on *editor, c *counting) {
				list := func(l ...core.Pane) {
					c.mu.Lock()
					defer c.mu.Unlock()
					c.List = l
				}
				e = on
				var take func(core.Request) error
				e.change(func() { e.more, take = 30*time.Second, e.take })
				p.tap(chooses(pounds))
				p.wait(time.Second)
				p.tap(confirms(pounds))
				list(core.Pane{ID: "other", PIDs: []int{8}})
				if err := take(core.Request{Start: true}); err != nil {
					t.Errorf("it stays: %v", err)
				}
				if back {
					list(core.Pane{ID: "mine", PIDs: []int{99}})
				}
				p.wait(40 * time.Second)
				p.key("h")
				if back { // it is seen again, so it is not to end any more
					p.shows("SESSIONS")
				} else {
					p.hides("SESSIONS")
				}
			})
			if done := e.disk.all["/shop/.git"][0].Tasks[0].Criteria[1].Checked; !done {
				t.Error("the change was cut off")
			}
		})
	}
}

// onATry opens the page of a task that is built and waits for the user's own try.
func onATry(t *testing.T, test func(p *pane, e *editor, works, failed core.Edit)) {
	t.Helper()
	onATask(t, func(p *pane, _ *agent, e *editor) {
		var works core.Edit
		e.disk.change(func() {
			b := e.disk.all["/shop/.git"][0]
			b.Statuses = []string{"To Do", "In Progress", "To verify", "Done"}
			k := b.Tasks[0]
			k.Status, k.Asks, k.Moved = "To verify", nil, time.Now().Add(-time.Hour).UTC()
			e.disk.all["/shop/.git"] = []core.Board{withTask(b, k)}
			works = pounds
			works.To, works.From, works.Since = "Done", "To verify", k.Moved
		})
		p.wait(3 * time.Second)
		failed := works
		failed.Kind, failed.To = core.FailedTry, "In Progress"
		test(p, e, works, failed)
	})
}

// press taps the button below the page and not the card that does the same.
func (p *pane) press(a screen.Action) {
	p.t.Helper()
	for _, b := range p.now().Taps {
		if b.Do == a && b.Bar {
			x, y := b.X+b.W/2, b.Y+b.H/2
			p.send(at(tty.Press, x, y), at(tty.Release, x, y))
			return
		}
	}
	p.t.Fatalf("there is no button for %+v:\n%s", a, p.now())
}

func TestTwoTapsSayThatItWorks(t *testing.T) {
	t.Parallel()
	onATry(t, func(p *pane, e *editor, works, _ core.Edit) {
		p.shows("waits for your try", "YOUR TRY", "try this")
		p.press(chooses(works))
		p.wait(100 * time.Millisecond)
		p.shows("Tap again: Done")
		p.press(confirms(works)) // invariant 12: a finger that came down twice
		p.wait(time.Second)
		e.times(t)
		p.shows("Tap again: Done")

		p.press(confirms(works))
		p.shows("ticking…")
		p.key("enter")
		p.wait(3 * time.Second)
		p.shows("all 2 checked", " done ", "SHOP-1 is Done")
		p.hides("your try")
		e.times(t, works)
	})
}

func TestWhatDoesNotWorkIsNotedOnTheTask(t *testing.T) {
	t.Parallel()
	onATry(t, func(p *pane, e *editor, _, failed core.Edit) {
		write := screen.Action{Kind: screen.Write, Edit: failed}
		p.tap(write)
		p.wait(time.Second)
		p.shows("YOUR TRY", "It says pounds", "what did you see?")
		p.key("enter")  // no words
		p.types("2 -h") // these are keys of their own elsewhere
		p.wait(time.Second)
		p.shows("2 -h", "Note it on SHOP-1, back to In Progress")
		e.times(t)
		p.tap(p.button(screen.GoBack, "")) // what was written is kept
		p.wait(time.Second)
		p.hides("2 -h")

		e.change(func() { e.err = errors.New("no") })
		p.tap(write)
		p.wait(time.Second)
		p.shows("2 -h")
		p.key("enter")
		p.shows("noting…")
		p.key("enter")
		p.wait(2 * time.Second)
		p.shows("no", "It does not")
		e.change(func() { e.err = nil })
		p.tap(write)
		p.wait(time.Second)
		said := failed
		said.Words = "2 -h"
		p.tap(confirms(said))
		p.wait(3 * time.Second)
		p.shows("in progress", "SHOP-1 is back to In Progress", "2 -h")
		p.hides("YOUR TRY")
		p.hides("Note it on")
		e.times(t, said, said)
	})
}

// Somebody else moves the task while the user has tapped once, or writes.
func TestATryIsNotAnsweredOnceTheTaskMoved(t *testing.T) {
	t.Parallel()
	for name, writes := range map[string]bool{"it works": false, "it does not": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			onATry(t, func(p *pane, e *editor, works, failed core.Edit) {
				if writes {
					p.tap(screen.Action{Kind: screen.Write, Edit: failed})
					p.wait(time.Second)
					p.types("mine")
				} else {
					p.tap(chooses(works))
				}
				p.wait(time.Second)
				e.disk.change(func() {
					b := e.disk.all["/shop/.git"][0]
					k := b.Tasks[0]
					k.Status, k.Moved = "In Progress", time.Now()
					e.disk.all["/shop/.git"] = []core.Board{withTask(b, k)}
				})
				p.wait(3 * time.Second)
				p.shows("this task changed, look again")
				p.key("enter")
				p.wait(2 * time.Second)
				e.times(t)
				if writes {
					p.shows("mine")
				}
			})
		})
	}
}

// A pane of a few rows has the task as a text, and says whose move it is too.
func TestAFewRowsSayWhoseTryItIs(t *testing.T) {
	t.Parallel()
	onATry(t, func(p *pane, e *editor, _, _ core.Edit) {
		p.resize(50, 16, 0, 0)
		p.wait(time.Second)
		p.shows("waits for your try: It says pounds")
	})
}
