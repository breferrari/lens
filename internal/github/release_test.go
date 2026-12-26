package github

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/world"
)

func TestTheNewestRelease(t *testing.T) {
	t.Parallel()
	w, err := world.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(w.Close)
	c := Client{Command: filepath.Join(w.Bin, "gh"), Env: w.Env()}
	if got, err := c.Newest(t.Context(), "breferrari/lens"); err != nil || got != (core.Release{}) {
		t.Errorf("without a release: got %+v, %v", got, err)
	}
	made := time.Date(2026, 1, 3, 12, 0, 0, 0, time.UTC)
	if err := w.Release("v0.2.0", made, nil); err != nil {
		t.Fatal(err)
	}
	if got, err := c.Newest(t.Context(), "breferrari/lens"); err != nil || got != (core.Release{Version: "v0.2.0", Made: made}) {
		t.Errorf("got %+v, %v", got, err)
	}
	if _, err := c.Newest(t.Context(), "acme/nothing"); err == nil || err.Error() != errHidden.Error() {
		t.Errorf("a repository that is not there: %v", err)
	}
}

// It is one question, to github.com whatever else gh is signed in to, and it reads only.
func TestWhatIsAskedAboutReleases(t *testing.T) {
	t.Parallel()
	s := made(t)
	if _, err := s.Newest(t.Context(), "breferrari/lens"); err != nil {
		t.Fatal(err)
	}
	said := s.asked()
	if len(said) != 1 || !strings.Contains(said[0], "api graphql --hostname github.com -f owner=breferrari -f name=lens -f query=query(") {
		t.Errorf("it asked %q", said)
	}
}

// Invariant 8: whoever could not look does not say that there is nothing newer.
func TestInvariant8ReleasesAreNotKnown(t *testing.T) {
	t.Parallel()
	s := made(t)
	for name, c := range map[string]struct{ does, want string }{
		"signed out": {`exit 4`, "gh is not signed in to GitHub"},
		"no network": {`echo 'error connecting to api.github.com' >&2; exit 1`, "GitHub did not answer: error connecting to api.github.com"},
		"no answer":  {`echo '{}'`, errUnread.Error()},
		"half":       {`echo '{"data":{"repository":{}}}'`, errUnread.Error()},
		"no name":    {`echo '{"data":{"repository":{"latestRelease":{"tagName":"","tagCommit":{"committedDate":"2026-01-03T12:00:00Z"}}}}}'`, errUnread.Error()},
		"no commit":  {`echo '{"data":{"repository":{"latestRelease":{"tagName":"v0.2.0","tagCommit":null}}}}'`, errUnread.Error()},
	} {
		s.Command = s.script(c.does)
		if got, err := s.Newest(t.Context(), "breferrari/lens"); err == nil || err.Error() != c.want || got != (core.Release{}) {
			t.Errorf("%s: got %+v, %v", name, got, err)
		}
	}
	s.Command = filepath.Join(t.TempDir(), "nobody")
	if _, err := s.Newest(t.Context(), "breferrari/lens"); err == nil {
		t.Error("without gh there is no error")
	}
	s.Command, s.Limit = s.script(`exec sleep 60`), 50*time.Millisecond
	if _, err := s.Newest(context.Background(), "breferrari/lens"); err == nil || err.Error() != errSlow.Error() {
		t.Errorf("it is silent: %v", err)
	}
}

func TestTheFilesOfAReleaseAreDownloaded(t *testing.T) {
	t.Parallel()
	w, err := world.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(w.Close)
	if err := w.Release("v1.3.0", time.Now(), map[string][]byte{"a-build": []byte("a program"), "another": nil, "SUMS": []byte("sums")}); err != nil {
		t.Fatal(err)
	}
	c, dir := Client{Command: filepath.Join(w.Bin, "gh"), Env: w.Env()}, t.TempDir()
	if err := c.Download(t.Context(), "breferrari/lens", "v1.3.0", dir, []string{"a-build", "SUMS", "SUMS.sig"}); err != nil {
		t.Error(err) // one that the release does not have is for the caller to miss
	}
	list, err := os.ReadDir(dir)
	if err != nil || len(list) != 2 {
		t.Errorf("got %v, %v", list, err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "a-build")); err != nil || string(b) != "a program" {
		t.Errorf("got %q, %v", b, err)
	}
	if err := c.Download(t.Context(), "breferrari/lens", "v9.9.9", t.TempDir(), []string{"a-build"}); err == nil || !strings.Contains(err.Error(), "release not found") {
		t.Errorf("got %v", err)
	}
}

// Like the question about the newest one it goes to github.com, whatever else gh is signed in to.
func TestWhereAReleaseIsDownloadedFrom(t *testing.T) {
	t.Parallel()
	s := made(t)
	_ = s.Download(t.Context(), "breferrari/lens", "v1.3.0", "/somewhere", []string{"a", "b"}) // there is no release, and only the question counts
	if said := s.asked(); len(said) != 1 || !strings.Contains(said[0], "release download v1.3.0 --dir /somewhere --pattern a --pattern b --repo=github.com/breferrari/lens") {
		t.Errorf("it asked %q", said)
	}
}

func TestADownloadThatDoesNotEnd(t *testing.T) {
	t.Parallel()
	s := made(t)
	s.Command, s.Limit = s.script("exec sleep 30"), 50*time.Millisecond
	if err := s.Download(t.Context(), "breferrari/lens", "v1.3.0", t.TempDir(), nil); err != errSlow {
		t.Errorf("got %v", err)
	}
	s.Command = s.script("exit 4")
	s.Limit = 0
	if err := s.Download(t.Context(), "breferrari/lens", "v1.3.0", t.TempDir(), nil); err == nil || err.Error() != "gh is not signed in to GitHub" {
		t.Errorf("got %v", err)
	}
}
