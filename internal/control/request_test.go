package control

import (
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"sync"
	"testing"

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
