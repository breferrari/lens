//go:build realrex

package rex_test

import (
	"bufio"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/terminaltest"
)

var (
	asker = flag.String("asker", "", "the folder of the program that TestRace starts")
	pages = flag.Bool("pages", false, "whether that program has one record for all its questions, as a dialog with several has")
	talk  = flag.Int("talk", 0, "how many lines of scrollback that program has")
)

// TestRace counts how many answers land on another question than the one that was seen, when a new one is asked
// about every 80 ms. It measures and has no limit to pass, so it runs only when asked:
//
//	go test -tags realrex -run 'TestRace$' -v ./internal/rex -racefor 30s
//
// With -pages the record stays the same, as when a page of a dialog is turned, so only the screen can tell.
func TestRace(t *testing.T) {
	if *raceFor == 0 {
		t.Skip("give -racefor")
	}
	dir := t.TempDir()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	session(t, self, "-test.run=^TestAsker$", "-asker="+dir, "-talk="+strconv.Itoa(*talk), "-pages="+strconv.FormatBool(*pages))
	pid := 0
	for end := time.Now().Add(5 * time.Second); pid == 0 && time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		b, _ := os.ReadFile(filepath.Join(dir, "pid")) // not there until the program has started
		pid, _ = strconv.Atoi(string(b))
	}
	term := rex.Terminal{}
	id := paneOf(t, terminaltest.Case{Terminal: term, PID: pid})

	in := core.Input{Text: "1"}
	if *pages {
		in.At = 1
	}
	var sent []string // the question that was seen, for each answer that was sent
	count, took := map[core.Outcome]int{}, time.Duration(0)
	for end := time.Now().Add(*raceFor); time.Now().Before(end); {
		s, err := term.Look(t.Context(), id, 0)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := s.Record(); !ok || !strings.HasPrefix(s.Lines[0].Text, "Question ") {
			continue // it changed while looking
		}
		start := time.Now()
		o, err := term.SendIf(t.Context(), id, s, core.Part{To: 4}, in)
		if err != nil {
			t.Fatal(err)
		}
		if count[o]++; o == core.Sent {
			took += time.Since(start)
			sent = append(sent, strings.TrimPrefix(s.Lines[0].Text, "Question "))
		}
	}
	time.Sleep(300 * time.Millisecond) // the last key has to arrive too
	b, err := os.ReadFile(filepath.Join(dir, "landed"))
	if err != nil {
		t.Fatal(err)
	}
	landed := strings.Fields(string(b))
	if len(landed) != len(sent) {
		t.Fatalf("%d were sent and %d arrived", len(sent), len(landed))
	}
	wrong := 0
	for i := range sent {
		if sent[i] != landed[i] {
			wrong++
		}
	}
	t.Logf("sent %d, on the wrong question %d, refused %d, %v for one", len(sent), wrong, count[core.Changed], took/time.Duration(max(1, len(sent))))
}

// TestAsker is the program that TestRace starts in a pane, not a test.
func TestAsker(t *testing.T) {
	if *asker == "" {
		t.Skip("TestRace starts it")
	}
	raw := exec.Command("stty", "raw", "-echo")
	raw.Stdin = os.Stdin
	if err := raw.Run(); err != nil {
		t.Fatal(err)
	}
	landed, err := os.Create(filepath.Join(*asker, "landed"))
	if err != nil {
		t.Fatal(err)
	}
	var now atomic.Int64
	go func() {
		for in := bufio.NewReader(os.Stdin); ; {
			if _, err := in.ReadByte(); err != nil {
				os.Exit(0) // the pane is closed
			}
			fmt.Fprintln(landed, now.Load())
		}
	}()
	for i := range *talk {
		fmt.Printf("\x1b[3%dmline %d of a long talk, about as long as usual\x1b[0m\r\n", i%7+1, i)
	}
	fmt.Print("\x1b[999;1H", strings.Repeat("\r\n", 60))
	if err := os.WriteFile(filepath.Join(*asker, "pid"), []byte(strconv.Itoa(os.Getpid())), 0o600); err != nil {
		t.Fatal(err)
	}
	for {
		n, report := now.Add(1), blocked
		if *pages && n > 1 {
			report = ""
		}
		fmt.Printf("\x1b[H\x1b[2J%sQuestion %d\r\n> 1. \x1b[36mYes\x1b[0m\r\n  2. No\r\n== end\r\n", report, n)
		time.Sleep(time.Duration(rand.IntN(160)) * time.Millisecond)
	}
}
