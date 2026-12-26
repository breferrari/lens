package whole

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func sh(script string) *exec.Cmd { return exec.Command("/bin/sh", "-c", script) }

func TestTheOutputIsWhole(t *testing.T) {
	t.Parallel()
	out, errs, err := Output(sh("(sleep 5 &)\nyes | head -c 300000; echo no >&2; exit 3"), 0, 0)
	if e, ended := err.(*exec.ExitError); !ended || e.ExitCode() != 3 || len(out) != 300_000 || string(errs) != "no\n" {
		t.Errorf("got %d bytes, %q, %v", len(out), errs, err)
	}
}

// A program may answer without reading all that it is given, and leave something running that could still read it.
func TestWhatIsNotReadHoldsNothingUp(t *testing.T) {
	t.Parallel()
	x := sh("exec 3<&0; (sleep 5 <&3 &)\nhead -c 3")
	x.Stdin = strings.NewReader("yes" + strings.Repeat(" ", 1_000_000)) // more than a pipe takes
	x.WaitDelay = 1                                                     // so that a wait for it is a failure, however fast it is
	if out, _, err := Output(x, 0, 0); err != nil || string(out) != "yes" {
		t.Errorf("got %q, %v", out, err)
	}
}

func TestAProgramThatWritesWithoutEndIsStopped(t *testing.T) {
	t.Parallel()
	if out, _, err := Output(sh("exec yes"), 1000, 0); len(out) != 1001 || err == nil {
		t.Errorf("got %d bytes, %v", len(out), err)
	}
	if _, errs, err := Output(sh("exec yes >&2"), 0, 1000); len(errs) != 1001 || err == nil {
		t.Errorf("got %d bytes of errors, %v", len(errs), err)
	}
}

func TestNoFileIsLeft(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	x := sh(`ls "$TMPDIR"; cat`)
	x.Stdin = strings.NewReader("given")
	out, _, err := Output(x, 0, 0)
	if left, failed := os.ReadDir(dir); err != nil || failed != nil || string(out) != "given" || len(left) > 0 {
		t.Errorf("the program saw %q, and %v is left: %v, %v", out, left, err, failed)
	}
}
