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
	asked []core.Edit
}

func (e *editor) there() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return !e.gone
}

func (e *editor) edit(ctx context.Context, x core.Edit) error {
	e.mu.Lock()
	e.asked = append(e.asked, x)
	err := e.err
	e.mu.Unlock()
	select {
	case <-time.After(time.Second):
	case <-ctx.Done():
		return ctx.Err()
	}
	if err != nil {
		return err
	}
	e.disk.change(func() {
		k := e.disk.all["/shop/.git"][0].Tasks[0]
		k.Criteria, k.Asks = slices.Clone(k.Criteria), slices.Clone(k.Asks)
		if x.Kind == core.AnswerQuestion {
			k.Asks = slices.DeleteFunc(k.Asks, func(q core.Question) bool { return q.Number == x.At })
		} else {
			k.Criteria[x.At-1].Checked = !x.Clear
		}
		e.disk.all["/shop/.git"] = []core.Board{planned("/shop", k)}
	})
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
	k := job("SHOP-1", "In Progress", "Weigh a parcel")
	k.Path = "/shop/backlog/tasks/shop-1 - x.md"
	k.Criteria = []core.Check{{Number: 1, Place: 1, Text: "It says grams", Checked: true}, {Number: 2, Place: 2, Text: "It says pounds"}}
	k.Asks = []core.Question{{Number: 3, Text: "Which scale?"}}
	e := &editor{disk: &disk{all: map[string][]core.Board{"/shop/.git": {planned("/shop", k)}}}}
	runApp(t, app.App{Repositories: new(hub).repositories, Boards: e.disk.boards, Edit: e.edit, Edits: e.there}, func(p *pane, a *agent, _ *counting) {
		a.say(in("/shop", session("a", core.Working)))
		p.wait(35 * time.Second)
		p.resize(50, 60, 0, 0)
		p.wait(time.Second)
		p.tap(openTask("/shop", "SHOP-1"))
		p.wait(time.Second)
		test(p, a, e)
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
