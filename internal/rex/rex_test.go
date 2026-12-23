package rex_test

import (
	"os"
	"path/filepath"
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
	return rex.Terminal{Command: f, Limit: 300 * time.Millisecond}
}

func TestRexPassesTheContract(t *testing.T) {
	t.Parallel()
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
	terminaltest.Run(t, terminaltest.Case{
		Terminal: rex.Terminal{Command: filepath.Join(w.Bin, "rex"), Env: w.Env()}, PID: pid, State: "blocked",
		Broken: command(t, "echo no server >&2; exit 1"), Hangs: command(t, "sleep 20"),
	})
}

func TestAnswersRexShouldNotGive(t *testing.T) {
	t.Parallel()
	for name, script := range map[string]string{
		"nothing":              "",
		"not JSON":             "echo hello",
		"a pane without state": `echo '{"panes":[{"id":"p","failed":"stopped"}]}'`,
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
