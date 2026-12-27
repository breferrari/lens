//go:build realrex

package rex_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/terminaltest"
)

// shell is a small program in a Rex session of its own. It draws what the test writes into one pipe, and keeps
// what is typed into it in a file.
type shell struct {
	t   *testing.T
	dir string
	pid int
}

// steered draws what comes through its pipe. It has that open for writing too, so that it does not end after each text:
// the next one could come just then, and be lost.
const steered = `cd "$0" && stty raw -echo && mkfifo pipe && { cat <> pipe & } && echo $$ > pid && exec cat > keys`

func start(t *testing.T) shell {
	t.Helper()
	p := shell{t: t, dir: t.TempDir()}
	session(t, "/bin/sh", "-c", steered, p.dir)
	for end := time.Now().Add(5 * time.Second); p.pid == 0 && time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		b, _ := os.ReadFile(filepath.Join(p.dir, "pid")) // not there until the program has started
		p.pid, _ = strconv.Atoi(strings.TrimSpace(string(b)))
	}
	if p.pid == 0 {
		t.Fatal("the program did not start")
	}
	return p
}

// session runs a program in a Rex session of its own, and closes that afterwards.
func session(t *testing.T, program ...string) {
	t.Helper()
	o, err := exec.Command("rex", append([]string{"new", "lens-test", "--json", "--"}, program...)...).Output()
	if err != nil {
		t.Fatal(err)
	}
	var made struct {
		SessionID string `json:"session_id"`
	}
	if err := json.Unmarshal(o, &made); err != nil || made.SessionID == "" {
		t.Fatalf("no session in %s: %v", o, err)
	}
	t.Cleanup(func() {
		if err := exec.Command("rex", "kill", made.SessionID).Run(); err != nil {
			t.Errorf("could not close the test session: %v", err)
		}
	})
}

const blocked = "\x1b]7501;state=blocked:kind=question:app=test:msg=aGk=\x1b\\"

func (p shell) Draw(screen string) {
	// Clearing alone would erase what is there. Line ends at the bottom move it to the scrollback first.
	p.write("\x1b[999;1H" + strings.Repeat("\n", 60) + "\x1b[H\x1b[2J" + strings.ReplaceAll(screen, "\n", "\r\n"))
}

func (p shell) Beside(name, state string) {
	if state == "" {
		state = "clear"
	}
	p.write("\x1b]7501;state=" + state + ":id=" + name + "\x1b\\")
}

func (p shell) write(codes string) {
	f, err := os.OpenFile(filepath.Join(p.dir, "pipe"), os.O_WRONLY, 0)
	if err != nil {
		p.t.Error(err)
		return
	}
	_, err = f.WriteString(codes)
	if err := errors.Join(err, f.Close()); err != nil {
		p.t.Error(err)
	}
}

func (p shell) Ask(screen string) { p.Draw(blocked + screen) }

func (p shell) Works() { p.write("\x1b]7501;state=working:app=test\x1b\\") }

func (p shell) Typed() string {
	b, err := os.ReadFile(filepath.Join(p.dir, "keys"))
	if err != nil {
		p.t.Error(err)
	}
	return string(b)
}

func realCase(t *testing.T) terminaltest.Case {
	t.Helper()
	p := start(t)
	p.Ask("")
	time.Sleep(300 * time.Millisecond) // Rex has to read the report too
	return terminaltest.Case{
		Terminal: rex.Terminal{}, PID: p.pid, State: core.Asking, Asks: "blocked", Works: "working", Program: p,
		Broken: command(t, "exit 1"), Hangs: hangs(t),
	}
}

// The same tests as for the stand-in, against the real Rex, in sessions of their own without an agent.
//
//	go test -tags realrex ./internal/rex
func TestRealRexPassesTheContract(t *testing.T) {
	t.Parallel()
	terminaltest.Run(t, realCase(t))
}

func TestInvariant1RealRexSendsOnlyIfNothingChanged(t *testing.T) {
	t.Parallel()
	terminaltest.Invariant1(t, realCase(t))
}

func TestInvariant1RealRexChecksTheLinesAboveToo(t *testing.T) {
	t.Parallel()
	terminaltest.InvariantAbove(t, realCase(t))
}

func TestRealRexDry(t *testing.T) {
	t.Parallel()
	dry(t, realCase(t))
}

// Rex answers with all of the scrollback, and refuses if that is more than a megabyte.
func TestRealRexFindsTheVisibleRowsBelowALongScrollback(t *testing.T) {
	t.Parallel()
	c := realCase(t)
	id := paneOf(t, c)
	plain := func(i int) string {
		return fmt.Sprintf("\x1b[3%dmline %d 漢字 ─────────────\x1b[0m and more", i%7+1, i)
	}
	bright := func(i int) string { // so many colours that 24 rows take more than the first piece that is read
		var l strings.Builder
		for x := range 78 {
			fmt.Fprintf(&l, "\x1b[38;2;%d;200;200;48;2;200;%d;200m%d", 100+x, 100+x, (x+i)%10)
		}
		return l.String() + "\x1b[0m"
	}
	for _, x := range []struct {
		lines int
		draw  func(int) string
	}{{0, plain}, {5, plain}, {500, plain}, {2000, plain}, {30000, plain}, {200, bright}} { // up to about 2 MB
		lines := x.lines
		var talk strings.Builder
		for i := range lines {
			talk.WriteString(x.draw(i) + "\n")
		}
		end := fmt.Sprintf("the last of %d", lines)
		c.Program.Draw(talk.String() + end)
		var s core.Seen
		for stop := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
			var err error
			if s, err = c.Terminal.Look(t.Context(), id, 0); err != nil {
				t.Fatal(err)
			}
			if slices.ContainsFunc(s.Lines, func(l core.Line) bool { return l.Text == end }) {
				break
			}
			if time.Now().After(stop) {
				t.Fatalf("%d lines: the end is not there: %+v", lines, s.Lines)
			}
		}
		// A page of a dialog is read once more before the key, also at the end of a long text.
		n, began := len(c.Program.Typed()), time.Now()
		last := slices.IndexFunc(s.Lines, func(l core.Line) bool { return l.Text == end })
		if o, err := c.Terminal.SendIf(t.Context(), id, s, core.Part{From: last, To: last + 1}, core.Input{Press: core.Right, At: 1}); o != core.Sent || err != nil {
			t.Errorf("%d lines: got %v, %v", lines, o, err)
		}
		t.Logf("%d lines: a key for a page took %v", lines, time.Since(began))
		for stop := time.Now().Add(5 * time.Second); c.Program.Typed()[n:] != "\x1b[C"; time.Sleep(10 * time.Millisecond) {
			if time.Now().After(stop) {
				t.Fatalf("%d lines: %q was typed", lines, c.Program.Typed()[n:])
			}
		}
		if len(s.Lines) != 24 {
			t.Errorf("%d lines: got %d rows, want the 24 of a session without a window", lines, len(s.Lines))
		}
		if lines > 24 && (s.Lines[23].Text != end || s.Lines[0].Text != core.Clean(x.draw(lines-23))) {
			t.Errorf("%d lines: got %q to %q", lines, s.Lines[0].Text, s.Lines[23].Text)
		}
	}
}

// A tab with one pane has nothing to zoom, whatever the other tabs of the session hold.
func TestRealRexSaysWhichPaneIsAlone(t *testing.T) {
	t.Parallel()
	c := realCase(t)
	at, block, _ := strings.Cut(string(paneOf(t, c)), "/")
	run := func(args ...string) string {
		t.Helper()
		b, err := exec.Command("rex", args...).Output()
		if err != nil {
			t.Fatalf("rex %s: %v", args[0], err)
		}
		return strings.TrimSpace(string(b))
	}
	alone := func(want bool, when string) {
		t.Helper()
		panes, err := c.Terminal.Panes(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(panes, func(p core.Pane) bool { return slices.Contains(p.PIDs, c.PID) })
		if i < 0 || panes[i].Alone != want {
			t.Errorf("%s: got %d of %d panes, want it alone: %v", when, i, len(panes), want)
		}
	}
	alone(true, "at first")
	run("window", "new", "-s", at, "--focus=false", "--", "sleep", "60")
	alone(true, "with another tab")
	run("split", "-s", at, "-b", block, "--focus=false", "--", "sleep", "60")
	alone(false, "after a split")
}

// Nobody shows these tabs, so no app of the user is asked. A script that owns the pane of Lens stands for the app. It
// cannot answer, and that is how it shows that it was the one to be asked.
func TestRealRexGoesToAPaneInAnotherTab(t *testing.T) {
	t.Parallel()
	out := func(args ...string) string {
		t.Helper()
		b, err := exec.Command("rex", args...).Output()
		if err != nil {
			t.Fatalf("rex %s: %v", args[0], err)
		}
		return string(b)
	}
	c := realCase(t)
	from := paneOf(t, c)
	at, block, _ := strings.Cut(string(from), "/")
	var made struct {
		Window string   `json:"window_id"`
		Blocks []string `json:"block_ids"`
	}
	if err := json.Unmarshal([]byte(out("window", "new", "-s", at, "--focus=false", "--json", "--", "sleep", "60")), &made); err != nil || len(made.Blocks) != 1 {
		t.Fatal(err, made)
	}
	to := core.PaneID(at + "/" + made.Blocks[0])
	active := func() string {
		var v struct {
			Active string `json:"active_window_id"`
		}
		if err := json.Unmarshal([]byte(out("session", "inspect", at, "--json")), &v); err != nil {
			t.Fatal(err)
		}
		return v.Active
	}
	if d, err := c.Terminal.(rex.Terminal).Device(t.Context(), from); err != nil || d != (core.Device{}) {
		t.Errorf("nobody shows the pane, and it gave %+v, %v", d, err)
	}
	if err := c.Terminal.Focus(t.Context(), from, to); err == nil || err.Error() != "no Rex app shows Lens" || active() != made.Window {
		t.Errorf("it gave %v, and %s is in front, not %s", err, active(), made.Window)
	}
	if err := c.Terminal.Focus(t.Context(), to, to); err != nil {
		t.Errorf("in the tab that is there already, it gave %v", err)
	}
	beside := core.PaneID(at + "/" + strings.TrimSpace(out("split", "-s", at, "-b", made.Blocks[0], "--focus=false", "--", "sleep", "60")))
	if err := c.Terminal.Zoom(t.Context(), to, true); err != nil {
		t.Fatal(err)
	}
	if err := c.Terminal.Focus(t.Context(), to, beside); err != nil || strings.Contains(out("session", "inspect", at, "--json"), "zoomed_block_id") {
		t.Errorf("beside a pane that fills the tab, it gave %v, and the zoom must be gone", err)
	}
	if err := c.Terminal.Focus(t.Context(), to, beside); err == nil || err.Error() != "it is in front already, says Rex" {
		t.Errorf("a second time it gave %v", err)
	}

	owner := exec.Command("rex", "do", "-e", `local a = rex.args
assert(rex.call("session.attach", { session_id = a.session }))
assert(rex.call("session.own_block", { session_id = a.session, block_ids = { a.block } }))
rex.sleep(30)`, "session="+at, "block="+block)
	if err := owner.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = owner.Wait() }() // it was killed
	defer func() { _ = owner.Process.Kill() }()
	for end := time.Now().Add(10 * time.Second); !strings.Contains(out("block", "call", "-s", at, "-b", block, "size", "{}"), `"owner":"client:`); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the pane got no owner")
		}
	}
	d, err := c.Terminal.(rex.Terminal).Device(t.Context(), from)
	if err != nil || d.Platform != "macos" || d.Version == "" {
		t.Errorf("a program on this computer shows the pane, and it gave %+v, %v", d, err)
	}
	out("focus", "-s", at, block)
	if err := c.Terminal.Focus(t.Context(), from, to); err == nil || err.Error() != "the Rex app did not answer" || active() != made.Window {
		t.Errorf("it gave %v, and %s is in front, not %s", err, active(), made.Window)
	}
}
