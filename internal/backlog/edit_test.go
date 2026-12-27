package backlog_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/backlog"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/world"
)

func TestMain(m *testing.M) {
	world.StandIn()
	os.Exit(m.Run())
}

// edits has the invented Backlog.md, a project with a task, and a way to read that.
func edits(t *testing.T) (w *world.World, c backlog.Command, file string, read func() core.Task) {
	t.Helper()
	w, err := world.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(w.Close)
	k := world.Planned("WEB-12")
	k.Text += "\n## Definition of Done\n<!-- DOD:BEGIN -->\n- [ ] #1 It is merged\n<!-- DOD:END -->\n" + world.Planned("WEB-15").Text[strings.Index(world.Planned("WEB-15").Text, "\n## Questions"):]
	dir := filepath.Join(w.Home, "dev/storefront.icons")
	if err := world.PutTask(dir, k); err != nil {
		t.Fatal(err)
	}
	file = world.TaskFile(dir, k)
	return w, backlog.Command{Name: filepath.Join(w.Bin, "backlog"), Env: append(w.Env(), "BACKLOG_CWD=/")}, file, func() core.Task {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		got, err := backlog.ParseTask(text)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
}

func TestBacklogMakesTheChange(t *testing.T) {
	t.Parallel()
	w, c, file, read := edits(t)
	third := core.Edit{Kind: core.TickCriterion, Task: "WEB-12", Path: file, At: 3, Text: "Nothing is lost when the connection breaks"}
	merged := core.Edit{Kind: core.TickFinishing, Task: "WEB-12", Path: file, At: 1, Text: "It is merged"}
	back, unmerged := third, merged
	back.Clear, unmerged.Clear = true, true
	answer := core.Edit{Kind: core.AnswerQuestion, Task: "WEB-12", Path: file, At: 1, Text: "May the page leave out the pictures on a train?", Words: `--author "no"; $(echo one)`}
	for _, e := range []core.Edit{third, merged, back, unmerged, answer} {
		if err := c.Edit(t.Context(), e); err != nil {
			t.Fatalf("%+v: %v", e, err)
		}
		switch there, made := e.Of(read()); {
		case e.Kind == core.AnswerQuestion && there, e.Kind != core.AnswerQuestion && !made:
			t.Errorf("%+v is not in the file", e)
		}
	}
	if err := c.Edit(t.Context(), back); err != nil { // somebody did it already, so there is nothing to do
		t.Error(err)
	}
	want := []string{
		`storefront.icons ["task" "edit" "WEB-12" "--check-ac" "3"]`, `storefront.icons ["task" "edit" "WEB-12" "--check-dod" "1"]`,
		`storefront.icons ["task" "edit" "WEB-12" "--uncheck-ac" "3"]`, `storefront.icons ["task" "edit" "WEB-12" "--uncheck-dod" "1"]`,
		`storefront.icons ["task" "answer" "--" "WEB-12" "1" "--author \"no\"; $(echo one)"]`,
	}
	if got := w.Changed(); !slices.Equal(got, want) {
		t.Errorf("it ran\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if text := read().Passage("Questions & answers"); !strings.Contains(text, "> "+answer.Words) {
		t.Errorf("the answer is not as it was written:\n%s", text)
	}
}

// tries is the same with a task to verify that has one criterion left, and the three ways to say what came of it.
func tries(t *testing.T) (w *world.World, c backlog.Command, file string, read func() core.Task, works, failed core.Edit) {
	t.Helper()
	w, c, file, read = edits(t)
	settings := filepath.Join(w.Home, "dev/storefront.icons/backlog/config.yml")
	if err := os.WriteFile(settings, []byte("project_name: \"storefront\"\nstatuses: [\"To Do\", \"In Progress\", \"To verify\", \"Done\"]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stands(t, file, "To verify")
	k := read()
	works = core.Edit{Kind: core.TickCriterion, Task: "WEB-12", Path: file, At: 3, Text: "Nothing is lost when the connection breaks", To: "Done", From: "To verify", Since: k.Moved}
	failed = works
	failed.Kind, failed.To, failed.Words = core.FailedTry, "In Progress", `--force; $(echo one) "lost"`
	return w, c, file, read, works, failed
}

// stands gives the task another status, as somebody with an editor does.
func stands(t *testing.T, file, status string) {
	t.Helper()
	text, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	head, rest, _ := strings.Cut(string(text), "\nstatus: ")
	_, rest, _ = strings.Cut(rest, "\n")
	if err := os.WriteFile(file, []byte(head+"\nstatus: "+status+"\n"+rest), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestATryThatWentWellEndsTheTask(t *testing.T) {
	t.Parallel()
	w, c, _, read, works, _ := tries(t)
	if err := c.Edit(t.Context(), works); err != nil {
		t.Fatal(err)
	}
	if k := read(); k.Status != "Done" || k.Met() != 3 {
		t.Errorf("it is %q with %d met", k.Status, k.Met())
	}
	if got, want := w.Changed(), []string{`storefront.icons ["task" "edit" "WEB-12" "--check-ac" "3" "--status=Done"]`}; !slices.Equal(got, want) {
		t.Errorf("it ran %q, want %q", got, want)
	}
}

func TestATaskWithNothingLeftToTickIsFinished(t *testing.T) {
	t.Parallel()
	w, c, _, read, works, _ := tries(t)
	tick := works
	tick.To, tick.From, tick.Since = "", "", time.Time{}
	finish := works
	finish.Kind, finish.At, finish.Text = core.FinishTask, 0, ""
	if u, _ := errors.AsType[core.Unmade](c.Edit(t.Context(), finish)); u.How != core.NotTried { // one is open
		t.Errorf("it is %+v", u)
	}
	for _, e := range []core.Edit{tick, finish} {
		if err := c.Edit(t.Context(), e); err != nil {
			t.Fatal(err)
		}
	}
	if k := read(); k.Status != "Done" {
		t.Errorf("it is %q", k.Status)
	}
	if got, want := w.Changed(), []string{`storefront.icons ["task" "edit" "WEB-12" "--check-ac" "3"]`, `storefront.icons ["task" "edit" "WEB-12" "--status=Done"]`}; !slices.Equal(got, want) {
		t.Errorf("it ran %q, want %q", got, want)
	}
}

// Invariant 5: the words are one argument, and nothing of them is an option.
func TestInvariant5WhatFailedIsOnlyANote(t *testing.T) {
	t.Parallel()
	w, c, file, read, _, failed := tries(t)
	if err := c.Edit(t.Context(), failed); err != nil {
		t.Fatal(err)
	}
	k := read()
	text, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if k.Status != "In Progress" || k.Met() != 2 || !strings.Contains(string(text), "\n"+failed.Words+"\n") || !strings.Contains(string(text), "The phone sends its basket late") {
		t.Errorf("it is %q with %d met, and the file is\n%s", k.Status, k.Met(), text)
	}
	if got, want := w.Changed(), []string{`storefront.icons ["task" "edit" "WEB-12" "--append-notes=--force; $(echo one) \"lost\"" "--status=In Progress"]`}; !slices.Equal(got, want) {
		t.Errorf("it ran\n%q, want\n%q", got, want)
	}
}

// Between the first tap and the second one somebody else moved the task, or it has no words to say what failed.
func TestATryIsNotAnsweredTwice(t *testing.T) {
	t.Parallel()
	w, c, file, _, works, failed := tries(t)
	silent := failed
	silent.Words = ""
	nowhere := failed
	nowhere.To = ""
	stand := func(e core.Edit, why string) {
		t.Helper()
		if u, _ := errors.AsType[core.Unmade](c.Edit(t.Context(), e)); u.How != core.NotTried || u.Why != "this task changed, look again" {
			t.Errorf("%s: it is %+v", why, u)
		}
	}
	stand(silent, "no words")
	stand(nowhere, "no status")
	stands(t, file, "In Progress")
	stand(works, "moved, it works")
	stand(failed, "moved, it does not")
	if got := w.Changed(); len(got) > 0 {
		t.Errorf("it ran %q", got)
	}
}

func TestNothingIsRunIfTheTaskChanged(t *testing.T) {
	t.Parallel()
	w, c, file, _ := edits(t)
	good := core.Edit{Kind: core.TickCriterion, Task: "WEB-12", Path: file, At: 3, Text: "Nothing is lost when the connection breaks"}
	for name, change := range map[string]func(*core.Edit){
		"another text":     func(e *core.Edit) { e.Text = "Nothing is lost" },
		"another place":    func(e *core.Edit) { e.At = 2 },
		"another task":     func(e *core.Edit) { e.Task = "WEB-1" },
		"the file is gone": func(e *core.Edit) { e.Path += "x" },
		"it is no task":    func(e *core.Edit) { e.Path = filepath.Join(filepath.Dir(file), "../config.yml") },
		"answered already": func(e *core.Edit) { e.Kind, e.At, e.Text, e.Words = core.AnswerQuestion, 2, "Now?", "Yes" },
		"no words of an answer": func(e *core.Edit) {
			e.Kind, e.At, e.Text = core.AnswerQuestion, 1, "May the page leave out the pictures on a train?"
		},
		"nothing to do": func(e *core.Edit) { e.Kind = core.NoEdit },
	} {
		e := good
		change(&e)
		u, ok := errors.AsType[core.Unmade](c.Edit(t.Context(), e))
		if !ok || u.How != core.NotTried || u.Why != "this task changed, look again" {
			t.Errorf("%s: it says %+v", name, u)
		}
	}
	if got := w.Changed(); len(got) > 0 {
		t.Errorf("it ran %q", got)
	}
}

func TestWhyAChangeWasNotMade(t *testing.T) {
	t.Parallel()
	w, c, file, _ := edits(t)
	e := core.Edit{Kind: core.TickCriterion, Task: "WEB-12", Path: file, At: 3, Text: "Nothing is lost when the connection breaks"}
	refused := func(why string) string {
		t.Helper()
		if err := w.Refuses(why); err != nil {
			t.Fatal(err)
		}
		u, _ := errors.AsType[core.Unmade](c.Edit(t.Context(), e))
		if u.How != core.Refused {
			t.Errorf("it is %+v", u)
		}
		return u.Why
	}
	// Invariant 5: its words are from outside.
	if got := refused("Task WEB-12 has different text here.\n\x1b[2JEdit the displayed version on branch \"other\"\u202e.\n\nmore\n"); got != `Backlog.md refused: Task WEB-12 has different text here. Edit the displayed version on branch "other".` {
		t.Errorf("it says %q", got)
	}
	if got := refused(" \n"); got != "Backlog.md refused: exit status 1" {
		t.Errorf("it says %q", got)
	}

	c.Name = "/usr/bin/true" // says that it did it
	if u, _ := errors.AsType[core.Unmade](c.Edit(t.Context(), e)); u.How != core.Uncertain || u.Why != "Backlog.md says that it is done, but the file does not have it" {
		t.Errorf("it is %+v", u)
	}

	// One that is not there is not looked for anywhere else.
	c.Name = filepath.Join(t.TempDir(), "backlog")
	if u, _ := errors.AsType[core.Unmade](c.Edit(t.Context(), e)); u.How != core.NotTried || u.Why != "Backlog.md is not installed" || c.There() {
		t.Errorf("it is %+v, %v", u, c.There())
	}
}

func TestABacklogThatHangsIsEnded(t *testing.T) {
	t.Parallel()
	_, c, file, _ := edits(t)
	c.Name = filepath.Join(t.TempDir(), "backlog")
	if err := os.WriteFile(c.Name, []byte("#!/bin/sh\nexec sleep 60\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	ctx, end := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer end()
	e := core.Edit{Kind: core.TickCriterion, Task: "WEB-12", Path: file, At: 3, Text: "Nothing is lost when the connection breaks"}
	if u, _ := errors.AsType[core.Unmade](c.Edit(ctx, e)); u.How != core.Uncertain || u.Why != "Backlog.md took too long, and the file does not have it yet" {
		t.Errorf("it is %+v", u)
	}
}

// Backlog.md may leave something running that still has its output. A change that was made is not called refused.
func TestWhatBacklogLeavesRunningDoesNotLoseTheChange(t *testing.T) {
	t.Parallel()
	_, c, file, read := edits(t)
	real := c.Name
	c.Name = filepath.Join(t.TempDir(), "backlog")
	if err := os.WriteFile(c.Name, []byte("#!/bin/sh\n(sleep 5 &)\nexec '"+real+"' \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	e := core.Edit{Kind: core.TickCriterion, Task: "WEB-12", Path: file, At: 3, Text: "Nothing is lost when the connection breaks"}
	err := c.Edit(t.Context(), e)
	if _, made := e.Of(read()); err != nil || !made {
		t.Errorf("got %v, and it is in the file: %v", err, made)
	}
}
