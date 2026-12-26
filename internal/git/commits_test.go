package git

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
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
	subject, err := r.run(t.Context(), docs, "log", "-1", "--format=%s")
	if err != nil {
		t.Fatal(err)
	}
	subject = strings.TrimSpace(subject)
	whole := at(docs, "HEAD")
	folders := []string{w.Home, "relative", filepath.Join(w.Home, "gone"), shop, docs}
	got, err := r.Commits(t.Context(), []string{"abcdef0123", both, "--help", tree, one}, folders)
	if want := map[string]core.Commit{
		both: {Hash: whole, In: []string{shop, docs}, Subject: subject, On: "main"}, one: {Hash: one, In: []string{shop}, Subject: "More", On: "main"},
	}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, %v, want %v", got, err, want)
	}
	if got, err := (Repos{Command: "git-that-is-nowhere"}).Commits(t.Context(), nil, folders); err != nil || len(got) != 0 {
		t.Errorf("nothing to ask: got %v, %v", got, err)
	}
}

// It says "on main" only of what is there, and it knows the main branch by the name that the server gave it.
func TestWhetherACommitIsOnTheMainBranch(t *testing.T) {
	t.Parallel()
	dev, r := made(t)
	shop := filepath.Join(dev, "storefront")
	git(t, r, shop, "switch", "-q", "-c", "trial")
	git(t, r, shop, "-c", "user.name=Ada", "-c", "user.email=ada@example.com", "commit", "-q", "--allow-empty", "-m", "Try \x1b[31mred")
	tried, base := git(t, r, shop, "rev-parse", "HEAD")[:8], git(t, r, shop, "rev-parse", "main")[:8]
	on := func() (string, string) {
		got, err := r.Commits(t.Context(), []string{tried, base}, []string{shop})
		if err != nil || got[tried].Subject != "Try red" {
			t.Errorf("got %+v, %v", got, err)
		}
		return got[tried].On, got[base].On
	}
	if a, b := on(); a != "" || b != "main" {
		t.Errorf("got %q and %q", a, b)
	}
	git(t, r, shop, "update-ref", "refs/remotes/origin/trial", "trial")
	git(t, r, shop, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/trial")
	if a, b := on(); a != "trial" || b != "trial" {
		t.Errorf("with a main branch of another name: got %q and %q", a, b)
	}
}

// Invariant 8: a repository that cannot be asked is not one without the commit, and the others still answer.
func TestInvariant8AFolderThatGitCannotAskIsAnError(t *testing.T) {
	t.Parallel()
	bad := filepath.Join(t.TempDir(), "git")
	if err := os.WriteFile(bad, []byte("#!/bin/sh\ncase \"$*\" in *good*) case \"$*\" in *cat-file*) echo commit;; esac;; *) echo 'fatal: broken' >&2; exit 128;; esac\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	got, err := Repos{Command: bad}.Commits(t.Context(), []string{"abcdef0123"}, []string{"/bad", "/good"})
	if err == nil || !strings.Contains(err.Error(), "broken") || len(got["abcdef0123"].In) != 1 {
		t.Errorf("got %v, %v", got, err)
	}
	if _, err := (Repos{Command: "git-that-is-nowhere"}).Commits(t.Context(), []string{"abcdef0123"}, []string{"/bad"}); err == nil {
		t.Error("git is missing, and nothing says so")
	}
}
