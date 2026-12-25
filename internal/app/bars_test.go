package app_test

import (
	"context"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
)

// running is a pull request of "shop" with three checks, of which so many have passed.
func running(done int) core.Pull {
	q := pull("shop", 42, core.Ready, "can be merged")
	if done < 3 {
		q.Stage, q.State = core.Running, "checks running"
	}
	q.Checks, q.Done = 3, done
	for i, name := range []string{"lint", "test", "e2e"} {
		how := core.Runs
		if i < done {
			how = core.Passed
		}
		q.Runs = append(q.Runs, core.Run{Name: name, How: how})
	}
	return q
}

// page is GitHub, for the page of that pull request.
func (h *hub) Open(_ context.Context, r core.Ref, _ []string) (core.Document, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	q := h.lists["shop"][0]
	return core.Document{Ref: q.Ref, Title: q.Title, Pull: &q, Paper: &core.Paper{State: "OPEN", Repo: "shop", Number: 42, Title: q.Title, Checks: q.Runs}}, nil
}

// until waits, a frame at a time, for a text that has to come within some time.
func (p *pane) until(text string, most time.Duration) string {
	p.t.Helper()
	for range most / beat {
		if s := p.now().String(); strings.Contains(s, text) {
			return s
		}
		time.Sleep(beat)
	}
	p.t.Fatalf("%q does not come:\n%s", text, p.now())
	return ""
}

// colourful gives the pane all colours, because with few of them no bar moves.
func (p *pane) colourful() {
	var m tea.ColorProfileMsg
	for m.Profile.String() != "TrueColor" {
		m.Profile++
	}
	p.program.Send(m)
}

func withChecks(t *testing.T, test func(p *pane, a *agent, h *hub)) {
	t.Helper()
	h := &hub{lists: map[string][]core.Pull{"shop": {running(2)}}}
	runMoving(t, app.App{Repositories: h.repositories, Pulls: h.pulls, Openers: map[core.RefKind]core.Opener{core.RefIssue: h}}, func(p *pane, a *agent, _ *counting) {
		a.say(in("/shop", session("a", core.AtRest)))
		p.colourful()
		p.until("2 of 3", 65*time.Second)
		time.Sleep(time.Second) // a list that just moved takes no tap
		test(p, a, h)
	})
}

const (
	counted  = "3 of 3"
	lastWord = "all 3 passed"
)

// The last check ends while Home is open: Lens shows how, and rests after that.
func TestTheEndOfTheChecksIsSeen(t *testing.T) {
	t.Parallel()
	withChecks(t, func(p *pane, _ *agent, h *hub) {
		h.change(func() { h.lists["shop"] = []core.Pull{running(3)} })
		if s := p.until(" ready ", 65*time.Second); !strings.Contains(s, counted) || strings.Contains(s, lastWord) {
			t.Errorf("it has ended at once:\n%s", s)
		}
		time.Sleep(screen.BarBeats * beat)
		p.shows(lastWord)
		p.hides(counted)
	})
}

// What ended before Lens looked for the first time, or while the user was elsewhere for long, is only there.
func TestWhatEndedEarlierDoesNotPlay(t *testing.T) {
	t.Parallel()
	h := &hub{lists: map[string][]core.Pull{"shop": {running(3)}}}
	runMoving(t, app.App{Repositories: h.repositories, Pulls: h.pulls}, func(p *pane, a *agent, _ *counting) {
		p.colourful()
		a.say(in("/shop", session("a", core.AtRest)))
		if s := p.until(" ready ", 65*time.Second); !strings.Contains(s, lastWord) {
			t.Errorf("the first look plays an end:\n%s", s)
		}
	})
	withChecks(t, func(p *pane, _ *agent, h *hub) {
		p.tap(openA)
		h.change(func() { h.lists["shop"] = []core.Pull{running(3)} })
		time.Sleep(5 * time.Minute)
		p.tap(home)
		if s := p.until(" ready ", 65*time.Second); !strings.Contains(s, lastWord) {
			t.Errorf("it plays what ended while the user was elsewhere:\n%s", s)
		}
	})
}

// On the page of a pull request nothing else moves once the last check has ended. Lens draws its end, and then no more.
func TestAPageDrawsTheEndOfItsBar(t *testing.T) {
	t.Parallel()
	withChecks(t, func(p *pane, _ *agent, h *hub) {
		p.tap(screen.Action{Kind: screen.OpenRef, Ref: running(2).Ref})
		p.until("1 running", 5*time.Second)
		h.change(func() { h.lists["shop"] = []core.Pull{running(3)} })
		s := p.until(counted, 65*time.Second)
		if strings.Contains(s, "all 3 passed") {
			t.Errorf("it has ended at once:\n%s", s)
		}
		p.mu.Lock()
		before := p.turns
		p.mu.Unlock()
		time.Sleep(screen.BarBeats * beat)
		p.shows("all 3 passed")
		n := p.worked() - before
		time.Sleep(time.Second)
		before = p.worked()
		time.Sleep(20 * time.Second)
		if rest := p.worked() - before; n < screen.BarBeats*9/10 || rest > 3*screen.Beats {
			t.Errorf("it worked %d times while the bar ended, and %d times in 20 seconds after that", n, rest)
		}
	})
}

// A criterion that is met while the task is open plays there, and the one on Home that nobody saw does not.
func TestACriterionThatIsMetIsSeen(t *testing.T) {
	t.Parallel()
	made := func(met bool) []core.Board {
		k := job("SHOP-1", "In Progress", "Weigh a parcel")
		k.Criteria = []core.Check{{Number: 1, Text: "It says grams", Checked: true}, {Number: 2, Text: "It says pounds", Checked: met}}
		return []core.Board{planned("/shop", k)}
	}
	s := &disk{all: map[string][]core.Board{"/shop/.git": made(false)}}
	runMoving(t, app.App{Boards: s.boards, Repositories: new(hub).repositories}, func(p *pane, a *agent, _ *counting) {
		a.say(in("/shop", session("a", core.AtRest)))
		p.colourful()
		p.until("1 of 2 checked", 65*time.Second)
		time.Sleep(time.Second)
		p.tap(openTask("/shop", "SHOP-1"))
		time.Sleep(3 * time.Second)
		p.shows("CRITERIA")
		s.change(func() { s.all["/shop/.git"] = made(true) })
		p.until("2 of 2 checked", 10*time.Second)
		time.Sleep(screen.BarBeats * beat)
		p.shows("all 2 checked")
		p.tap(home)
		p.shows("all 2 checked")
	})
}
