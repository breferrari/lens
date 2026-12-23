// Package rex is the only place that talks to the Rex terminal, so another terminal can be added beside it.
package rex

import (
	"bytes"
	"context"
	_ "embed" // the scripts
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/breferrari/lens/internal/core"
)

//go:embed panes.lua
var panesScript string

// Terminal is Rex, through its command.
type Terminal struct {
	Command string        // "" means rex, wherever the PATH has it
	Env     []string      // nil means the environment of Lens
	Limit   time.Duration // for each command; 0 means 10 seconds
}

// Abilities is what this version of Lens uses of Rex. Each task that brings more of the contract adds its own.
func (Terminal) Abilities() core.Abilities {
	const later = "Lens cannot do that yet"
	return core.Abilities{core.Status: "", core.Send: later, core.Focus: later, core.Zoom: "", core.Follow: later}
}

type pane struct {
	Session, ID, Failed string
	Process             struct {
		Child, Foreground process
		Ancestors         []process
	}
	Records []struct {
		State, Kind, Msg string
		UpdatedAt        string `json:"updated_at"`
		Owner            process
	}
}

// states is what a program can report to Rex, in the words of Lens. Any other word stays unknown.
var states = map[string]core.State{"blocked": core.Asking, "working": core.Working, "idle": core.AtRest, "done": core.AtRest}

type process struct {
	PID int
	CWD string
}

// Panes is every pane of every Rex session.
func (t Terminal) Panes(ctx context.Context) ([]core.Pane, error) {
	var got struct{ Panes []pane }
	if err := t.script(ctx, panesScript, struct{}{}, &got); err != nil {
		return nil, fmt.Errorf("list the panes: %w", err)
	}
	var out []core.Pane
	for _, p := range got.Panes {
		q := core.Pane{ID: core.PaneID(p.Session + "/" + p.ID), Folder: p.Process.Foreground.CWD}
		for _, x := range append([]process{p.Process.Child, p.Process.Foreground}, p.Process.Ancestors...) {
			if x.PID > 0 {
				q.PIDs = append(q.PIDs, x.PID)
			}
		}
		if p.Failed != "" {
			q.Err = fmt.Errorf("read the status of a pane: %s", core.Clean(p.Failed))
		}
		for _, r := range p.Records {
			q.Records = append(q.Records, core.Record{ID: r.UpdatedAt, State: states[r.State], Kind: r.Kind, Msg: core.Clean(r.Msg), PID: r.Owner.PID})
		}
		out = append(out, q)
	}
	return out, nil
}

// Zoom fills the window with a pane, or puts it back.
func (t Terminal) Zoom(ctx context.Context, id core.PaneID) error {
	session, block, ok := strings.Cut(string(id), "/")
	if !ok || session == "" || block == "" { // without a name rex would take the pane that has the focus
		return fmt.Errorf("%q is not a pane of rex", id)
	}
	_, err := t.run(ctx, nil, "zoom", "-s", session, "-b", block)
	return err
}

// script runs one of the scripts inside Rex. What it needs goes through the input, never the command line,
// where every other program could read it.
func (t Terminal) script(ctx context.Context, lua string, args, into any) error {
	in, err := json.Marshal(args)
	if err != nil {
		return err
	}
	o, err := t.run(ctx, in, "do", "-e", lua, "--args", "-")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(o, into); err != nil {
		return fmt.Errorf("read what rex answered: %w", err)
	}
	return nil
}

func (t Terminal) run(ctx context.Context, in []byte, args ...string) ([]byte, error) {
	limit, command := t.Limit, t.Command
	if limit == 0 {
		limit = 10 * time.Second
	}
	if command == "" {
		command = "rex"
	}
	ctx, stop := context.WithTimeout(ctx, limit)
	defer stop()
	c := exec.CommandContext(ctx, command, args...)
	c.Env, c.Stdin = t.Env, bytes.NewReader(in)
	c.WaitDelay = time.Second // a child that keeps the output open must not hold Lens up
	o, err := c.Output()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("rex did not answer in time: %w", ctx.Err())
	}
	if e, ok := errors.AsType[*exec.ExitError](err); ok {
		return nil, fmt.Errorf("rex: %s: %w", core.Clean(strings.TrimSpace(string(e.Stderr))), err)
	}
	return o, err
}
