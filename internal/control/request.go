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
	"os"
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

// errSilent means that the connection ended without an answer: whoever had the socket is ending. errLate means that nothing
// came in time.
var (
	errSilent = errors.New("no answer from Lens")
	errLate   = errors.New("no answer from Lens in time")
)

type reply struct {
	OK    bool   `json:"ok,omitempty"`
	Error string `json:"error,omitempty"`
	Pane  string `json:"pane,omitempty"` // it is in, if it does not make room for another start
	Label string `json:"label,omitempty"`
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
			_ = answer(ctx, c, take) // whoever asked is gone, so there is nobody to tell
			_ = c.Close()
		})
	}
}

func answer(ctx context.Context, c net.Conn, take func(core.Request) error) error {
	if err := c.SetDeadline(time.Now().Add(patience)); err != nil {
		return err
	}
	defer context.AfterFunc(ctx, func() { _ = c.SetReadDeadline(time.Now()) })() // an answer can still be written
	r, err := read(c)
	if err == nil {
		err = take(r)
	}
	if err != nil && ctx.Err() != nil {
		return err // Lens is ending, and says so by not answering
	}
	out := reply{OK: err == nil}
	if err != nil {
		out.Error = err.Error()
		if at, ok := errors.AsType[core.Elsewhere](err); ok {
			out.Pane, out.Label = string(at.Pane), at.Label
		}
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
	end, set := ctx.Deadline()
	if most := time.Now().Add(patience); !set || end.After(most) {
		end = most
	}
	if err := c.SetDeadline(end); err != nil {
		return err
	}
	if _, err := c.Write(append(line, '\n')); err != nil {
		return unanswered(err)
	}
	said, err := bufio.NewReader(io.LimitReader(c, most)).ReadBytes('\n')
	if err != nil {
		return unanswered(err)
	}
	var got reply
	if err := json.Unmarshal(said, &got); err != nil {
		return errors.New("the answer of Lens could not be read")
	}
	if got.Pane != "" {
		return core.Elsewhere{Pane: core.PaneID(got.Pane), Label: core.Readable(got.Label)}
	}
	if got.Error != "" {
		return errors.New(got.Error)
	}
	if !got.OK {
		return errors.New("it was not taken")
	}
	return nil
}

func unanswered(err error) error {
	if errors.Is(err, os.ErrDeadlineExceeded) {
		return errLate
	}
	return errSilent
}

// Instead is Own for a second start: the Lens that has the socket ends if its pane is gone. If it stays, the error is a
// core.Elsewhere, with its place if that is known.
func Instead(path string) (*Socket, error) { return instead(path, patience) }

func instead(path string, patience time.Duration) (*Socket, error) {
	leaves, err := leaving(path, patience)
	if err != nil {
		return nil, err
	}
	s, err := Own(path)
	if !leaves {
		return s, err
	}
	for end := time.Now().Add(patience); errors.Is(err, ErrRunning) && time.Now().Before(end); {
		time.Sleep(50 * time.Millisecond)
		s, err = Own(path)
	}
	if !errors.Is(err, ErrRunning) {
		return s, err
	}
	if _, err := leaving(path, patience); err != nil { // another start was faster, and that one knows where it is
		return nil, err
	}
	return Own(path)
}

// leaving asks the Lens that has the socket to end, and says whether it does. The error is why there can be no other one.
// If nobody listens, there is no error, but nothing to wait for either.
func leaving(path string, patience time.Duration) (bool, error) {
	ctx, stop := context.WithTimeout(context.Background(), patience)
	defer stop()
	err := Send(ctx, path, core.Request{Start: true})
	at, stays := errors.AsType[core.Elsewhere](err)
	switch {
	case err == nil, errors.Is(err, errSilent):
		return true, nil
	case errors.Is(err, ErrNotRunning):
		return false, nil
	case stays:
		return false, at
	default:
		return false, ErrRunning // it hangs, or does not know the question: an older version, or something else
	}
}
