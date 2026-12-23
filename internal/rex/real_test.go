//go:build realrex

package rex_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/terminaltest"
)

// The same contract against the real Rex, in a session of its own without an agent. It is closed afterwards.
//
//	go test -tags realrex ./internal/rex
func TestRealRexPassesTheContract(t *testing.T) {
	t.Parallel()
	note := filepath.Join(t.TempDir(), "pid")
	program := `echo $$ > "$0"; printf '\033]7501;state=blocked:kind=question:app=test:msg=aGk=\033\\'; exec cat`
	o, err := exec.Command("rex", "new", "lens-test", "--json", "--", "/bin/sh", "-c", program, note).Output()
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
	pid := 0
	for end := time.Now().Add(5 * time.Second); pid == 0 && time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		b, _ := os.ReadFile(note) // not there until the program has started
		pid, _ = strconv.Atoi(strings.TrimSpace(string(b)))
	}
	time.Sleep(300 * time.Millisecond) // Rex has to read the report too
	terminaltest.Run(t, terminaltest.Case{
		Terminal: rex.Terminal{}, PID: pid, State: core.Asking,
		Broken: command(t, "exit 1"), Hangs: command(t, "sleep 20"),
	})
}
