package github

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/git"
	"github.com/breferrari/lens/internal/reader"
	"github.com/breferrari/lens/internal/world"
)

func TestMain(m *testing.M) {
	world.StandIn()
	os.Exit(m.Run())
}

// shop is the invented projects, and what asks the invented gh about them. No test here can reach the real one: the
// command is always named in full, or does not exist.
type shop struct {
	*testing.T
	dev, log string
	Client
}

func made(t *testing.T) shop {
	t.Helper()
	w, err := world.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(w.Close)
	s := shop{t, filepath.Join(w.Home, "dev"), filepath.Join(t.TempDir(), "log"), Client{
		Env: w.Env(), Code: filepath.Join(w.Home, "dev"), Markdown: reader.Markdown, Distinct: git.Repos{Env: w.Env()}.Distinct,
	}}
	s.Command = s.script(`printf '%s\n' "$PWD: $*" >> '` + s.log + `'; exec '` + filepath.Join(w.Bin, "gh") + `' "$@"`)
	return s
}

// script is a program to run in place of gh.
func (s shop) script(text string) string {
	s.Helper()
	at := filepath.Join(s.TempDir(), "gh")
	if err := os.WriteFile(at, []byte("#!/bin/sh\n"+text+"\n"), 0o700); err != nil {
		s.Fatal(err)
	}
	return at
}

// asked is what gh was run with since the last time.
func (s shop) asked() []string {
	s.Helper()
	b, err := os.ReadFile(s.log)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		s.Fatal(err)
	}
	_ = os.Remove(s.log) // it may not be there
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

func (s shop) in(names ...string) (out []string) {
	for _, n := range names {
		out = append(out, filepath.Join(s.dev, n))
	}
	return out
}

func number(name, in string) core.Ref { return core.Ref{Kind: core.RefIssue, Name: name, In: in} }

func (s shop) open(name, in string, folders ...string) core.Document {
	s.Helper()
	d, err := s.Open(s.Context(), number(name, in), folders)
	if err != nil {
		s.Fatalf("open %s: %v", name, err)
	}
	return d
}

func text(d core.Document) string {
	var b strings.Builder
	for _, p := range d.Text {
		for _, x := range p.Spans {
			b.WriteString(x.Text)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func TestAnIssueAndAPullRequestOpen(t *testing.T) {
	t.Parallel()
	s := made(t)
	d := s.open("#42", "", s.in("shop-api")...)
	if d.Title != "#42 fix: keep the cart after signing in" || d.Sub != "acme/shop-api pull request" || d.Pull == nil || d.Pull.State != "can be merged" || d.Ref != number("acme/shop-api#42", "acme/shop-api") {
		t.Errorf("got %q, %q, %+v", d.Title, d.Sub, d.Ref)
	}
	if got := text(d); !strings.HasPrefix(got, "OPEN · by ada · +128 -31 · checks green\n\n\nSummary\n") || !strings.HasSuffix(got, "nothing is doubled\n") {
		t.Errorf("got %s", got)
	}
	d = s.open("#39", "", s.in("shop-api")...)
	if d.Title != "#39 The cart is empty after signing in" || d.Sub != "acme/shop-api issue" {
		t.Errorf("got %q, %q", d.Title, d.Sub)
	}
	if got := text(d); !strings.HasPrefix(got, "OPEN · by grace · bug · cart\n\nI put three") || !strings.HasSuffix(got, "3. Look at the cart\n\n\nada · 2025-12-30\nI can see it too. It happens only with a guest cart.\n") {
		t.Errorf("got %s", got)
	}
	// Only two commands are ever run, and both only read.
	for _, a := range s.asked() {
		if _, args, _ := strings.Cut(a, ": "); !strings.HasPrefix(args, "pr view 42 --json ") && !strings.HasPrefix(args, "pr view 39 --json ") && !strings.HasPrefix(args, "issue view 39 --json ") {
			t.Errorf("ran gh %s", args)
		}
	}
}

func TestWhereANumberIsLookedFor(t *testing.T) {
	t.Parallel()
	s := made(t)
	for _, dir := range []string{"other/shop-api", "acme/of-old"} { // projects that GitHub knows under another name
		if err := errors.Join(os.MkdirAll(filepath.Join(s.dev, filepath.Dir(dir)), 0o700), os.Symlink(filepath.Join(s.dev, "shop-api"), filepath.Join(s.dev, dir))); err != nil {
			t.Fatal(err)
		}
	}
	all := s.in("docs-site", "storefront", "shop-api")
	for _, c := range []struct {
		name, in string
		folders  []string
		want     string // the repository, or "" for nothing
	}{
		{"acme/shop-api#39", "", nil, "acme/shop-api"},
		{"acme/shop-api#39", "acme/docs-site", all, "acme/shop-api"},
		{"other/shop-api#39", "", nil, "acme/shop-api"},          // as a folder in LENS_CODE
		{"shop-api #39", "", s.in("docs-site"), "acme/shop-api"}, // the same
		{"shop-api#42", "acme/docs-site", all, "acme/shop-api"},
		{"Closes #42", "", all, "acme/shop-api"},           // no project has that name
		{"#39", "acme/storefront", all, "acme/storefront"}, // what the page is about comes first
		{"#42", "acme/storefront", all, "acme/shop-api"},   // but it has no such number
		{"#42", "", all, "acme/shop-api"},
		{"#42", "", append(s.in("shop-api.keep-cart", "", "gone"), all...), "acme/shop-api"},

		{"#39", s.in("storefront")[0], all, "acme/storefront"}, // that of the pane that names it
		{"#42", s.in("storefront")[0], all, ""},                // which has none, so no other one is meant
		{"#42", t.TempDir(), all, "acme/shop-api"},             // and that says nothing about a project
		{"shop-api #42", s.in("storefront")[0], all, "acme/shop-api"},

		{"#42", "", s.in("docs-site"), ""},
		{"#42", "", nil, ""},
		{"#42", "", []string{t.TempDir()}, ""},
		{"shop-api #87", "", all, ""}, // a text that says where means there, and nowhere else
		{"acme/shop-api#87", "", all, ""},
		{"acme/nothing#42", "", all, ""},
		{"../shop-api#42", "", nil, ""},
		{"-R/x#42", "", nil, ""}, {"--web #42", "", nil, ""}, {"42", "", all, ""}, {"#", "", all, ""}, {"#42 --web", "", all, ""},
	} {
		d, err := s.Open(t.Context(), number(c.name, c.in), c.folders)
		if c.want == "" {
			if !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("%q: got %q %q, %v, want nothing", c.name, d.Title, d.Sub, err)
			}
			continue
		}
		if err != nil || d.Ref.In != c.want || len(d.Text) == 0 || d.Note != "" {
			t.Errorf("%q in %q: got %+v, %q, %v, want %s", c.name, c.in, d.Ref, d.Note, err, c.want)
		}
	}
	// A name can never become an option.
	for _, a := range s.asked() {
		_, args, _ := strings.Cut(a, ": ")
		for f := range strings.FieldsSeq(args) {
			if strings.HasPrefix(f, "-") && f != "--json" && !strings.HasPrefix(f, "--repo=") {
				t.Errorf("ran gh %s", args)
			}
		}
	}
}

func TestANumberInSeveralRepositoriesAsksWhichOne(t *testing.T) {
	t.Parallel()
	s := made(t)
	d := s.open("#39", "", s.in("shop-api", "storefront.icons", "storefront", "docs-site")...)
	want := []core.Item{}
	for _, n := range []string{"shop-api", "storefront", "docs-site"} {
		want = append(want, core.Item{Title: "#39 The cart is empty after signing in", Sub: "acme/" + n + " issue", Open: number("acme/"+n+"#39", "")})
	}
	if d.Title != "#39" || d.Sub != "exists in several repos open here" || !slices.Equal(d.Items, want) || d.Text != nil {
		t.Errorf("got %+v", d)
	}
	if n := len(s.asked()); n != 6 {
		t.Errorf("gh was run %d times, want twice for each of three repositories", n)
	}
	// Opened again it stays this choice, whatever the panes are now, and also if one is left.
	if again := s.open(d.Ref.Name, d.Ref.In, s.in("shop-api")...); !slices.Equal(again.Items, want) || again.Ref != d.Ref {
		t.Errorf("again it is %+v", again)
	}
	if again := s.open("#42", "acme/shop-api acme/docs-site"); len(again.Items) != 1 {
		t.Errorf("one is left, and it is %+v", again)
	}
}

// Invariant 8: a GitHub that does not answer is not one that has nothing.
func TestInvariant8GitHubThatDoesNotAnswerSaysSo(t *testing.T) {
	t.Parallel()
	s := made(t)
	real := s.Command
	for name, c := range map[string]struct{ command, want string }{
		"not installed": {"no-such-gh", "gh is not installed"},
		"not signed in": {s.script(`echo "To get started with GitHub CLI, please run:  gh auth login" >&2; exit 4`), "gh is not signed in to GitHub"},
		"no network":    {s.script(`printf 'error connecting to api.github.com\033[2J\ncheck your internet connection\n' >&2; exit 1`), "GitHub did not answer: error connecting to api.github.com"},
		"no name":       {s.script(`echo "dial tcp: lookup api.github.com: Could not resolve host" >&2; exit 1`), "GitHub did not answer: dial tcp"},
		"silent":        {s.script("exit 1"), "GitHub did not answer"},
		"half":          {s.script(`echo '{"number":42,'`), "GitHub's answer could not be read"},
		"nonsense":      {s.script(`echo '{}'`), "GitHub's answer could not be read"},
		"endless":       {s.script(`exec yes`), "GitHub's answer is too long"},
		"only issues":   {s.script(`case $1 in pr) echo "GraphQL: Could not resolve to a PullRequest with the number of 42. (x)" >&2;; *) echo later >&2; esac; exit 1`), "GitHub did not answer: later"},
	} {
		s.Command = c.command
		for _, r := range []core.Ref{number("acme/shop-api#42", ""), number("#42", ""), number("#42", "acme/shop-api"), number("shop-api #42", ""), number("#42", "acme/shop-api acme/docs-site")} {
			_, err := s.Open(t.Context(), r, s.in("shop-api"))
			if err == nil || errors.Is(err, fs.ErrNotExist) || !strings.HasPrefix(err.Error(), c.want) || strings.Contains(err.Error(), "\x1b") {
				t.Errorf("%s, %+v: got %v, want %q", name, r, err, c.want)
			}
		}
	}

	s.Command, s.Limit = s.script("exec sleep 60"), 300*time.Millisecond
	if _, err := s.Open(t.Context(), number("#42", ""), s.in("shop-api")); err == nil || err.Error() != "GitHub did not answer in time" {
		t.Errorf("got %v", err)
	}
	s.Limit = 0
	ctx, stop := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer stop()
	if _, err := s.Open(ctx, number("#42", ""), s.in("shop-api")); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("told to stop, it says %v", err)
	}

	// One of several does not answer: what was found opens, and says that it may not be all.
	s.Command = s.script(`case $PWD in */storefront) echo later >&2; exit 1; esac; exec '` + real + `' "$@"`)
	const note = "storefront was left out: GitHub did not answer: later"
	if d := s.open("#42", "", s.in("shop-api", "storefront")...); d.Note != note || d.Ref.In != "acme/shop-api" {
		t.Errorf("got %q, %+v", d.Note, d.Ref)
	}
	if d := s.open("#39", "", s.in("shop-api", "storefront", "docs-site")...); d.Note != note || len(d.Items) != 2 {
		t.Errorf("got %q, %+v", d.Note, d.Items)
	}
	if _, err := s.Open(t.Context(), number("#42", ""), s.in("docs-site", "storefront")); err == nil || errors.Is(err, fs.ErrNotExist) {
		t.Errorf("nothing was found and one did not answer, and it says %v", err)
	}
}

// What is on this machine but not on GitHub has no numbers, and that is no failure.
func TestARepositoryThatIsNotOnGitHub(t *testing.T) {
	t.Parallel()
	s := made(t)
	real := s.Command
	for _, says := range []string{
		"no git remotes found",
		"none of the git remotes configured for this repository point to a known GitHub host. To tell gh about a new GitHub host, please use `gh auth login`",
		"the 'acme/storefront' repository has disabled issues",
		"GraphQL: Could not resolve to a Repository with the name 'acme/storefront'. (repository)",
	} {
		s.Command = s.script("case $PWD in */storefront) echo \"" + strings.ReplaceAll(says, "`", "'") + "\" >&2; exit 1; esac; exec '" + real + `' "$@"`)
		if d := s.open("#42", "", s.in("storefront", "shop-api")...); d.Note != "" || d.Ref.In != "acme/shop-api" {
			t.Errorf("%s: got %q, %+v", says, d.Note, d.Ref)
		}
	}
}

// gh may leave something running that still has its output, as a helper that it started would. What gh said is whole
// when gh has ended, so the answer is there, and Lens does not wait for the other program.
func TestWhatGhLeavesRunningDoesNotLoseTheAnswer(t *testing.T) {
	t.Parallel()
	s := made(t)
	s.Command = s.script("(sleep 5 &)\nexec '" + s.Command + `' "$@"`)
	if d := s.open("#42", "", s.in("shop-api")...); d.Ref.In != "acme/shop-api" {
		t.Errorf("got %q, %+v", d.Note, d.Ref)
	}
}

func TestTheChecksInWords(t *testing.T) {
	t.Parallel()
	c := func(name, conclusion, at string) check {
		return check{Name: name, WorkflowName: "ci", Conclusion: conclusion, StartedAt: at}
	}
	for want, list := range map[string][]check{
		"":                                 nil,
		"checks green":                     {c("a", "SUCCESS", ""), c("b", "SKIPPED", ""), {Context: "c", State: "SUCCESS"}},
		"1 check failing, 1 running":       {c("a", "FAILURE", ""), c("b", "", "")},
		"4 checks failing":                 {c("a", "TIMED_OUT", ""), c("b", "STARTUP_FAILURE", ""), c("c", "ACTION_REQUIRED", ""), {Context: "c", State: "ERROR"}},
		"1 check running":                  {c("a", "", ""), c("b", "SUCCESS", "")},
		"3 checks running":                 {c("a", "", ""), {Context: "c", State: "PENDING"}, {Context: "d", State: "EXPECTED"}},
		"checks green after all":           {c("a", "SUCCESS", "2026-01-02"), c("a", "FAILURE", "2026-01-01")},
		"checks green after a second push": {c("a", "SUCCESS", "2026-01-02"), c("a", "CANCELLED", "2026-01-01")},
		"1 check cancelled":                {c("a", "SUCCESS", ""), c("b", "CANCELLED", "")},
		"1 check failing, 2 cancelled, 1 running": {c("a", "FAILURE", ""), c("b", "CANCELLED", ""), c("c", "STALE", ""), c("d", "", "")},
	} {
		facts := Client{Markdown: reader.Markdown}.text(thing{State: "OPEN", Checks: list}, true)[0].Spans
		got := ""
		if len(facts) > 4 {
			got = facts[len(facts)-1].Text
		}
		if want, _, _ = strings.Cut(want, " after"); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

// What the card says beside the count.
func TestWhichCheckFailedAndSinceWhenOthersRun(t *testing.T) {
	t.Parallel()
	c := func(name, conclusion, at string) check {
		return check{Name: name, Conclusion: conclusion, StartedAt: at}
	}
	early, late, never := "2026-01-02T10:00:00Z", "2026-01-02T10:05:00Z", "0001-01-01T00:00:00Z"
	for _, x := range []struct {
		list  []check
		first string
		since string
	}{
		{nil, "", ""},
		{[]check{c("lint", "SUCCESS", early), c("test", "FAILURE", early), c("e2e", "FAILURE", early)}, "test", ""},
		{[]check{c("lint", "CANCELLED", early), c("test", "FAILURE", early)}, "test", ""},
		{[]check{c("lint", "CANCELLED", early)}, "lint", ""},
		{[]check{c("test", "FAILURE", early), c("test", "", late)}, "", late}, // it runs again
		{[]check{c("lint", "SUCCESS", early), c("a", "", late), c("b", "", never)}, "", late},
		{[]check{c("a", "", never), {Context: "outside", State: "PENDING"}}, "", ""},
		{[]check{{Context: "outside", State: "ERROR"}}, "outside", ""},
	} {
		n, since := count(x.list), ""
		if !n.since.IsZero() {
			since = n.since.Format(time.RFC3339)
		}
		if n.first != x.first || since != x.since {
			t.Errorf("%+v: got %q since %q", x.list, n.first, since)
		}
	}
}

// What can be done with one, in the words of the prototype.
func TestWhereAPullRequestStands(t *testing.T) {
	t.Parallel()
	c := func(list ...string) (out []check) {
		for i, x := range list {
			out = append(out, check{Name: string(rune('a' + i)), Conclusion: x})
		}
		return out
	}
	for _, x := range []struct {
		merge  string
		draft  bool
		checks []check
		stage  core.Stage
		say    string
	}{
		{"CLEAN", false, c("SUCCESS", "SKIPPED"), core.Ready, "can be merged"},
		{"CLEAN", false, nil, core.Ready, "can be merged"},
		{"HAS_HOOKS", false, nil, core.Ready, "can be merged"},
		{"CLEAN", false, c("SUCCESS", "CANCELLED"), core.Ready, "can be merged, 1 check cancelled"},
		{"BLOCKED", false, c("", "", "SUCCESS"), core.Running, "2 checks running"},
		{"UNKNOWN", false, c("SUCCESS"), core.Unsettled, "GitHub is still checking it"},
		{"BEHIND", false, c("SUCCESS"), core.Behind, "behind its base branch"},
		{"UNSTABLE", false, c("FAILURE", ""), core.Failing, "1 check failing, 1 running"},
		{"UNSTABLE", false, c("CANCELLED"), core.Failing, "1 check cancelled"},
		{"UNSTABLE", false, c("ODD"), core.Failing, "a check did not pass"},
		{"DIRTY", false, c("FAILURE"), core.Conflicts, "has conflicts"},
		{"BLOCKED", false, c("SUCCESS"), core.Blocked, "blocked by the repository rules"},
		{"", false, nil, core.Blocked, "blocked by the repository rules"},
		{"CLEAN", true, nil, core.Draft, "draft"},
		{"DIRTY", true, nil, core.Draft, "draft, has conflicts"},
	} {
		if stage, say := (thing{IsDraft: x.draft, Merge: x.merge, Checks: x.checks}).stands(); stage != x.stage || say != x.say {
			t.Errorf("%+v: got %d, %q", x, stage, say)
		}
	}
}

func (s shop) repo(name string) core.Repo { return core.Repo{Name: name, Folders: s.in(name)} }

func TestTheOpenPullRequests(t *testing.T) {
	t.Parallel()
	s := made(t)
	got, err := s.Pulls(t.Context(), s.repo("storefront"))
	want := []core.Pull{
		{Ref: number("acme/storefront#87", "acme/storefront"), Number: 87, Title: "feat: show delivery dates at checkout", Stage: core.Running, State: "2 checks running", Checks: 3, Done: 1, Since: world.Now.Add(-4 * time.Minute).UTC(), Branch: "delivery-dates"},
		{Ref: number("acme/storefront#81", "acme/storefront"), Number: 81, Title: "chore: update the icon set", Stage: core.Failing, State: "1 check failing", Checks: 2, Done: 2, Failing: 1, Failed: "test", Branch: "icons"},
	}
	ran := func(name string, how core.Going) core.Run { // the times are those of the world
		r := core.Run{Name: name, Flow: "ci", How: how, Began: world.Now.Add(-4 * time.Minute).UTC()}
		if how != core.Runs {
			r.Began = world.Now.Add(-time.Hour).UTC()
			r.Ended = r.Began.Add(time.Duration(len(name)) * 30 * time.Second)
		}
		return r
	}
	want[0].Runs = []core.Run{ran("test", core.Runs), ran("e2e", core.Runs), ran("lint", core.Passed)} // in GitHub's order
	want[1].Runs = []core.Run{ran("test", core.Broken), ran("lint", core.Passed)}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v", got, err)
	}
	if a := s.asked(); len(a) != 1 || !strings.Contains(a[0], ": pr list ") {
		t.Errorf("ran %q", a)
	}
	// What Home names is what opens.
	if d := s.open(want[0].Ref.Name, want[0].Ref.In); d.Ref != want[0].Ref || d.Pull == nil || !reflect.DeepEqual(*d.Pull, want[0]) {
		t.Errorf("got %+v, %+v", d.Ref, d.Pull)
	}
	if got, err := s.Pulls(t.Context(), s.repo("docs-site")); err != nil || len(got) != 0 {
		t.Errorf("one without any: got %+v, %v", got, err)
	}
}

// What waits, what runs and what did not have to run are three things. A status from outside does not say which it is.
func TestHowACheckGoes(t *testing.T) {
	t.Parallel()
	for want, list := range map[core.Going][]check{
		core.Waits:   {{Status: "QUEUED"}, {Status: "WAITING"}, {Status: "PENDING"}, {Status: "REQUESTED"}, {Context: "a", State: "EXPECTED"}},
		core.Runs:    {{Status: "IN_PROGRESS"}, {}, {Context: "a", State: "PENDING"}},
		core.Skipped: {{Status: "COMPLETED", Conclusion: "SKIPPED"}},
		core.Passed:  {{Status: "COMPLETED", Conclusion: "SUCCESS"}, {Status: "COMPLETED", Conclusion: "NEUTRAL"}, {Context: "a", State: "SUCCESS"}},
		core.GivenUp: {{Status: "COMPLETED", Conclusion: "CANCELLED"}},
		core.Broken:  {{Status: "COMPLETED", Conclusion: "FAILURE"}, {Context: "a", State: "ERROR"}},
	} {
		for _, c := range list {
			if got := c.going(); got != want {
				t.Errorf("%+v: got %d, want %d", c, got, want)
			}
		}
	}
	if n := count([]check{{Name: "a", Status: "QUEUED"}, {Name: "b", Conclusion: "SKIPPED"}}); n.running != 1 || n.all != 2 {
		t.Errorf("got %+v", n)
	}
}

// Invariant 8: only a GitHub that answered can say that there are none.
func TestInvariant8AListThatCouldNotBeRead(t *testing.T) {
	t.Parallel()
	s := made(t)
	for says, want := range map[string]string{
		`echo "no git remotes found" >&2; exit 1`: "",
		`echo "none of the git remotes configured for this repository point to a known GitHub host." >&2; exit 1`: "",
		`echo "GraphQL: Could not resolve to a Repository with the name 'acme/x'. (repository)" >&2; exit 1`:      "GitHub does not show this repository to you",
		`exit 1`:                "GitHub did not answer",
		`exit 4`:                "gh is not signed in to GitHub",
		`echo '[{"number":1}]'`: "GitHub's answer could not be read",
		`echo '[{"number":1},'`: "GitHub's answer could not be read",
	} {
		s.Command = s.script(says)
		got, err := s.Pulls(t.Context(), s.repo("shop-api"))
		if len(got) != 0 || (err == nil) != (want == "") || err != nil && err.Error() != want {
			t.Errorf("%s: got %+v, %v, want %q", says, got, err, want)
		}
	}
	s.Command, s.Limit = s.script("exec sleep 60"), 300*time.Millisecond
	if _, err := s.Pulls(t.Context(), s.repo("shop-api")); err == nil || err.Error() != "GitHub did not answer in time" {
		t.Errorf("got %v", err)
	}
}

// The main branch of somebody's fork says nothing about the main branch here.
func TestTheBranchOfAPullRequest(t *testing.T) {
	t.Parallel()
	s := made(t)
	one := func(head string, fork string) string {
		return `{"number":7,"url":"https://github.com/acme/shop-api/pull/7","headRefName":"` + head + `","baseRefName":"main","isCrossRepository":` + fork + `}`
	}
	s.Command = s.script("echo '[" + one("main", "true") + "," + one("cart", "true") + "," + one("cart", "false") + "]'")
	got, err := s.Pulls(t.Context(), s.repo("shop-api"))
	if err != nil || len(got) != 3 || got[0].Branch != "" || got[1].Branch != "cart" || got[2].Branch != "cart" {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestInvariant5TitlesInTheListAreOnlyText(t *testing.T) {
	t.Parallel()
	s := made(t)
	s.Command = s.script(`cat <<'JSON'
[{"number":7,"title":"one\u001b]52;c;aGk=\u0007 \u001b[2Jtwo\n\u202ethree","url":"https://github.com/acme/shop-api/pull/7"}]
JSON`)
	got, err := s.Pulls(t.Context(), s.repo("shop-api"))
	if err != nil || len(got) != 1 || got[0].Title != "one two three" {
		t.Errorf("got %+v, %v", got, err)
	}
}

// Invariant 5: what people write on GitHub is only text, wherever it stands.
func TestInvariant5WhatGitHubSaysIsOnlyText(t *testing.T) {
	t.Parallel()
	s := made(t)
	const bad = `one\u001b]52;c;aGk=\u0007 \u001b[2Jtwo \u202ethree\u200e`
	answer := `{"number":7,"title":"` + bad + `\nx","state":"` + bad + `","url":"https://github.com/acme/shop-api/pull/7","isDraft":true,` +
		`"body":"---\nhidden: no\n---\n` + bad + "\\n```\\n" + `open","labels":[{"name":"` + bad + `\n# label"}],"author":null,` +
		`"comments":[{"author":{"login":"` + bad + `"},"createdAt":"` + bad + `","body":"` + bad + `\r\nlast"},{"author":null,"createdAt":"","body":""}]}`
	s.Command = s.script("cat <<'JSON'\n" + answer + "\nJSON")
	d := s.open("acme/shop-api#7", "")
	got := d.Title + "\n" + d.Sub + "\n" + text(d)
	if core.Readable(got) != got {
		t.Errorf("a code is left: %q", got)
	}
	want := "#7 one two three x\nacme/shop-api pull request\nDRAFT · by ? · +0 -0 · one two three # label\n\n" +
		"---\nhidden: no\n---\none two three\n  open\n" + // a text cannot hide its own beginning
		"\n\none two three\none two three\nlast\n" + // nor pull a comment into its code
		"\n\n?\n\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
