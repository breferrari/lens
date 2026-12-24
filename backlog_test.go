package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var idOf = regexp.MustCompile(`(?m)^id: *['"]?([\w.-]+)`)

// sameID names the files under a folder that have the id of an earlier one. A task keeps its id when it is archived.
func sameID(dir string) (twice []string, n int, err error) {
	first := map[string]string{}
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".md" {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		m := idOf.FindSubmatch(b)
		if m == nil {
			return nil
		}
		id := strings.ToLower(string(m[1]))
		if was, ok := first[id]; ok {
			twice = append(twice, id+" is in "+was+" and in "+p)
		} else {
			first[id] = p
		}
		n++
		return nil
	})
	return twice, n, err
}

// Two clones that have not fetched each other can give two tasks the same id. Backlog.md says so, but ends without an error.
func TestNoTwoTasksHaveTheSameID(t *testing.T) {
	twice, n, err := sameID("backlog")
	if err != nil || n < 30 {
		t.Fatalf("read %d tasks: %v", n, err)
	}
	for _, s := range twice {
		t.Errorf("%s: give one of them a new id", s)
	}
}

func TestTheSameIDIsFound(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"tasks/a.md": "---\nid: LENS-7\ntitle: a\n---\n", "archive/tasks/b.md": "---\nid: 'lens-7'\ntitle: b\n---\n",
		"tasks/c.md": "---\nid: LENS-7.1\ntitle: c\n---\n", "tasks/d.md": "---\nid: LENS-70\ntitle: d\n---\n",
	} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	twice, n, err := sameID(dir)
	if err != nil || n != 4 || len(twice) != 1 || !strings.Contains(twice[0], "a.md") || !strings.Contains(twice[0], "b.md") {
		t.Errorf("got %q of %d, %v", twice, n, err)
	}
}
