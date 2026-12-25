// Package claude knows Claude Code: where its sessions are, what they last said, and how it asks.
package claude

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"syscall"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// Agent is Claude Code, through the files it keeps.
type Agent struct {
	Dir  string // its folder, normally ~/.claude
	kept *kept
}

// New is an agent that remembers what it read, for a program that looks again and again.
func New(dir string) Agent { return Agent{Dir: dir, kept: &kept{}} }

// kept is what the conversations said at the last look. They can be long, and most of them did not change since.
type kept struct {
	mu    sync.Mutex
	talks map[string]talk // by file
}

type file struct {
	PID             int
	SessionID       string
	CWD, Kind, Name string
	Version         string
	Status          string
	WaitingFor      string
	PromptedAt      int64
	StatusUpdatedAt int64
}

var (
	sessionFile = regexp.MustCompile(`^\d+\.json$`)
	notWord     = regexp.MustCompile(`[^A-Za-z0-9]`)
	// "shell" is a session that has said its last word, while a command of it still runs in the background.
	states = map[string]core.State{"waiting": core.Asking, "busy": core.Working, "shell": core.Working, "idle": core.AtRest}
)

// Sessions is every session that runs now. When some cannot be read, it returns the others and an error.
func (a Agent) Sessions(ctx context.Context) ([]core.Session, error) {
	dir := filepath.Join(a.Dir, "sessions")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("list the sessions: %w", err)
	}
	var out []core.Session
	var failed []error
	before, now := map[string]talk{}, map[string]talk{}
	if a.kept != nil {
		a.kept.mu.Lock()
		defer a.kept.mu.Unlock()
		before = a.kept.talks
		defer func() { a.kept.talks = now }() // so those of ended sessions go
	}
	for _, e := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !sessionFile.MatchString(e.Name()) {
			continue
		}
		f, err := read(filepath.Join(dir, e.Name()))
		switch {
		case errors.Is(err, fs.ErrNotExist): // it ended just now
			continue
		case err != nil:
			failed = append(failed, fmt.Errorf("read a session: %w", err))
			continue
		case f.Kind != "interactive" || !running(f.PID):
			continue
		}
		t, name, err := a.talk(f, before, now)
		if err != nil {
			failed = append(failed, fmt.Errorf("read what a session said: %w", err))
		}
		s := session(f, t.last)
		s.Full = a.full(f, t)
		s.Asked, s.AskedAt, s.Model = t.asked, t.askedAt, modelName(t.model)
		if s.State == core.Working {
			s.Began, s.Slow, s.Helpers = t.began, f.slow(t.calls), helpers(name)
		}
		out = append(out, s)
	}
	return out, errors.Join(failed...)
}

func read(name string) (f file, err error) {
	b, err := os.ReadFile(name)
	if err != nil {
		return f, err
	}
	return f, json.Unmarshal(b, &f)
}

func running(pid int) bool {
	err := syscall.Kill(pid, 0)
	return pid > 0 && (err == nil || errors.Is(err, syscall.EPERM))
}

func session(f file, last string) core.Session {
	s := core.Session{
		ID: f.SessionID, PID: f.PID, Folder: f.CWD, State: states[f.Status],
		Name: core.Clean(cmp.Or(f.Name, filepath.Base(f.CWD))), Last: last, Since: time.UnixMilli(f.StatusUpdatedAt),
	}
	switch s.State {
	case core.Working:
		s.Since = time.UnixMilli(f.PromptedAt)
	case core.Asking:
		s.Want = "has a question"
		if f.WaitingFor == "permission prompt" {
			s.Want = core.WantsPermission
		}
	}
	return s
}
