package github

import (
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/world"
)

func TestWhatThePageOfAPullRequestShows(t *testing.T) {
	t.Parallel()
	s := made(t)
	p := s.open("#87", "", s.in("storefront")...).Paper
	if p == nil {
		t.Fatal("there is nothing")
	}
	if p.State != "OPEN" || p.Repo != "acme/storefront" || p.Number != 87 || p.Author != "ada" || p.Branch != "delivery-dates" || p.Base != "main" || p.Behind || !p.Made.Equal(world.Now.Add(-2*time.Hour)) || p.URL != "https://github.com/acme/storefront/pull/87" {
		t.Errorf("got %+v", p)
	}
	added, removed := 0, 0
	for _, f := range p.Files {
		added, removed = added+f.Added, removed+f.Removed
	}
	if len(p.Files) != 5 || p.AllFiles != 5 || p.Files[0] != (core.File{Path: "checkout/dates.ts", Added: 96, Removed: 4}) || added != p.Added || removed != p.Removed {
		t.Errorf("got %d files, +%d -%d, but it says +%d -%d", len(p.Files), added, removed, p.Added, p.Removed)
	}
	var names []string
	for _, c := range core.InOrder(p.Checks, world.Now) {
		names = append(names, c.Name)
	}
	if got := strings.Join(names, " "); got != "test e2e lint" { // two run, and one passed
		t.Errorf("got %s", got)
	}
	if d := s.open("#39", "", s.in("storefront")...); d.Paper != nil {
		t.Error("an issue has one")
	}
}

func TestTheOrderOfTheChecks(t *testing.T) {
	now := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	ran := func(name string, how core.Going, long time.Duration) core.Run {
		c := core.Run{Name: name, How: how, Began: now.Add(-time.Hour), Ended: now.Add(-time.Hour + long)}
		if how == core.Runs {
			c.Began, c.Ended = now.Add(-long), time.Time{}
		}
		return c
	}
	var got []string
	for _, c := range core.InOrder([]core.Run{ran("quick", core.Passed, time.Second), ran("slow", core.Passed, time.Minute), ran("new", core.Runs, time.Second), ran("old", core.Runs, time.Hour), ran("stopped", core.GivenUp, time.Hour), ran("broken", core.Broken, time.Second), {Name: "unknown", How: core.Passed}}, now) {
		got = append(got, c.Name)
	}
	if s := strings.Join(got, " "); s != "broken stopped old new slow quick unknown" {
		t.Errorf("got %s", s)
	}
}

func TestTheStateOfAPullRequestAndAllItsFiles(t *testing.T) {
	for state, want := range map[string]string{`"state":"MERGED"`: "MERGED", `"state":"OPEN","isDraft":true`: "DRAFT", `"state":"CLOSED","isDraft":true`: "CLOSED"} {
		s := made(t)
		s.Command = s.script(`echo '{"number":5,"title":"One","url":"https://github.com/acme/shop-api/pull/5","mergeStateStatus":"BEHIND","files":[{"path":"a\u001b[31mb","additions":1}],"changedFiles":140,` + state + `}'`)
		p := s.open("#5", "", s.in("shop-api")...).Paper
		if p == nil || p.State != want || !p.Behind || p.AllFiles != 140 || strings.Contains(p.Files[0].Path, "\x1b") {
			t.Errorf("%s: got %+v", state, p)
		}
	}
}
