package screen

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

func pull(n int, stage core.Stage, state string) core.Pull {
	return core.Pull{Ref: core.Ref{Kind: core.RefIssue, Name: string(rune('a' + n))}, Number: n, Title: "Title " + string(rune('a'+n)), Stage: stage, State: state}
}

func repo(name string, list ...core.Pull) core.Repo {
	r := core.Repo{Dir: "/" + name, Name: name, Folders: []string{"/" + name}}
	r.Pulls.Set(list, nil, now)
	return r
}

func home(p core.Picture) string { return Draw(View{Picture: p}, 50, 100).String() }

func TestPullRequestsComeInTheOrderOfWhatCanBeDone(t *testing.T) {
	t.Parallel()
	p := picture(works)
	p.Repos = []core.Repo{
		repo("b", pull(1, core.Draft, "draft"), pull(2, core.Blocked, "blocked by the repository rules"), pull(3, core.Ready, "can be merged"), pull(4, core.Failing, "2 checks failing")),
		repo("a", pull(5, core.Conflicts, "has conflicts"), pull(6, core.Behind, "behind its base branch"), pull(7, core.Running, "1 check running"), pull(8, core.Ready, "can be merged")),
	}
	text, last := home(p), 0
	for _, want := range []string{"WAITING", "#8 can be merged", "#3 can be merged", "#7 1 check running", "#6 behind", "#4 2 checks failing", "#5 has conflicts", "#2 blocked", "#1 draft", "SESSIONS"} {
		i := strings.Index(text, want)
		if i <= last {
			t.Errorf("%q is missing or too early:\n%s", want, text)
		}
		last = i
	}
	has(t, Draw(View{Picture: p}, 60, 100), "nothing waiting", "2 ready to merge")
}

func TestWhoStillWorksOnWhatCanBeMerged(t *testing.T) {
	t.Parallel()
	in := func(s core.Session) core.Session { s.Folder = "/shop"; return s }
	for want, list := range map[string][]core.Session{
		"":                                  {in(rests), works},
		"its session is still working":      {in(works)},
		"1 of its 2 sessions still working": {in(works), in(rests)},
	} {
		p := picture(list...)
		p.Repos = []core.Repo{repo("shop", pull(1, core.Ready, "can be merged"))}
		if text := home(p); !strings.Contains(text, want) || want == "" && strings.Contains(text, "still") {
			t.Errorf("%q is not there:\n%s", want, text)
		}
	}
}

// Invariant 8: nothing about pull requests looks like none, unless GitHub said so.
func TestInvariant8HomeSaysWhatGitHubDidNotSay(t *testing.T) {
	t.Parallel()
	late := func(name, why string, list ...core.Pull) core.Repo {
		r := repo(name, list...)
		if r.Pulls.At = now.Add(-10 * time.Minute); len(list) == 0 {
			r.Pulls = core.Source[[]core.Pull]{}
		}
		if why != "" {
			r.Pulls.Err = errors.New(why)
		}
		return r
	}
	one := pull(1, core.Ready, "can be merged")
	for name, c := range map[string]struct {
		repos    []core.Repo
		git      error
		has, not []string
	}{
		"nobody asked yet": {nil, nil, []string{"nothing waiting"}, []string{"PULL", "ready"}},
		"on its way":       {[]core.Repo{late("shop", "")}, nil, []string{"nothing waiting", "PULL REQUESTS", " asking GitHub…\n"}, []string{"ready"}},
		"there are none":   {[]core.Repo{repo("shop")}, nil, []string{"nothing waiting"}, []string{"PULL", "ready"}},
		"never answered":   {[]core.Repo{late("shop", "no network")}, nil, []string{"nothing waiting", "PULL REQUESTS", " GitHub did not answer\n", "✗ shop: no network"}, []string{"ready", "as of"}},
		"late":             {[]core.Repo{late("shop", "no network", one), repo("docs")}, nil, []string{"1 ready", "PULL REQUESTS", "─ GitHub did not answer", "✗ shop since 09:50: no network", "#1 can be merged"}, nil},
		"many are late":    {[]core.Repo{late("a", "no network", one), late("b", "no network"), late("c", "no network"), late("d", "slow")}, nil, []string{"3 repositories since 09:50: no network", "d: slow"}, nil},
		"git failed":       {[]core.Repo{repo("shop", one)}, errors.New("odd"), []string{"─ as of 10:00\n", "Some repositories may be missing: odd"}, nil},
	} {
		p := picture()
		p.Repos, p.NoRepos = c.repos, c.git
		f := Draw(View{Picture: p}, 60, 60)
		has(t, f, c.has...)
		for _, w := range c.not {
			if strings.Contains(f.String(), w) {
				t.Errorf("%s: %q is on the screen:\n%s", name, w, f)
			}
		}
	}
	// A pane too short for tiles has a row for each.
	second := asks
	second.ID = "e"
	short := picture(asks, second, rests)
	short.Repos, short.NoRepos = []core.Repo{late("shop", "no network", one)}, errors.New("odd")
	has(t, Draw(View{Picture: short}, 50, 12), "Some repositories may be missing: odd", "shop since 09:50: no network", "● shop: has", "✓ #1 can be merged: Title b", "● site")
	// With room for it, the heading has the time as well.
	p := picture()
	p.Repos = []core.Repo{late("shop", "no network", one)}
	has(t, Draw(View{Picture: p}, 104, 44), "─ GitHub did not answer, as of 09:50\n")
}

func TestHomeHoldsBackSomePullRequests(t *testing.T) {
	t.Parallel()
	p := picture(works)
	var list []core.Pull
	for i := range 11 {
		list = append(list, pull(i+1, core.Ready, "can be merged"))
	}
	p.Repos = []core.Repo{repo("shop", list...)}
	for _, size := range [][2]int{{60, 100}, {104, 60}} {
		f := Draw(View{Picture: p}, size[0], size[1])
		has(t, f, "11 ready to merge", "#8 can", "3 more pull requests")
		if strings.Contains(f.String(), "#9 can") {
			t.Errorf("too many:\n%s", f)
		}
		if !slices.ContainsFunc(f.Taps, func(a Tap) bool { return a.Do.Kind == AllPulls }) {
			t.Error("the others cannot be reached")
		}
		f = Draw(View{Picture: p, AllPulls: true}, size[0], size[1])
		if has(t, f, "#11 can"); strings.Contains(f.String(), "more pull") {
			t.Errorf("all are there, and it says more:\n%s", f)
		}
	}
}

func TestInvariant5APullRequestActsOnNothing(t *testing.T) {
	t.Parallel()
	const bad = "a\x1b[2J\x1b]52;c;aGk=\x07b\u202ec"
	q := pull(1, core.Ready, bad)
	q.Title, q.Ref.In = bad, "x"
	r := repo(bad, q)
	r.Pulls.Err = errors.New(bad)
	s := works
	s.Name, s.Folder = bad, r.Folders[0]
	p := picture(s)
	p.Repos, p.NoRepos = []core.Repo{r}, errors.New(bad)
	d := core.Document{Ref: q.Ref, Title: bad, Sub: bad, Pull: &q}
	for _, v := range []View{{Picture: p}, {Picture: p, Doc: &d}} {
		for _, size := range [][2]int{{30, 12}, {50, 40}} {
			for _, row := range Draw(v, size[0], size[1]).Rows {
				for _, c := range row {
					if c.Text != core.Readable(c.Text) {
						t.Fatalf("a cell holds %q", c.Text)
					}
				}
			}
		}
	}
}

func TestThePageOfAPullRequestSaysWhoWorksThere(t *testing.T) {
	t.Parallel()
	q := pull(1, core.Ready, "can be merged")
	q.Ref.In = "acme/shop"
	d := core.Document{Ref: q.Ref, Title: "#1", Sub: "acme/shop pull request", Pull: &q}
	in := func(s core.Session) core.Session { s.Folder = "/shop"; return s }
	for want, list := range map[string][]core.Session{
		"can be merged · no session open for it · acme/shop pull request":            {works},
		"can be merged · its session is site · acme/shop pull request":               {in(rests)},
		"can be merged · its session docs is still working · acme/shop pull request": {in(works)},
		"can be merged · its sessions are docs, site · acme/shop pull request":       {in(works), in(rests)},
	} {
		p := picture(list...)
		p.Repos = []core.Repo{repo("shop", q)}
		has(t, Draw(View{Picture: p, Doc: &d}, 104, 44), want)
	}
	has(t, Draw(View{Doc: &d}, 104, 44), "can be merged · acme/shop pull request") // not from the list
	d.Pull = nil
	has(t, Draw(View{Doc: &d}, 104, 44), "  #1  acme/shop pull request")
}
