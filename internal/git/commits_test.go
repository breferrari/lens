package git

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/world"
)

func TestWhichFoldersHaveACommit(t *testing.T) {
	t.Parallel()
	w, err := world.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(w.Close)
	r := Repos{Env: w.Env()}
	shop, docs := filepath.Join(w.Home, "dev/shop-api"), filepath.Join(w.Home, "dev/docs-site")
	at := func(dir, what string) string {
		s, err := r.run(t.Context(), dir, "rev-parse", what)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(s)
	}
	if _, err := r.run(t.Context(), shop, "-c", "user.name=Ada", "-c", "user.email=ada@example.com", "commit", "-q", "--allow-empty", "-m", "More"); err != nil {
		t.Fatal(err)
	}
	both, one, tree := at(docs, "HEAD")[:8], at(shop, "HEAD"), at(docs, "HEAD^{tree}")[:9]
	folders := []string{w.Home, "relative", filepath.Join(w.Home, "gone"), shop, docs}
	got, err := r.Commits(t.Context(), []string{"abcdef0123", both, "--help", tree, one}, folders)
	if want := map[string][]string{both: {shop, docs}, one: {shop}}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, %v, want %v", got, err, want)
	}
	if got, err := (Repos{Command: "git-that-is-nowhere"}).Commits(t.Context(), nil, folders); err != nil || len(got) != 0 {
		t.Errorf("nothing to ask: got %v, %v", got, err)
	}
}

// Invariant 8: a repository that cannot be asked is not one without the commit, and the others still answer.
func TestInvariant8AFolderThatGitCannotAskIsAnError(t *testing.T) {
	t.Parallel()
	bad := filepath.Join(t.TempDir(), "git")
	if err := os.WriteFile(bad, []byte("#!/bin/sh\ncase \"$*\" in *good*) echo commit;; *) echo 'fatal: broken' >&2; exit 128;; esac\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	got, err := Repos{Command: bad}.Commits(t.Context(), []string{"abcdef0123"}, []string{"/bad", "/good"})
	if err == nil || !strings.Contains(err.Error(), "broken") || len(got["abcdef0123"]) != 1 {
		t.Errorf("got %v, %v", got, err)
	}
	if _, err := (Repos{Command: "git-that-is-nowhere"}).Commits(t.Context(), []string{"abcdef0123"}, []string{"/bad"}); err == nil {
		t.Error("git is missing, and nothing says so")
	}
}
