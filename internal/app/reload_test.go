package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/world"
)

func TestAVersionThatCannotStartChangesNothing(t *testing.T) {
	t.Parallel()
	try := func(context.Context) error { return errors.New("made up") }
	err := withTry(t, world.RealRest, try, func(p *pane, w *world.World, send func(core.Request)) {
		send(sign(w))
		p.tap(p.button(screen.Choose, welcome))
		send(core.Request{Reload: true})
		p.shows("the new version cannot start: made up", "● Welcome, come in", "types: "+welcome)
		p.tap(p.button(screen.Confirm, welcome))
		time.Sleep(3 * time.Second)
		if got := all(w); got != welcome+"\r" {
			t.Errorf("typed %q", got)
		}
	})
	if err != nil {
		t.Error(err)
	}
}

// Whenever the reload comes, an answer is sent once if it was confirmed, and not at all if it was not.
func TestAReloadNeverSendsTwice(t *testing.T) {
	t.Parallel()
	const slow = 2 * time.Second
	for name, c := range map[string]struct {
		try     time.Duration
		confirm bool
		before  bool // the reload comes before the user confirms
		want    string
	}{
		"while it is sent":            {confirm: true, want: welcome + "\r"},
		"sent while the new one runs": {confirm: true, before: true, try: slow, want: welcome + "\r"},
		"only chosen":                 {},
	} {
		t.Run(name, func(t *testing.T) {
			try := func(context.Context) error { time.Sleep(c.try); return nil }
			err := withTry(t, world.RealRest, try, func(p *pane, w *world.World, send func(core.Request)) {
				send(sign(w))
				p.tap(p.button(screen.Choose, welcome))
				time.Sleep(time.Second)
				if c.before {
					send(core.Request{Reload: true})
				}
				if c.confirm {
					p.key("enter")
				}
				if !c.before {
					send(core.Request{Reload: true})
				}
				time.Sleep(5 * time.Second)
				if got := all(w); got != c.want {
					t.Errorf("typed %q, want %q", got, c.want)
				}
			})
			if !errors.Is(err, app.ErrReload) {
				t.Errorf("it ended with %v", err)
			}
		})
	}
}
