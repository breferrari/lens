package github

import (
	"errors"
	"io/fs"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
)

func TestTheChangesOfAPullRequest(t *testing.T) {
	t.Parallel()
	s := made(t)
	at := func(name string) (core.Document, error) {
		return s.Open(s.Context(), core.Ref{Kind: core.RefDiff, Name: name, In: "acme/storefront#87"}, nil)
	}
	d, err := at("")
	if err != nil {
		t.Fatal(err)
	}
	if got := text(d); d.Title != "All changes of #87" || d.Sub != "acme/storefront#87" || strings.Count(got, "diff --git") != 5 {
		t.Errorf("got %q, %q: %s", d.Title, d.Sub, got)
	}
	for _, name := range []string{"checkout/dates.ts", "carrier/client.ts", "docs/checkout.md"} {
		d, err := at(name)
		if err != nil {
			t.Fatal(err)
		}
		if got := text(d); d.Title != name || strings.Count(got, "diff --git") != 1 || !strings.Contains(got, "+++ b/"+name+"\n") {
			t.Errorf("%s: got %q: %s", name, d.Title, got)
		}
	}
	if _, err := at("dates.ts"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a file that it does not change: %v", err)
	}
	for _, a := range s.asked() {
		if _, args, _ := strings.Cut(a, ": "); args != "pr diff 87 --color=never --repo=acme/storefront" {
			t.Errorf("ran gh %s", args)
		}
	}
}

func TestThePartOfOneFile(t *testing.T) {
	const all = "diff --git a/a b.txt b/a b.txt\n--- a/a b.txt\t\n+++ b/a b.txt\t\n@@ -1 +1 @@\n-1\n+2\n" +
		"diff --git \"a/\\303\\244.txt\" \"b/\\303\\244.txt\"\nBinary files differ\n" +
		"diff --git a/old.txt b/new.txt\nsimilarity index 90%\nrename from old.txt\nrename to new.txt\n@@ -1 +1 @@\n-diff --git a/x b/x\n+rename to y\n"
	for name, want := range map[string]string{"a b.txt": "+2\n", "ä.txt": "differ\n", "new.txt": "+rename to y\n", "x": "", "y": "", "b.txt": ""} {
		got := only(all, name)
		if (got == "") != (want == "") || !strings.HasSuffix(got, want) || strings.Count(got, "\ndiff --git ") > 0 {
			t.Errorf("%s: got %q", name, got)
		}
	}
}
