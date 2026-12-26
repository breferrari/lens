package git

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/world"
)

func TestMain(m *testing.M) {
	world.StandIn()
	os.Exit(m.Run())
}

// made gives the invented projects, and what reads them.
func made(t *testing.T) (dev string, r Repos) {
	t.Helper()
	w, err := world.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(w.Close)
	return filepath.Join(w.Home, "dev"), Repos{Env: w.Env()}
}

func git(t *testing.T, r Repos, dir string, args ...string) string {
	t.Helper()
	c := exec.Command("git", args...)
	c.Dir = dir
	c.Env = append(r.Env, "GIT_AUTHOR_NAME=Ada", "GIT_AUTHOR_EMAIL=ada@example.com", "GIT_COMMITTER_NAME=Ada", "GIT_COMMITTER_EMAIL=ada@example.com")
	o, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, o)
	}
	return strings.TrimSpace(string(o))
}

// commit changes a file and gives the hash.
func commit(t *testing.T, r Repos, dir, file, text, message string) string {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	git(t, r, dir, "add", "-A")
	git(t, r, dir, "commit", "-q", "--cleanup=verbatim", "-m", message)
	return git(t, r, dir, "rev-parse", "HEAD")
}

func named(hash string) core.Ref { return core.Ref{Kind: core.RefCommit, Name: hash} }

func text(d core.Document) string {
	var b strings.Builder
	for _, p := range d.Text {
		for _, s := range p.Spans {
			b.WriteString(s.Text)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func TestACommitOpens(t *testing.T) {
	t.Parallel()
	dev, r := made(t)
	shop, docs := filepath.Join(dev, "shop-api"), filepath.Join(dev, "docs-site")
	hash := commit(t, r, docs, "a.txt", "one\n", "Say one\n\nBecause of #39.")
	// Folders that hold no repository, and one that is gone, say nothing about the commit.
	folders := []string{"", "relative", t.TempDir(), filepath.Join(dev, "gone"), shop, docs}
	for _, name := range []string{hash[:7], hash} {
		d, err := r.Open(t.Context(), named(name), folders)
		if err != nil {
			t.Fatal(err)
		}
		if want := (core.Ref{Kind: core.RefCommit, Name: name, In: docs}); d.Ref != want || d.Title != name[:min(9, len(name))] || d.Sub != "commit in docs-site" {
			t.Errorf("got %+v, %q, %q", d.Ref, d.Title, d.Sub)
		}
		if got := text(d); !strings.HasPrefix(got, "Say one\n\nAda, ") || !strings.Contains(got, " ago\n\nBecause of #39.\n") || !strings.Contains(got, "\n+one\n") || !strings.Contains(got, "1 file changed") {
			t.Errorf("got %s", got)
		}
		if !d.Text[0].Cut {
			t.Error("the lines of a change are broken")
		}
		if again, err := r.Open(t.Context(), d.Ref, nil); err != nil || again.Title != d.Title {
			t.Errorf("it does not open again: %v", err)
		}
	}
}

func TestTheChangeGetsItsColours(t *testing.T) {
	t.Parallel()
	dev, r := made(t)
	docs := filepath.Join(dev, "docs-site")
	r.Lines = func(_ context.Context, name, text string) ([]core.Paragraph, string) {
		if !strings.HasSuffix(name, ".diff") || !strings.HasPrefix(text, "Start\n") {
			t.Errorf("got %q, %q", name, text)
		}
		return []core.Paragraph{{Spans: []core.Span{{Text: "coloured"}}}}, "a remark"
	}
	if d, err := r.Open(t.Context(), named(git(t, r, docs, "rev-parse", "HEAD")), []string{docs}); err != nil || text(d) != "coloured\n" || d.Note != "a remark" {
		t.Errorf("got %+v, %v", d, err)
	}
}

func TestWhatIsNoCommitIsNotThere(t *testing.T) {
	t.Parallel()
	dev, r := made(t)
	docs := filepath.Join(dev, "docs-site")
	for _, name := range []string{"abcdef1", strings.Repeat("ab12", 10), git(t, r, docs, "rev-parse", "HEAD^{tree}"), "main", "--help", "-abcdef1", "abc12", ""} {
		if d, err := r.Open(t.Context(), named(name), []string{docs}); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%q: got %+v, %v", name, d, err)
		}
	}
}

// Invariant 8: a git that fails is not one that does not know the commit.
func TestInvariant8GitThatFailsSaysSo(t *testing.T) {
	t.Parallel()
	dev, r := made(t)
	shop, docs := filepath.Join(dev, "shop-api"), filepath.Join(dev, "docs-site")
	hash := git(t, r, docs, "rev-parse", "HEAD")
	fails := func(name string, r Repos, want string) {
		t.Helper()
		if d, err := r.Open(t.Context(), named(hash), []string{docs}); err == nil || errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %+v, %v", name, d, err)
		}
	}
	fails("not installed", Repos{Command: "no-such-git", Env: r.Env}, "git is not installed")
	slow := Repos{Command: script(t, "exec sleep 60"), Env: r.Env, Limit: 100 * time.Millisecond}
	fails("it hangs", slow, context.DeadlineExceeded.Error())
	fails("it breaks", Repos{Command: script(t, `echo "fatal: something \033[2Jbroke" >&2; exit 128`), Env: r.Env}, "git failed: something broke")
	fails("it breaks later", Repos{Command: script(t, `case "$*" in *rev-parse*) echo `+hash+`;; *) echo half; exit 3; esac`), Env: r.Env}, "git failed")

	// One repository that cannot be read does not hide the commit in another.
	config := filepath.Join(shop, ".git/config")
	if err := os.WriteFile(config, []byte("[broken\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Open(t.Context(), named(hash), []string{shop, docs}); err != nil {
		t.Errorf("got %v", err)
	}
	if _, err := r.Open(t.Context(), named("abcdef1"), []string{shop, docs}); err == nil || errors.Is(err, fs.ErrNotExist) {
		t.Errorf("got %v, though one could not be looked in", err)
	}
}

// git may leave something running that still has its output, as its upkeep in the background would. What it said is whole
// when it has ended.
func TestWhatGitLeavesRunningDoesNotLoseTheAnswer(t *testing.T) {
	t.Parallel()
	dev, r := made(t)
	docs := filepath.Join(dev, "docs-site")
	hash := commit(t, r, docs, "a.txt", "one\n", "Say one")
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	r.Command = script(t, "(sleep 5 &)\nexec '"+real+`' "$@"`)
	if d, err := r.Open(t.Context(), named(hash), []string{docs}); err != nil || !strings.Contains(text(d), "\n+one\n") {
		t.Errorf("got %q, %v", text(d), err)
	}
}

func script(t *testing.T, text string) string {
	t.Helper()
	at := filepath.Join(t.TempDir(), "git")
	if err := os.WriteFile(at, []byte("#!/bin/sh\n"+text+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return at
}

// Invariant 5: a commit is only text. Nothing in it reaches the terminal, and nothing in its repository is run.
func TestInvariant5ACommitIsOnlyText(t *testing.T) {
	t.Parallel()
	dev, r := made(t)
	docs := filepath.Join(dev, "docs-site")
	ran := filepath.Join(t.TempDir(), "ran")
	for _, a := range [][]string{
		{"diff.external", "touch " + ran}, {"diff.x.textconv", "touch " + ran + "; cat"}, {"diff.x.command", "touch " + ran},
		{"core.pager", "touch " + ran}, {"core.fsmonitor", "touch " + ran}, {"color.ui", "always"},
	} {
		git(t, r, docs, "config", a[0], a[1])
	}
	const bad = "one\x1b]52;c;aGk=\x07 \x1b[2Jtwo \u202ethree\u200e"
	if err := os.WriteFile(filepath.Join(docs, ".gitattributes"), []byte("* diff=x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(ran) // from preparing it
	hash := commit(t, r, docs, "a.txt", bad+"\n", bad+"\n\n"+bad)
	_ = os.Remove(ran)
	d, err := r.Open(t.Context(), named(hash), []string{docs})
	if err != nil {
		t.Fatal(err)
	}
	if got := text(d); core.Readable(got) != got || !strings.HasPrefix(got, "one two three\n") || !strings.Contains(got, "+one two three\n") {
		t.Errorf("got %q", got)
	}
	if _, err := os.Stat(ran); err == nil {
		t.Error("a command from the settings of the repository was run")
	}
}

func TestALargeCommitIsCut(t *testing.T) {
	t.Parallel()
	dev, r := made(t)
	docs := filepath.Join(dev, "docs-site")
	hash := commit(t, r, docs, "a.txt", strings.Repeat("a line with é in it\n", 200_000), "Much")
	d, err := r.Open(t.Context(), named(hash), []string{docs})
	if err != nil {
		t.Fatal(err)
	}
	got := text(d)
	if len(got) > most+1 || len(got) < most-100 || !strings.HasSuffix(got, "é in it\n") || d.Sub != "commit in docs-site · only the beginning" {
		t.Errorf("%d bytes, %q, ends with %q", len(got), d.Sub, got[len(got)-30:])
	}
}

func TestEachRepositoryOnce(t *testing.T) {
	t.Parallel()
	dev, r := made(t)
	at := func(name string) string { return filepath.Join(dev, name) }
	in := []string{"", t.TempDir(), at("storefront.icons"), at("shop-api/src"), at("storefront"), at("gone"), at("shop-api"), at("docs-site")}
	if got, want := r.Distinct(t.Context(), in), []string{at("storefront.icons"), at("shop-api/src"), at("docs-site")}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	// If git cannot tell, nothing is left out: who asks next finds out why.
	r.Command = "no-such-git"
	if got := r.Distinct(t.Context(), in); !slices.Equal(got, in[1:]) {
		t.Errorf("got %q, want %q", got, in[1:])
	}
}

func TestWhichRepositoryAFolderBelongsTo(t *testing.T) {
	t.Parallel()
	dev, r := made(t)
	in := func(n string) string { return filepath.Join(dev, n) }
	git(t, r, dev, "init", "-q", "--bare", "tools.git")
	got, err := r.Repositories(t.Context(), []string{in("storefront.icons"), in("shop-api/src"), "", t.TempDir(), in("gone"), in("storefront"), in("tools.git")})
	if err != nil {
		t.Fatal(err)
	}
	want := []core.Repo{
		{Dir: in("storefront/.git"), Name: "storefront", Folders: []string{in("storefront.icons"), in("storefront")}},
		{Dir: in("shop-api/.git"), Name: "shop-api", Folders: []string{in("shop-api/src")}},
		{Dir: in("tools.git"), Name: "tools", Folders: []string{in("tools.git")}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// Invariant 8: a folder that git cannot tell about is not one without a repository.
func TestInvariant8AFolderGitCannotTellAbout(t *testing.T) {
	t.Parallel()
	dev, r := made(t)
	r.Command = filepath.Join(t.TempDir(), "git")
	if err := os.WriteFile(r.Command, []byte("#!/bin/sh\ncase \"$*\" in *shop-api*) echo 'fatal: odd' >&2; exit 128; esac\nexec git \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	folders := []string{filepath.Join(dev, "shop-api"), filepath.Join(dev, "docs-site")}
	got, err := r.Repositories(t.Context(), folders)
	if err == nil || err.Error() != "git failed: odd" || len(got) != 1 || got[0].Name != "docs-site" {
		t.Errorf("got %+v, %v", got, err)
	}
	if err := os.WriteFile(r.Command, []byte("#!/bin/sh\nexec sleep 60\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	r.Limit = 300 * time.Millisecond
	if _, err := r.Repositories(t.Context(), folders); err == nil || err.Error() != "git did not answer in time" {
		t.Errorf("got %v", err)
	}
}
