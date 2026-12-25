package screen

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// Invariant 8: a project says what git said, and what it did not.
func TestInvariant8HomeSaysWhatGitDidNotSay(t *testing.T) {
	t.Parallel()
	odd := errors.New("odd")
	with := func(at time.Time, err error, list ...core.Tree) core.Repo {
		r := core.Repo{Dir: "/shop/.git", Name: "shop"}
		r.Trees = core.Source[[]core.Tree]{Value: list, At: at, Err: err}
		return r
	}
	for name, c := range map[string]struct {
		repo core.Repo
		want []string
	}{
		"one":           {with(now, nil, core.Tree{}), []string{"1 worktree ", "nothing changed"}},
		"several":       {with(now, nil, core.Tree{Changed: 3}, core.Tree{}, core.Tree{Gone: true}), []string{"3 worktrees ", "3 files", "its folder is missing", "1 more, nothing changed"}},
		"one is odd":    {with(now, nil, core.Tree{Changed: 3}, core.Tree{Err: odd}), []string{"2 worktrees ", "3 files", "✗ ", "not read: odd"}},
		"on its way":    {with(time.Time{}, nil), []string{"looking…"}},
		"never":         {with(time.Time{}, odd), []string{"✗ not read", "✗ shop not read: odd"}},
		"not this time": {with(now, odd, core.Tree{}), []string{"1 worktree ", "✗ shop not read since 10:00: odd"}},
	} {
		p := picture()
		p.Repos = []core.Repo{c.repo}
		f := Draw(View{Picture: p}, 60, 60)
		has(t, f, append(c.want, "WORKTREES", "│ shop ")...)
		if !slices.ContainsFunc(f.Taps, func(a Tap) bool { return a.Do == openTrees(c.repo) }) {
			t.Errorf("%s: it cannot be opened", name)
		}
	}
	p := picture(asks, asks, asks)
	p.Repos = []core.Repo{with(now, nil, core.Tree{Changed: 1})}
	has(t, Draw(View{Picture: p}, 60, 12), "shop: 1 worktree · 1 with uncommitted changes")
}

// forest is projects whose worktrees stand in every way that their card tells.
func forest() core.Picture {
	ago := func(m int) time.Time { return now.Add(-time.Duration(m) * time.Minute) }
	at := func(name, folder string, state core.State) core.Session {
		return core.Session{ID: name, Name: name, Folder: folder, State: state, Since: ago(3), Began: ago(3), Last: "Half the time."}
	}
	asks := at("bakes", "/bakery.oven", core.Asking)
	asks.Want = "has a question"
	p := picture(at("counter", "/bakery.button/src", core.Working), asks, at("docs", "/bakery.long", core.AtRest), at("till", "/till", core.Working))

	b := repo("bakery", core.Pull{Number: 94, Stage: core.Ready, Branch: "button"}, core.Pull{Number: 95, Stage: core.Failing, Branch: "oven"})
	b.Trees.Set([]core.Tree{
		{Folder: "/bakery", Branch: "main", Main: true, Changed: 1},
		{Folder: "/bakery.quiet", Branch: "quiet"},
		{Folder: "/bakery.keys", Branch: "keys"},
		{Folder: "/bakery.button", Branch: "button", Changed: 4},
		{Folder: "/bakery.long", Branch: "feature/a-very-long-name-for-a-branch-that-goes-on", Changed: 1},
		{Folder: "/bakery.sent", Branch: "sent"},
		{Folder: "/bakery.oven", Branch: "oven", Changed: 7},
		{Folder: "/bakery.card", Branch: "bak-54-card", Changed: 2},
		{Folder: "/bakery.gone", Branch: "gone", Gone: true},
		{Folder: "/bakery.odd", Branch: "odd", Err: errors.New("git failed: odd")},
		{Folder: "/bakery.flags", Branch: "flags"},
	}, nil, now)
	b.Stands.Set(core.Stands{Main: "main", Fetched: ago(120), Trees: map[string]core.Standing{
		"/bakery":        {Touched: ago(30), Added: 113, Tracks: true, Late: 3},
		"/bakery.button": {Touched: ago(3), Added: 212, Removed: 38, Unpushed: 2, Files: map[string]string{"look.go": ""}},
		"/bakery.long": {Touched: ago(150), Added: 3, Removed: 3, Behind: 14, Files: map[string]string{
			"a/deep/folder/with/the/frame_that_is_read_first.rs": "", "b.go": "", "z.go": "", "c.go": "same"}},
		"/bakery.sent": {Touched: ago(400), Unpushed: 1, Behind: 1, Files: map[string]string{"c.go": "same"}},
		"/bakery.oven": {Touched: ago(0), Added: 540, Removed: 12, Files: map[string]string{
			"a/deep/folder/with/the/frame_that_is_read_first.rs": "", "b.go": "", "z.go": ""}},
		"/bakery.card":  {Touched: ago(60), Added: 64, Removed: 9, Unpushed: 2, Conflicts: []string{"look.go"}},
		"/bakery.keys":  {Left: core.Past{Number: 93, Merged: true}, Unpushed: 2},
		"/bakery.flags": {Left: core.Past{Number: 80}, Unpushed: 1},
	}}, nil, now)
	core.Share(b.Trees.Value, b.Stands.Value.Trees)
	b.Rooms = map[string]core.Room{"/bakery.keys": {Bytes: 400_000_000, At: now}, "/bakery.flags": {Bytes: 3_100_000_000, At: now}}

	till := repo("till")
	till.Trees.Set([]core.Tree{{Folder: "/till", Branch: "main", Main: true}, {Folder: "/till.a", Branch: "a"}, {Folder: "/till.b", Branch: "b"}}, nil, now)
	till.Stands.Set(core.Stands{Main: "main", Fetched: ago(5), Trees: map[string]core.Standing{"/till": {Tracks: true}}}, nil, now)

	notes := repo("notes")
	notes.Trees.Set([]core.Tree{{Folder: "/notes", Branch: "main", Main: true, Changed: 1}}, nil, now)
	notes.Stands.Set(core.Stands{Trees: map[string]core.Standing{"/notes": {Touched: ago(14), Added: 18, Removed: 2, Unpushed: 1}}}, nil, now)
	p.Repos = []core.Repo{b, till, notes}

	task := core.Task{ID: "BAK-54", Title: "Pay by card", Status: "In Progress", Moved: now, Updated: now}
	board := core.Join("/bakery", "bakery", []core.Copy{
		{Tree: b.Trees.Value[0], Statuses: []string{"To Do", "In Progress", "Done"}, Tasks: []core.Task{task}},
		{Tree: b.Trees.Value[7], Statuses: []string{"To Do", "In Progress", "Done"}, Tasks: []core.Task{task}},
	})
	return withBoards(p, board)
}

// woodOf is the rows of the card of a project, without its edges.
func woodOf(t *testing.T, f *Frame, r core.Repo) (rows []string, x, y int) {
	t.Helper()
	i := slices.IndexFunc(f.Taps, func(a Tap) bool { return a.Do == openTrees(r) })
	if i < 0 {
		t.Fatalf("there is no card:\n%s", f)
	}
	x, y = f.Taps[i].X, f.Taps[i].Y
	for _, l := range f.Rows[y:] {
		if l[x].Text == "╰" {
			break
		}
		row := ""
		for _, c := range l[x+2 : x+f.Taps[i].W-2] {
			row += c.Text
		}
		rows = append(rows, strings.TrimRight(row, " "))
	}
	return rows, x, y
}

// The order of the worktrees, and all that is known about each of them. A long line goes on in the next row.
func TestTheCardOfTheWorktrees(t *testing.T) {
	t.Parallel()
	p := forest()
	for _, w := range []int{46, 47, 95, 137, 288} {
		f := Draw(View{Picture: p}, w, 400)
		rows, _, _ := woodOf(t, f, p.Repos[0])
		text := strings.Join(strings.Fields(strings.Join(rows, " ")), " ")
		at := 0
		for _, want := range []string{
			"bakery 11 worktrees", "2 left over · about 3.5 GB",
			"● main where you work", "30 min ago", "1 file +113 −0", "behind origin by 3, fetched 2 h ago",
			"✗ bakery.card", "1 h ago", "on bak-54-card", "2 files +64 −9", "2 commits not pushed", "will not merge cleanly into main:", "look.go", "BAK-54", "no session", "diff ›",
			"● bakery.oven", "just now", "7 files +540 −12", "also changed in bakery.long:", "b.go", "and 1 more", "bakes", "✗ #95", "diff ›",
			"○ bakery.long", "2 h 30 min ago", "on feature/a-very-long-name-for-a-branch-that-goes-on", "1 file +3 −3", "behind main by 14", "also changed in bakery.oven:", "and 1 more", "docs",
			"● bakery.sent", "1 commit not pushed · behind main by 1", "no session, no task",
			"◐ bakery.button", "3 min ago", "4 files +212 −38", "2 commits not pushed", "counter", "✓ #94", "diff ›",
			"○ bakery.gone", "its folder is missing", "✗ bakery.odd", "not read: git failed: odd",
			"○ bakery.keys", "about 0.4 GB", "left over: #93 is merged", "○ bakery.flags", "about 3.1 GB", "left over: #80 is closed",
			"1 more, nothing changed",
			"a/deep/folder/with/the/frame_that_is_read_first.rs",
		} {
			flat := text[at:]
			if strings.HasPrefix(want, "a/deep") {
				flat = text
			}
			if strings.HasPrefix(want, "on feature/") || strings.HasPrefix(want, "a/deep") { // it is broken in the middle of the word
				flat, want = strings.ReplaceAll(flat, " ", ""), strings.ReplaceAll(want, " ", "")
				if !strings.Contains(flat, want) {
					t.Errorf("at %d columns there is no %q:\n%s", w, want, strings.Join(rows, "\n"))
				}
				continue
			}
			i := strings.Index(flat, want)
			if i < 0 {
				t.Fatalf("at %d columns there is no %q, or not at its place:\n%s", w, want, strings.Join(rows, "\n"))
			}
			at += i + len(want)
		}
		if strings.Contains(text, "…") {
			t.Errorf("at %d columns something is cut:\n%s", w, strings.Join(rows, "\n"))
		}
		rows, _, _ = woodOf(t, f, p.Repos[1])
		if text := strings.Join(rows, "\n"); !strings.Contains(text, "◐ main") || !strings.Contains(text, "level with origin, fetched 5 min ago") || !strings.Contains(text, "2 more, nothing changed") {
			t.Errorf("at %d columns:\n%s", w, text)
		}
		rows, _, _ = woodOf(t, f, p.Repos[2])
		if text := strings.Join(rows, "\n"); !strings.Contains(text, "● main") || !strings.Contains(text, "1 commit not pushed") || strings.Contains(text, "origin") {
			t.Errorf("at %d columns:\n%s", w, text)
		}
	}
}

// Yellow is only for what the user has to do.
func TestWhoseMoveAWorktreeIs(t *testing.T) {
	t.Parallel()
	p := forest()
	f := Draw(View{Picture: p}, 137, 400)
	rows, x, y := woodOf(t, f, p.Repos[0])
	colour := func(after, text string) Color {
		t.Helper()
		seen := after == ""
		for i, l := range rows {
			seen = seen || strings.Contains(l, after)
			if before, _, ok := strings.Cut(l, text); ok && seen {
				return f.Rows[y+i][x+2+Width(before)].FG
			}
		}
		t.Fatalf("there is no %q after %q", text, after)
		return Color{}
	}
	for _, c := range []struct {
		after, text string
		want        Color
	}{
		{"", "● main", warn}, {"", "✗ bakery.card", bad}, {"", "● bakery.oven", warm}, {"", "○ bakery.long", quiet}, {"", "● bakery.sent", warn},
		{"", "◐ bakery.button", calm}, {"", "○ bakery.keys", quiet},
		{"bakery.card", "2 commits not pushed", warn}, {"bakery.button", "2 commits not pushed", quiet}, {"bakery.sent", "1 commit not pushed", warn},
		{"", "behind main by 14", quiet}, {"", "behind origin by 3", warn}, {"", "will not merge", bad}, {"", "also changed in", warn},
		{"bakery.card", "no session", warn}, {"bakery.button", "+212", good}, {"bakery.button", "−38", bad},
	} {
		if got := colour(c.after, c.text); got != c.want {
			t.Errorf("%q after %q is %v, want %v", c.text, c.after, got, c.want)
		}
	}
}

// The rows of a worktree lead to its changes, and all others to the page of the project.
func TestAWorktreeOpensItsChanges(t *testing.T) {
	t.Parallel()
	p := forest()
	for _, w := range []int{46, 137, 288} {
		f := Draw(View{Picture: p}, w, 400)
		rows, x, y := woodOf(t, f, p.Repos[0])
		want := openTrees(p.Repos[0])
		for i, l := range rows {
			switch {
			case strings.TrimSpace(l) == "", strings.Contains(l, "nothing changed"):
				want = openTrees(p.Repos[0])
			case strings.Contains(l, "bakery."), strings.Contains(l, "● main"):
				if name := strings.Fields(l)[1]; !strings.HasSuffix(name, ":") && len([]rune(l)) > 2 && l[0] != ' ' {
					want = openChanges(core.Tree{Folder: "/" + strings.Replace(name, "main", "bakery", 1)})
				}
			}
			if a := f.At(x+3, y+i); a == nil || a.Do != want {
				t.Errorf("at %d columns %q opens %+v, want %+v", w, l, a, want)
			}
		}
	}
}

// Invariant 8: what could not be found out is said, and what is not known is left out.
func TestInvariant8WhatIsNotKnownOfAWorktree(t *testing.T) {
	t.Parallel()
	odd := errors.New("odd")
	r := repo("shop")
	r.Trees.Set([]core.Tree{{Folder: "/shop", Branch: "main", Main: true}, {Folder: "/shop.a", Branch: "a", Changed: 2}}, nil, now)
	draw := func() *Frame {
		p := picture()
		p.Repos = []core.Repo{r}
		return Draw(View{Picture: p}, 60, 60)
	}
	f := draw()
	has(t, f, "2 files", "nothing changed")
	for _, not := range []string{"origin", "+0", "pushed", "behind", "merge"} {
		if strings.Contains(f.String(), not) {
			t.Errorf("%q is on the screen:\n%s", not, f)
		}
	}
	r.Stands.Set(core.Stands{}, odd, now)
	r.Past.Set(nil, odd, now)
	has(t, draw(), "✗ shop: what is pushed and merged not read: odd", "✗ shop: old pull requests not read: odd", "2 files")
	r.Pulls.Err = odd
	if f := draw(); strings.Contains(f.String(), "old pull requests") {
		t.Errorf("it is said twice:\n%s", f)
	}
	r.Stands = core.Source[core.Stands]{}
	r.Stands.Set(core.Stands{Main: "main", Trees: map[string]core.Standing{"/shop": {Tracks: true}, "/shop.a": {Err: odd}}}, nil, now)
	has(t, draw(), "not all of it read: odd", "level with origin at the last fetch")
}
