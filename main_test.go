package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/reader"
	"github.com/breferrari/lens/internal/record"
	"github.com/breferrari/lens/internal/release"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/rex/rextest"
	"github.com/breferrari/lens/internal/tty/ttytest"
	"github.com/breferrari/lens/internal/world"
	"github.com/breferrari/lens/internal/world/reference"
)

func TestMain(m *testing.M) {
	world.StandIn()
	switch os.Getenv("LENS_TEST_RUN") { // this program is Lens then
	case "yes":
		main()
	case "debug":
		if len(os.Args) == 1 {
			os.Args = append(os.Args, "--debug")
		}
		main()
	case "update": // a released Lens, for which the invented world has a newer one
		keys, err := release.ReadKeys(os.Getenv("LENS_TEST_KEYS"))
		if err != nil || len(keys) == 0 {
			panic("the test gave no key")
		}
		runOrExit(os.Args[1:], origin{build: about("v0.1.0"), keys: keys})
	case "updated": // the release that took over from it
		keys, err := release.ReadKeys(os.Getenv("LENS_TEST_KEYS"))
		if err != nil || len(keys) == 0 {
			panic("the test gave no key")
		}
		runOrExit(os.Args[1:], origin{build: about("v0.2.0"), keys: keys})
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

func (*crashes) Box(core.Session, core.Seen) core.Box { return core.Box{} }

// started is Lens in a pane of the invented world.
type started struct {
	*exec.Cmd
	t       *testing.T
	outside *os.File
	inside  *os.File
	before  syscall.Termios
	said    *strings.Builder    // what it wrote to the error output
	got     chan string         // what it drew
	seen    strings.Builder     // all that it drew. A string that grows with each read is copied each time, and the reading falls behind
	part    string              // of a frame that has not ended
	screen  *reference.Terminal // the same, drawn
	odd     error               // what it does not know
	down    int                 // the pages that it went down on this page
}

// take draws what Lens wrote, frame by frame: the screen never has half of one. What comes after the last whole frame
// waits for its end. A read ends where it ends, and on a slow machine Lens has always begun the next frame by then, so a
// test that waited for a read to end with a frame waited for as long as it had.
func (l *started) take(s string) {
	const begin, end = "\x1b[?2026h", "\x1b[?2026l"
	l.seen.WriteString(s)
	l.part += s
	whole := l.part[:strings.LastIndex(l.part, end)+1]
	if whole != "" {
		whole += end[1:]
	}
	if rest := l.part[len(whole):]; !strings.Contains(rest, begin) && !strings.HasSuffix(rest, "\x1b") {
		whole = l.part // it is in no frame
	}
	if l.part = l.part[len(whole):]; l.odd == nil {
		_, l.odd = io.WriteString(l.screen, whole)
	}
}

func start(t *testing.T, w *world.World, how string, env ...string) *started {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return startAt(t, w, self, how, env...)
}

// startAt starts the Lens that is installed at a place.
func startAt(t *testing.T, w *world.World, self, how string, env ...string) *started {
	t.Helper()
	outside, inside := ttytest.New(t)
	l := &started{t: t, Cmd: exec.CommandContext(t.Context(), self), outside: outside, inside: inside, before: ttytest.Settings(t, inside), said: &strings.Builder{}, screen: reference.NewTerminal(50, 40), got: make(chan string, 1000)}
	l.Env = append(append(w.Env(), "LENS_TEST_RUN="+how, "COLORTERM=truecolor", "TERM_PROGRAM=rex"), env...)
	l.Dir = w.Home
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
			if bytes.Contains(b[:n], []byte("\x1b[?2026$p")) { // it draws a frame at once, and joined characters as one
				_, _ = io.WriteString(outside, "\x1b[?2026;2$y\x1b[?2027;1$y")
			}
			if bytes.Contains(b[:n], []byte("a=q")) { // and pictures, with cells of 8 by 16
				_, _ = io.WriteString(outside, "\x1b_Gi=7577;OK\x1b\\\x1b[6;16;8t\x1b[?62c")
			}
		}
	}()
	return l
}

// startIn starts Lens in a pane that the terminal has before Lens looks for the first time. put gives the process one. With
// OUT its output goes to that file.
func startIn(t *testing.T, w *world.World, put func(pid int) error, how string, env ...string) *started {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	waits := filepath.Join(short(t), "lens")
	script := fmt.Sprintf("#!/bin/sh\nread go\n[ -z \"$OUT\" ] || exec >\"$OUT\"\nexec %q\n", self) // which keeps the process number
	if err := os.WriteFile(waits, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	l := startAt(t, w, waits, how, env...)
	if err := put(l.Process.Pid); err != nil {
		t.Fatal(err)
	}
	l.send("\n")
	return l
}

// patient is long enough for a busy computer, where Lens may ask a second time, a minute later.
const patient = 90 * time.Second

func (l *started) waitFor(text string) {
	l.t.Helper()
	limit := time.After(patient)
	for !strings.Contains(l.seen.String(), text) {
		select {
		case s := <-l.got:
			l.take(s)
		case <-limit:
			l.t.Fatalf("%q did not come. It drew %q and said %q", text, l.seen.String(), l.said)
		}
	}
}

func (l *started) send(s string) {
	l.t.Helper()
	if _, err := io.WriteString(l.outside, s); err != nil {
		l.t.Fatal(err)
	}
}

// pageDown goes down so many pages. After a tap that Lens refused, the driver goes there again.
func (l *started) pageDown(n int) {
	l.t.Helper()
	for range n {
		l.send("\x1b[6~")
		time.Sleep(300 * time.Millisecond)
	}
	l.down = n
}

// downTo goes down until some texts are on the screen. Home grows while it is read, so its end can move on.
func (l *started) downTo(texts ...string) {
	l.t.Helper()
	missing := func(x string) bool { return !strings.Contains(strings.Join(l.screen.Screen().Lines(), "\n"), x) }
	for limit := time.Now().Add(patient); slices.ContainsFunc(texts, missing); l.down++ {
		if time.Now().After(limit) {
			l.t.Fatalf("%q did not come. There is:\n%s", texts, strings.Join(l.screen.Screen().Lines(), "\n"))
		}
		l.send("\x1b[6~")
		for end := time.After(300 * time.Millisecond); end != nil; {
			select {
			case x := <-l.got:
				l.take(x)
			case <-end:
				end = nil
			}
		}
	}
}

// logged gives the last lines of the log, if Lens writes one. It holds no text of a session, so it can be printed.
func (l *started) logged(lines int) string {
	b, err := os.ReadFile(filepath.Join(l.Dir, "Library/Logs/Lens/lens.log"))
	if err != nil {
		return "there is none: " + err.Error()
	}
	all := strings.Split(strings.TrimSpace(string(b)), "\n")
	return strings.Join(all[max(0, len(all)-lines):], "\n")
}

// place is where something stands, or nothing.
type place struct{ row, col int }

// tapAt taps on something, once it has stood still for as long as Lens asks for, until the screen has a text that only
// the page behind it has. A tap that was taken can be slow to draw, and one more would land on the page that it opens. So
// it taps again only if Lens says so, and after those words are gone.
//
// It reads all that Lens has written before it looks, and does not wait for Lens to write nothing: Home moves 30 times a
// second, and on a slow machine something new is always there, so that the tap was never sent. It must read all of it:
// a look at a screen that is behind taps where something was, and that opens another thing or nothing.
func (l *started) tapAt(then string, at func() place) {
	l.t.Helper()
	const refused = "moved just then" // not "tap again", because a line of a task says that of itself
	on := func(x string) bool { return strings.Contains(strings.Join(l.screen.Screen().Lines(), "\n"), x) }
	limit := time.After(patient)
	doing, taps := "it waited for the place to stand still", 0
	until := func(ok func() bool) {
		l.t.Helper()
		for {
			for more := true; more; {
				select {
				case s := <-l.got:
					l.take(s)
				default:
					more = false
				}
			}
			if ok() {
				return
			}
			if l.odd != nil {
				l.t.Fatal(l.odd)
			}
			select {
			case s := <-l.got:
				l.take(s)
			case <-time.After(50 * time.Millisecond):
			case <-limit:
				l.t.Fatalf("%q did not come while %s, after %d taps. There is:\n%s\nThe end of the log:\n%s", then, doing, taps, strings.Join(l.screen.Screen().Lines(), "\n"), l.logged(60))
			}
		}
	}
	for {
		var is place
		since := time.Now()
		looks, moves, began, slowest := 0, []string{}, time.Now(), time.Duration(0)
		until(func() bool {
			looks++
			asked := time.Now()
			now := at()
			slowest = max(slowest, time.Since(asked))
			if now != is {
				is, since = now, time.Now()
				moves = append(moves, fmt.Sprintf("%v at %v", now, time.Since(began).Round(time.Millisecond)))
			}
			doing = fmt.Sprintf("it waited for the place to stand still: %d looks in %v, the slowest took %v, it moved %d times, last %v",
				looks, time.Since(began).Round(time.Second), slowest.Round(time.Millisecond), len(moves), moves[max(0, len(moves)-6):])
			return is != place{} && time.Since(since) > 400*time.Millisecond
		})
		l.send(fmt.Sprintf("\x1b[<0;%d;%dM\x1b[<0;%d;%dm", is.col, is.row, is.col, is.row))
		taps++
		doing = fmt.Sprintf("it waited for the page after a tap at row %d", is.row)
		if until(func() bool { return on(then) || on(refused) }); on(then) {
			l.down = 0
			return
		}
		doing = "it waited for the refusal to go"
		l.send("\x1b[5~") // Page Up takes them away. While the user writes it does not
		most := time.Now().Add(10 * time.Second)
		until(func() bool { return !on(refused) || time.Now().After(most) })
		l.pageDown(l.down)
		doing = "it waited for the place to stand still again"
	}
}

// opens taps on a row.
func (l *started) opens(then string, row func() int) {
	l.t.Helper()
	l.tapAt(then, func() place { return place{row(), 5} })
}

// whole waits until Home has what comes after the sessions and moves the rows under a finger: the pull requests, which
// the header counts, and the tasks of both projects. One is named on a session, and the question of another takes two
// rows above what comes after the sessions. The projects are read apart, so one can be there before the other. A tap
// before that goes to the row where something was: to nothing, and then no page opens, or to another card.
func (l *started) whole() {
	l.t.Helper()
	l.rowOf("✗ 1", "SHOP-7", "WEB-15 asks")
}

// rowOf waits until some texts are on the screen, and gives the row of the last one. The screen has whole frames only.
func (l *started) rowOf(texts ...string) (row int) {
	l.t.Helper()
	limit := time.After(patient)
	for {
		if l.odd != nil {
			l.t.Fatal(l.odd)
		}
		lines, all := l.screen.Screen().Lines(), true
		for _, x := range texts {
			row = 1 + slices.IndexFunc(lines, func(line string) bool { return strings.Contains(line, x) })
			all = all && row > 0
		}
		if all {
			return row
		}
		select {
		case s := <-l.got:
			l.take(s)
		case <-limit:
			l.t.Fatalf("%q did not come. There is:\n%s", texts, strings.Join(lines, "\n"))
		}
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

const back = "\x1b[?1049l" // what was in the pane before

func TestThePaneIsUsableAgain(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		end  func(l *started)
		code int
	}{
		"after q":            {func(l *started) { l.send("qq") }, 0},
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
	third.send("qq")
	if err := third.Wait(); err != nil {
		t.Errorf("%v: %s", err, third.said)
	}
}

// command runs "lens" with these words as an agent does, in the pane of a session.
func command(t *testing.T, w *world.World, socket string, words ...string) (said string, code int) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	c := exec.CommandContext(t.Context(), self, words...)
	c.Env = append(w.In("storefront"), "LENS_TEST_RUN=yes", socket)
	c.Dir = w.Home
	out, err := c.CombinedOutput()
	if _, ended := errors.AsType[*exec.ExitError](err); err != nil && !ended {
		t.Fatal(err)
	}
	return string(out), c.ProcessState.ExitCode()
}

// short is a folder with a short path, because that of a socket cannot be long.
func short(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "lens")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
	})
	return dir
}

// Everything between "lens ask" in the pane of an agent and the answer in it.
func TestAnAgentCanShowAndAsk(t *testing.T) {
	w, err := world.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	for _, file := range []string{"news.md", "b.png"} {
		if err := os.WriteFile(filepath.Join(w.Home, file), []byte("Fresh from the agent.\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Show("storefront", world.RealRest); err != nil {
		t.Fatal(err)
	}
	socket := "LENS_SOCK=" + filepath.Join(short(t), "s")
	try := func(code int, want string, words ...string) {
		t.Helper()
		if said, got := command(t, w, socket, words...); got != code || !strings.Contains(said, want) || code == 0 && said != "" {
			t.Errorf("lens %q ended with %d and said %q, want %d and %q", words, got, said, code, want)
		}
	}
	try(1, "no Lens pane is running", "show", "news.md")
	try(1, "no Lens pane is running", "ask", "Which?", "a", "b")

	l := start(t, w, "yes", socket)
	l.waitFor("storefront")
	for _, words := range [][]string{{"show"}, {"show", "a", "b"}, {"show", "news.md", "--title"}, {"ask", "Which?", "a"}, {"ask"}, {"dance"}, {"ask", "Which?", "a", " "}} {
		try(2, "usage: ", words...)
	}
	try(1, "no such file", "show", "gone.md")
	try(0, "", "show", "news.md", "--title", "The news")
	l.rowOf("The news", "Fresh from the agent.")
	try(0, "", "ask", "Which sign?", "Open", "Welcome, come in", "b.png", "no-picture.png")
	l.rowOf("storefront asks", "Welcome, come in", "cannot be drawn")
	time.Sleep(400 * time.Millisecond) // Lens refuses what comes just after a move
	l.send("2")
	l.rowOf("types: 2. Welcome, come in", "Send it")
	time.Sleep(400 * time.Millisecond)
	l.send("\r")
	l.rowOf(" sent ")
	if got := w.Program("storefront").Typed(); got != "2. Welcome, come in\r" {
		t.Errorf("typed %q", got)
	}
	l.send("qq")
	if err := l.Wait(); err != nil {
		t.Error(err, l.said)
	}
	try(1, "no Lens pane is running", "show", "news.md")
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
	l.rowOf("#42", "#81", "WEB-15 asks")                                   // they come later and move the session
	l.pageDown(1)                                                          // its card is not there whole yet
	l.opens("~/dev/docs-site", func() int { return l.rowOf("only-here") }) // Home has the text too, but not the folder
	l.opens("found it", func() int { return l.rowOf("only-here") })
	l.send("qq")
	if err := l.Wait(); err != nil {
		t.Errorf("%v: %s", err, l.said)
	}
	if k := w.Typed(); len(k) > 0 {
		t.Errorf("it typed %v", k)
	}
}

// "Go to its pane" that shows nothing says why, and what to do about it. All of that can be read in a narrow pane.
func TestGoToPaneIsNeverSilent(t *testing.T) {
	t.Parallel()
	w := made(t)
	l := startIn(t, w, w.LensIs, "yes")
	l.rowOf("#42", "#81", "WEB-15 asks")
	l.opens("Go to its pane", func() int { return l.rowOf("● storefront") })
	for why, want := range map[string]string{
		"client.perform: declined (status=403 code=refused)": "not shown: the Rex app on this device did not let Lens change the tab. Turn on Remote Control in its settings, under General, then tap again",
		"nobody":       "not shown: no Rex app shows Lens",
		"front":        "not shown: it is in front already, says Rex",
		"behind":       "not shown: the pane did not come to the front",
		"code=timeout": "not shown: the Rex app did not answer",
	} {
		w.Unseen(why)
		words := strings.Fields(want)
		time.Sleep(400 * time.Millisecond)
		l.opens(words[len(words)-1], func() int { return l.rowOf("Go to its pane") })
		for limit := time.After(patient); ; {
			if got := strings.Join(strings.Fields(strings.Join(l.screen.Screen().Lines(), " ")), " "); strings.Contains(got, want) {
				break
			}
			select {
			case s := <-l.got:
				l.take(s)
			case <-limit:
				t.Fatalf("%q did not come. There is:\n%s", want, strings.Join(l.screen.Screen().Lines(), "\n"))
			}
		}
	}
	l.send("qq")
	if err := l.Wait(); err != nil {
		t.Errorf("%v: %s", err, l.said)
	}
}

// The log has a line for each thing, in the words of its contract, and nothing that a session, the user or a file said.
func TestTheLogSaysWhatHappened(t *testing.T) {
	t.Parallel()
	w := made(t)
	for name, kind := range map[string]world.Kind{"storefront": world.RealQuestion, "docs-site": world.RealRest} {
		if err := w.Show(name, kind); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(w.Home, "dev/shop-api/zanzibar-file.txt"), []byte("zanzibar-inside\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	l := startIn(t, w, w.LensIs, "debug")
	l.rowOf("debug: Lens writes down", "~/Library/Logs/Lens/lens.log")
	if first := l.screen.Screen().Lines()[0]; !strings.HasPrefix(first, "●") {
		t.Errorf("there is no sign that it records: %q", first)
	}
	l.whole()
	l.opens("Go to its pane", func() int { return l.rowOf("● storefront") })
	w.Unseen("client.perform: declined (status=403 code=refused)")
	l.opens("Remote Control", func() int { return l.rowOf("Go to its pane") })
	w.Unseen("")
	l.send("h")
	l.opens("Go to its pane", func() int { return l.rowOf("LENS  ● 4", "● storefront") })
	l.opens("● Their last order", func() int { return l.rowOf("Their last order") })
	l.opens("LENS  ● 3", func() int { return l.rowOf("Choose “Their last order”") })
	w.Program("shop-api").Copy("clipboard_written", "zanzibar-copied")
	l.rowOf("nothing found for that")
	w.Program("shop-api").Copy("clipboard_written", "zanzibar-file.txt")
	l.rowOf("zanzibar-inside")
	l.send("h")
	l.opens("Merge #42", func() int { return l.rowOf("#42") })
	l.send("h")
	l.opens("Should I open", func() int { return l.rowOf("● docs-site") })
	l.send("w") // opens the field
	l.rowOf("Send it")
	l.send("zanzibar-written")
	l.rowOf("zanzibar-written")
	l.send("\r")
	l.rowOf("the box has more in it")     // the invented one does not show a text that it does not know
	_ = l.Process.Signal(syscall.SIGTERM) // a "q" would go into the field
	if err := l.Wait(); err != nil {
		t.Errorf("%v: %s", err, l.said)
	}
	at := filepath.Join(w.Home, "Library/Logs/Lens/lens.log")
	b, err := os.ReadFile(at)
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	if i, err := os.Stat(at); err != nil || i.Mode().Perm() != 0o600 {
		t.Errorf("others can read it: %v, %v", i.Mode(), err)
	}
	for _, want := range []string{
		`^\S+ start date=\S+ lens=\S+ commit=\S+ terminal=Rex terminal-version=\S+ goes-on=no cols=50 rows=40 `,
		` pane cols=50 rows=40 colours="16 million" pictures=yes app="Rex for macOS" app-version=1.0.2\n`,
		` opened page=session about=\w{8}\n`,
		` saw session=\w{8} pane=yes records=1 each="asks question without id" counts=first state=asks\n`,
		` prompt session=\w{8} prompt=\w{8} answers=3 rows=40 above=0\n`,
		` tap what="go to its pane" page=session session=\w{8} x=\d+ y=\d+\n`,
		` rex script=focus ms=\d+ result="not shown" why="client.perform: declined \(status=403 code=refused\)"\n`,
		` said what="not shown, the Rex app on this device did not let Lens change the tab`,
		` rex script=send ms=\d+ result=ok\n`,
		` typed text=1:\w{8} enter=no working=no dry=no outcome=sent stopped-by=nothing\n`,
		` key what=home page=session\n`,
		` copied how=\w+ length=15\n`,
		` said what="nothing found for that" `,
		` said what="typed, but not sent, the box has more in it"\n`,
		` opened page=document about=\w{8}\n`,
		` opened page="pull request" about=\w{8}\n`,
		` typed text=16:\w{8} enter=yes working=no dry=no outcome="not certain" stopped-by="the box has more in it"\n`,
		` stop by="the end of Lens"\n$`,
	} {
		if !regexp.MustCompile(want).MatchString(got) {
			t.Errorf("there is no line like %s", want)
		}
	}
	chose := regexp.MustCompile(`tap what=confirm .* text=(\S+)`).FindStringSubmatch(got)
	sent := regexp.MustCompile(` typed text=(\S+)`).FindStringSubmatch(got)
	if chose == nil || sent == nil || chose[1] != sent[1] {
		t.Errorf("what was tapped is not what was sent: %q, %q", chose, sent)
	}
	for _, private := range []string{"storefront", "docs-site", "shop-api", "cart", "order", "Products", "Bash", "#42", "#81", "zanzibar", w.Home, "/dev/"} {
		if strings.Contains(got, private) {
			t.Errorf("%q is in it", private)
		}
	}
	t.Log("\n" + got) // go test -v shows it
}

// The whole of Lens goes through a dialog with three questions: answer all, go back, change one, submit. From the lines of
// the log alone it can be proven, question by question, that what was tapped is what was sent.
func TestADialogWithSeveralQuestionsFromTheFirstTapToTheSubmit(t *testing.T) {
	t.Parallel()
	w := made(t)
	if err := w.Show("storefront", world.RealSeveral); err != nil {
		t.Fatal(err)
	}
	l := start(t, w, "debug")
	l.rowOf("debug: Lens writes down")
	l.whole()
	l.opens("Colour ›", func() int { return l.rowOf("● storefront") }) // its question is on Home too
	pick := func(answer, button, then string) {
		t.Helper()
		l.opens(button, func() int { return l.rowOf(answer) })
		l.opens(then, func() int { return l.rowOf(button) })
	}
	pick("○ Search", "Choose “Search”", "Which colour?")
	pick("○ Green", "Choose “Green”", "What should the shop be called?")
	pick("○ Little shop", "Choose “Little shop”", "These answers go to storefront:")
	turn := func(to, button, then string) { // two of these buttons may stand beside each other
		t.Helper()
		l.touch(to, button)
		l.touch(button, then)
	}
	turn("‹ Name", "Open Name again", "✓ your answer")
	turn("‹ Colour", "Open Colour again", "Which colour?")
	pick("○ Blue", "Choose “Blue”", "What should the shop be called?")
	pick("○ Garden", "Choose “Garden”", "These answers go to storefront:")
	l.rowOf("Blue", "Garden")
	pick("○ Submit answers", "Submit 3 answers", "PULL REQUESTS")
	want := "122\x1b[D\x1b[D111"
	if got := w.Program("storefront").Typed(); got != want {
		t.Errorf("typed %q, want %q", got, want)
	}
	l.send("qq")
	if err := l.Wait(); err != nil {
		t.Errorf("%v: %s", err, l.said)
	}
	b, err := os.ReadFile(filepath.Join(w.Home, "Library/Logs/Lens/lens.log"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	for _, line := range []string{
		` dialog session=\w{8} id=\w{8} questions=3 titles=\w{8},\w{8},\w{8}\n`,
		` question id=\w{8} at=1 sign=\w{8} answers=3 picked=none marked=none by="record and titles"\n`,
		` question id=\w{8} at=2 sign=\w{8} answers=2 picked=2 marked=1,2,3 by=titles\n`,
		` tap what=choose page=session session=\w{8} prompt=\w{8} at=1 keys=1 x=`,
		` chose id=\w{8} at=4 sign=none press=left\n`,
		` typed at=4 sign=none press=left enter=no working=no dry=no outcome=sent stopped-by=nothing\n`,
		` moved id=\w{8} from=4 to=3 outcome=moved\n`,
		` shows id=\w{8} after=1 at=2 marked=1 picked=none screen=\w{8} outcome=taken\n`,
		` submitted id=\w{8} questions=3 outcome=submitted\n`,
	} {
		if !regexp.MustCompile(line).MatchString(got) {
			t.Errorf("there is no line like %s", line)
		}
	}
	if why := proves(got, 3); why != "" {
		t.Error(why)
	}
	for _, line := range []string{" chose ", " typed ", " review "} { // a log that lacks one, or has another key, proves nothing
		at := strings.LastIndex(got, line)
		if at < 0 {
			t.Fatalf("no line with %q", line)
		}
		end := at + strings.Index(got[at:], "\n")
		if proves(got[:at]+got[end:], 3) == "" {
			t.Errorf("it is proven without the last line with %q", line)
		}
	}
	if proves(strings.Replace(got, " key=1 ", " key=2 ", 1), 3) == "" {
		t.Error("another key was sent, and it is proven")
	}
	for _, private := range []string{"storefront", "Pages", "Colour", "Search", "Green", "Blue", "Garden", "Little", "Which", "called", "Submit", w.Home} {
		if strings.Contains(got, private) {
			t.Errorf("%q is in it", private)
		}
	}
	t.Log("\n" + got)
}

// The same for a question with several ticks and one in own words, where one confirm leads to more than one key.
func TestTicksAndOwnWordsFromTheFirstTapToTheSubmit(t *testing.T) {
	t.Parallel()
	w := made(t)
	if err := w.Show("storefront", world.RealTicks); err != nil {
		t.Fatal(err)
	}
	l := start(t, w, "debug")
	l.rowOf("debug: Lens writes down")
	l.whole()
	l.opens("Colour ›", func() int { return l.rowOf("● storefront") })
	l.opens("Tick Checkout", func() int { return l.rowOf("○ Checkout") })
	l.opens("Tick Checkout and Search", func() int { return l.rowOf("○ Search") })
	l.opens("sent to storefront: Search, Checkout", func() int { return l.rowOf("Tick Checkout and Search") })
	l.touch("Colour ›", "Open Colour")
	l.touch("Open Colour", "Which colour?")
	l.opens("Enter sends it", func() int { return l.rowOf("✎ Type something else") })
	l.send("2 zanzibar")
	l.rowOf("2 zanzibar")
	l.opens("These answers go to storefront:", func() int { return l.rowOf("Choose what you wrote") })
	l.opens("Submit 2 answers", func() int { return l.rowOf("○ Submit answers") })
	l.opens("PULL REQUESTS", func() int { return l.rowOf("Submit 2 answers") })
	want := "31\x1b[C32 zanzibar\r1"
	if got := w.Program("storefront").Typed(); got != want {
		t.Errorf("typed %q, want %q", got, want)
	}
	l.send("qq")
	if err := l.Wait(); err != nil {
		t.Errorf("%v: %s", err, l.said)
	}
	b, err := os.ReadFile(filepath.Join(w.Home, "Library/Logs/Lens/lens.log"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	if why := proves(got, 2); why != "" {
		t.Error(why)
	}
	for old, with := range map[string]string{" key=3 enter": " key=2 enter", "picked=1,3 screen": "picked=1,2 screen", "keys=3,1": "keys=3"} {
		if !strings.Contains(got, old) || proves(strings.Replace(got, old, with, 1), 2) == "" {
			t.Errorf("it is proven with %q in place of %q", with, old)
		}
	}
	for _, private := range []string{"storefront", "Pages", "Search", "zanzibar", w.Home} {
		if strings.Contains(got, private) {
			t.Errorf("%q is in it", private)
		}
	}
	t.Log("\n" + got)
}

// Own words that a listed answer replaced go out with it. The log shows that they are the ones that were written, and not
// what they are.
func TestReplacedWordsFromTheFirstTapToTheSubmit(t *testing.T) {
	t.Parallel()
	w := made(t)
	if err := w.Show("storefront", world.RealSeveral); err != nil {
		t.Fatal(err)
	}
	l := start(t, w, "debug")
	l.rowOf("debug: Lens writes down")
	l.whole()
	l.opens("Colour ›", func() int { return l.rowOf("● storefront") })
	pick := func(answer, then string) {
		t.Helper()
		l.opens("Choose “"+answer+"”", func() int { return l.rowOf("○ " + answer) })
		l.opens(then, func() int { return l.rowOf("Choose “" + answer + "”") })
	}
	pick("Search", "Which colour?")
	l.opens("Enter sends it", func() int { return l.rowOf("✎ Type something else") })
	l.send("only in zanzibar")
	l.rowOf("only in zanzibar")
	l.opens("What should the shop be called?", func() int { return l.rowOf("Choose what you wrote") })
	l.touch("‹ Colour", "Open Colour again")
	l.touch("Open Colour again", "Which colour?")
	pick("Blue", "What should the shop be called?")
	pick("Garden", "These answers go to storefront:")
	l.rowOf("Blue", "Note: only in zanzibar")
	l.opens("Submit 3 answers", func() int { return l.rowOf("○ Submit answers") })
	l.opens("PULL REQUESTS", func() int { return l.rowOf("Submit 3 answers") })
	if got, want := w.Program("storefront").Typed(), "13only in zanzibar\r\x1b[D111"; got != want {
		t.Errorf("typed %q, want %q", got, want)
	}
	l.send("qq")
	if err := l.Wait(); err != nil {
		t.Errorf("%v: %s", err, l.said)
	}
	b, err := os.ReadFile(filepath.Join(w.Home, "Library/Logs/Lens/lens.log"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	if why := proves(got, 3); why != "" {
		t.Error(why)
	}
	wrote := regexp.MustCompile(` chose id=\w{8} at=2 sign=\w{8} answer=own text=(16:\w{8})\n`).FindStringSubmatch(got)
	if wrote == nil || !regexp.MustCompile(` note id=\w{8} at=2 text=`+wrote[1]+` same=yes\n`).MatchString(got) {
		t.Errorf("the note is not said to be what was written: %q", wrote)
	}
	for _, private := range []string{"storefront", "Colour", "Blue", "only in", "zanzibar", w.Home} {
		if strings.Contains(got, private) {
			t.Errorf("%q is in it", private)
		}
	}
	t.Log("\n" + got)
}

// One question that takes several answers and is alone: it has a row that submits in place of a last page.
func TestOneQuestionWithSeveralAnswersFromTheFirstTapToTheSubmit(t *testing.T) {
	t.Parallel()
	w := made(t)
	if err := w.Show("storefront", world.RealAlone); err != nil {
		t.Fatal(err)
	}
	l := start(t, w, "debug")
	l.rowOf("debug: Lens writes down")
	l.whole()
	l.opens("Submit ›", func() int { return l.rowOf("● storefront") })
	l.opens("Tick Checkout", func() int { return l.rowOf("○ Checkout") })
	l.opens("Tick Checkout and Search", func() int { return l.rowOf("○ Search") })
	l.opens("sent to storefront: Search, Checkout", func() int { return l.rowOf("Tick Checkout and Search") })
	l.opens("Open the last step", func() int { return l.rowOf("Submit ›") })
	l.opens("These answers go to storefront:", func() int { return l.rowOf("Open the last step") })
	l.rowOf("Search, Checkout")
	l.opens("Submit this answer", func() int { return l.rowOf("○ Submit") })
	l.opens("PULL REQUESTS", func() int { return l.rowOf("Submit this answer") })
	if got, want := w.Program("storefront").Typed(), "31\x1b[C\r"; got != want {
		t.Errorf("typed %q, want %q", got, want)
	}
	l.send("qq")
	if err := l.Wait(); err != nil {
		t.Errorf("%v: %s", err, l.said)
	}
	b, err := os.ReadFile(filepath.Join(w.Home, "Library/Logs/Lens/lens.log"))
	if err != nil {
		t.Fatal(err)
	}
	if why := proves(string(b), 1); why != "" {
		t.Errorf("%s\n%s", why, b)
	}
}

// proves reads the lines of a dialog as somebody does who has only the log. It says what is not proven.
func proves(log string, questions int) string {
	type fact map[string]string
	pairs := regexp.MustCompile(`([\w-]+)=("[^"]*"|\S*)`)
	var tap, chose, typed fact
	var keys []string             // of the tap that confirmed, and not typed yet
	answer := map[string]string{} // the sign of the text that was typed or chosen last, for each question
	ticks := map[string][]string{}
	review, shows := map[string]fact{}, map[string]fact{}
	submitted := false
	for l := range strings.Lines(log) {
		words := strings.Fields(l)
		if len(words) < 2 {
			continue
		}
		f := fact{}
		for _, m := range pairs.FindAllStringSubmatch(l, -1) {
			f[m[1]] = strings.Trim(m[2], `"`)
		}
		switch at := f["at"]; words[1] {
		case "tap":
			if tap, keys = f, nil; f["what"] == "confirm" && f["keys"] != "" {
				keys = strings.Split(f["keys"], ",")
			}
		case "chose":
			switch {
			case chose != nil:
				return "something was chosen, and nothing was typed: " + chose["at"]
			case tap["what"] != "confirm" || tap["prompt"] != f["id"] || tap["at"] != at:
				return "nobody confirmed what was chosen at " + at
			case f["answer"] == "own": // the key of the row, and then the words
				if tap["text"] == "" || f["text"] != "" && f["text"] != tap["text"] {
					return "other words were chosen at " + at
				}
			case f["press"] != "":
				if f["press"] != tap["press"] {
					return "another way was chosen at " + at
				}
			case len(keys) == 0 || keys[0] != f["key"]:
				return "another key was chosen at " + at
			default:
				keys = keys[1:]
			}
			chose = f
		case "typed":
			if chose == nil {
				return "something was typed that nobody chose"
			}
			compare := []string{"at", "sign", "key", "press"}
			if chose["answer"] == "own" {
				compare = append(compare, "text")
			}
			for _, k := range compare {
				if f[k] != chose[k] {
					return "what was typed is not what was chosen: " + k + " at " + at
				}
			}
			if typed = f; f["outcome"] == "sent" && chose["text"] != "" {
				answer[at] = chose["text"]
				if i := slices.Index(ticks[at], chose["answer"]); i >= 0 {
					ticks[at] = slices.Delete(ticks[at], i, i+1)
				} else {
					ticks[at] = append(ticks[at], chose["answer"])
				}
			}
			chose = nil
		case "shows":
			shows[f["after"]] = f
		case "review":
			review[at] = f
		case "submitted":
			submitted = f["outcome"] == "submitted" && typed["at"] == strconv.Itoa(questions+1)
		}
	}
	if !submitted || chose != nil || len(keys) > 0 {
		return "it was not submitted, or not all that was confirmed was typed"
	}
	for i := range questions {
		at := strconv.Itoa(i + 1)
		if answer[at] == "" || review[at] == nil || review[at]["same"] != "yes" {
			return "question " + at + " does not show what was chosen"
		}
		if shows[at]["at"] == at { // the page stayed, so it takes several answers, and the last page has them in one text
			if slices.Sort(ticks[at]); strings.Join(ticks[at], ",") != shows[at]["picked"] {
				return "question " + at + " does not have the ticks that were chosen"
			}
		} else if review[at]["text"] != answer[at] {
			return "question " + at + " has another answer"
		}
	}
	return ""
}

func TestTheLogGoesOnAfterAReload(t *testing.T) {
	t.Parallel()
	w, socket := made(t), "LENS_SOCK="+filepath.Join(short(t), "s")
	l := start(t, w, "debug", socket)
	l.rowOf("debug: Lens writes down", "#42")
	at := filepath.Join(w.Home, "Library/Logs/Lens/lens.log")
	if said, code := command(t, w, socket, "reload"); code != 0 || said != "" {
		t.Fatalf("lens reload ended with %d and said %q", code, said)
	}
	goes := regexp.MustCompile(` stop by="lens reload"\n\S+ start date=`)
	for limit := time.Now().Add(patient); ; time.Sleep(50 * time.Millisecond) {
		b, err := os.ReadFile(at)
		if err != nil {
			t.Fatal(err)
		}
		if goes.Match(b) {
			break
		}
		if time.Now().After(limit) {
			t.Fatalf("it did not go on:\n%s", b)
		}
	}
	l.send("qq")
	if err := l.Wait(); err != nil {
		t.Errorf("%v: %s", err, l.said)
	}
}

// A program that was built from a commit says which one, and a released one its version too.
func TestTheLogSaysWhichLensThisIs(t *testing.T) {
	facts := func(b *debug.BuildInfo) string { return record.Same(built(b, b != nil)) }
	commit := debug.BuildSetting{Key: "vcs.revision", Value: "89036bfb90a0ec0f297645c8b8f4577b056d2d63"}
	if got := facts(&debug.BuildInfo{Main: debug.Module{Version: "v1.2.3"}, Settings: []debug.BuildSetting{commit}}); !strings.HasPrefix(got, "lens=v1.2.3\ncommit="+commit.Value+"\n") {
		t.Errorf("got %q", got)
	}
	if got := facts(nil); !strings.HasPrefix(got, "lens=unknown\ncommit=unknown\n") {
		t.Errorf("got %q", got)
	}
}

// Started as always, Lens writes nothing down and shows nothing of it.
func TestWithoutDebugThereIsNoLog(t *testing.T) {
	t.Parallel()
	w := made(t)
	l := start(t, w, "yes")
	l.rowOf("#42", "#81", "WEB-15 asks")
	if first := l.screen.Screen().Lines()[0]; strings.HasPrefix(first, "●") {
		t.Errorf("it shows that it records: %q", first)
	}
	l.send("qq")
	if err := l.Wait(); err != nil {
		t.Errorf("%v: %s", err, l.said)
	}
	if _, err := os.Stat(filepath.Join(w.Home, "Library/Logs/Lens")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("there is something: %v", err)
	}
}

// Home has a button for the folder in LENS_PICTURES. It opens the gallery, and however Lens ends then, the pane has no
// picture any more and there is no file that was not there before.
func TestNoPictureIsLeft(t *testing.T) {
	t.Parallel()
	for name, end := range map[string]func(l *started){
		"after q":            func(l *started) { l.send("qq") },
		"when told to end":   func(l *started) { _ = l.Process.Signal(syscall.SIGTERM) },
		"when the pane goes": func(l *started) { _ = l.Process.Signal(syscall.SIGHUP) },
		"when it is killed":  func(l *started) { _ = l.Process.Kill() },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := made(t)
			temp, album := t.TempDir(), filepath.Join(w.Home, "my pictures")
			if err := os.Mkdir(album, 0o700); err != nil {
				t.Fatal(err)
			}
			for n, png := range reference.Album() {
				if err := os.WriteFile(filepath.Join(album, n), []byte(png), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(filepath.Join(w.Bin, "magick"), []byte("#!/bin/sh\ncat\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			before := files(t, w.Home, temp)
			l := start(t, w, "yes", "LENS_PICTURES="+album, "TMPDIR="+temp)
			l.rowOf("#42", "#81", "WEB-15 asks")
			l.downTo("3 files  +3 −0", "2 more, nothing changed", "9 pictures")
			l.opens("Snow", func() int { return l.rowOf("3 files  +3 −0", "2 more, nothing changed", "9 pictures") }) // the button is the last thing
			l.waitFor("a=T")
			end(l)
			_ = l.Wait() // how it ended is told by TestThePaneIsUsableAgain
			if name != "when it is killed" {
				l.waitFor(back)
				if strings.LastIndex(l.seen.String(), "a=d") < strings.LastIndex(l.seen.String(), "a=T") {
					t.Error("the pictures stay in the pane")
				}
			}
			if after := files(t, w.Home, temp); !slices.Equal(after, before) {
				t.Errorf("there is now %q, and before there was %q", after, before)
			}
		})
	}
}

// files is every file in some folders.
func files(t *testing.T, in ...string) (out []string) {
	t.Helper()
	for _, d := range in {
		err := filepath.WalkDir(d, func(p string, _ os.DirEntry, err error) error {
			out = append(out, p)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return out
}

func TestTheFolderOfPicturesIsBesideLens(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if self, err = filepath.EvalSymlinks(self); err != nil {
		t.Fatal(err)
	}
	here, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for set, want := range map[string]reader.Album{
		"":         {Dir: filepath.Join(filepath.Dir(self), "pictures"), Unset: true},
		"some/new": {Dir: filepath.Join(here, "some/new")},
		"/there":   {Dir: "/there"},
	} {
		t.Setenv("LENS_PICTURES", set)
		if got, err := pictures(reader.Files{}); got != want || err != nil {
			t.Errorf("LENS_PICTURES=%q: got %+v, %v, want %+v", set, got, err, want)
		}
	}
}

// Three versions are installed over a running Lens, and each time "lens reload" is run.
func TestInvariant7ReloadKeepsOneLensInThePane(t *testing.T) {
	w := made(t)
	real, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := short(t)
	self, socket := filepath.Join(dir, "lens"), "LENS_SOCK="+filepath.Join(dir, "s")
	install := func(script string) {
		t.Helper()
		if err := os.WriteFile(self+".new", []byte("#!/bin/sh\n"+script), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(self+".new", self); err != nil {
			t.Fatal(err)
		}
	}
	reload := func() {
		t.Helper()
		if said, code := command(t, w, socket, "reload"); code != 0 || said != "" {
			t.Fatalf("lens reload ended with %d and said %q", code, said)
		}
	}
	alone := func() {
		t.Helper()
		if said, code := command(t, w, socket); code != 1 || !strings.Contains(said, "already running") {
			t.Errorf("a second Lens ended with %d and said %q", code, said)
		}
	}
	if said, code := command(t, w, socket, "reload"); code != 1 || !strings.Contains(said, "no Lens pane is running") {
		t.Errorf("without a Lens it ended with %d and said %q", code, said)
	}
	if said, code := command(t, w, socket, "version"); code != 0 || !strings.HasPrefix(said, "lens ") {
		t.Errorf("lens version ended with %d and said %q", code, said)
	}

	if err := os.Symlink(real, self); err != nil {
		t.Fatal(err)
	}
	l := startAt(t, w, self, "yes", socket)
	l.waitFor("storefront")

	install("echo made up >&2; exit 3\n")
	reload()
	l.rowOf("the new version cannot start: made up")
	alone()

	install(`rm "$0"` + "\n") // it is gone when it is needed
	reload()
	l.rowOf("could not restart: no such file")
	alone()

	// The new version first tries what another one would do in this moment.
	install(fmt.Sprintf(`if [ "$1" != version ]; then
	env -u LENS_LOCK %q >%q.other 2>&1
	echo $$ >%q.pid.new && mv %q.pid.new %q.pid
fi
exec %q "$@"
`, real, self, self, self, self, real))
	reload()
	for limit := time.Now().Add(patient); ; time.Sleep(50 * time.Millisecond) {
		if _, err := os.Stat(self + ".pid"); err == nil {
			break
		}
		if time.Now().After(limit) {
			t.Fatalf("the new version did not come. The old one said %q", l.said)
		}
	}
	if b, err := os.ReadFile(self + ".other"); err != nil || !strings.Contains(string(b), "already running") {
		t.Errorf("another Lens could start in between: %q, %v", b, err)
	}
	if b, err := os.ReadFile(self + ".pid"); err != nil || strings.TrimSpace(string(b)) != fmt.Sprint(l.Process.Pid) {
		t.Errorf("it is process %q, want %d: %v", b, l.Process.Pid, err)
	}
	if err := os.WriteFile(filepath.Join(w.Home, "after.md"), []byte("Read after the restart.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for limit := time.Now().Add(patient); ; time.Sleep(50 * time.Millisecond) {
		said, code := command(t, w, socket, "show", filepath.Join(w.Home, "after.md"))
		if code == 0 {
			break
		}
		if time.Now().After(limit) {
			t.Fatalf("the new version does not answer: %q", said)
		}
	}
	l.rowOf("Read after the restart.")
	alone()
	l.send("qq")
	if err := l.Wait(); err != nil {
		t.Error(err, l.said)
	}
}

// Every setting is read and has its effect. Those of folders may be relative.
func TestSettings(t *testing.T) {
	w := made(t)
	put := func(name, text string, mode os.FileMode) {
		t.Helper()
		at := filepath.Join(w.Home, name)
		if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(at, []byte(text), mode); err != nil {
			t.Fatal(err)
		}
	}
	put("code/side/only-here.txt", "Out of the folder of code.\n", 0o600)
	put("notes/Shop rules.md", "Out of the folder of notes.\n", 0o600)
	put("qmd", "#!/bin/sh\necho \"$@\" >>'"+filepath.Join(w.Home, "searched")+"'\necho '[]'\n", 0o700)
	if err := os.Rename(filepath.Join(w.Home, "qmd"), filepath.Join(w.Bin, "qmd")); err != nil {
		t.Fatal(err)
	}
	if err := w.Show("storefront", world.RealRest); err != nil {
		t.Fatal(err)
	}
	dry := filepath.Join(w.Home, "dry")
	// Lens is in no pane of the invented world, so it follows another one only because of LENS_WATCH.
	l := start(t, w, "yes", "LENS_CODE=code", "LENS_NOTES=notes", "LENS_QMD_INDEX=my-index", "LENS_WATCH=invented", "LENS_DRY="+dry)
	copies := func(text string) {
		t.Helper()
		w.Program("shop-api").Copy("clipboard_written", text)
	}

	l.rowOf("#42", "#81", "WEB-15 asks") // they come later and move the list
	l.opens("Go to its pane", func() int { return l.rowOf("● storefront") })
	time.Sleep(400 * time.Millisecond)
	l.send("1")
	l.rowOf("types: yes")
	time.Sleep(400 * time.Millisecond)
	l.send("\r")
	l.rowOf("nothing was typed: typing is off (LENS_DRY)")
	if b, err := os.ReadFile(dry); err != nil || string(b) != "send yes\nsend-key enter\n" {
		t.Errorf("LENS_DRY got %q, %v", b, err)
	}
	if got := w.Typed(); len(got) != 0 {
		t.Errorf("%v was typed in spite of LENS_DRY", got)
	}
	copies("side/only-here.txt")
	l.rowOf("Out of the folder of code.")
	copies("Shop rules")
	l.rowOf("Out of the folder of notes.")
	copies("made up words")
	l.rowOf("nothing found for that copy, 13 characters")
	if b, err := os.ReadFile(filepath.Join(w.Home, "searched")); err != nil || !strings.Contains(string(b), "--index my-index search made up words") {
		t.Errorf("qmd was asked %q, %v", b, err)
	}
	l.send("qq")
	if err := l.Wait(); err != nil {
		t.Error(err, l.said)
	}
}

// end goes to the end of the page, also when something comes later and moves it.
func (l *started) end() { l.pageDown(8) }

// touch taps where a text stands.
func (l *started) touch(text, then string) {
	l.t.Helper()
	l.tapAt(then, func() place {
		for y, line := range l.screen.Screen().Lines() {
			if before, _, found := strings.Cut(line, text); found {
				return place{y + 1, utf8.RuneCountInString(before) + 1}
			}
		}
		return place{}
	})
}

// All of the way through the tasks, with the real parts of Lens and real files: Home, a board, another column, a task, a
// file that it names, its session, and back. What changes on the disk is there by itself.
func TestTheTasksOfAProject(t *testing.T) {
	t.Parallel()
	w := made(t)
	l := start(t, w, "yes")
	l.rowOf("#42", "#81", "WEB-15 asks")
	l.downTo("3 files  +3 −0", "2 more, nothing changed") // all of it is there, so nothing moves any more
	l.send("\x1b[5~\x1b[5~" + strings.Repeat("\x1b[B", 5))
	l.rowOf("storefront  ", "2 to do · 2 in progress · 2 done", "WAITS ON YOU  1", "● WEB-15", "May the page leave out", "IN PROGRESS  1", "◐ WEB-12", "2 of 3 checked", "● storefront", "next: Nothing is lost")
	if strings.Contains(strings.Join(l.screen.Screen().Lines(), "\n"), "docs-site  board") {
		t.Error("a project without tasks has a board")
	}
	l.touch("2 to do · 2 in progress · 2 done", "from 4 worktrees")
	l.rowOf("waits for WEB-12")
	l.touch("Done 2", "WEB-4")

	// Somebody finishes a task in another worktree, and something else breaks.
	web := filepath.Join(w.Home, "dev/storefront")
	k := world.Planned("WEB-15")
	k.Status, k.Moved = "Done", world.Now
	broken := world.Planned("WEB-9")
	if err := errors.Join(world.PutTask(web+".icons", k), os.WriteFile(world.TaskFile(web, broken), []byte("<<<<<<< HEAD\n"), 0o600)); err != nil {
		t.Fatal(err)
	}
	l.rowOf("In Progress 1", "Done 3", "WEB-15")
	l.rowOf("web-9 - Print-a-receipt.md")

	l.touch("In Progress 1", "◐ WEB-12")
	l.touch("Keep the basket", "2 of 3 checked")
	l.touch("Open its file", "- [x] #1 What was in both")
	l.touch("Back", "2 of 3 checked")
	l.end()
	l.touch("src/search.ts", "export const search = 1")
	l.touch("Back", "Save the result")
	l.send("\x1b[5~\x1b[5~")
	l.touch("board ›", "In Progress 1")
	l.touch("Home", "PULL REQUESTS")
	l.send("\x1b[5~\x1b[5~\x1b[5~")
	l.touch("● storefront", "Go to its pane")
	l.send("\x1b[6~") // its question comes first
	l.rowOf("WEB-12")
	l.touch("WEB-12", "2 of 3 checked")
	l.touch("Home", "PULL REQUESTS")
	l.end()
	l.rowOf("web-9 - Print-a-receipt.md") // and Home names it too
	l.send("qq")
	if err := l.Wait(); err != nil {
		t.Errorf("%v: %s", err, l.said)
	}
	if k := w.Typed(); len(k) > 0 {
		t.Errorf("it typed %v", k)
	}
}

// A criterion is ticked and a question answered with the real parts of Lens, real files and the invented Backlog.md. The
// log has every step of it and no word.
func TestATaskIsChangedFromLens(t *testing.T) {
	t.Parallel()
	w := made(t)
	l := start(t, w, "debug")
	l.rowOf("#42", "#81", "WEB-15 asks")
	l.downTo("3 files  +3 −0", "2 more, nothing changed") // all of it is there, so nothing moves any more
	l.send("\x1b[5~\x1b[5~" + strings.Repeat("\x1b[B", 5))
	l.rowOf("May the page leave out", "next: Nothing is lost") // both are there only after the last key, and each key can take long
	l.touch("May the page leave out", "Answer the question")
	l.touch("Answer the question", "write your answer")
	l.send("--author zanzibar")
	l.rowOf("--author zanzibar")
	l.touch("Answer WEB-15", "0 of 2 checked")
	l.rowOf("Open its file")
	l.end()
	l.touch("Words are there before pictures", "tap again to tick it")
	l.touch("Words are there before pictures", "1 of 2 checked")
	if err := w.Refuses("zanzibar says no"); err != nil {
		t.Fatal(err)
	}
	l.touch("Words are there before pictures", "tap again to untick it")
	l.touch("Words are there before pictures", "Backlog.md refused: zanzibar says no")
	l.send("qq")
	if err := l.Wait(); err != nil {
		t.Errorf("%v: %s", err, l.said)
	}
	want := []string{`storefront ["task" "answer" "--" "WEB-15" "1" "--author zanzibar"]`, `storefront ["task" "edit" "WEB-15" "--check-ac" "1"]`, `storefront ["task" "edit" "WEB-15" "--uncheck-ac" "1"]`}
	if got := w.Changed(); !slices.Equal(got, want) {
		t.Errorf("it ran %q, want %q", got, want)
	}
	b, err := os.ReadFile(world.TaskFile(filepath.Join(w.Home, "dev/storefront"), world.Planned("WEB-15")))
	if err != nil || !strings.Contains(string(b), "> --author zanzibar") || !strings.Contains(string(b), "- [x] #1 Words are there") {
		t.Errorf("the file has %s, %v", b, err)
	}
	if k := w.Typed(); len(k) > 0 {
		t.Errorf("it typed %v", k)
	}
	b, err = os.ReadFile(filepath.Join(w.Home, "Library/Logs/Lens/lens.log"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		` tap what="write to it" page=task edit=answer ref=\w{8} line=1 x=`,
		` tap what=confirm page=task edit=answer ref=\w{8} line=1 text=17:\w{8} x=`,
		` edited edit=answer ref=\w{8} line=1 text=17:\w{8} outcome=done\n`,
		` tap what=choose page=task edit=criterion ref=\w{8} line=1 clear=no x=`,
		` edited edit=criterion ref=\w{8} line=1 clear=no outcome=done\n`,
		` edited edit=criterion ref=\w{8} line=1 clear=yes outcome=refused\n`,
		` said what="Backlog.md refused" rest=16:\w{8}\n`,
	} {
		if !regexp.MustCompile(line).Match(b) {
			t.Errorf("there is no line like %s in\n%s", line, b)
		}
	}
	for _, private := range []string{"zanzibar", "WEB-15", "pictures on", "Words are", "storefront"} {
		if strings.Contains(string(b), private) {
			t.Errorf("%q is in the log", private)
		}
	}
}

// A send that went through must not be called failed. Rex may leave something running that still has its output, and a
// busy machine may not let Lens read in time: what rex said is there when it has ended, and Lens says that it was sent.
func TestASendThatWentThroughIsNotCalledFailed(t *testing.T) {
	t.Parallel()
	w := made(t)
	if err := w.Show("storefront", world.RealQuestion); err != nil {
		t.Fatal(err)
	}
	real, at := filepath.Join(w.Bin, "real", rextest.Name), filepath.Join(w.Bin, rextest.Name)
	script := fmt.Sprintf("#!/bin/sh\ncase \"$*\" in *'-- send: types'*) (sleep 5 &) ;; esac\nexec %q \"$@\"\n", real)
	if err := errors.Join(os.Mkdir(filepath.Dir(real), 0o700), os.Rename(at, real), os.WriteFile(at, []byte(script), 0o700)); err != nil {
		t.Fatal(err)
	}
	l := start(t, w, "debug")
	l.whole()
	l.touch("● storefront", "Go to its pane")
	l.touch("○ Their last order", "● Their last order")
	l.touch("Choose “Their last order”", "PULL REQUESTS") // it goes back to Home only after an answer that arrived
	l.send("qq")
	if err := l.Wait(); err != nil {
		t.Errorf("%v: %s", err, l.said)
	}
	if got := w.Program("storefront").Typed(); got != "2" {
		t.Errorf("typed %q, want 2", got)
	}
	b, err := os.ReadFile(filepath.Join(w.Home, "Library/Logs/Lens/lens.log"))
	if err != nil || !strings.Contains(string(b), " outcome=sent ") || strings.Contains(string(b), "not sure") {
		t.Errorf("the log does not say that it was sent: %v\n%s", err, b)
	}
}

// Invariant 7: one Lens owns the socket. One whose pane is gone makes room, and one that is in a pane stays.
func TestInvariant7ALensWithoutAPaneMakesRoom(t *testing.T) {
	t.Parallel()
	w := made(t)
	first := startIn(t, w, w.LensIs, "yes")
	first.waitFor("shop-api")
	refused := func(l *started, how string) {
		t.Helper()
		if _ = l.Wait(); l.ProcessState.ExitCode() != 1 || !strings.Contains(l.said.String(), "a Lens pane is already running in “invented”") {
			t.Errorf("%s: exit code %d, and it said %q", how, l.ProcessState.ExitCode(), l.said)
		}
		if got := w.InFront(); got != "" {
			t.Errorf("%s: it went to %q", how, got)
		}
	}

	refused(start(t, w, "yes"), "from no pane") // and it does not wait for Enter, because it could not go there
	out := filepath.Join(short(t), "out")
	refused(startIn(t, w, w.Beside, "yes", "OUT="+out), "with its output in a file")
	if b, err := os.ReadFile(out); err != nil || len(b) > 0 {
		t.Errorf("it asked a file: %q, %v", b, err)
	}
	third := startIn(t, w, w.Beside, "yes")
	third.waitFor("Press Enter to go there")
	third.send("no\r")
	refused(third, "without going there")

	second := startIn(t, w, w.Beside, "yes")
	second.waitFor("already running in “invented”")
	second.send("\r")
	if err := second.Wait(); err != nil {
		t.Errorf("it did not go there: %v, %s", err, second.said)
	}
	if got := w.InFront(); got != "lens" {
		t.Errorf("it went to %q, want the pane of the first one", got)
	}

	if err := w.LensGoes(); err != nil { // its program is held for a while
		t.Fatal(err)
	}
	next := start(t, w, "yes")
	next.waitFor("shop-api")
	if err := first.Wait(); err != nil {
		t.Errorf("the one without a pane did not end as on quit: %v, %s", err, first.said)
	}
	next.send("qq")
	if err := next.Wait(); err != nil {
		t.Error(err)
	}
}
