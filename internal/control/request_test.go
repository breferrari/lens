package control

import (
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// serve runs a socket until the test ends, and gives what arrived.
func serve(t *testing.T, refuse error) (path string, arrived func() []core.Request) {
	t.Helper()
	path = place(t)
	s := own(t, path)
	ctx, stop := context.WithCancel(t.Context())
	var (
		mu    sync.Mutex
		list  []core.Request
		ended = make(chan error, 1)
	)
	go func() {
		ended <- s.Serve(ctx, func(r core.Request) error {
			mu.Lock()
			defer mu.Unlock()
			list = append(list, r)
			return refuse
		})
	}()
	t.Cleanup(func() {
		stop()
		if err := errors.Join(<-ended, s.Close()); err != nil {
			t.Error(err)
		}
	})
	return path, func() []core.Request {
		mu.Lock()
		defer mu.Unlock()
		return list
	}
}

func TestARequestArrivesWhole(t *testing.T) {
	path, arrived := serve(t, nil)
	want := core.Request{Pane: "p", Ask: "Which?\nThis \"one\"", Options: []core.Option{{Text: "a"}, {Text: "b", Picture: "/b.png"}}}
	var all sync.WaitGroup
	for range 20 {
		all.Go(func() {
			if err := Send(t.Context(), path, want); err != nil {
				t.Error(err)
			}
		})
	}
	all.Wait()
	got := arrived()
	if len(got) != 20 || got[7].Ask != want.Ask || got[7].Pane != "p" || len(got[7].Options) != 2 || got[7].Options[1] != want.Options[1] {
		t.Errorf("%d arrived, one of them as %+v", len(got), got)
	}
}

func TestWhatIsWrongIsSaid(t *testing.T) {
	path, arrived := serve(t, nil)
	for want, line := range map[string]string{
		"could not be read":        "hello\n",
		"did not end":              `{"show":"/a"}`,
		"too long":                 `{"show":"/` + strings.Repeat("a", most) + "\"}\n",
		"ask for one thing":        "{}\n",
		"the path is not whole":    `{"show":"a"}` + "\n",
		"at least two options":     `{"ask":"a","options":[{"text":"b"}]}` + "\n",
		"option 2 is empty":        `{"ask":"a","options":[{"text":"b"},{"text":" \u001b "}]}` + "\n",
		"path of option 1 is not ": `{"ask":"a","options":[{"text":"b","picture":"b.png"},{"text":"c"}]}` + "\n",
	} {
		c, err := net.Dial("unix", path)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.WriteString(c, line) // Lens may stop reading before all of it came
		_ = c.(*net.UnixConn).CloseWrite()
		b, _ := io.ReadAll(c)
		_ = c.Close()
		if !strings.Contains(string(b), want) || !strings.Contains(string(b), `"error"`) {
			t.Errorf("%.40q: got %q, want %q", line, b, want)
		}
	}
	if n := len(arrived()); n != 0 {
		t.Errorf("%d were taken", n)
	}

	path, _ = serve(t, errors.New("not now"))
	if err := Send(t.Context(), path, core.Request{Show: "/a"}); err == nil || err.Error() != "not now" {
		t.Errorf("got %v", err)
	}
}

func TestNobodyIsThere(t *testing.T) {
	path := place(t)
	r := core.Request{Show: "/a"}
	if err := Send(t.Context(), path, r); !errors.Is(err, ErrNotRunning) {
		t.Errorf("without a socket: %v", err)
	}
	l, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	l.(*net.UnixListener).SetUnlinkOnClose(false)
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if err := Send(t.Context(), path, r); !errors.Is(err, ErrNotRunning) {
		t.Errorf("after a crash: %v", err)
	}
}

// A second start is told where the first one is. An older one does not know the question, and stays.
func TestASecondStart(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ says, want error }{
		"it is in a pane":        {core.Elsewhere{Pane: "s/b", Label: "Lens"}, core.Elsewhere{Pane: "s/b", Label: "Lens"}},
		"nobody knows where":     {core.Elsewhere{}, core.Elsewhere{}},
		"it is an older version": {errors.New("ask for one thing: show, ask or reload"), core.Elsewhere{}},
		"it has no pane":         {nil, nil},
	} {
		path := place(t)
		first, err := Own(path)
		if err != nil {
			t.Fatal(err)
		}
		ctx, stop := context.WithCancel(t.Context())
		end := make(chan error, 1)
		var ends atomic.Bool
		go func() {
			err := first.Serve(ctx, func(r core.Request) error {
				if !r.Start {
					t.Errorf("%s: it was asked for %+v", name, r)
				}
				if ends.Load() {
					stop()
				}
				return c.says
			})
			end <- errors.Join(err, first.Close())
		}()
		if c.says == nil { // the answer comes while it still runs, so this is no silence of one that ended
			if err := Send(t.Context(), path, core.Request{Start: true}); err != nil {
				t.Errorf("%s: it said %v", name, err)
			}
			ends.Store(true)
		}
		second, err := Instead(path)
		if !errors.Is(err, c.want) {
			t.Errorf("%s: got %#v, want %#v", name, err, c.want)
		}
		if second != nil {
			_ = second.Close()
		}
		stop()
		if err := <-end; err != nil {
			t.Error(err)
		}
	}
}

// A Lens that is ending still says ok if it decided that, and says nothing instead of an error.
func TestTheLastAnswerOfALensThatEnds(t *testing.T) {
	for name, c := range map[string]struct{ says, want error }{
		"ok":       {nil, nil},
		"an error": {context.Canceled, errSilent},
	} {
		path := place(t)
		s := own(t, path)
		ctx, stop := context.WithCancel(t.Context())
		end := make(chan error, 1)
		go func() {
			end <- s.Serve(ctx, func(core.Request) error {
				stop()
				for { // until it has let go of everything that the end of the context takes away
					c, err := net.Dial("unix", path)
					if err != nil {
						break
					}
					_ = c.Close()
				}
				return c.says
			})
		}()
		if err := Send(t.Context(), path, core.Request{Start: true}); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", name, err, c.want)
		}
		if err := errors.Join(<-end, s.Close()); err != nil {
			t.Error(err)
		}
	}
}

// One that goes away before it has read the request is silent too.
func TestAWriteThatFailsIsSilence(t *testing.T) {
	l, err := net.Listen("unix", place(t))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	go func() {
		if c, err := l.Accept(); err == nil {
			_ = c.Close()
		}
	}()
	if err := Send(t.Context(), l.Addr().String(), core.Request{Show: "/" + strings.Repeat("a", most/2)}); !errors.Is(err, errSilent) {
		t.Errorf("got %v", err)
	}
}

// Something that has the socket and gives no answer that Lens knows is left alone at once. The lock is not waited for: here
// it is free as soon as the second start has given up asking.
func TestASecondStartDoesNotWaitForWhatHangs(t *testing.T) {
	for name, says := range map[string]string{"a silent one": "", "a stranger": "220 ready\n"} {
		path := place(t)
		first := own(t, path)
		end := make(chan error, 1)
		go func() {
			c, err := first.listener.Accept()
			if err != nil {
				end <- err
				return
			}
			_, _ = io.WriteString(c, says)
			_, _ = io.Copy(io.Discard, c) // until the other one closes it
			end <- errors.Join(c.Close(), first.Close())
		}()
		second, err := instead(path, 200*time.Millisecond)
		if second != nil || !errors.Is(err, ErrRunning) {
			t.Errorf("%s: got %v, %v", name, second, err)
		}
		if second != nil {
			_ = second.Close()
		}
		if err := <-end; err != nil {
			t.Error(err)
		}
	}
}

// Two starts at once find a Lens without a pane. One takes its place, and the other one learns where that one is.
func TestTwoStartsAtOnce(t *testing.T) {
	path := place(t)
	first := own(t, path)
	ctx, stop := context.WithCancel(t.Context())
	var asked sync.WaitGroup
	asked.Add(2)
	end := make(chan error, 1)
	go func() {
		err := first.Serve(ctx, func(core.Request) error {
			asked.Done()
			asked.Wait()
			stop()
			return nil
		})
		end <- errors.Join(err, first.Close())
	}()

	at := core.Elsewhere{Pane: "s/new", Label: "Shop"}
	running, quit := context.WithCancel(t.Context())
	var starts, wins sync.WaitGroup
	var won atomic.Int32
	for range 2 {
		starts.Go(func() {
			s, err := instead(path, 2*time.Second)
			if err != nil {
				if !errors.Is(err, at) {
					t.Errorf("the one that lost got %#v, want %#v", err, at)
				}
				return
			}
			won.Add(1)
			wins.Go(func() {
				if err := errors.Join(s.Serve(running, func(core.Request) error { return at }), s.Close()); err != nil {
					t.Error(err)
				}
			})
		})
	}
	starts.Wait()
	quit()
	wins.Wait()
	if won.Load() != 1 {
		t.Errorf("%d took its place", won.Load())
	}
	if err := <-end; err != nil {
		t.Error(err)
	}
}
