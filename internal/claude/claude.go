// Package claude knows Claude Code: where its sessions are, what they last said, and how it asks.
package claude

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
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

type talk struct {
	size    int64
	changed time.Time
	last    string
}

type file struct {
	PID             int
	SessionID       string
	CWD, Kind, Name string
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
		last, err := a.last(f, before, now)
		if err != nil {
			failed = append(failed, fmt.Errorf("read what a session said: %w", err))
		}
		out = append(out, session(f, last))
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
			s.Want = "wants permission"
		}
	}
	return s
}

const tail = 768 << 10 // enough to find the last message without reading a long conversation

// last is the newest text the session wrote to the user, or "" if there is none yet. A conversation that is as it was
// before is not read again.
func (a Agent) last(f file, before, now map[string]talk) (text string, err error) {
	h, err := os.Open(filepath.Join(a.Dir, "projects", notWord.ReplaceAllString(f.CWD, "-"), f.SessionID+".jsonl"))
	if errors.Is(err, fs.ErrNotExist) {
		found, _ := filepath.Glob(filepath.Join(a.Dir, "projects", "*", f.SessionID+".jsonl")) // the pattern is ours, so it is valid
		if len(found) == 0 {
			return "", nil // it has not said anything yet
		}
		h, err = os.Open(found[0])
	}
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, h.Close()) }()
	st, err := h.Stat()
	if err != nil {
		return "", err
	}
	t := talk{size: st.Size(), changed: st.ModTime()}
	if was, ok := before[h.Name()]; ok && was.size == t.size && was.changed.Equal(t.changed) {
		now[h.Name()] = was
		return was.last, nil
	}
	b, err := io.ReadAll(io.NewSectionReader(h, max(0, st.Size()-tail), tail))
	if err != nil {
		return "", err
	}
	lines := bytes.Split(b, []byte("\n"))
	for _, line := range slices.Backward(lines) {
		if t.last = said(line); t.last != "" {
			break
		}
	}
	now[h.Name()] = t
	return t.last, nil
}

// said is what one line of a conversation told the user. A line cut in half, or of another kind, says nothing.
func said(line []byte) string {
	if !bytes.Contains(line, []byte(`"assistant"`)) {
		return ""
	}
	var e struct {
		Type        string
		IsSidechain bool
		Message     struct{ Content []struct{ Type, Text string } }
	}
	if json.Unmarshal(line, &e) != nil || e.Type != "assistant" || e.IsSidechain {
		return ""
	}
	var t []string
	for _, c := range e.Message.Content {
		if c.Type == "text" {
			t = append(t, c.Text)
		}
	}
	return strings.TrimSpace(core.Clean(strings.Join(t, "\n")))
}
