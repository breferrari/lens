package github

import (
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

func TestTheOldPullRequestsOfBranches(t *testing.T) {
	t.Parallel()
	s := made(t)
	at := s.in("storefront")
	run := func(args ...string) string {
		t.Helper()
		x := exec.Command("git", args...)
		x.Dir, x.Env = at[0], s.Env
		o, err := x.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %s", args, o)
		}
		return strings.TrimSpace(string(o))
	}
	run("branch", "old-banner")
	run("branch", "gift-notes")
	r := core.Repo{Folders: at}
	r.Trees.Set([]core.Tree{
		{Folder: "/a", Branch: "main", Main: true}, {Folder: "/b", Branch: "old-banner"}, {Folder: "/c", Branch: "never-sent"},
		{Folder: "/d", Branch: "gift-notes"}, {Folder: "/e", Branch: "icons"}, {Folder: "/f", Branch: "changed", Changed: 1}, {Folder: "/g", Branch: "at 12345678"},
	}, nil, time.Now())
	r.Pulls.Set([]core.Pull{{Number: 81, Branch: "icons"}}, nil, time.Now())
	head := run("rev-parse", "HEAD")
	got, err := s.Past(t.Context(), r)
	want := []core.Past{
		{Ref: number("acme/storefront#79", "acme/storefront"), Number: 79, Merged: true, Branch: "old-banner", Head: head},
		{Ref: number("acme/storefront#74", "acme/storefront"), Number: 74, Branch: "gift-notes", Head: head},
	}
	if err != nil || len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("got %+v, %v, want %+v", got, err, want)
	}
	said := s.asked()
	if len(said) != 1 || strings.Contains(said[0], "icons") || strings.Contains(said[0], "changed") || !strings.Contains(said[0], "b1=never-sent") {
		t.Errorf("it asked %q", said)
	}

	// Nobody is asked when there is no such branch.
	r.Trees.Value = r.Trees.Value[:1]
	if got, err := s.Past(t.Context(), r); err != nil || got != nil || s.asked()[0] != "" {
		t.Errorf("got %+v, %v", got, err)
	}
}

// Invariant 8: what GitHub did not say is not the same as no pull request.
func TestInvariant8OldPullRequestsAreNotKnown(t *testing.T) {
	t.Parallel()
	s := made(t)
	r := core.Repo{Folders: s.in("storefront")}
	r.Trees.Set([]core.Tree{{Folder: "/b", Branch: "b"}}, nil, time.Now())
	for name, c := range map[string]struct{ does, want string }{
		"not on GitHub": {`echo 'error parsing "owner" value: no git remotes found' >&2; exit 1`, ""},
		"signed out":    {`exit 4`, "gh is not signed in to GitHub"},
		"not shown":     {`echo "gh: Could not resolve to a Repository with the name 'a/b'." >&2; exit 1`, "GitHub does not show this repository to you"},
		"half":          {`echo '{"data":{"repository":{}}}'`, errUnread.Error()},
		"no address":    {`echo '{"data":{"repository":{"b0":{"nodes":[{"number":1,"state":"MERGED"}]}}}}'`, errUnread.Error()},
	} {
		s.Command = s.script(c.does)
		got, err := s.Past(t.Context(), r)
		if len(got) != 0 || (err == nil) != (c.want == "") || err != nil && err.Error() != c.want {
			t.Errorf("%s: got %+v, %v", name, got, err)
		}
	}
}
