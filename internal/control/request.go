package control

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"sync"
	"syscall"
	"time"

	"github.com/breferrari/lens/internal/core"
)

const (
	most     = 1 << 20 // bytes of a request
	patience = 10 * time.Second
)

// ErrNotRunning means that nobody owns the socket.
var ErrNotRunning = errors.New("no Lens pane is running")

type reply struct {
	OK    bool   `json:"ok,omitempty"`
	Error string `json:"error,omitempty"`
}

// Serve hands over each request until the context ends. take says whether it was accepted.
func (s *Socket) Serve(ctx context.Context, take func(core.Request) error) error {
	var open sync.WaitGroup
	defer open.Wait()
	defer context.AfterFunc(ctx, func() { _ = s.listener.Close() })() // that ends Accept
	for {
		c, err := s.listener.Accept()
		if ctx.Err() != nil {
			if err == nil {
				_ = c.Close() // Lens is ending, and says so by not answering
			}
			return nil
		}
		if err != nil {
			return err
		}
		open.Go(func() {
			defer context.AfterFunc(ctx, func() { _ = c.Close() })()
			_ = answer(c, take) // whoever asked is gone, so there is nobody to tell
			_ = c.Close()
		})
	}
}

func answer(c net.Conn, take func(core.Request) error) error {
	if err := c.SetDeadline(time.Now().Add(patience)); err != nil {
		return err
	}
	r, err := read(c)
	if err == nil {
		err = take(r)
	}
	out := reply{OK: err == nil}
	if err != nil {
		out.Error = err.Error()
	}
	return json.NewEncoder(c).Encode(out) // which ends the line too
}

func read(c io.Reader) (r core.Request, err error) {
	line, err := bufio.NewReader(io.LimitReader(c, most+1)).ReadBytes('\n')
	if len(line) > most {
		return r, errors.New("the request is too long")
	}
	if err != nil {
		return r, errors.New("the request did not end")
	}
	if err := json.Unmarshal(line, &r); err != nil {
		return r, errors.New("the request could not be read")
	}
	return r, r.Wrong()
}

// Send gives a request to the Lens that owns the socket, and returns once it was taken.
func Send(ctx context.Context, path string, r core.Request) (err error) {
	line, err := json.Marshal(r)
	if err != nil {
		return err
	}
	if len(line) >= most {
		return errors.New("that is too long")
	}
	c, err := (&net.Dialer{Timeout: patience}).DialContext(ctx, "unix", path)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ECONNREFUSED) {
		return ErrNotRunning
	}
	if err != nil {
		return fmt.Errorf("reach Lens: %w", err)
	}
	defer func() { err = errors.Join(err, c.Close()) }()
	if err := c.SetDeadline(time.Now().Add(patience)); err != nil {
		return err
	}
	if _, err := c.Write(append(line, '\n')); err != nil {
		return fmt.Errorf("reach Lens: %w", err)
	}
	var got reply
	if err := json.NewDecoder(io.LimitReader(c, most)).Decode(&got); err != nil {
		return errors.New("Lens did not answer")
	}
	if got.Error != "" {
		return errors.New(got.Error)
	}
	if !got.OK {
		return errors.New("Lens did not take it")
	}
	return nil
}
