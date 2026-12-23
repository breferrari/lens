package rex_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/terminaltest"
	"github.com/breferrari/lens/internal/world"
)

// listening counts the processes of this test that run "COMMAND events".
func listening(t *testing.T, command string) func() int {
	return func() (n int) {
		t.Helper()
		o, err := exec.CommandContext(t.Context(), "ps", "-axo", "ppid=,command=").Output()
		if err != nil {
			t.Fatal(err)
		}
		for l := range strings.Lines(string(o)) {
			parent, what, _ := strings.Cut(strings.TrimSpace(l), " ")
			if parent == strconv.Itoa(os.Getpid()) && strings.HasPrefix(strings.TrimSpace(what), command+" events") {
				n++
			}
		}
		return n
	}
}

func TestRexTellsWhatChanged(t *testing.T) {
	t.Parallel()
	w, err := world.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(w.Close)
	term := rex.Terminal{Command: filepath.Join(w.Bin, "rex"), Env: w.Env()}
	terminaltest.Events(t, terminaltest.Told{
		Terminal: term, Broken: command(t, "echo no server >&2; exit 1"), Hangs: hangs(t),
		Change:    func() error { return w.Show("storefront", world.Question) },
		Listening: listening(t, term.Command),
	})
}

func wrapped(name, payload string) string {
	return `{"type":"session_event","payload":{"session_id":"s","event":{"type":"block_event","payload":{"block_id":"b","creator_name":"com.superlogical.terminal","name":"` + name + `","payload":` + payload + `}}}}`
}

func status(state string) string {
	return wrapped("program_status_changed", `{"id":"","record":{"state":"`+state+`"}}`)
}

func TestWhichEventsOfRexCount(t *testing.T) {
	t.Parallel()
	removed := wrapped("program_status_removed", `{"ids":[""]}`)
	for name, c := range map[string]struct {
		lines []string
		want  int
	}{
		"a first status":              {[]string{status("working")}, 1},
		"another state":               {[]string{status("working"), status("blocked"), status("idle")}, 3},
		"the same state again":        {[]string{status("working"), status("working"), status("working")}, 1},
		"asking again is a new thing": {[]string{status("blocked"), status("blocked")}, 2},
		"gone, and back":              {[]string{status("idle"), removed, status("idle")}, 3},
		"a client that came and left": {[]string{
			`{"type":"client_joined","payload":{"client":{"info":{"name":"program_status_changed"}}}}`,
			`{"type":"session_event","payload":{"session_id":"s","event":{"type":"client_connected","payload":{"client_id":"c"}}}}`,
			`{"type":"session_event","payload":{"session_id":"s","event":{"type":"client_disconnected","payload":{"client_id":"c"}}}}`,
		}, 0},
		"text that was copied":         {[]string{wrapped("selection_copied", `{"text":"program_status_changed"}`)}, 0},
		"what a newer Rex may send":    {[]string{`{"type":"new"}`, `[]`, `not JSON, program_status_changed`, ``, status("idle")}, 1},
		"a line too long for a status": {[]string{wrapped("selection_copied", `{"text":"`+strings.Repeat("x", 300_000)+`"}`), status("idle")}, 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := filepath.Join(t.TempDir(), "lines")
			if err := os.WriteFile(f, []byte(strings.Join(c.lines, "\n")+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			n := 0
			err := command(t, "cat '"+f+"'").Events(t.Context(), func(core.Event) { n++ })
			if n != c.want {
				t.Errorf("told %d events, want %d", n, c.want)
			}
			if err == nil {
				t.Error("it stopped by itself, and gave no reason")
			}
		})
	}
}

func TestEventsSaysWhyRexDoesNotTell(t *testing.T) {
	t.Parallel()
	err := command(t, `printf 'no\033[2J server' >&2; exit 1`).Events(t.Context(), func(core.Event) {})
	if err == nil || !strings.Contains(err.Error(), "no server") {
		t.Errorf("got %v", err)
	}
	ctx, stop := context.WithCancel(t.Context())
	stop()
	if err := command(t, "sleep 20").Events(ctx, func(core.Event) {}); err == nil {
		t.Error("it began although it was told to stop")
	}
}
