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
	"regexp"
	"strings"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/record"
)

// Events tells when a program in any session is in another state or asks something new, when the layout of a session
// changes, and what is copied, selected or clicked in any pane. One command hears all sessions,
// also those that start later. It has no time limit, because it is meant to run as long as Lens does.
func (t Terminal) Events(ctx context.Context, to func(core.Event)) error {
	began := time.Now()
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
	first, _, _ := strings.Cut(strings.TrimPrefix(strings.TrimSpace(core.Readable(said.String())), "Error: "), "\n")
	first = cmp.Or(first, "rex stopped")
	t.called(record.Is("command", "events"), time.Since(began), "failed", first)
	return fmt.Errorf("%s: %w", first, cmp.Or(err, io.EOF)) // the reason first: there is little room
}

// tell reads the lines of rex and passes on those that are news.
func tell(from io.Reader, to func(core.Event)) error {
	in := bufio.NewReader(from)
	last := map[string]string{} // the state of each record
	for {
		line, err := in.ReadBytes('\n')
		if e, ok := news(line, last); ok {
			to(e)
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// copies is what Rex calls each way a text comes out of a pane.
var copies = map[string]core.EventKind{
	"clipboard_written": core.TextCopied, "selection_copied": core.TextSelected, "url_clicked": core.LinkClicked,
}

// told says whether a line can be news, before all of it is read. Most are about other things.
var told = regexp.MustCompile(`"(?:program_status_|session_view_changed"|clipboard_written"|selection_copied"|url_clicked")`)

// news is what a line tells: another state, a new question, another layout, or a text that was copied. Rex also tells that a client
// came or left, which every look of Lens causes. No error here may hold a piece of the line: it could be a password.
func news(line []byte, last map[string]string) (none core.Event, ok bool) {
	if !told.Match(line) {
		return none, false
	}
	type block struct {
		ID      string `json:"block_id"`
		Name    string
		Payload struct {
			ID        json.RawMessage // of a copied text it is a number
			Record    struct{ State string }
			Text, URL string
		}
	}
	var e struct {
		Payload struct {
			Session string `json:"session_id"`
			Event   struct {
				Type    string
				Payload block
			}
		}
	}
	if json.Unmarshal(line, &e) != nil {
		return none, false
	}
	if e.Payload.Event.Type == "session_view_changed" { // a zoom from anywhere is one, but a look of Lens is not
		return core.Event{Kind: core.LayoutChanged, Group: e.Payload.Session}, true
	}
	b := e.Payload.Event.Payload
	changed := core.Event{Kind: core.StatusChanged}
	switch b.Name {
	case "program_status_removed":
		clear(last) // it can name several, and forgetting too much only costs one more look
		return changed, true
	case "program_status_changed":
		record, state := b.ID+" "+string(b.Payload.ID), b.Payload.Record.State
		if last[record] == state && states[state] != core.Asking { // a program that works says so again and again
			return none, false
		}
		last[record] = state
		return changed, true
	}
	text := cmp.Or(b.Payload.Text, b.Payload.URL)
	kind := copies[b.Name]
	if kind == "" || text == "" {
		return none, false
	}
	return core.Event{Kind: kind, Pane: paneID(e.Payload.Session, b.ID), Group: e.Payload.Session, Text: core.NewCopied(text)}, true
}
