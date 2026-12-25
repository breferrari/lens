package app_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
)

var openPictures = screen.Action{Kind: screen.OpenRef, Ref: core.Ref{Kind: core.RefPictures}}

// folder is a folder of pictures that a test changes.
type folder struct {
	mu    sync.Mutex
	holds int
	err   error
	takes time.Duration
	asked int
}

func (f *folder) count(ctx context.Context) (int, error) {
	f.mu.Lock()
	n, err, takes := f.holds, f.err, f.takes
	f.asked++
	f.mu.Unlock()
	select {
	case <-time.After(takes):
		return n, err
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

func (f *folder) set(holds int, err error, takes time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.holds, f.err, f.takes = holds, err, takes
}

func (f *folder) times() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.asked
}

// shown is a gallery of two, and each of them alone.
type shown struct{}

func (shown) Open(_ context.Context, r core.Ref, _ []string) (core.Document, error) {
	m := &core.Image{PNG: []byte("made up"), W: 300, H: 200}
	if r.Name != "" && r.Name != "all" {
		return core.Document{Ref: r, Title: r.Name, Image: m}, nil
	}
	r.Name = "all"
	return core.Document{Ref: r, Title: "Pictures", Gallery: true, Items: []core.Item{
		{Title: "first", Image: m, Open: core.Ref{Kind: core.RefPictures, Name: "one"}},
		{Title: "second", Image: m, Open: core.Ref{Kind: core.RefPictures, Name: "two"}},
	}}, nil
}

func withPictures(t *testing.T, f *folder, test func(p *pane)) {
	t.Helper()
	a := app.App{Pictures: f.count, Openers: map[core.RefKind]core.Opener{core.RefPictures: shown{}}}
	runApp(t, a, func(p *pane, _ *agent, _ *counting) {
		p.wait(time.Second)
		test(p)
	})
}

func TestHomeCountsThePictures(t *testing.T) {
	t.Parallel()
	f := &folder{holds: 9}
	withPictures(t, f, func(p *pane) {
		p.shows("· 9 pictures ", "open ›")
		f.set(10, nil, 0)
		p.wait(40 * time.Second)
		p.shows("10 pictures")
		p.tap(openA) // away from Home nobody sees it
		n := f.times()
		p.wait(5 * time.Minute)
		if f.times() != n {
			t.Errorf("counted %d times while Home was closed", f.times()-n)
		}
		f.set(0, nil, 0)
		p.key("h")
		p.wait(3 * time.Second)
		p.hides("open the gallery")
	})
}

// Invariant 8, and a disk that hangs holds nothing up.
func TestInvariant8AFolderOfPicturesThatFails(t *testing.T) {
	t.Parallel()
	f := &folder{holds: 9}
	withPictures(t, f, func(p *pane) {
		f.set(0, errors.New("permission denied"), 0)
		p.wait(40 * time.Second)
		p.shows("Pictures not read since ", ": permission\n", "denied\n", "9 pictures")
		f.set(3, nil, time.Hour)
		n := f.times()
		p.wait(33 * time.Second)
		p.tap(openA)
		p.shows("a said this.")
		p.key("h")
		p.wait(20 * time.Second)
		p.shows("Pictures not read since ", ": it took too\n", "long\n")
		if got := f.times() - n; got > 2 {
			t.Errorf("asked %d times in 53 seconds", got)
		}
	})
}

// A picture lies over the cells, so a page without pictures has to have none in its frame.
func TestAPictureGoesWhenThePageDoes(t *testing.T) {
	t.Parallel()
	withPictures(t, &folder{holds: 2}, func(p *pane) {
		is := func(step string, n int) {
			t.Helper()
			if got := len(p.now().Pictures); got != n {
				t.Errorf("%s: %d pictures, want %d:\n%s", step, got, n, p.now())
			}
		}
		is("Home", 0)
		p.tap(openPictures)
		p.wait(time.Second)
		is("the gallery", 2)
		p.key("2")
		p.wait(time.Second)
		p.shows("two")
		is("the second one", 1)
		p.key("left")
		p.wait(time.Second)
		is("back in the gallery", 2)
		p.resize(104, 44, 0, 0)
		p.wait(3 * time.Second)
		if q := p.now().Pictures; len(q) != 2 || q[1].X != 39 {
			t.Errorf("in a wider pane: %+v", q)
		}
		p.key("h")
		is("Home again", 0)
	})
}

func TestTheShapeOfACellReachesTheScreen(t *testing.T) {
	t.Parallel()
	withPictures(t, &folder{holds: 2}, func(p *pane) {
		p.resize(50, 40, 10, 10)
		p.tap(openPictures)
		p.wait(time.Second)
		if q := p.now().Pictures; len(q) < 2 || q[0].W != 16 || q[0].H != 11 || !q[len(q)-1].Stays {
			t.Errorf("got %+v", q)
		}
	})
}
