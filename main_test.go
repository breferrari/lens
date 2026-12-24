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
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/reader"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/tty/ttytest"
	"github.com/breferrari/lens/internal/world"
	"github.com/breferrari/lens/internal/world/reference"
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

func (*crashes) Box(core.Session, core.Seen) core.Box { return core.Box{} }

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
	screen  *reference.Terminal // the same, drawn
	odd     error               // what it does not know
}

func (l *started) take(s string) {
	l.seen += s
	if l.odd == nil {
		_, l.odd = io.WriteString(l.screen, s)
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

// patient is long enough for a busy computer, where Lens may ask a second time, a minute later.
const patient = 90 * time.Second

func (l *started) waitFor(text string) {
	l.t.Helper()
	limit := time.After(patient)
	for !strings.Contains(l.seen, text) {
		select {
		case s := <-l.got:
			l.take(s)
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

func (l *started) tap(row int) {
	l.t.Helper()
	time.Sleep(400 * time.Millisecond) // not for something to happen: Lens refuses a tap just after a move
	l.send(fmt.Sprintf("\x1b[<0;5;%dM\x1b[<0;5;%dm", row, row))
}

// opens taps until the screen has a text that only the page behind that tap has. Lens refuses a tap while the page still
// moves, as it does for longer on a busy computer, and says "tap again". So this does.
func (l *started) opens(text string, row func() int) {
	l.t.Helper()
	on := func(x string) bool { return strings.Contains(strings.Join(l.screen.Screen().Lines(), "\n"), x) }
	limit := time.After(patient)
	for {
		l.tap(row())
		answered := time.After(time.Second) // a second refusal draws nothing new, so the screen is what counts
		for waiting := true; waiting || !on("tap again"); {
			if on(text) {
				return
			}
			select {
			case s := <-l.got:
				l.take(s)
			case <-answered:
				waiting = false
			case <-limit:
				l.t.Fatalf("%q did not come. There is:\n%s", text, strings.Join(l.screen.Screen().Lines(), "\n"))
			}
		}
	}
}

// rowOf waits until some texts are on the screen, and gives the row of the last one. What is drawn arrives in pieces.
func (l *started) rowOf(texts ...string) (row int) {
	l.t.Helper()
	limit := time.After(patient)
	for {
		if l.odd != nil {
			l.t.Fatal(l.odd)
		}
		lines, all := l.screen.Screen().Lines(), strings.HasSuffix(l.seen, "\x1b[?2026l")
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
	l.rowOf("#42", "#87")                                                  // they come later and move the session
	l.send("\x1b[6~")                                                      // its card is not there whole yet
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

// "Go to pane" that shows nothing says why, and what to do about it. All of that can be read in a narrow pane.
func TestGoToPaneIsNeverSilent(t *testing.T) {
	t.Parallel()
	w := made(t)
	l := start(t, w, "yes")
	l.rowOf("#42", "#81")
	l.opens("Go to pane", func() int { return l.rowOf("● storefront") })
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
		l.tap(l.rowOf("Go to pane"))
		l.rowOf(words[len(words)-1])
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
			l.rowOf("#42", "#87")
			for range 8 { // to the end, also when something comes later and moves it
				l.send("\x1b[6~")
				time.Sleep(300 * time.Millisecond)
			}
			l.opens("Snow", func() int { return l.rowOf("1 worktree ", "9 pictures") }) // the button is the last thing
			l.waitFor("a=T")
			end(l)
			_ = l.Wait() // how it ended is told by TestThePaneIsUsableAgain
			if name != "when it is killed" {
				l.waitFor(back)
				if strings.LastIndex(l.seen, "a=d") < strings.LastIndex(l.seen, "a=T") {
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

	l.rowOf("#42", "#81") // they come later and move the list
	l.opens("Go to pane", func() int { return l.rowOf("● storefront") })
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
