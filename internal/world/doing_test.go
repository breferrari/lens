package world

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTwoSessionsThatWorkDoNotSayTheSame(t *testing.T) {
	t.Parallel()
	w, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	for _, name := range []string{"shop-api", "storefront", "docs-site"} {
		l, err := w.look(name, Busy)
		if err != nil {
			t.Fatal(err)
		}
		said := ""
		for file, text := range l.Files {
			if filepath.Ext(file) == ".jsonl" {
				said = text
			}
		}
		for _, text := range []string{l.Record.Msg, said} {
			if other := seen[text]; other != "" || text == "" {
				t.Errorf("%s says %q, as %s does", name, text, other)
			}
			seen[text] = name
		}
	}
}

// The checks of a pull request can pass while somebody looks. gh is a program of its own, so it has to be told.
func TestTheChecksOfAPullRequestCanPass(t *testing.T) {
	t.Parallel()
	w := made(t)
	at := filepath.Join(w.Home, "dev", "storefront")
	ask := func() string { return must(t, w, at, "gh", "pr", "list") }
	if got := ask(); !strings.Contains(got, `"conclusion":""`) {
		t.Fatalf("no check runs: %s", got)
	}
	if err := w.Pass(87); err != nil {
		t.Fatal(err)
	}
	got := ask()
	if strings.Contains(got, `"conclusion":""`) || !strings.Contains(got, `"mergeStateStatus":"CLEAN"`) || !strings.Contains(got, `"conclusion":"FAILURE"`) {
		t.Errorf("got %s", got)
	}
	if err := w.Pass(5); err == nil {
		t.Error("one that is not there can pass")
	}
}

// A conversation only grows, and who follows one reads only what is new in it.
func TestAConversationOnlyGrows(t *testing.T) {
	t.Parallel()
	w := made(t)
	talks, err := filepath.Glob(filepath.Join(w.Home, ".claude/projects", "*", "storefront-0000.jsonl"))
	if err != nil || len(talks) != 1 {
		t.Fatalf("found %v, %v", talks, err)
	}
	was := ""
	for _, k := range []Kind{Busy, JustDone, Question} {
		if err := w.Show("storefront", k); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(talks[0])
		if err != nil {
			t.Fatal(err)
		}
		if got := string(b); !strings.HasPrefix(got, was) || got == was {
			t.Errorf("%s: it did not go on", k)
		}
		was = string(b)
	}
}
