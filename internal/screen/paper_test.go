package screen

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

var paperNow = time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)

// paperView is a pull request with nine checks, three files and a session at rest.
func paperView(stage core.Stage, state string, change func(*core.Paper, *core.Session)) View {
	now := paperNow
	paper := &core.Paper{State: "OPEN", Repo: "acme/shop", Number: 87, Title: "Show delivery dates", Author: "ada", Made: now.Add(-2 * time.Hour),
		Branch: "dates", Base: "main", URL: "https://github.com/acme/shop/pull/87", AllFiles: 3, Added: 9, Removed: 3,
		Files: []core.File{{Path: "dates.go", Added: 7, Removed: 3}, {Path: "page.go", Added: 1}, {Path: "help.md", Added: 1}},
		Text:  []core.Paragraph{{Spans: []core.Span{{Text: "Checked", Bold: true}}}, {Spans: []core.Span{{Text: "- A day off is not counted"}}}}}
	for i := range 9 {
		began := now.Add(-20 * time.Minute)
		paper.Checks = append(paper.Checks, core.Run{Name: fmt.Sprintf("check-%d", i+1), How: core.Passed, Began: began, Ended: began.Add(time.Duration(i+1) * time.Minute)})
	}
	s := core.Session{ID: "a", Name: "shop", Pane: "p", PID: 1, State: core.AtRest, Since: now.Add(-4 * time.Minute), Folder: "/shop"}
	if change != nil {
		change(paper, &s)
	}
	can := core.Abilities{core.Status: "", core.Send: "", core.Focus: ""}
	records := []core.Record{{ID: "1", State: s.State, PID: 1}}
	p := core.Picture{Now: now, Repos: []core.Repo{{Dir: "/shop", Name: "shop", Folders: []string{"/shop"}}}}
	p.Sessions.Set(core.Place([]core.Session{s}, []core.Pane{{ID: "p", PIDs: []int{1}, Records: records}}, can), nil, now)
	ref := core.Ref{Kind: core.RefIssue, Name: "acme/shop#87", In: "/shop"}
	pull := &core.Pull{Ref: ref, Number: 87, Title: paper.Title, Stage: stage, State: state, Checks: 9, Done: 9}
	if stage == core.Running {
		pull.Done = 6
	}
	p.Repos[0].Pulls.Set([]core.Pull{*pull}, nil, now)
	return View{Picture: p, Can: can, Doc: &core.Document{Ref: ref, Title: paper.Title, Pull: pull, Paper: paper}}
}

func tapFor(f *Frame, k ActionKind, answer string) *Tap {
	for i, t := range f.Taps {
		if t.Do.Kind == k && t.Do.Answer == answer {
			return &f.Taps[i]
		}
	}
	return nil
}

func green(f *Frame) (n int) {
	bg := darker(good, 0.55)
	for _, t := range f.Taps {
		if t.Bar && f.Rows[t.Y][t.X].BG == bg {
			n++
		}
	}
	return n
}

func TestTheButtonsFollowHowAPullRequestStands(t *testing.T) {
	const fix = "The checks of #87 fail. Find out why, fix it and push. Do not merge."
	left := core.Pull{Number: 87}.Messages()[0].Words
	for name, c := range map[string]struct {
		stage  core.Stage
		change func(*core.Paper, *core.Session)
		offers []string
		not    []string
		greens int
		on     string
	}{
		"ready":            {core.Ready, nil, []string{"Merge #87.", left}, []string{fix}, 1, "Merge #87"},
		"failing":          {core.Failing, nil, []string{fix, left}, []string{"Merge #87."}, 1, "Ask it to fix this"},
		"running":          {core.Running, nil, []string{left}, []string{"Merge #87.", fix}, 0, "Merge #87: not yet, 3 checks run"},
		"blocked":          {core.Blocked, nil, []string{left}, []string{"Merge #87.", fix}, 0, "Open on GitHub"},
		"at work":          {core.Ready, func(_ *core.Paper, s *core.Session) { s.State = core.Working }, []string{left}, []string{"Merge #87."}, 1, "Merge #87: not yet, it works"},
		"failing, at work": {core.Failing, func(_ *core.Paper, s *core.Session) { s.State = core.Working }, []string{left}, []string{fix}, 0, "Ask it to fix this: not yet, it works"},
	} {
		for _, w := range []int{46, 137, 288} {
			f := Draw(paperView(c.stage, name, c.change), w, 90)
			has(t, f, c.on, "Open on GitHub")
			for _, a := range c.offers {
				if tapFor(f, Choose, a) == nil {
					t.Errorf("%s at %d: nothing sends %q:\n%s", name, w, a, f)
				}
			}
			for _, a := range c.not {
				if tapFor(f, Choose, a) != nil {
					t.Errorf("%s at %d: it offers %q", name, w, a)
				}
			}
			if tapFor(f, OpenWeb, "") == nil {
				t.Errorf("%s at %d: no way to GitHub", name, w)
			}
			if n := green(f); n != c.greens {
				t.Errorf("%s at %d: %d green buttons, not %d:\n%s", name, w, n, c.greens, f)
			}
		}
	}
}

// What is done stays named only as far as it matters: what failed first, then the slowest.
func TestTheChecksOfAPullRequestAreNamedOnce(t *testing.T) {
	f := Draw(paperView(core.Failing, "1 check failing", func(p *core.Paper, _ *core.Session) { p.Checks[0].How = core.Broken }), 137, 60)
	has(t, f, "1 failing · 8 passed", "failed after 1 min", "and 3 more, all passed")
	s := f.String()
	if a, b := strings.Index(s, "check-1 "), strings.Index(s, "check-9"); a < 0 || a > b {
		t.Errorf("what failed is not first:\n%s", f)
	}
	for _, name := range []string{"check-2 ", "check-3 ", "check-4 "} {
		if strings.Contains(s, name) {
			t.Errorf("%q is named, though it was quick and passed", name)
		}
	}
	if strings.Count(s, "check-9") != 1 {
		t.Errorf("a check is there more than once:\n%s", f)
	}
}

func TestAFileOfAPullRequestOpensItsChanges(t *testing.T) {
	many := func(p *core.Paper, _ *core.Session) {
		for i := range 9 {
			p.Files = append(p.Files, core.File{Path: fmt.Sprintf("more/%d.go", i), Added: 1})
		}
		p.AllFiles = len(p.Files)
	}
	v := paperView(core.Ready, "can be merged", many)
	diff := func(f *Frame, name string) bool {
		for _, t := range f.Taps {
			if t.Do.Kind == OpenRef && t.Do.Ref == (core.Ref{Kind: core.RefDiff, Name: name, In: "acme/shop#87"}) {
				return true
			}
		}
		return false
	}
	f := Draw(v, 137, 90)
	has(t, f, "12 files", "6 more files", "all changes together", "✓ A day off is not counted")
	if !diff(f, "dates.go") || !diff(f, "") || diff(f, "more/8.go") || tapFor(f, AllFiles, "") == nil {
		t.Errorf("the cards of the files do not open what they name:\n%s", f)
	}
	v.AllFiles = true
	if f = Draw(v, 137, 90); !diff(f, "more/8.go") || tapFor(f, AllFiles, "") != nil {
		t.Errorf("not every file is there:\n%s", f)
	}
}

// The tile of a session is the way to its pane, and no button says it again.
func TestAPullRequestLeadsToItsSessionOnce(t *testing.T) {
	f, n := Draw(paperView(core.Ready, "can be merged", nil), 137, 60), 0
	for _, x := range f.Taps {
		if x.Do.Kind == GoToPane {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d ways to the pane:\n%s", n, f)
	}
	has(t, f, "go to its pane ›", "finished 4 min ago")
}

// The buttons stay while the page scrolls.
func TestTheButtonsOfAPullRequestStay(t *testing.T) {
	v := paperView(core.Ready, "can be merged", nil)
	at := tapFor(Draw(v, 46, 40), Choose, "Merge #87.")
	v.Scroll = 10
	then := tapFor(Draw(v, 46, 40), Choose, "Merge #87.")
	if at == nil || then == nil || at.Y != then.Y {
		t.Errorf("the button moved from %v to %v", at, then)
	}
}

// What Lens says has a row of its own below the buttons, and all of the page moves while it comes in.
func TestTheButtonsLeaveRoomForWhatLensSays(t *testing.T) {
	v := paperView(core.Ready, "can be merged", nil)
	v.Note = "opened on this computer: https://github.com/acme/shop/pull/87"
	for _, size := range [][2]int{{46, 90}, {137, 60}, {137, 24}, {288, 60}} {
		f := Draw(v, size[0], size[1])
		for _, b := range f.Taps {
			if b.Bar && b.Do.Kind == OpenWeb && b.Y+b.H > f.floor() {
				t.Errorf("%v: a button stands in the row of the note:\n%s", size, f)
			}
		}
	}
	v.Note, v.Slide = "", 30
	f := Draw(v, 137, 60)
	for y := range f.floor() + 1 {
		for x := range v.Slide {
			if c := f.Rows[y][x]; c.Text != " " || c.BG != (Color{}) {
				t.Fatalf("row %d does not move with the page:\n%s", y, f)
			}
		}
	}
}
