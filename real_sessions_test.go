//go:build realsessions

package main

import (
	"cmp"
	"context"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/claude"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/rex"
)

var watch = flag.Duration("watch", time.Minute, "how long to watch the real sessions")

// reads is all this test gets of a terminal, so it cannot type.
type reads interface {
	Panes(context.Context) ([]core.Pane, error)
	Look(context.Context, core.PaneID) (core.Seen, error)
}

// asked is what is kept of one question: never a text from the screen or from the record.
type asked struct {
	kind               string
	first, last        string // "offered", or one of the reader's own reasons
	looks, below       int
	lineBelow          bool // a full line below the question
	inside, outside    bool // what changed by itself while the question stayed the same
	byHand, lasting, n int
}

// TestRealSessions tries the reading rules on the sessions that run on this machine, with the setup of their user.
// Ask them first. It only looks, and it says and keeps nothing but counts and reasons:
//
//	go test -tags realsessions -run TestRealSessions -watch 1h -timeout 2h -v .
func TestRealSessions(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	var (
		term      reads = rex.Terminal{}
		can             = rex.Terminal{}.Abilities()
		agent           = claude.Agent{Dir: filepath.Join(home, ".claude")}
		questions       = map[string]*asked{}
		before          = map[string]core.Seen{}
		count           = map[string]int{}
		rested          = map[string]time.Time{}
		states          = map[string]map[string]bool{}
	)
	report := func() {
		tally := map[string]int{}
		for _, q := range questions {
			tally[fmt.Sprintf("%s: at first %q, at last %q", q.kind, q.first, q.last)]++
			for what, is := range map[string]bool{
				"questions that changed by themselves": q.inside, "questions with a change outside them": q.outside,
				"questions with a full line below them": q.lineBelow, "questions with more than 4 lines below them": q.below > 4,
				"offered with a row left to the pane": q.byHand > 0, "offered with a lasting answer": q.lasting > 0,
			} {
				if is {
					tally[what]++
				}
			}
		}
		maps.Copy(tally, count)
		for what, ids := range states {
			tally["sessions seen "+what] = len(ids)
		}
		var b strings.Builder
		fmt.Fprintf(&b, "%d questions\n", len(questions))
		for _, k := range slices.Sorted(maps.Keys(tally)) {
			fmt.Fprintf(&b, "%5d  %s\n", tally[k], k)
		}
		t.Log(b.String())
	}
	defer report()
	seen := func(what, id string) {
		if states[what] == nil {
			states[what] = map[string]bool{}
		}
		states[what][id] = true
	}

	told := time.Now()
	for end := time.Now().Add(*watch); time.Now().Before(end); time.Sleep(3 * time.Second) {
		if time.Since(told) > 15*time.Minute {
			told = time.Now()
			report()
		}
		panes, err := term.Panes(t.Context())
		if err != nil {
			count["looks at all panes that failed"]++
			continue
		}
		sessions, err := agent.Sessions(t.Context())
		if err != nil {
			count["session files that could not all be read"]++
		}
		for _, s := range core.Place(sessions, panes, can) {
			seen(cmp.Or(string(s.State), "in an unknown state"), s.ID)
			if s.Pane == "" {
				seen("without a certain pane", s.ID)
				continue
			}
			if !s.MayType() {
				count["refused before looking: "+s.NoTyping]++
			}
			resting := s.State == core.AtRest && time.Since(rested[s.ID]) > time.Minute
			if s.State != core.Asking && !resting {
				continue
			}
			look, err := term.Look(t.Context(), s.Pane, 0)
			if err != nil {
				count["looks at one pane that failed"]++
				continue
			}
			if s.State == core.AtRest {
				rested[s.ID] = time.Now()
				time.Sleep(2 * time.Second)
				again, err := term.Look(t.Context(), s.Pane, 0)
				if err != nil {
					continue
				}
				below, _ := under(look, lastLine(look)+1)
				count[fmt.Sprintf("looks at a session at rest with %d lines below its message box", below)]++
				if same(look.Lines, again.Lines) {
					count["looks at a session at rest where nothing moved in 2 seconds"]++
				} else {
					count["looks at a session at rest where something moved in 2 seconds"]++
				}
				continue
			}
			r, ok := look.Record()
			if !ok {
				count["looks without one certain record"]++
				continue
			}
			id := s.ID + r.ID
			p := agent.Prompt(s, look)
			result := cmp.Or(p.Refusal, "offered")
			q := questions[id]
			if q == nil {
				q = &asked{kind: kindOf(r), first: result}
				questions[id] = q
			} else if was, ok := before[id]; ok {
				old := agent.Prompt(s, was)
				if a, ok := old.Part.Of(was); ok && p.Refusal == "" && old.Refusal == "" {
					b, _ := p.Part.Of(look)
					q.inside = q.inside || !same(a, b)
					q.outside = q.outside || same(a, b) && !same(was.Lines, look.Lines)
				}
			}
			before[id] = look
			q.last, q.looks, q.byHand, q.n, q.lasting = result, q.looks+1, len(p.ByHand), len(p.Answers), 0
			for _, a := range p.Answers {
				if a.Lasting {
					q.lasting++
				}
			}
			if p.Refusal == "" {
				q.below, q.lineBelow = under(look, p.Part.To)
			}
		}
	}
}

// kindOf is one of a few words of ours.
func kindOf(r core.Record) string {
	switch {
	case r.Kind == "question", r.Kind == "permission" && !strings.Contains(r.Msg, "(MCP)"):
		return r.Kind
	case r.Kind == "permission":
		return "permission for an MCP tool"
	}
	return "another kind"
}

func same(a, b []core.Line) bool { return slices.Equal(a, b) }

func full(l core.Line) bool {
	return strings.HasPrefix(strings.TrimSpace(l.Text), "────────")
}

func lastLine(s core.Seen) int {
	for i := len(s.Lines) - 1; i >= 0; i-- {
		if full(s.Lines[i]) {
			return i
		}
	}
	return len(s.Lines)
}

// under counts the lines with a text from a row on, and says whether one of them is a full line.
func under(s core.Seen, from int) (n int, line bool) {
	for i := from; i < len(s.Lines); i++ {
		if strings.TrimSpace(s.Lines[i].Text) != "" {
			n++
		}
		line = line || full(s.Lines[i])
	}
	return n, line
}
