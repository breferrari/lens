package rex

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"

	"github.com/breferrari/lens/internal/core"
)

const longest = 64 << 10 // bytes of a line that can be about a status; longer ones are texts that somebody copied

// Events tells when a program in any session is in another state or asks something new. One command hears all sessions,
// also those that start later. It has no time limit, because it is meant to run as long as Lens does.
func (t Terminal) Events(ctx context.Context, to func(core.Event)) error {
	c := exec.CommandContext(ctx, cmp.Or(t.Command, "rex"), "events", "--all", "--json")
	var said bytes.Buffer
	c.Env, c.Stderr = t.Env, &said
	c.WaitDelay = time.Second // a child that keeps the output open must not hold Lens up
	out, err := c.StdoutPipe()
	if err != nil {
		return err
	}
	if err := c.Start(); err != nil {
		return fmt.Errorf("listen to rex: %w", err)
	}
	read := make(chan error, 1)
	go func() { read <- tell(out, to) }()
	select { // Wait closes the output, so what is still in it has to be read first
	case err = <-read:
		err = errors.Join(err, c.Wait())
	case <-ctx.Done():
		err = errors.Join(c.Wait(), <-read)
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return fmt.Errorf("rex stopped telling what happens: %s: %w", core.Clean(strings.TrimSpace(said.String())), cmp.Or(err, io.EOF))
}

// tell reads the lines of rex and passes on those that are news.
func tell(from io.Reader, to func(core.Event)) error {
	in := bufio.NewReaderSize(from, longest)
	last := map[string]string{} // the state of each record
	for {
		line, err := in.ReadSlice('\n')
		if errors.Is(err, bufio.ErrBufferFull) {
			for errors.Is(err, bufio.ErrBufferFull) {
				_, err = in.ReadSlice('\n')
			}
			line = nil
		}
		if isNews(line, last) {
			to(core.Event{Kind: core.StatusChanged})
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// isNews says whether a line tells of another state or of a new question. Rex also tells what was copied, which goes
// no further than here, and that a client came or left, which every look of Lens causes.
func isNews(line []byte, last map[string]string) bool {
	if !bytes.Contains(line, []byte(`"program_status_`)) {
		return false
	}
	type block struct {
		ID      string `json:"block_id"`
		Name    string
		Payload struct {
			ID     string
			Record struct{ State string }
		}
	}
	var e struct {
		Payload struct{ Event struct{ Payload block } }
	}
	if json.Unmarshal(line, &e) != nil {
		return false
	}
	switch b := e.Payload.Event.Payload; b.Name {
	case "program_status_removed":
		clear(last) // it can name several, and forgetting too much only costs one more look
		return true
	case "program_status_changed":
		record, state := b.ID+" "+b.Payload.ID, b.Payload.Record.State
		if last[record] == state && states[state] != core.Asking { // a program that works says so again and again
			return false
		}
		last[record] = state
		return true
	}
	return false
}
