package world

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/claude"
	"github.com/breferrari/lens/internal/core"
	lens "github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/rex/rextest"
)

const rex = rextest.Name

func TestMain(m *testing.M) {
	StandIn()
	os.Exit(m.Run())
}

func made(t *testing.T) *World {
	t.Helper()
	w, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(w.Close)
	return w
}

// in runs a command the way Lens would, inside the world.
func in(t *testing.T, w *World, dir, name string, args ...string) (string, error) {
	t.Helper()
	path := filepath.Join(w.Bin, name)
	if name != rex && name != "gh" {
		path = name
	}
	c := exec.Command(path, args...)
	c.Dir, c.Env = dir, w.Env()
	o, err := c.Output()
	return string(o), err
}

func must(t *testing.T, w *World, dir, name string, args ...string) string {
	t.Helper()
	o, err := in(t, w, dir, name, args...)
	if err != nil {
		t.Fatalf("%s %v: %v", name, args, err)
	}
	return o
}

func TestEveryKindOfScreen(t *testing.T) {
	t.Parallel()
	w := made(t)
	for _, c := range []struct {
		kind                    Kind
		screen, status, waiting string
		record                  string
	}{
		{Question, "❯ 1. Products they might like", "waiting", "input needed", `"kind":"question"`},
		{Permission, "Do you want to proceed?", "waiting", "permission prompt", `"kind":"permission"`},
		{MultiSelect, "1. [ ] Search", "waiting", "input needed", `"kind":"question"`},
		{FreeText, "❯ 3. Type something", "waiting", "input needed", `"kind":"question"`},
		{Draft, "❯ also check the empty", "idle", "", `"state":"idle"`},
		{Finished, "❯ Try", "idle", "", `"state":"idle"`},
		{Busy, "src/search.ts", "busy", "", `"state":"working"`},
	} {
		if err := w.Show("storefront", c.kind); err != nil {
			t.Fatal(err)
		}
		b := w.Block("storefront")
		if got := must(t, w, "", rex, "capture", "-s", b, "-b", b); !strings.Contains(got, c.screen) || strings.Contains(got, "\x1b") {
			t.Errorf("%s: screen is %q, want %q and no escape codes", c.kind, got, c.screen)
		}
		if got := must(t, w, "", rex, "block", "call", "-s", b, "-b", b, "program_status", "{}"); !strings.Contains(got, c.record) {
			t.Errorf("%s: Rex says %s, want %s", c.kind, got, c.record)
		}
		var s struct{ Status, WaitingFor string }
		read(t, w.sessionFile("storefront"), &s)
		if s.Status != c.status || s.WaitingFor != c.waiting {
			t.Errorf("%s: session file says %+v", c.kind, s)
		}
	}
}

func read(t *testing.T, f string, v any) {
	t.Helper()
	b, err := os.ReadFile(f)
	if err == nil {
		err = json.Unmarshal(b, v)
	}
	if err != nil {
		t.Fatal(err)
	}
}

// A draft is typed text; a suggestion is faint. Only the styled capture tells them apart.
func TestDraftAndSuggestionDiffer(t *testing.T) {
	t.Parallel()
	w := made(t)
	b := w.Block("storefront")
	faint := func(k Kind) bool {
		if err := w.Show("storefront", k); err != nil {
			t.Fatal(err)
		}
		return strings.Contains(must(t, w, "", rex, "capture", "-s", b, "-b", b, "--format", "vt"), "❯ \x1b[2m")
	}
	if faint(Draft) || !faint(Finished) {
		t.Error("a draft must not be faint, and a suggestion must be")
	}
}

func TestAnswerIsRecordedAndChangesTheSession(t *testing.T) {
	t.Parallel()
	w := made(t)
	b := w.Block("storefront")
	must(t, w, "", rex, "send", "-s", b, "-b", b, "2")
	if got := w.Typed(); len(got) != 1 || got[0] != (Key{Session: "storefront", Text: "2"}) {
		t.Errorf("typed %+v", got)
	}
	if got := must(t, w, "", rex, "capture", "-b", b); strings.Contains(got, "1. Products") {
		t.Error("the question is still open after an answer")
	}
	must(t, w, "", rex, "send-key", "-s", b, "-b", b, "enter")
	if got := w.Typed(); len(got) != 2 || got[1].Text != "<enter>" {
		t.Errorf("typed %+v", got)
	}
}

// What cannot be done must fail, never look like an empty answer.
func TestStandInsRefuseWhatTheyDoNotKnow(t *testing.T) {
	t.Parallel()
	w := made(t)
	shop := filepath.Join(w.Home, "dev", "shop-api")
	for _, c := range [][]string{
		{rex, "capture", "-b", "block:00000000-0000-0000-0000-000000000000"},
		{rex, "send", "-b", "block:00000000-0000-0000-0000-000000000000", "1"},
		{rex, "kill", "x"},
		{"gh", "pr", "merge", "42"},
		{"gh", "pr", "view", "999"},
		{"gh", "api", "user"},
	} {
		if o, err := in(t, w, shop, c[0], c[1:]...); err == nil {
			t.Errorf("%v answered %q", c, o)
		}
	}
	if len(w.Typed()) != 0 {
		t.Errorf("typed %+v", w.Typed())
	}
}

// It answers as the real one does, because Lens tells "not there" from a failure by its words.
func TestGhKnowsIssuesAndRepositories(t *testing.T) {
	t.Parallel()
	w := made(t)
	shop := filepath.Join(w.Home, "dev", "shop-api")
	for _, c := range []struct {
		args       string
		says, errs string
	}{
		{"issue view 39", `"url":"https://github.com/acme/shop-api/issues/39"`, ""},
		{"issue view 39 -R acme/docs-site", `"url":"https://github.com/acme/docs-site/issues/39"`, ""},
		{"issue view 39 --json number --repo=acme/docs-site", `"url":"https://github.com/acme/docs-site/issues/39"`, ""},
		{"issue view 42", `"url":"https://github.com/acme/shop-api/pull/42"`, ""},
		{"pr view 87 --repo=acme/storefront", `"number":87`, ""},
		{"pr view 39", "", "GraphQL: Could not resolve to a PullRequest with the number of 39. (repository.pullRequest)"},
		{"issue view 999", "", "GraphQL: Could not resolve to an issue or pull request with the number of 999. (repository.issue)"},
		{"pr view 42 --repo=acme/nothing", "", "GraphQL: Could not resolve to a Repository with the name 'acme/nothing'. (repository)"},
	} {
		x := exec.Command(filepath.Join(w.Bin, "gh"), strings.Fields(c.args)...)
		x.Dir, x.Env = shop, w.Env()
		var errs strings.Builder
		x.Stderr = &errs
		o, err := x.Output()
		if (err == nil) != (c.errs == "") || !strings.Contains(string(o), c.says) || strings.TrimSpace(errs.String()) != c.errs {
			t.Errorf("gh %s: %v, %s%s", c.args, err, o, errs.String())
		}
	}
	x := exec.Command(filepath.Join(w.Bin, "gh"), "pr", "view", "42")
	x.Dir, x.Env = t.TempDir(), w.Env()
	if o, err := x.CombinedOutput(); err == nil || !strings.Contains(string(o), "not a git repository") {
		t.Errorf("outside a repository: %v, %s", err, o)
	}
}

// A gh that could not write its answer must not look like one that had nothing to say.
// The checks run for four minutes at any time of the world, also where that is the real time. gh is a program of its own.
func TestGhHasTheTimeOfTheWorld(t *testing.T) {
	t.Parallel()
	w := made(t)
	env, at := w.Env(), -1
	for i, v := range env {
		if strings.HasPrefix(v, timeVar+"=") {
			at = i
		}
	}
	if at < 0 {
		t.Fatal("a program is not told the time")
	}
	env[at] = timeVar + "=2027-03-04T12:00:00Z"
	c := exec.Command(filepath.Join(w.Bin, "gh"), "pr", "view", "87")
	c.Dir, c.Env = filepath.Join(w.Home, "dev", "storefront"), env
	if out, err := c.Output(); err != nil || !strings.Contains(string(out), `"startedAt":"2027-03-04T11:56:00Z"`) {
		t.Errorf("%v, %s", err, out)
	}
}

func TestGhFailsWhenItsAnswerIsNotWritten(t *testing.T) {
	t.Parallel()
	w := made(t)
	file := filepath.Join(t.TempDir(), "out")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"pr", "list"}, {"pr", "view", "42"}} {
		readOnly, err := os.Open(file)
		if err != nil {
			t.Fatal(err)
		}
		c := exec.Command(filepath.Join(w.Bin, "gh"), args...)
		c.Dir, c.Env, c.Stdout = filepath.Join(w.Home, "dev", "shop-api"), w.Env(), readOnly
		if err := c.Run(); err == nil {
			t.Errorf("gh %v: got success, want a failure", args)
		}
		if err := readOnly.Close(); err != nil {
			t.Error(err)
		}
	}
}

func TestSessionsBelongToTheirPanes(t *testing.T) {
	t.Parallel()
	w := made(t)
	for _, name := range []string{"shop-api", "storefront", "docs-site"} {
		var s struct {
			PID  int
			CWD  string
			Name string
		}
		read(t, w.sessionFile(name), &s)
		if s.Name != name || syscall.Kill(s.PID, 0) != nil {
			t.Errorf("%s: %+v is not a running session", name, s)
		}
		env := must(t, w, "", "ps", "eww", "-o", "command=", "-p", itoa(s.PID))
		if !strings.Contains(env, rextest.PaneVar+"="+w.Block(name)) {
			t.Errorf("%s: its process does not name its pane", name)
		}
		var p struct{ Foreground struct{ PID int } }
		if err := json.Unmarshal([]byte(must(t, w, "", rex, "block", "call", "-b", w.Block(name), "process", "{}")), &p); err != nil || p.Foreground.PID != s.PID {
			t.Errorf("%s: Rex names process %d, the session file %d", name, p.Foreground.PID, s.PID)
		}
	}
}

func TestPullRequestsAndWorktrees(t *testing.T) {
	t.Parallel()
	w := made(t)
	shop, store := filepath.Join(w.Home, "dev", "shop-api"), filepath.Join(w.Home, "dev", "storefront")
	var list []struct{ Number int }
	if err := json.Unmarshal([]byte(must(t, w, store, "gh", "pr", "list", "--json", "number")), &list); err != nil || len(list) != 2 {
		t.Errorf("storefront has %v, %v", list, err)
	}
	if got := must(t, w, filepath.Join(w.Home, "dev", "docs-site"), "gh", "pr", "list"); strings.TrimSpace(got) != "[]" {
		t.Errorf("docs-site has %q", got)
	}
	if got := must(t, w, shop, "gh", "pr", "view", "42", "--json", "title"); !strings.Contains(got, "keep the cart") {
		t.Errorf("pull request 42 is %q", got)
	}
	if got := strings.Count(must(t, w, store, "git", "worktree", "list"), "\n"); got != 4 {
		t.Errorf("storefront has %d worktrees", got)
	}
	if got := must(t, w, filepath.Join(w.Home, "dev", "storefront.empty-cart"), "git", "status", "--short"); strings.Count(got, "\n") != 3 {
		t.Errorf("empty-cart has changes %q", got)
	}
}

// Two worlds must be the same, or a saved screen could never be compared.
func TestWorldIsTheSameEveryTime(t *testing.T) {
	t.Parallel()
	a, b := made(t), made(t)
	for _, repo := range []string{"shop-api", "storefront", "docs-site"} {
		x := must(t, a, filepath.Join(a.Home, "dev", repo), "git", "log", "--all", "--format=%H %cI %an")
		if y := must(t, b, filepath.Join(b.Home, "dev", repo), "git", "log", "--all", "--format=%H %cI %an"); x != y {
			t.Errorf("%s: %q and %q", repo, x, y)
		}
	}
	var s struct{ StatusUpdatedAt int64 }
	read(t, a.sessionFile("storefront"), &s)
	if got := Now.Sub(time.UnixMilli(s.StatusUpdatedAt)); got != 2*time.Minute {
		t.Errorf("the question is %v old", got)
	}
}

// Nothing of the machine it runs on may reach Lens, or a picture of the world would show it.
func TestNothingRealLeaksIn(t *testing.T) {
	t.Setenv("LENS_NOTES", "/real/notes")
	t.Setenv(rextest.PaneVar, "block:real")
	t.Setenv(rextest.ServerVar, "unix:///real")
	w := made(t)
	for _, e := range w.Env() {
		if strings.Contains(e, "real") {
			t.Errorf("%s came in from outside", e)
		}
	}
	for _, name := range []string{rex, "gh", "claude"} {
		c := exec.Command("sh", "-c", "command -v "+name)
		c.Env = w.Env()
		if o, _ := c.Output(); filepath.Dir(strings.TrimSpace(string(o))) != w.Bin {
			t.Errorf("%s is %s", name, o)
		}
	}
	user := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(filepath.Base(os.Getenv("HOME"))) + `\b`)
	if o := must(t, w, "", rex, "whoami", "--json"); user.MatchString(o) {
		t.Errorf("Rex names the real user: %s", o)
	}
}

// After Bars the checks go on with time: they pass one after the other, one fails, and in the end none is open.
func TestTheChecksGoOn(t *testing.T) {
	t.Parallel()
	w := made(t)
	if err := w.Bars(); err != nil {
		t.Fatal(err)
	}
	for minute, want := range []string{"passed 3 skipped 1 running 3 waiting 2", "passed 5 skipped 1 running 3", "passed 7 skipped 1 running 1", "passed 8 skipped 1", "passed 8 skipped 1", "passed 3 skipped 1 running 3 waiting 2"} {
		began := time.Now().Add(-time.Duration(minute)*time.Minute - time.Second)
		if err := os.Chtimes(filepath.Join(filepath.Dir(w.Bin), bars), began, began); err != nil {
			t.Fatal(err)
		}
		of := func(project, n string) (string, []check) {
			var q struct{ StatusCheckRollup []check }
			if err := json.Unmarshal([]byte(must(t, w, filepath.Join(w.Home, "dev", project), "gh", "pr", "view", n)), &q); err != nil {
				t.Fatal(err)
			}
			count, said := map[string]int{}, []string{}
			for _, c := range q.StatusCheckRollup {
				count[c.Status+c.Conclusion]++
			}
			for _, k := range [][2]string{{"passed", "COMPLETEDSUCCESS"}, {"skipped", "COMPLETEDSKIPPED"}, {"failed", "COMPLETEDFAILURE"}, {"running", "IN_PROGRESS"}, {"waiting", "QUEUED"}} {
				if n := count[k[1]]; n > 0 {
					said = append(said, fmt.Sprintf("%s %d", k[0], n))
				}
			}
			return strings.Join(said, " "), q.StatusCheckRollup
		}
		if got, _ := of("storefront", "87"); got != want {
			t.Errorf("after %d minutes: %s, want %s", minute, got, want)
		}
		if got, _ := of("storefront", "81"); strings.Contains(got, "failed 1") != (minute%5 > 0) {
			t.Errorf("after %d minutes: %s", minute, got)
		}
		if _, list := of("shop-api", "42"); len(list) != 70 {
			t.Errorf("there are %d checks", len(list))
		}
	}
	for met := range 4 {
		if err := w.Tick(met); err != nil {
			t.Fatal(err)
		}
		text, err := os.ReadFile(TaskFile(filepath.Join(w.Home, "dev/storefront"), Planned("WEB-12")))
		if err != nil || strings.Count(string(text), "- [x]") != met || strings.Count(string(text), "- [ ]") != 3-met {
			t.Errorf("%d are met: %v\n%s", met, err, text)
		}
	}
}

// After Signs there is one session of each kind whose sign moves, and one pull request whose checks run after a failure.
func TestEverySignThatMovesIsThere(t *testing.T) {
	t.Parallel()
	w := made(t)
	if err := w.Signs(); err != nil {
		t.Fatal(err)
	}
	list, err := claude.New(filepath.Join(w.Home, ".claude")).Sessions(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, s := range list {
		got[s.Name] = fmt.Sprintf("%s %d%% %v", s.State, s.Full, s.WaitsLong(Now))
	}
	for name, want := range map[string]string{"shop-api": "asking 78% false", "storefront": "working 92% false", "docs-site": "working 30% true", fourth: "working 41% false"} {
		if got[name] != want {
			t.Errorf("%s is %q, want %q", name, got[name], want)
		}
	}
	var checks struct{ StatusCheckRollup []check }
	if err := json.Unmarshal([]byte(must(t, w, filepath.Join(w.Home, "dev", "storefront"), "gh", "pr", "view", "81")), &checks); err != nil || len(checks.StatusCheckRollup) != 3 || checks.StatusCheckRollup[2].Conclusion != "" {
		t.Errorf("the checks are %+v, %v", checks, err)
	}
}

// Going to a pane is told as Rex does: an app that shows a pane can only be asked if the pane of whoever asks is known.
func TestGoingToAPane(t *testing.T) {
	t.Parallel()
	w := made(t)
	if err := w.Beside(4242); err != nil {
		t.Fatal(err)
	}
	term := lens.Terminal{Command: filepath.Join(w.Bin, rex), Env: w.Env()}
	list := func() (own, beside core.PaneID) {
		t.Helper()
		panes, err := term.Panes(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return core.PaneOf(os.Getpid(), panes), core.PaneOf(4242, panes)
	}
	own, beside := list()
	if own == "" || beside == "" || own == beside {
		t.Fatalf("the panes are %q and %q", own, beside)
	}
	if err := term.Focus(t.Context(), beside, own); err != nil || w.InFront() != "lens" {
		t.Errorf("got %v, and %q is in front", err, w.InFront())
	}
	if err := term.Focus(t.Context(), "", beside); err == nil || !strings.Contains(err.Error(), "no Rex app shows Lens") {
		t.Errorf("without its own pane: %v", err)
	}
	if err := w.LensGoes(); err != nil {
		t.Fatal(err)
	}
	if err := term.Focus(t.Context(), beside, own); err == nil || !strings.Contains(err.Error(), "the pane is gone") {
		t.Errorf("to a pane that is gone: %v", err)
	}
	if now, _ := list(); now != "" {
		t.Errorf("the pane %q is still there", now)
	}
	if got, err := term.Read(t.Context(), []core.PaneID{own}); err != nil || !errors.Is(got[0].Err, core.ErrGone) {
		t.Errorf("got %v, %v", got, err)
	}
}
