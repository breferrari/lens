// Package world builds an invented world for tests and pictures: projects, Claude Code sessions, and stand-ins
// for rex, gh, backlog and claude. Nothing in it is real, and nothing done in it reaches anything real.
package world

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/breferrari/lens/internal/rex/rextest"
)

// Now is the time in the world. It never moves, so that a test sees the same each time. The command invent sets it to the
// real time before it makes a world.
var Now = func() time.Time {
	if t, err := time.Parse(time.RFC3339, os.Getenv(timeVar)); err == nil {
		return t
	}
	return time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
}()

const (
	stateVar = "INVENTED_WORLD" // where a stand-in finds the world it belongs to
	timeVar  = "INVENTED_NOW"   // and the time there, because it is a program of its own
)

// Kind is what a session is doing.
type Kind string

const (
	Question    Kind = "question"
	Permission  Kind = "permission"
	MultiSelect Kind = "multi-select"
	FreeText    Kind = "free text"
	Draft       Kind = "draft"
	Finished    Kind = "finished"
	JustDone    Kind = "just done" // with what it was asked in the pictures
	Busy        Kind = "busy"

	// These are captures of the real program, so what reads a question can be tested on them.
	RealQuestion   Kind = "real question"
	RealPermission Kind = "real permission"
	RealRest       Kind = "real rest"
	RealSeveral    Kind = "several questions" // one answer each. They behave as captured, too
	RealTicks      Kind = "several answers"   // the first question takes more than one
	RealAlone      Kind = "one with several"  // one question that is alone and takes more than one
	RealReplaced   Kind = "words to replace"  // three questions, as in the capture where own words were replaced by a listed answer
	RealWork       Kind = "real work"         // the box of RealRest in a session that works, and spoke long ago

	Full Kind = "nearly full" // it works, and its context is at 92 percent
	Slow Kind = "slow"        // it works, and waits on a command that runs for four minutes already
)

// Kinds are all of them.
var Kinds = []Kind{Question, Permission, MultiSelect, FreeText, Draft, Finished, JustDone, Busy, RealQuestion, RealPermission, RealRest, RealWork, RealSeveral, RealTicks, RealAlone, RealReplaced, Full, Slow}

// Key is something typed into a session.
type Key = rextest.Key

// World is one invented world on disk.
type World struct {
	Home, Bin string
	store     rextest.Store
	pids      map[string]int
	stops     []func()
}

var names = []string{"shop-api", "storefront", "docs-site"}

const (
	fourth = "storefront.icons" // a session that is only there after Signs, in the worktree of that name
	signs  = "signs"            // a file that tells the stand-in for gh the same
)

const (
	newest   = "newest-release" // a file with what the stand-in for gh says about the newest release of Lens
	releases = "releases"       // a folder with one for the files of each
)

// Release makes a version of Lens the newest one on GitHub, with the time of its commit and the files that can be
// downloaded. A new world has none.
func (w *World) Release(version string, made time.Time, files map[string][]byte) error {
	state := filepath.Dir(w.Bin)
	dir := filepath.Join(state, releases, version)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	for name, b := range files {
		if err := put(filepath.Join(dir, name), string(b)); err != nil {
			return err
		}
	}
	return put(filepath.Join(state, newest), version+" "+made.UTC().Format(time.RFC3339))
}

const lensPane = "block:00000000-0000-4000-8000-000000000000"

func itoa(n int) string { return strconv.Itoa(n) }

// StandIn turns this program into rex, gh, backlog or claude when it was started under that name.
// Call it first in main, or in TestMain. Otherwise it returns and does nothing.
func StandIn() {
	dir := os.Getenv(stateVar)
	switch name := filepath.Base(os.Args[0]); {
	case dir == "":
	case name == rextest.Name:
		os.Exit(rextest.Store(filepath.Join(dir, "rex.json")).Main(os.Args[1:]))
	case name == "gh":
		os.Exit(gh(os.Args[1:]))
	case name == "backlog":
		os.Exit(backlog(dir, os.Args[1:]))
	case name == "open": // no browser: only what it was asked for
		if err := os.WriteFile(filepath.Join(dir, "opened"), []byte(strings.Join(os.Args[1:], " ")), 0o600); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	case name == "claude":
		_, _ = io.Copy(io.Discard, os.Stdin) // a session lives until its input closes, whatever the reason
		os.Exit(0)
	}
}

// New builds a world in an empty folder: one session asks, one wants permission, one works.
func New(dir string) (*World, error) {
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, err
	}
	w := &World{Home: filepath.Join(dir, "home"), Bin: filepath.Join(dir, "bin"), store: rextest.Store(filepath.Join(dir, "rex.json")), pids: map[string]int{}}
	if err := w.build(); err != nil {
		w.Close()
		return nil, err
	}
	return w, nil
}

// Close ends the invented sessions. The folder is the caller's.
func (w *World) Close() {
	for _, stop := range w.stops {
		stop()
	}
	w.stops = nil
}

func (w *World) build() error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	for _, d := range []string{w.Bin, filepath.Join(w.Home, ".claude/sessions")} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return err
		}
	}
	for _, name := range []string{rextest.Name, "gh", "claude", "backlog", "open"} {
		if err := os.Symlink(self, filepath.Join(w.Bin, name)); err != nil {
			return err
		}
	}
	if err := w.projects(); err != nil {
		return err
	}
	if err := w.LensIs(os.Getpid()); err != nil {
		return err
	}
	for _, name := range names {
		if err := w.start(name); err != nil {
			return err
		}
	}
	for i, kind := range []Kind{Permission, Question, Busy} { // always in this order, because Rex lists its panes in theirs
		if err := w.Show(names[i], kind); err != nil {
			return err
		}
	}
	return w.helper("docs-site", "a1")
}

// Signs changes the world so that Home has every sign that moves: a session that waits, one that works, one whose context is
// nearly full and one that waits on a long command, and pull requests whose checks run, one of them with a failure already.
func (w *World) Signs() error {
	if err := put(filepath.Join(filepath.Dir(w.Bin), signs), ""); err != nil {
		return err
	}
	if err := w.start(fourth); err != nil {
		return err
	}
	for _, s := range []struct {
		name string
		kind Kind
	}{{names[0], Permission}, {names[1], Full}, {names[2], Slow}, {fourth, Busy}} {
		if err := w.Show(s.name, s.kind); err != nil {
			return err
		}
	}
	return nil
}

// helper gives a session an agent that works.
func (w *World) helper(name, id string) error {
	talk := filepath.Join(w.Home, ".claude/projects", notWord.ReplaceAllString(filepath.Join(w.Home, "dev", name), "-"), name+"-0000")
	if err := put(filepath.Join(talk, "subagents", "agent-"+id+".jsonl"), ""); err != nil {
		return err
	}
	return w.store.Report(w.Block(name), id, rextest.Record{State: "working", App: "claude-code"})
}

// LensIs says which process is the Lens in the pane that the world has for it. At first it is the one that made the world.
func (w *World) LensIs(pid int) error {
	return w.store.Put(rextest.Pane{ID: lensPane, Name: "lens", CWD: filepath.Join(w.Home, "dev", names[0]), PID: pid})
}

// Beside gives another program a pane of its own.
func (w *World) Beside(pid int) error {
	return w.store.Put(rextest.Pane{ID: fmt.Sprintf("block:00000000-0000-4000-8000-1%011d", pid), Name: "beside", CWD: w.Home, PID: pid})
}

// LensGoes closes the pane of Lens. Its program is not told, as while Rex holds a pane so that closing it can be undone.
func (w *World) LensGoes() error { return w.store.Remove(lensPane) }

// InFront is the name of the pane that was gone to last: that of a session, "lens" or "beside". Nothing at first.
func (w *World) InFront() string {
	name, err := w.store.Front()
	if err != nil {
		panic(err) // an unreadable record must not look like "nowhere"
	}
	return name
}

// start runs a process that stands for a session, because Lens finds a session's pane through its process.
func (w *World) start(name string) error {
	c := exec.Command(filepath.Join(w.Bin, "claude"))
	c.Dir = filepath.Join(w.Home, "dev", name)
	for _, e := range w.Env() {
		if !strings.HasPrefix(e, rextest.PaneVar+"=") {
			c.Env = append(c.Env, e)
		}
	}
	c.Env = append(c.Env, rextest.PaneVar+"="+w.Block(name))
	in, err := c.StdinPipe()
	if err != nil {
		return err
	}
	if err := c.Start(); err != nil {
		return err
	}
	w.pids[name] = c.Process.Pid
	w.stops = append(w.stops, func() {
		_, _ = in.Close(), c.Wait() // the stand-in may be gone already, and has nothing to report
	})
	return nil
}

// Env is the environment for a program that runs in the world, in the pane of Lens itself.
func (w *World) Env() []string {
	return []string{
		"HOME=" + w.Home,
		"PATH=" + w.Bin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"TMPDIR=" + os.TempDir(),
		"TERM=xterm-256color", "LANG=en_US.UTF-8", "TZ=UTC",
		"GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"LENS_SOCK=" + filepath.Join(filepath.Dir(w.Bin), "lens.sock"),
		"GORACE=atexit_sleep_ms=0", // a stand-in built with -race would wait a second at every exit
		stateVar + "=" + filepath.Dir(w.Bin),
		timeVar + "=" + Now.Format(time.RFC3339),
		rextest.PaneVar + "=" + lensPane,
	}
}

// In is the environment of what a session starts itself.
func (w *World) In(name string) []string { return append(w.Env(), rextest.PaneVar+"="+w.Block(name)) }

// Block is the pane a session runs in.
func (w *World) Block(name string) string {
	for i, n := range append(slices.Clone(names), fourth) {
		if n == name {
			return fmt.Sprintf("block:00000000-0000-4000-8000-%012d", i+1)
		}
	}
	return ""
}

// Typed is everything that was typed into any session, in order.
func (w *World) Typed() []Key {
	keys, err := w.store.Keys()
	if err != nil {
		panic(err) // an unreadable record must not look like "nothing was typed"
	}
	return keys
}

// Program lets a test steer what the pane of a session shows, line by line. It is for the tests of a terminal.
type Program struct {
	store    rextest.Store
	id, name string
}

// Unseen makes the app of the terminal refuse to show another pane, with a reason in the words of the script.
func (w *World) Unseen(why string) {
	if err := w.store.Unseen(why); err != nil {
		panic(err)
	}
}

// Zoom fills the window with the pane of a session, as an app of the terminal does by itself. No name restores the layout.
func (w *World) Zoom(name string) {
	id := ""
	if name != "" {
		id = w.Block(name)
	}
	if err := w.store.Zoom(id); err != nil {
		panic(err)
	}
}

// Program is the one in the pane of a session.
func (w *World) Program(name string) Program { return Program{w.store, w.Block(name), name} }

// Draw clears the screen and draws this. What was there goes to the scrollback.
func (p Program) Draw(screen string) { p.draw(screen, nil) }

// Ask draws too, and reports that something new is asked.
func (p Program) Ask(screen string) {
	p.draw(screen, &rextest.Record{State: "blocked", Kind: "question", App: "test", Msg: "hi"})
}

// Press presses keys in its pane, as somebody does who sits at it. Typed does not have them.
func (p Program) Press(keys ...string) {
	if err := p.store.Press(p.id, keys...); err != nil {
		panic(err)
	}
}

// Late draws a screen right after the script that types has read the records, one for each time that it does. "" draws nothing.
func (p Program) Late(screens ...string) {
	if err := p.store.Late(p.id, screens...); err != nil {
		panic(err)
	}
}

// Works reports anew that the program works, as Claude Code does with each step.
func (p Program) Works() { p.draw("", &rextest.Record{State: "working", App: "test"}) }

// Copy tells that a text was copied out of its pane, with the terminal's own name for how.
func (p Program) Copy(how, text string) {
	if err := p.store.Copy(p.id, how, text); err != nil {
		panic(err)
	}
}

// Beside reports a second thing under a name, as a session does for a subagent. Without a state it takes it back.
func (p Program) Beside(name, state string) {
	if err := p.store.Report(p.id, name, rextest.Record{State: state, App: "test"}); err != nil {
		panic(err)
	}
}

func (p Program) draw(screen string, r *rextest.Record) {
	if err := p.store.Draw(p.id, screen, r); err != nil {
		panic(err)
	}
}

// Typed is everything that was typed into it.
func (p Program) Typed() string {
	keys, err := p.store.Keys()
	if err != nil {
		panic(err) // an unreadable record must not look like "nothing was typed"
	}
	var all strings.Builder
	for _, k := range keys {
		if k.Session == p.name {
			all.WriteString(k.Text)
		}
	}
	return all.String()
}

func (w *World) sessionFile(name string) string {
	return filepath.Join(w.Home, ".claude/sessions", itoa(w.pids[name])+".json")
}

// Show puts a session in a state, as if it had just got there.
func (w *World) Show(name string, kind Kind) error {
	if w.pids[name] == 0 {
		return fmt.Errorf("no session %q", name)
	}
	look, err := w.look(name, kind)
	if err != nil {
		return err
	}
	p := rextest.Pane{ID: w.Block(name), Name: name, CWD: filepath.Join(w.Home, "dev", name), PID: w.pids[name], Rows: 40, Now: look}
	if asks := scenes[kind].asks; asks != nil {
		after, err := w.look(name, Busy)
		if err != nil {
			return err
		}
		p.Dialog = &rextest.Dialog{Asks: asks, After: after}
	}
	if s := scenes[kind]; s.waiting != "" && kind != MultiSelect && s.asks == nil {
		after, err := w.look(name, Busy)
		if err != nil {
			return err
		}
		p.Next = map[string]rextest.Look{}
		for _, k := range s.keys {
			p.Next[k] = after
		}
	}
	if kind == RealQuestion {
		after, err := w.look(name, Busy)
		if err != nil {
			return err
		}
		p.Next["4"] = ownRow(look, after)
	}
	if kind == RealRest || kind == RealWork {
		if p.Next, err = w.box(name, look); err != nil {
			return err
		}
	}
	return w.store.Put(p)
}

// ownRow is the real question with the cursor on the row for own words, drawn as the captures in own-words show it.
// Text appears in it, and Enter sends it.
func ownRow(open, after rextest.Look) rextest.Look {
	r := strings.NewReplacer("  ❯ 1. ", "    1. ", "    4. Type something else", "  ❯ 4. "+faint+"Type something else"+plain, "enter to select", "enter to submit")
	row := open
	row.Screen = strings.TrimRight(r.Replace(open.Screen), "\n ") // an empty line at the end would move all of it up
	line := 1 + strings.Count(row.Screen[:strings.Index(row.Screen, "  ❯ 4. ")], "\n")
	row.Screen += fmt.Sprintf("\x1b[%d;8H", line)
	row.Next = map[string]rextest.Look{}
	for _, text := range []string{"2 of them, please", "a \"thank you\" page"} {
		full := row
		full.Screen = strings.Replace(row.Screen, faint+"Type something else"+plain, text, 1)
		full.Next = map[string]rextest.Look{"\r": after}
		row.Next[text] = full
	}
	return row
}

// box is what the message box of the capture leads to: the text appears in it, and Enter sends it.
func (w *World) box(name string, empty rextest.Look) (map[string]rextest.Look, error) {
	busy, err := w.look(name, Busy)
	if err != nil {
		return nil, err
	}
	out := map[string]rextest.Look{}
	for _, text := range []string{"yes", "no", "Where are we? Short answer.", "Merge #42.", "What is left before #42 can merge? Short answer.", "2. Welcome, come in", "2. 03 Evening", "go on", "1 quick fix, the cart"} {
		full := empty
		full.Files = nil
		full.Screen = strings.Replace(empty.Screen, "\n❯\u00a0\n", "\n❯\u00a0"+text+"\n", 1)
		full.Next = map[string]rextest.Look{"\r": busy}
		out[text] = full
	}
	return out, nil
}

var notWord = regexp.MustCompile(`[^A-Za-z0-9]`)

func (w *World) look(name string, kind Kind) (rextest.Look, error) {
	s, ok := scenes[kind]
	if !ok {
		return rextest.Look{}, fmt.Errorf("no kind %q", kind)
	}
	r := s.record
	r.App = "claude-code"
	if own, has := doing[name]; has && kind == Busy {
		r.Msg, s.said, s.tokens = own.now, own.said, 0
	}
	cwd := filepath.Join(w.Home, "dev", name)
	talk := filepath.Join(w.Home, ".claude/projects", notWord.ReplaceAllString(cwd, "-"))
	if err := os.MkdirAll(talk, 0o700); err != nil {
		return rextest.Look{}, err
	}
	at := Now.Add(-s.ago).UnixMilli()
	file := map[string]any{"pid": w.pids[name], "sessionId": name + "-0000", "cwd": cwd, "kind": "interactive", "name": name, "status": s.status, "statusUpdatedAt": at, "promptedAt": at, "version": "2.1.357"}
	if s.waiting != "" {
		file["waitingFor"] = s.waiting
	}
	status, err := json.Marshal(file)
	if err != nil {
		return rextest.Look{}, err
	}
	var talked strings.Builder
	for _, line := range []map[string]any{
		{"type": "user", "timestamp": Now.Add(-s.ago).UTC().Format(time.RFC3339), "message": map[string]any{"content": "go on"}},
		{"type": "assistant", "message": map[string]any{
			"model": "claude-opus-5-6", "usage": map[string]int{"cache_read_input_tokens": cmp.Or(s.tokens, 96_000)},
			"content": []any{map[string]string{"type": "text", "text": s.said}},
		}},
		{"type": "system", "subtype": "turn_duration"},
	} {
		if line["type"] == "system" && s.status != "idle" {
			continue
		}
		b, err := json.Marshal(line)
		if err != nil {
			return rextest.Look{}, err
		}
		talked.Write(append(b, '\n'))
	}
	if s.runs > 0 {
		b, err := json.Marshal(map[string]any{"type": "assistant", "timestamp": Now.Add(-s.runs).UTC().Format(time.RFC3339), "message": map[string]any{
			"id": "msg-2", "content": []any{map[string]any{"type": "tool_use", "id": "call-1", "name": "Bash", "input": map[string]string{"command": "npm run e2e"}}},
		}})
		if err != nil {
			return rextest.Look{}, err
		}
		talked.Write(append(b, '\n'))
	}
	return rextest.Look{Screen: s.screen, Record: &r, Files: map[string]string{
		w.sessionFile(name):                     string(status),
		filepath.Join(talk, name+"-0000.jsonl"): talked.String() + s.then,
	}}, nil
}

// ----- projects -----

type project struct {
	name  string
	trees map[string][]string // a branch with a worktree of its own, and the files changed in it
}

var projects = []project{
	{"shop-api", map[string][]string{"keep-cart": nil, "orders-table": {"src/orders.sql"}}},
	{"storefront", map[string][]string{"delivery-dates": nil, "empty-cart": {"src/cart1.ts", "src/cart2.ts", "src/cart3.ts"}, "icons": nil}},
	{"docs-site", nil},
}

func (w *World) projects() error {
	errs := make([]error, len(projects))
	var all sync.WaitGroup
	for i, p := range projects {
		all.Go(func() { errs[i] = w.project(p) })
	}
	all.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func (w *World) project(p project) error {
	dir := filepath.Join(w.Home, "dev", p.name)
	if err := put(filepath.Join(dir, "src/search.ts"), "export const search = 1\n"); err != nil {
		return err
	}
	steps := [][]string{
		{"init", "-q", "-b", "main"}, {"add", "-A"}, {"commit", "-q", "-m", "Start"},
		{"remote", "add", "origin", "https://github.com/acme/" + p.name},
	}
	for branch := range p.trees {
		steps = append(steps, []string{"worktree", "add", "-q", "-b", branch, dir + "." + branch})
	}
	when := Now.Add(-24 * time.Hour).Format(time.RFC3339)
	for _, a := range steps {
		c := exec.Command("git", a...)
		c.Dir = dir
		c.Env = append(w.Env(), "GIT_AUTHOR_NAME=Ada", "GIT_AUTHOR_EMAIL=ada@example.com", "GIT_AUTHOR_DATE="+when, "GIT_COMMITTER_NAME=Ada", "GIT_COMMITTER_EMAIL=ada@example.com", "GIT_COMMITTER_DATE="+when)
		if o, err := c.CombinedOutput(); err != nil {
			return fmt.Errorf("git %v: %w: %s", a, err, o)
		}
	}
	for branch, files := range p.trees {
		for _, f := range files {
			if err := put(filepath.Join(dir+"."+branch, f), "new\n"); err != nil {
				return err
			}
		}
	}
	return w.plan(p)
}

func put(file, text string) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(text), 0o600)
}
