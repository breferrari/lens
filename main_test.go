package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/tty/ttytest"
	"github.com/breferrari/lens/internal/world"
)

func TestMain(m *testing.M) {
	world.StandIn()
	switch os.Getenv("LENS_TEST_RUN") { // this program is Lens then
	case "yes":
		main()
	case "crash":
		if err := show(app.App{Terminal: rex.Terminal{}, Agent: &crashes{}}); err != nil {
			panic(err)
		}
	default:
		os.Exit(m.Run())
	}
}

// crashes is an agent part with a fault that shows at the second look.
type crashes struct{ looks int }

func (c *crashes) Sessions(context.Context) ([]core.Session, error) {
	if c.looks++; c.looks > 1 {
		panic("made up")
	}
	return []core.Session{{ID: "1", Name: "shop-api"}}, nil
}

// Prompt is not asked for by the loop yet.
func (*crashes) Prompt(core.Session, core.Seen) core.Prompt { return core.Prompt{} }

// started is Lens in a pane of the invented world.
type started struct {
	*exec.Cmd
	t       *testing.T
	outside *os.File
	inside  *os.File
	before  syscall.Termios
	said    *strings.Builder // what it wrote to the error output
	got     chan string      // what it drew
	seen    string
}

func start(t *testing.T, w *world.World, how string) *started {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	outside, inside := ttytest.New(t)
	l := &started{t: t, Cmd: exec.CommandContext(t.Context(), self), outside: outside, inside: inside, before: ttytest.Settings(t, inside), said: &strings.Builder{}, got: make(chan string, 1000)}
	l.Env = append(w.Env(), "LENS_TEST_RUN="+how)
	l.Stdin, l.Stdout, l.Stderr = inside, inside, l.said
	if err := l.Start(); err != nil {
		t.Fatal(err)
	}
	go func() {
		defer close(l.got)
		b := make([]byte, 1<<16)
		for {
			n, err := outside.Read(b)
			if err != nil {
				return // the test is over
			}
			l.got <- string(b[:n])
		}
	}()
	return l
}

func (l *started) waitFor(text string) {
	l.t.Helper()
	limit := time.After(10 * time.Second)
	for !strings.Contains(l.seen, text) {
		select {
		case s := <-l.got:
			l.seen += s
		case <-limit:
			l.t.Fatalf("%q did not come. It drew %q and said %q", text, l.seen, l.said)
		}
	}
}

func (l *started) send(s string) {
	l.t.Helper()
	if _, err := io.WriteString(l.outside, s); err != nil {
		l.t.Fatal(err)
	}
}

func made(t *testing.T) *world.World {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "lens") // short, because of the socket in it
	if err != nil {
		t.Fatal(err)
	}
	w, err := world.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		w.Close()
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
	})
	return w
}

const back = "\x1b[?25h\x1b[?1049l" // the cursor is there again, and what was in the pane before

func TestThePaneIsUsableAgain(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		end  func(l *started)
		code int
	}{
		"after q":            {func(l *started) { l.send("q") }, 0},
		"after Ctrl-C":       {func(l *started) { l.send("\x03") }, 0},
		"when told to end":   {func(l *started) { _ = l.Process.Signal(syscall.SIGTERM) }, 0},
		"when the pane goes": {func(l *started) { _ = l.Process.Signal(syscall.SIGHUP) }, 0},
		"after a crash":      {func(*started) {}, 2},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := made(t)
			how := "yes"
			if c.code == 2 {
				how = "crash"
			}
			l := start(t, w, how)
			l.waitFor("shop-api")
			if now := ttytest.Settings(t, l.inside); now == l.before {
				t.Error("it did not take the pane over, so this test shows nothing")
			}
			c.end(l)
			_ = l.Wait() // the code says it
			if got := l.ProcessState.ExitCode(); got != c.code {
				t.Errorf("exit code %d, want %d: %s", got, c.code, l.said)
			}
			l.waitFor(back)
			if text := l.said.String(); c.code == 2 && !strings.Contains(text, "made up") {
				t.Errorf("it does not say why: %s", text)
			}
			if after := ttytest.Settings(t, l.inside); after != l.before {
				t.Errorf("the settings are %+v, want %+v", after, l.before)
			}
			if k := w.Typed(); len(k) > 0 {
				t.Errorf("it typed %v", k)
			}
		})
	}
}

func TestInvariant7ASecondLensSaysThatOneIsRunning(t *testing.T) {
	t.Parallel()
	w := made(t)
	first := start(t, w, "yes")
	first.waitFor("shop-api")
	second := start(t, w, "yes")
	_ = second.Wait()
	if got := second.ProcessState.ExitCode(); got != 1 || !strings.Contains(second.said.String(), "already running") {
		t.Errorf("exit code %d, and it said %q", got, second.said)
	}

	// A crash that nothing can catch leaves the socket. The next one replaces it.
	if err := first.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = first.Wait()
	if _, err := os.Lstat(filepath.Join(filepath.Dir(w.Bin), "lens.sock")); err != nil {
		t.Fatalf("the test needs a leftover socket: %v", err)
	}
	third := start(t, w, "yes")
	third.waitFor("shop-api")
	third.send("q")
	if err := third.Wait(); err != nil {
		t.Errorf("%v: %s", err, third.said)
	}
}

// A session names a file, a tap opens it, and it is found in the folder of that session.
func TestAFileOpensInThePane(t *testing.T) {
	t.Parallel()
	w := made(t)
	said, err := filepath.Glob(filepath.Join(w.Home, ".claude/projects/*docs-site/*.jsonl"))
	if err != nil || len(said) != 1 {
		t.Fatalf("found %q, %v", said, err)
	}
	const says = `{"type":"assistant","message":{"content":[{"type":"text","text":"src/only-here.txt is new."}]}}`
	for file, text := range map[string]string{said[0]: says + "\n", filepath.Join(w.Home, "dev/docs-site/src/only-here.txt"): "found it\n"} {
		if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	l := start(t, w, "yes")
	l.waitFor("only-here")
	tap := func(row int) {
		time.Sleep(400 * time.Millisecond) // not for something to happen: Lens refuses a tap just after a move
		l.send(fmt.Sprintf("\x1b[<0;5;%dM\x1b[<0;5;%dm", row, row))
	}
	name, _, _ := strings.Cut(l.seen, "docs-site")
	row := lastRow(name)
	l.seen = ""
	tap(row)
	l.waitFor("is new.")
	tap(4)
	l.waitFor("found it")
	l.waitFor("~/dev/docs-site/src/only-here.txt")
	l.send("q")
	if err := l.Wait(); err != nil {
		t.Errorf("%v: %s", err, l.said)
	}
	if k := w.Typed(); len(k) > 0 {
		t.Errorf("it typed %v", k)
	}
}

var place = regexp.MustCompile(`\x1b\[(\d+);\d+H`)

// lastRow is where the cursor was put last.
func lastRow(drawn string) int {
	m := place.FindAllStringSubmatch(drawn, -1)
	if m == nil {
		return 0
	}
	row, err := strconv.Atoi(m[len(m)-1][1])
	if err != nil {
		return 0
	}
	return row
}
