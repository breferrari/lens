//go:build realrex

package rex_test

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/terminaltest"
)

// server is a Rex of its own, for tests that would hear every session of the user.
type server struct{ env []string }

func newServer(t *testing.T) server {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "lens") // the path of a socket has to be short
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
	})
	config, at := filepath.Join(dir, "init.lua"), "unix://"+filepath.Join(dir, "s")
	if err := os.WriteFile(config, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	c := exec.Command("rex", "server", "run", "--listen", at, "--state-dir", filepath.Join(dir, "state"), "--restore=false", "--config", config)
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := errors.Join(c.Process.Signal(os.Interrupt), c.Wait()); err != nil {
			t.Errorf("stop the server: %v", err)
		}
	})
	s := server{[]string{"REX_SERVER=" + at}}
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "REX_") {
			s.env = append(s.env, e)
		}
	}
	for end := time.Now().Add(5 * time.Second); s.run("ls", "--autostart=false") != nil; time.Sleep(50 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the server did not start")
		}
	}
	return s
}

func (s server) run(args ...string) error {
	c := exec.Command("rex", args...)
	c.Env = s.env
	if o, err := c.CombinedOutput(); err != nil {
		return fmt.Errorf("rex %s: %w: %s", args[0], err, o)
	}
	return nil
}

func TestRealRexTellsWhatChanged(t *testing.T) {
	t.Parallel()
	s := newServer(t)
	const asks = `while read -r l; do [ -n "$l" ] && printf '\033]52;c;%s\033\\' "$l"; printf '\033]7501;state=blocked:kind=question:app=test:msg=aGk=\033\\'; done`
	names := []string{"one", "two"} // one command hears both
	for _, name := range names {
		if err := s.run("new", name, "--", "/bin/sh", "-c", asks); err != nil {
			t.Fatal(err)
		}
	}
	turn := 0
	terminaltest.Events(t, terminaltest.Told{
		Terminal: rex.Terminal{Env: s.env}, Broken: command(t, "exit 1"), Hangs: hangs(t),
		Change: func() error {
			turn++
			return s.run("send-key", "-s", names[turn%2], "Enter")
		},
		Listening: listening(t, "rex"),
		Zoom: func(on bool) error { // as another program does. The app itself is not tried here
			return s.run("zoom", "-s", "one", map[bool]string{true: "--on", false: "--off"}[on])
		},
		Copy: func(text string) error { // as a program copies
			return errors.Join(s.run("send", "-s", "one", base64.StdEncoding.EncodeToString([]byte(text))), s.run("send-key", "-s", "one", "Enter"))
		},
	})
}

const measured = "LENS_TEST_WIDTHS" // names the texts to measure, for this program when it runs inside Rex

// Lens and Rex have to agree on the width of a text, or what follows it is in the wrong place.
func TestRealRexDrawsTextAsWideAsLensThinks(t *testing.T) {
	if in := os.Getenv(measured); in != "" {
		if err := measure(in); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Parallel()
	texts := []string{
		"abc", "é", "e\u0301", "日本", "한", "\u1112\u1161\u11ab", "Ａ", "ｶ", "●…⌂▲", "◄─►▟▙◢◣◥◤◖◗", "‹›▼⤢○➤✎", "✅", "⌚", "⚠", "⚠\ufe0f", "❤", "❤\ufe0f", "⌚\ufe0e", "1\ufe0f\u20e3", "a\ufe0f",
		"👨\u200d👩\u200d👧", "👩\u200d❤\ufe0f\u200d👨", "👩🏽\u200d💻", "🏳\ufe0f\u200d🌈", "👍🏽", "☝🏽", "a🏽", "日🏽", "🇧🇷", "🇧🇷🇧", "🇧🇷🇧🇷",
		"🏴\U000e0067\U000e0062\U000e0065\U000e006e\U000e0067\U000e007f", "日\u200d本", "a\u200bb", "a\ufeffb", "a\u00adb", "कि", "שלום", "سلام",
	}
	for r := rune(0xa1); r < 0x1fb00; r++ { // and one in 29 of all others, alone
		if r%29 == 0 && unicode.IsGraphic(r) && !unicode.IsMark(r) {
			texts = append(texts, string(r))
		}
	}
	s, in := newServer(t), filepath.Join(t.TempDir(), "texts")
	b, err := json.Marshal(texts)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(in, b, 0o600); err != nil {
		t.Fatal(err)
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err := s.run("new", "widths", "--", "/usr/bin/env", measured+"="+in, self, "-test.run=^TestRealRexDrawsTextAsWideAsLensThinks$"); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(20 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if b, err = os.ReadFile(in + ".wide"); err == nil {
			break
		}
		if time.Now().After(end) {
			t.Fatal("no answer")
		}
	}
	var got []int
	if err := json.Unmarshal(b, &got); err != nil || len(got) != len(texts) {
		t.Fatalf("got %d of %d widths: %v", len(got), len(texts), err)
	}
	for i, x := range texts {
		if w := screen.Width(x); w != got[i] {
			t.Errorf("%q (%U) is %d wide in Rex, and Lens thinks %d", x, []rune(x), got[i], w)
		}
	}
}

// measure prints each text and asks where the cursor is afterwards.
func measure(in string) error {
	b, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	var texts []string
	if err := json.Unmarshal(b, &texts); err != nil {
		return err
	}
	raw := exec.Command("stty", "raw", "-echo")
	raw.Stdin = os.Stdin
	if err := raw.Run(); err != nil {
		return err
	}
	var wide []int
	answers := bufio.NewReader(os.Stdin)
	for _, x := range texts {
		fmt.Printf("\x1b[2J\x1b[1;1H%s\x1b[6n", x)
		a, err := answers.ReadString('R')
		if err != nil {
			return err
		}
		var row, col int
		if _, err := fmt.Sscanf(a, "\x1b[%d;%dR", &row, &col); err != nil {
			return err
		}
		wide = append(wide, col-1)
	}
	if b, err = json.Marshal(wide); err != nil {
		return err
	}
	if err := os.WriteFile(in+".part", b, 0o600); err != nil {
		return err
	}
	return os.Rename(in+".part", in+".wide")
}
