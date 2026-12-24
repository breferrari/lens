package backlog

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

func task(id, status, title string) string {
	return "---\nid: " + id + "\ntitle: " + title + "\nstatus: " + status + "\ncreated_date: 2026-01-01\n---\n"
}

// folder makes some files in a new folder, whose name has no links in it.
func folder(t *testing.T, files map[string]string) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	write(t, dir, files)
	return dir
}

func boards(t *testing.T, r *Reader, g core.Ground) []core.Board {
	t.Helper()
	list, err := r.Boards(t.Context(), g)
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func titles(b core.Board) (out []string) {
	for _, k := range b.Tasks {
		out = append(out, k.ID+" "+k.Title)
	}
	return out
}

func unread(b core.Board) (out []string) {
	for _, u := range b.Unread {
		out = append(out, u.Name+": "+u.Err.Error())
	}
	return out
}

func TestAProjectIsFoundFromBelow(t *testing.T) {
	t.Parallel()
	dir := folder(t, map[string]string{
		"shop/backlog/config.yml": "project_name: Shop\n", "shop/backlog/tasks/a-1 - x.md": task("A-1", "To Do", "one"), "shop/src/deep/x.ts": "",
		"docs/backlog/tasks/b-1 - x.md": task("B-1", "To Do", "only called so"), "odd/backlog": "a file",
	})
	link := filepath.Join(dir, "link")
	if err := os.Symlink(filepath.Join(dir, "shop/src"), link); err != nil {
		t.Fatal(err)
	}
	for from, want := range map[string]int{"shop": 1, "shop/src/deep": 1, "link": 1, "docs": 0, "odd": 0, "gone": 0, "": 0} {
		at := filepath.Join(dir, from)
		list := boards(t, new(Reader), core.Ground{Dir: at, Folders: []string{at}})
		if len(list) != want {
			t.Errorf("from %q there are %d", from, len(list))
			continue
		}
		if want == 1 && (list[0].Name != "Shop" || list[0].Dir != filepath.Join(dir, "shop") || len(list[0].Trees) != 1 || !slices.Equal(list[0].Trees[0].Works, []string{at})) {
			t.Errorf("from %q there is %+v", from, list[0])
		}
	}
}

func TestEveryWorktreeIsRead(t *testing.T) {
	t.Parallel()
	const config = "/web/backlog/config.yml"
	dir := folder(t, map[string]string{
		"a" + config: "", "a/web/backlog/tasks/w-1 - x.md": task("W-1", "To Do", "one"), "a/web/backlog/completed/w-3 - x.md": task("W-3", "Done", "x"),
		"a.b" + config: "", "a.b/web/backlog/tasks/w-2 - x.md": task("W-2", "To Do", "two"), "a.b/web/backlog/tasks/w-3 - x.md": task("W-3", "To Do", "three"),
		"a.old/web/x.ts": "", "other/x": "",
	})
	at := func(s string) string { return filepath.Join(dir, s) }
	g := core.Ground{Dir: at("a/.git"), Err: errors.New("git did not answer in time"), Trees: []core.Tree{
		{Folder: at("a"), Branch: "main", Main: true}, {Folder: at("a.b"), Branch: "b"}, {Folder: at("a.old"), Branch: "old"}, {Folder: at("a.gone"), Branch: "gone"},
	}, Folders: []string{at("a.b/web"), at("a.old")}}
	list := boards(t, new(Reader), g)
	if len(list) != 1 {
		t.Fatalf("got %+v", list)
	}
	b := list[0]
	if got := titles(b); b.Dir != at("a/web") || len(b.Trees) != 3 || !slices.Equal(got, []string{"W-1 one", "W-2 two"}) {
		t.Errorf("got %q, %+v", got, b)
	}
	if got, want := unread(b), []string{"the worktree a.gone: its folder is missing", "other worktrees: git did not answer in time"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if !slices.Equal(b.Trees[1].Works, []string{at("a.b/web")}) || b.Trees[0].Works != nil {
		t.Errorf("got %+v", b.Trees)
	}

	// From a worktree that is older than the tasks, those of its repository are found, if they are where Lens can know it.
	write(t, dir, map[string]string{"a/backlog/config.yml": "project_name: All\n"})
	g.Folders = []string{at("a.old")}
	if list = boards(t, new(Reader), g); len(list) != 1 || list[0].Name != "All" || !slices.Equal(list[0].Trees[2].Works, g.Folders) {
		t.Errorf("got %+v", list)
	}
}

func TestAWorkspaceNamesItsProjects(t *testing.T) {
	t.Parallel()
	dir := folder(t, map[string]string{"all/backlog/config.yml": "projects: [./api, web, ../out, /etc, sly, gone]\n", "all/api/x": "", "all/web/x": "", "out/x": ""})
	if err := os.Symlink(filepath.Join(dir, "out"), filepath.Join(dir, "all/sly")); err != nil {
		t.Fatal(err)
	}
	all := filepath.Join(dir, "all")
	b := boards(t, new(Reader), core.Ground{Folders: []string{all}})[0]
	if want := []string{filepath.Join(all, "api"), filepath.Join(all, "web")}; !slices.Equal(b.Projects, want) {
		t.Errorf("got %q, want %q", b.Projects, want)
	}
	const outside = ": it is outside the workspace"
	if got, want := unread(b), []string{"the project ../out" + outside, "the project /etc" + outside, "the project sly" + outside, "the project gone: its folder is missing"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Invariant 8: each reason is there without the path, which nobody could read in a narrow pane.
func TestInvariant8WhatCannotBeReadHasItsReason(t *testing.T) {
	t.Parallel()
	const at = "backlog/tasks/a-1 - x.md"
	dir := folder(t, map[string]string{"backlog/config.yml": "", at: task("A-1", "To Do", "one"), "backlog/tasks/a-2 - x.md": task("A-2", "To Do", "Broken: colon")})
	deny := func(name string, mode os.FileMode) {
		t.Helper()
		if err := os.Chmod(filepath.Join(dir, name), mode); err != nil {
			t.Fatal(err)
		}
	}
	r, g := new(Reader), core.Ground{Folders: []string{dir}}
	deny(at, 0)
	if got := unread(boards(t, r, g)[0]); len(got) != 2 || got[0] != "a-1 - x.md: permission denied" || !strings.HasPrefix(got[1], "a-2 - x.md: title in line 3") {
		t.Errorf("got %q", got)
	}
	deny(at, 0o600) // nothing else changed, and it is read again
	if b := boards(t, r, g)[0]; !slices.Equal(titles(b), []string{"A-1 one"}) || len(b.Unread) != 1 {
		t.Errorf("got %q and %q", titles(b), unread(b))
	}
	deny("backlog/tasks", 0)
	b := boards(t, r, g)[0]
	deny("backlog/tasks", 0o700)
	if got := unread(b); len(got) != 1 || got[0] != "the tasks: the folder could not be read: permission denied" {
		t.Errorf("got %q", got)
	}
	deny("backlog/config.yml", 0)
	r = new(Reader)
	if b := boards(t, r, g)[0]; b.Err == nil || b.Err.Error() != "backlog/config.yml: permission denied" {
		t.Errorf("got %v", b.Err)
	}
}

func TestWhatDidNotChangeIsNotReadAgain(t *testing.T) {
	t.Parallel()
	const name = "backlog/tasks/a-1 - x.md"
	dir := folder(t, map[string]string{"backlog/config.yml": "", name: task("A-1", "To Do", "one")})
	at := filepath.Join(dir, name)
	s, err := os.Stat(at)
	if err != nil {
		t.Fatal(err)
	}
	r, g := new(Reader), core.Ground{Folders: []string{dir}}
	put := func(title string, when time.Time) {
		t.Helper()
		write(t, dir, map[string]string{name: task("A-1", "To Do", title)})
		if err := os.Chtimes(at, when, when); err != nil {
			t.Fatal(err)
		}
	}
	for i, c := range []struct {
		title string
		when  time.Time
		want  string
	}{{"one", s.ModTime(), "one"}, {"two", s.ModTime(), "one"}, {"two", s.ModTime().Add(1), "two"}, {"three", s.ModTime().Add(1), "three"}} {
		put(c.title, c.when)
		if got := titles(boards(t, r, g)[0]); !slices.Equal(got, []string{"A-1 " + c.want}) {
			t.Errorf("%d: got %q, want %s", i, got, c.want)
		}
	}
	if err := os.Remove(at); err != nil {
		t.Fatal(err)
	}
	if b := boards(t, r, g)[0]; len(b.Tasks) != 0 || len(r.files) != 1 {
		t.Errorf("got %q, and it keeps %d files", titles(b), len(r.files))
	}
}

// A disk that does not answer costs one read that hangs, and not one more at each look.
func TestADiskThatHangsIsReadOnce(t *testing.T) {
	t.Parallel()
	r := &Reader{busy: map[string]bool{"/x": true}}
	if _, err := r.Boards(t.Context(), core.Ground{Dir: "/x"}); err == nil {
		t.Error("it looked again")
	}
	ctx, stop := context.WithCancel(t.Context())
	stop()
	if _, err := r.Boards(ctx, core.Ground{Dir: "/y"}); err != nil && !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
	// What is no file would never end.
	dir := folder(t, map[string]string{"backlog/config.yml": "", "backlog/tasks/x": ""})
	if err := syscall.Mkfifo(filepath.Join(dir, "backlog/tasks/a-1 - x.md"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := unread(boards(t, r, core.Ground{Folders: []string{dir}})[0]); !slices.Equal(got, []string{"a-1 - x.md: it is no file"}) {
		t.Errorf("got %q", got)
	}
}
