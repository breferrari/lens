package record

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func made(t *testing.T) *Log {
	return &Log{Dir: filepath.Join(t.TempDir(), "Logs", "Lens"), Now: func() time.Time { return time.Date(2026, 12, 24, 21, 31, 4, 512e6, time.UTC) }}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestALineSaysWhatHappened(t *testing.T) {
	l := made(t)
	l.Pane(Count("cols", 46))
	if err := l.Start(Version("lens", "v1.2.0"), Version("terminal", "a b")); err != nil {
		t.Fatal(err)
	}
	l.Add("tap", Is("what", "go to pane"), Yes("bar", false), List("each", []Word{"asking", "working"}))
	l.Pane(Count("cols", 46))
	l.Pane(Count("cols", 95))
	l.Add("failed", Said("why", "it said \x1b[31m\"no\"\nand more"))
	l.Add("shows", Counts("marked", []int{1, 3}), Counts("picked", nil))
	l.Stop("user")
	l.Add("tap")
	const want = `21:31:04.512 start date=2026-12-24 lens=v1.2.0 terminal=unknown goes-on=no cols=46
21:31:04.512 tap what="go to pane" bar=no each="asking, working"
21:31:04.512 pane cols=95
21:31:04.512 failed why="it said \"no\" and more"
21:31:04.512 shows marked=1,3 picked=none
21:31:04.512 stop by=user
`
	if got := read(t, l.Path()); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
}

// The sign is the same for the same text, but only within a recording, and the text is not there.
func TestATextIsOnlyASign(t *testing.T) {
	l := made(t)
	var signs []string
	for range 2 {
		if err := l.Start(); err != nil {
			t.Fatal(err)
		}
		l.Add("dialog", IDs("titles", []string{"yes", "no"}))
		l.Add("chose", Text("text", "yes"))
		l.Add("typed", Text("text", "yes"))
		l.Add("typed", Text("text", "no"))
		l.Stop("user")
	}
	for line := range strings.Lines(read(t, l.Path())) {
		if _, s, ok := strings.Cut(line, " text="); ok {
			signs = append(signs, strings.TrimSpace(s))
		}
	}
	if len(signs) != 6 || signs[0] != signs[1] || signs[1] == signs[2] || signs[0] == signs[3] || !strings.HasPrefix(signs[0], "3:") {
		t.Errorf("got %q", signs)
	}
	if strings.Contains(read(t, l.Path()), "yes") {
		t.Error("the text is there")
	}
}

func TestWithoutAStartThereIsNoFile(t *testing.T) {
	l := made(t)
	l.Add("tap")
	l.Stop("user")
	var none *Log
	none.Add("tap")
	none.Pane()
	none.Stop("user")
	if _, err := os.Stat(l.Dir); !os.IsNotExist(err) {
		t.Errorf("got %v", err)
	}
}

func TestOnlyTheUserCanReadIt(t *testing.T) {
	l := made(t)
	if err := os.MkdirAll(l.Dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(l.Path(), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := l.Start(); err != nil {
		t.Fatal(err)
	}
	defer l.Stop("user")
	for path, want := range map[string]os.FileMode{l.Dir: 0o700, l.Path(): 0o600} {
		if at, err := os.Stat(path); err != nil || at.Mode().Perm() != want {
			t.Errorf("%s: got %v, %v", path, at.Mode(), err)
		}
	}
}

func TestItFollowsNoLink(t *testing.T) {
	l := made(t)
	if err := os.MkdirAll(l.Dir, 0o700); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(t.TempDir(), "other")
	if err := os.Symlink(other, l.Path()); err != nil {
		t.Fatal(err)
	}
	if err := l.Start(); err == nil {
		t.Error("it wrote through a link")
	}
	if _, on := l.On(); on {
		t.Error("it says that it records")
	}
}

func TestAFullFileBecomesTheOlderOne(t *testing.T) {
	l := made(t)
	l.full = 1000
	if err := l.Start(Version("lens", "v1")); err != nil {
		t.Fatal(err)
	}
	for i := range 100 {
		l.Add("tap", Count("n", i))
	}
	l.Stop("user")
	now, before := read(t, l.Path()), read(t, filepath.Join(l.Dir, old))
	if len(now) > 1100 || len(before) > 1100 || !strings.Contains(now, "start date=2026-12-24 lens=v1 goes-on=yes") || !strings.Contains(now, "n=99") {
		t.Errorf("%d and %d bytes, now\n%s", len(now), len(before), now)
	}
	if all, _ := os.ReadDir(l.Dir); len(all) != 2 {
		t.Errorf("there are %d files", len(all))
	}
}

// A line that cannot be written ends it, and says so once.
func TestItStopsWhenItCannotWrite(t *testing.T) {
	l, told := made(t), make(chan error, 9)
	l.Broken = func(err error) { told <- err }
	if err := l.Start(); err != nil {
		t.Fatal(err)
	}
	if err := l.file.Close(); err != nil {
		t.Fatal(err)
	}
	l.Add("tap")
	l.Add("tap")
	if err := <-told; err == nil {
		t.Error("it did not say why")
	}
	if _, on := l.On(); on || len(told) > 0 {
		t.Errorf("on %v, told %d more times", on, len(told))
	}
}
