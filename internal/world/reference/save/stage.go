package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/breferrari/lens/internal/rex/rextest"
	"github.com/breferrari/lens/internal/world"
	"github.com/breferrari/lens/internal/world/reference"
)

//go:embed stage.mjs
var stageScript []byte

const (
	quiet   = 600 * time.Millisecond // no change for this long, and longer than the prototype refuses taps
	patient = 40 * time.Second       // less than the minute in which every time on screen stays the same
)

// The prototype starts in a pane so tall that all of Home shows. Only there can be seen that it read
// everything. Then the pane gets its real size.
const tallCols, tallRows = 104, 200

// stage is one run of the prototype in a world of its own.
type stage struct {
	*world.World
	dir, prototype string
	env            []string
	ready          []string // what Home shows once everything was read
	commit         string   // the commit named in another pane
	after          []func()

	in     io.WriteCloser
	mu     sync.Mutex // guards what follows
	term   *reference.Terminal
	last   time.Time
	broken error
}

func newStage(dir, prototype string) (*stage, error) {
	w, err := world.New(dir)
	if err != nil {
		return nil, err
	}
	return &stage{
		World: w, dir: filepath.Dir(w.Bin), prototype: prototype,
		env: append(w.Env(),
			"LENS_PICTURES="+filepath.Join(w.Home, "pictures"), // there is none, unless a screen needs it
			"GIT_TEST_DATE_NOW="+strconv.FormatInt(world.Now.Unix(), 10),
		),
		ready: []string{"#42", "#87", "#81", "3 worktrees", "4 worktrees", "1 worktree ·", "as of 10:00", "src/search.ts"},
	}, nil
}

func (s *stage) close() {
	for _, f := range s.after {
		f()
	}
	s.Close()
}

// run starts the prototype, waits until it has read everything, and gives it its size.
func (s *stage) run(ctx context.Context, cols, rows int) (stop func(), err error) {
	script := filepath.Join(s.dir, "stage.mjs")
	if err := os.WriteFile(script, stageScript, 0o600); err != nil {
		return nil, err
	}
	c := exec.CommandContext(ctx, "node", filepath.Join(s.prototype, "lens.mjs"))
	c.Env = append(s.env,
		"NODE_OPTIONS=--import="+(&url.URL{Scheme: "file", Path: script}).String(),
		fmt.Sprintf("LENS_STAGE_NOW=%d", world.Now.UnixMilli()),
		fmt.Sprintf("LENS_STAGE_SIZE=%dx%d", tallCols, tallRows),
		fmt.Sprintf("LENS_STAGE_NEXT=%dx%d", cols, rows),
	)
	s.term, s.last = reference.NewTerminal(tallCols, tallRows), time.Now()
	c.Stdout, c.Stderr = s, os.Stderr
	if s.in, err = c.StdinPipe(); err != nil {
		return nil, err
	}
	if err := c.Start(); err != nil {
		return nil, err
	}
	stop = func() {
		_, _ = io.WriteString(s.in, "q") // it removes its temporary pictures; if it is gone, there is nothing to stop
		_ = c.Wait()                     // what it drew was judged already
	}
	if err := s.resize(ctx, c.Process, cols, rows); err != nil {
		stop()
		return nil, err
	}
	return stop, nil
}

func (s *stage) resize(ctx context.Context, p *os.Process, cols, rows int) error {
	if err := s.shows(ctx, s.ready...); err != nil {
		return err
	}
	s.mu.Lock()
	s.term.Resize(cols, rows)
	s.mu.Unlock()
	if err := p.Signal(syscall.SIGUSR2); err != nil {
		return err
	}
	for {
		if got := s.screen(); len(got.Cells) == rows && len(got.Cells[0]) == cols {
			return s.shows(ctx)
		}
		if err := pause(ctx); err != nil {
			return errors.New("it did not take its new size")
		}
	}
}

// Write takes what the prototype draws.
func (s *stage) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.last = time.Now()
	n, err := s.term.Write(p)
	s.broken = errors.Join(s.broken, err)
	return n, err
}

func (s *stage) screen() reference.Screen {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.term.Screen()
}

func (s *stage) text() string { return strings.Join(s.screen().Lines(), "\n") }

func pause(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(20 * time.Millisecond):
		return nil
	}
}

// shows waits until the screen holds all these words and has stopped changing.
func (s *stage) shows(ctx context.Context, words ...string) error {
	for {
		s.mu.Lock()
		still, broken := time.Since(s.last) > quiet, s.broken
		s.mu.Unlock()
		if broken != nil {
			return broken
		}
		all, missing := s.text(), ""
		for _, w := range words {
			if !strings.Contains(all, w) {
				missing = w
			}
		}
		if still && missing == "" && !strings.Contains(all, "looking…") {
			return nil
		}
		if err := pause(ctx); err != nil {
			return fmt.Errorf("waited for %q, and got:\n%s", missing, strings.TrimSpace(all))
		}
	}
}

func (s *stage) keys(text string) error {
	s.mu.Lock()
	s.last = time.Now() // so that shows waits for the answer to this
	s.mu.Unlock()
	_, err := io.WriteString(s.in, text)
	return err
}

// tap taps the first place where the words stand. It goes down until they show.
func (s *stage) tap(ctx context.Context, words string) error {
	for range 12 {
		for y, l := range s.screen().Lines() {
			if before, _, ok := strings.Cut(l, words); ok {
				x := len([]rune(before)) + 1
				return s.keys(fmt.Sprintf("\x1b[<0;%d;%dM\x1b[<0;%d;%dm", x, y+1, x, y+1))
			}
		}
		if err := s.keys(pageDown); err != nil {
			return err
		}
		if err := s.shows(ctx); err != nil {
			return err
		}
	}
	return fmt.Errorf("%q is nowhere to tap:\n%s", words, strings.TrimSpace(s.text()))
}

// ----- changing the world -----

// lens runs "lens show" or "lens ask" from the pane of the storefront session.
func (s *stage) lens(ctx context.Context, args ...string) error {
	c := exec.CommandContext(ctx, "node", append([]string{filepath.Join(s.prototype, "lens.mjs")}, args...)...)
	c.Env, c.Dir = append(s.env, rextest.PaneVar+"="+s.Block("storefront")), s.Home
	if o, err := c.CombinedOutput(); err != nil {
		return fmt.Errorf("lens %v: %w: %s", args, err, o)
	}
	return nil
}

func (s *stage) put(name, text string) error {
	f := filepath.Join(s.Home, name)
	if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
		return err
	}
	return os.WriteFile(f, []byte(text), 0o600)
}

// instead puts a script in the place of a command. It can still run the command, as "$real".
func (s *stage) instead(command, script string) error {
	at, real := filepath.Join(s.Bin, command), filepath.Join(s.dir, "real", command)
	if err := os.MkdirAll(filepath.Dir(real), 0o700); err != nil {
		return err
	}
	if err := os.Rename(at, real); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.WriteFile(at, []byte("#!/bin/sh\nreal='"+real+"'\n"+script+"\n"), 0o700)
}

// session finds the file in which Claude Code says what a session does.
func (s *stage) session(name string) (file string, holds map[string]any, err error) {
	files, err := filepath.Glob(filepath.Join(s.Home, ".claude/sessions/*.json"))
	if err != nil {
		return "", nil, err
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return "", nil, err
		}
		var v map[string]any
		if err := json.Unmarshal(b, &v); err != nil {
			return "", nil, err
		}
		if v["name"] == name {
			return f, v, nil
		}
	}
	return "", nil, fmt.Errorf("no session %q", name)
}

// set changes what that file says.
func (s *stage) set(name string, to map[string]any) error {
	f, v, err := s.session(name)
	if err != nil {
		return err
	}
	maps.Copy(v, to)
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return os.WriteFile(f, b, 0o600)
}

// says changes the last message of a session.
func (s *stage) says(name, text string) error {
	files, err := filepath.Glob(filepath.Join(s.Home, ".claude/projects/*", name+"-0000.jsonl"))
	if err != nil {
		return err
	}
	if len(files) != 1 {
		return fmt.Errorf("%s has %d records", name, len(files))
	}
	b, err := json.Marshal(map[string]any{"type": "assistant", "message": map[string]any{"content": []any{map[string]string{"type": "text", "text": text}}}})
	if err != nil {
		return err
	}
	return os.WriteFile(files[0], append(b, '\n'), 0o600)
}

// pane changes what stands on the screen of a session.
func (s *stage) pane(name, text string) error {
	_, v, err := s.session(name)
	if err != nil {
		return err
	}
	pid, ok := v["pid"].(float64)
	if !ok {
		return fmt.Errorf("session %s has no process", name)
	}
	return rextest.Store(filepath.Join(s.dir, "rex.json")).Put(rextest.Pane{
		ID: s.Block(name), Name: name, CWD: filepath.Join(s.Home, "dev", name), PID: int(pid), Now: rextest.Look{Screen: text},
	})
}
