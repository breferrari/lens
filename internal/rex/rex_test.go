package rex_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/claude"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/terminaltest"
	"github.com/breferrari/lens/internal/world"
)

func TestMain(m *testing.M) {
	world.StandIn()
	os.Exit(m.Run())
}

// command is a program that stands where rex should be.
func command(t *testing.T, script string) rex.Terminal {
	t.Helper()
	f := filepath.Join(t.TempDir(), "command")
	if err := os.WriteFile(f, []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return rex.Terminal{Command: f, Limit: 20 * time.Second} // a busy computer takes long to start it
}

// hangs never answers.
func hangs(t *testing.T) rex.Terminal {
	t.Helper()
	r := command(t, "sleep 20")
	r.Limit = 300 * time.Millisecond
	return r
}

func invented(t *testing.T) terminaltest.Case {
	t.Helper()
	w, err := world.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(w.Close)
	sessions, err := claude.Agent{Dir: filepath.Join(w.Home, ".claude")}.Sessions(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	pid := 0
	for _, s := range sessions {
		if s.Name == "storefront" {
			pid = s.PID
		}
	}
	return terminaltest.Case{
		Terminal: rex.Terminal{Command: filepath.Join(w.Bin, "rex"), Env: w.Env()}, PID: pid, State: core.Asking, Asks: "blocked", Works: "working",
		Broken: command(t, "echo no server >&2; exit 1"), Hangs: hangs(t),
		Program: w.Program("storefront"), Late: w.Program("storefront").Late,
	}
}

func TestRexPassesTheContract(t *testing.T) {
	t.Parallel()
	terminaltest.Run(t, invented(t))
}

func TestInvariant1RexSendsOnlyIfNothingChanged(t *testing.T) {
	t.Parallel()
	terminaltest.Invariant1(t, invented(t))
}

func TestInvariant1RexChecksTheLinesAboveToo(t *testing.T) {
	t.Parallel()
	terminaltest.InvariantAbove(t, invented(t))
}

func TestDry(t *testing.T) {
	t.Parallel()
	dry(t, invented(t))
}

func paneOf(t *testing.T, c terminaltest.Case) core.PaneID {
	t.Helper()
	panes, err := c.Terminal.Panes(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range panes {
		if slices.Contains(p.PIDs, c.PID) {
			return p.ID
		}
	}
	t.Fatal("the program is in no pane")
	return ""
}

// dry: every check runs, the file gets the input, and the pane gets nothing.
func dry(t *testing.T, c terminaltest.Case) {
	t.Helper()
	term := c.Terminal.(rex.Terminal)
	term.Dry = filepath.Join(t.TempDir(), "typed")
	id := paneOf(t, c)
	seen, err := term.Look(t.Context(), id, 0)
	if err != nil {
		t.Fatal(err)
	}
	all, before := core.Part{To: len(seen.Lines)}, c.Program.Typed()
	send := func(term rex.Terminal, in core.Input) (core.Outcome, error) {
		return term.SendIf(t.Context(), id, seen, all, in)
	}
	for _, in := range []core.Input{{Text: "1"}, {Text: "yes, go on", Enter: true}, {Enter: true}, {Press: core.Left}} {
		if o, err := send(term, in); o != core.Failed || err == nil || err.Error() != "nothing was typed: typing is off (LENS_DRY)" {
			t.Errorf("%+v: got %v, %v", in, o, err)
		}
	}
	lost := term
	lost.Dry = t.TempDir() // a folder cannot be written to
	if o, err := send(lost, core.Input{Text: "2"}); o != core.Failed || err == nil {
		t.Errorf("a file that cannot be written: got %v, %v", o, err)
	}
	c.Program.Ask("something else")
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		s, err := term.Look(t.Context(), id, 0)
		if err != nil {
			t.Fatal(err)
		}
		if s.Lines[0].Text == "something else" {
			break
		}
		if time.Now().After(end) {
			t.Fatal("it was never drawn")
		}
	}
	if o, err := send(term, core.Input{Text: "3"}); o != core.Changed || err != nil {
		t.Errorf("after a change: got %v, %v", o, err)
	}
	b, err := os.ReadFile(term.Dry)
	if want := "send 1\nsend yes, go on\nsend-key enter\nsend-key enter\nsend-key left\n"; err != nil || string(b) != want {
		t.Errorf("the file has %q, %v, want %q", b, err, want)
	}
	if got := c.Program.Typed(); got != before {
		t.Errorf("%q was typed", got[len(before):])
	}
}

// Whatever Rex answers that is not a clear yes or no, it must not look like nothing was typed.
func TestAnswersToSendThatAreNotClear(t *testing.T) {
	t.Parallel()
	r := []core.Record{{ID: "1", State: core.Asking}}
	seen := core.Seen{Pane: "s/p", Before: r, After: r, Lines: []core.Line{{Text: "a", Raw: "a"}}}
	for script, want := range map[string]core.Outcome{
		"":                                  core.Unclear,
		"echo hello":                        core.Unclear,
		"echo '{}'":                         core.Unclear,
		`echo '{"outcome":"dancing"}'`:      core.Unclear,
		`echo '{"outcome":"sent"'`:          core.Unclear,
		`echo '{"outcome":"unclear"}'`:      core.Unclear,
		`echo '{"outcome":"failed"}'`:       core.Failed,
		`echo '{"outcome":"changed"}'`:      core.Changed,
		`echo '{"outcome":"sent"}'`:         core.Sent,
		`echo '{"outcome":"sent"}'; exit 1`: core.Unclear,
	} {
		o, err := command(t, script).SendIf(t.Context(), "s/p", seen, core.Part{To: 1}, core.Input{Text: "1"})
		if o != want || (err == nil) != (want == core.Sent || want == core.Changed) {
			t.Errorf("%s: got %v, %v, want %v", script, o, err, want)
		}
	}
}

// Rex may leave something running that still has its output. What it said is whole when it has ended.
func TestWhatRexLeavesRunningDoesNotLoseTheAnswer(t *testing.T) {
	t.Parallel()
	r := []core.Record{{ID: "1", State: core.Asking}}
	seen := core.Seen{Pane: "s/p", Before: r, After: r, Lines: []core.Line{{Text: "a", Raw: "a"}}}
	o, err := command(t, `(sleep 5 &)`+"\n"+`echo '{"outcome":"sent"}'`).SendIf(t.Context(), "s/p", seen, core.Part{To: 1}, core.Input{Text: "1"})
	if o != core.Sent || err != nil {
		t.Errorf("a send: got %v, %v", o, err)
	}

	w, err := world.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(w.Close)
	c := command(t, "(sleep 5 &)\nexec '"+filepath.Join(w.Bin, "rex")+`' "$@"`)
	c.Env = w.Env()
	if panes, err := c.Panes(t.Context()); err != nil || len(panes) != 4 {
		t.Errorf("the panes: got %d, %v", len(panes), err)
	}
}

func TestLookFillsTheCellsThatRexSkips(t *testing.T) {
	t.Parallel()
	s, err := command(t, `printf '%s' '{"lines":["a\u001b[3Cb\u001b[Cc\u001b[44m\u001b[2X\u001b[2C\u001b[0md"]}'`).Look(t.Context(), "s/p", 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Lines[0].Text; got != "a   b c  d" {
		t.Errorf("got %q", got)
	}
	if s, err := command(t, "echo '{}'").Look(t.Context(), "s/p", 0); err == nil {
		t.Errorf("no lines at all: got %+v and no error", s)
	}
}

func TestAnswersRexShouldNotGive(t *testing.T) {
	t.Parallel()
	for name, script := range map[string]string{
		"nothing":  "",
		"not JSON": "echo hello",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if panes, err := command(t, script).Panes(t.Context()); err == nil {
				t.Errorf("got %v and no error", panes)
			}
		})
	}
	panes, err := command(t, "echo '{}'").Panes(t.Context())
	if err != nil || len(panes) != 0 {
		t.Errorf("a Rex without panes: got %v, %v", panes, err)
	}
}

func TestOnePaneThatFailsDoesNotTakeTheOthersAlong(t *testing.T) {
	t.Parallel()
	panes, err := command(t, `echo '{"panes":[{"id":"p","failed":"stopped"},{"id":"q","records":[{"state":"idle"}]}]}'`).Panes(t.Context())
	if err != nil || len(panes) != 2 {
		t.Fatalf("got %v, %v", panes, err)
	}
	if panes[0].Err == nil || len(panes[0].Records) != 0 || panes[1].Err != nil || len(panes[1].Records) != 1 {
		t.Errorf("got %+v", panes)
	}
}

// What Rex does not say is not known, and then no pane is called alone.
func TestAPaneIsAloneOnlyIfRexSaysSo(t *testing.T) {
	t.Parallel()
	panes, err := command(t, `echo '{"panes":[{"id":"p","window":"w","alone":true},{"id":"q","window":"x","alone":false},{"id":"r","window":"y"}]}'`).Panes(t.Context())
	if err != nil || len(panes) != 3 {
		t.Fatalf("got %v, %v", panes, err)
	}
	if !panes[0].Alone || panes[1].Alone || panes[2].Alone {
		t.Errorf("got %+v, want only the first one alone", panes)
	}
}

func TestStatesInTheWordsOfLens(t *testing.T) {
	t.Parallel()
	for word, want := range map[string]core.State{"blocked": core.Asking, "working": core.Working, "idle": core.AtRest, "done": core.AtRest, "error": core.Unknown, "asking": core.Unknown, "": core.Unknown} {
		panes, err := command(t, `echo '{"panes":[{"id":"p","records":[{"state":"`+word+`"}]}]}'`).Panes(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if got := panes[0].Records[0].State; got != want {
			t.Errorf("%q became %q, want %q", word, got, want)
		}
	}
}

// Invariant 5: what a program reports cannot carry control codes into Lens.
func TestInvariant5ReportsAreCleaned(t *testing.T) {
	t.Parallel()
	panes, err := command(t, `printf '%s' '{"panes":[{"id":"p","records":[{"state":"blocked","msg":"a\u001b[31mb\u202e"}]}]}'`).Panes(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got := panes[0].Records[0].Msg; got != "ab" {
		t.Errorf("got %q, want %q", got, "ab")
	}
}

var _ core.Terminal = rex.Terminal{}

// An app that does not show the pane is an error that says why, and what to do about it.
func TestFocusSaysWhyNothingIsSeen(t *testing.T) {
	for why, want := range map[string]string{
		"nobody": "no Rex app shows Lens",
		"client.perform: declined (status=403 code=refused)": "the Rex app on this device did not let Lens change the tab. Turn on Remote Control in its settings, under General, then tap again",
		"front":  "it is in front already, says Rex",
		"behind": "the pane did not come to the front",
		"rex 1.0.1 did not answer within 5s (code=timeout)":     "the Rex app did not answer",
		"it is reconnecting (code=client_unavailable)":          "the Rex app did not answer",
		"session.select is unknown (code=not_supported)\x1b[2J": "session.select is unknown (code=not_supported)",
	} {
		b, err := json.Marshal(map[string]string{"why": why})
		if err != nil {
			t.Fatal(err)
		}
		if err := command(t, "cat <<'E'\n"+string(b)+"\nE").Focus(t.Context(), "s/a", "s/b"); err == nil || err.Error() != want {
			t.Errorf("%q: got %v, want %q", why, err, want)
		}
	}
	if err := command(t, "echo '{}'").Focus(t.Context(), "", "s/b"); err != nil {
		t.Errorf("it worked, and gave %v", err)
	}
}
