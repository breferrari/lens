package world

import (
	"strings"
	"testing"
	"time"
)

func TestGhKnowsTheNewestReleaseOfLens(t *testing.T) {
	t.Parallel()
	w := made(t)
	ask := []string{"api", "graphql", "-f", "owner=breferrari", "-f", "name=lens", "-f", "query=query{repository{latestRelease{tagName}}}"}
	if got := must(t, w, w.Home, "gh", ask...); strings.TrimSpace(got) != `{"data":{"repository":{"latestRelease":null}}}` {
		t.Errorf("a new world has %s", got)
	}
	if err := w.Release("v1.2.3", time.Date(2026, 1, 3, 12, 0, 0, 0, time.UTC), nil); err != nil {
		t.Fatal(err)
	}
	if got := must(t, w, w.Home, "gh", ask...); !strings.Contains(got, `"tagCommit":{"committedDate":"2026-01-03T12:00:00Z"},"tagName":"v1.2.3"`) {
		t.Errorf("got %s", got)
	}
}
