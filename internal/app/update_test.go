package app_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/tty"
	"github.com/breferrari/lens/internal/world"
)

// installer has a release, and somebody who installs it in ten seconds.
type installer struct {
	stock
	wrong  error // why it cannot be installed
	broken error // why the installed one does not start
	calls  []core.Update
	tries  int
}

func (s *installer) install(ctx context.Context, u core.Update) (core.Installed, error) {
	s.mu.Lock()
	s.calls = append(s.calls, u)
	err := s.wrong
	s.mu.Unlock()
	select {
	case <-time.After(10 * time.Second):
	case <-ctx.Done():
		return core.Installed{}, ctx.Err()
	}
	if err != nil {
		return core.Installed{}, err
	}
	return core.Installed{Program: "/opt/my tools/lens", Old: "/opt/my tools/lens.old"}, nil
}

func (s *installer) try(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tries++
	return s.broken
}

func (s *installer) change(f func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f()
}

// did says what was installed, and how often an installed Lens was tried.
func (s *installer) did(t *testing.T, tries int, want ...core.Update) {
	t.Helper()
	s.change(func() {
		if !slices.Equal(s.calls, want) || s.tries != tries {
			t.Errorf("it installed %+v and tried %d times, want %+v and %d", s.calls, s.tries, want, tries)
		}
	})
}

var (
	chooseIt  = screen.Action{Kind: screen.ChooseUpdate, Version: "v0.2.0"}
	installIt = screen.Action{Kind: screen.InstallUpdate, Version: "v0.2.0"}
)

// reads is says for a text that goes on in the next row of a card.
func (p *pane) reads(want ...string) {
	p.t.Helper()
	f := p.now()
	text := strings.Join(strings.Fields(strings.NewReplacer("│", " ", "┃", " ").Replace(f.String())), " ")
	for _, x := range want {
		if !strings.Contains(text, x) {
			p.t.Errorf("%q is not on the screen:\n%s", x, f)
		}
	}
}

func updating(t *testing.T, s *installer, test func(p *pane, a *agent)) {
	t.Helper()
	s.has = isOut
	runApp(t, app.App{Newer: s.newer, Install: s.install, Try: s.try}, func(p *pane, a *agent, _ *counting) { test(p, a) })
}

// Invariant 4: the button names the version, and nothing happens before the tap on it.
func TestInvariant4NothingIsInstalledBeforeTheSecondTap(t *testing.T) {
	t.Parallel()
	var s installer
	updating(t, &s, func(p *pane, _ *agent) {
		p.wait(3 * time.Hour)
		s.did(t, 0)
		p.tap(chooseIt)
		p.shows("Install v0.2.0", "this one (v0.1.0)")
		p.reads("starts again in this pane")
		p.wait(3 * time.Hour)
		s.did(t, 0)

		// Whoever goes away or back has not confirmed anything.
		p.tap(openA)
		p.wait(time.Second)
		p.tap(home)
		p.wait(time.Second)
		p.hides("Install v0.2.0")
		p.tap(chooseIt)
		p.wait(time.Second)
		p.tap(screen.Action{Kind: screen.GoBack})
		p.hides("Install v0.2.0")
		p.shows("Lens v0.2.0 is out")
		p.key("enter")
		p.wait(time.Minute)
		s.did(t, 0)
	})
}

// Invariant 12: a finger that came down twice confirms nothing.
func TestInvariant12ADoubleTapInstallsNothing(t *testing.T) {
	t.Parallel()
	var s installer
	updating(t, &s, func(p *pane, _ *agent) {
		p.tap(chooseIt)
		p.wait(100 * time.Millisecond)
		p.tap(installIt)
		p.shows("the list moved just then", "Install v0.2.0")
		p.wait(time.Minute)
		s.did(t, 0)
	})
}

// It is installed once, whatever else is tapped, and then Lens ends for the new one.
func TestTheSecondTapInstallsAndRestarts(t *testing.T) {
	t.Parallel()
	s := installer{has: isOut}
	runToEnd(t, &counting{}, app.App{Newer: s.newer, Install: s.install, Try: s.try, Still: true}, func(p *pane, _ *agent, _ *counting) {
		p.tap(chooseIt)
		p.wait(time.Second)
		p.tap(installIt)
		p.shows("downloading and checking v0.2.0…")
		p.wait(time.Second)
		p.tap(chooseIt)
		p.shows("an update is on its way already", "downloading and checking v0.2.0…")
		p.key("enter")
		p.wait(5 * time.Second)
		s.did(t, 0, isOut)
		p.wait(5 * time.Second)
		s.did(t, 1, isOut)
	}, func(t *testing.T, err error) {
		u, ok := errors.AsType[app.Updated](err)
		if !errors.Is(err, app.ErrReload) || !ok || u.Back != goBack {
			t.Errorf("it ended with %#v", err)
		}
	})
}

const goBack = "To go back, run: mv '/opt/my tools/lens.old' '/opt/my tools/lens'"

func TestWhyAnUpdateWasNotInstalled(t *testing.T) {
	t.Parallel()
	s := installer{wrong: errors.New("v0.2.0 cannot be trusted: no key that Lens trusts signed this")}
	updating(t, &s, func(p *pane, _ *agent) {
		p.tap(chooseIt)
		p.wait(time.Second)
		p.key("enter")
		p.wait(15 * time.Second)
		p.reads("The update did not work", "no key that Lens trusts", "Lens v0.2.0 is out")
		p.hides("downloading")
		s.did(t, 0, isOut) // so nothing reloads

		// It is still there after a while, and also when somebody looked at something else.
		p.tap(openA)
		p.wait(time.Hour)
		p.tap(home)
		p.reads("The update did not work")

		// Once more, and the user reads something else then.
		p.wait(time.Second)
		p.tap(chooseIt)
		p.wait(time.Second)
		p.tap(installIt)
		p.hides("did not work")
		p.wait(time.Second)
		p.tap(openA)
		p.wait(12 * time.Second)
		p.reads("a said this.", "The update did not work", "no key that Lens trusts")
		s.did(t, 0, isOut, isOut)
	})
}

func TestANewVersionThatCannotStart(t *testing.T) {
	t.Parallel()
	s := installer{broken: errors.New("made up")}
	updating(t, &s, func(p *pane, _ *agent) {
		for n, elsewhere := range []bool{false, true} {
			p.wait(time.Second)
			p.tap(chooseIt)
			p.wait(time.Second)
			p.tap(installIt)
			if p.wait(time.Second); elsewhere {
				p.tap(openA)
			}
			p.wait(12 * time.Second)
			p.reads("v0.2.0 is installed, but it cannot start: made up", "This is still the old one.", "mv '/opt/my tools/lens.old' '/opt/my tools/lens'")
			p.hides("trying")
			s.did(t, n+1, slices.Repeat([]core.Update{isOut}, n+1)...)
		}
		p.wait(time.Second) // and it goes on
		p.tap(home)
		p.shows("SESSIONS")
	})
}

// The second time the release is on disk already, so it is refused. The way back to the old one must stay on the tile.
func TestTheWayBackStaysWhenTheSameReleaseIsRefused(t *testing.T) {
	t.Parallel()
	s := installer{broken: errors.New("made up")}
	updating(t, &s, func(p *pane, _ *agent) {
		p.wait(time.Second)
		p.tap(chooseIt)
		p.wait(time.Second)
		p.tap(installIt)
		p.wait(12 * time.Second)
		p.reads("v0.2.0 is installed, but it cannot start: made up")
		s.change(func() { s.wrong = errors.New("the Lens on disk is already v0.2.0") })
		p.wait(time.Second)
		p.tap(chooseIt)
		p.wait(time.Second)
		p.tap(installIt)
		p.wait(12 * time.Second)
		p.reads("v0.2.0 is installed, but it cannot start: made up", "This is still the old one.", "mv '/opt/my tools/lens.old' '/opt/my tools/lens'")
		p.hides("did not work")
	})
}

// A reload that somebody else asks for must not start what is only half installed, nor end the download.
func TestAReloadWaitsForTheUpdate(t *testing.T) {
	t.Parallel()
	s := installer{wrong: errors.New("made up"),
		has: isOut}
	runApp(t, app.App{Newer: s.newer, Install: s.install, Try: s.try, Requests: func(ctx context.Context, take func(core.Request) error) error {
		select {
		case <-time.After(5 * time.Second): // while it is downloaded
			return errors.Join(take(core.Request{Reload: true}), waits(ctx))
		case <-ctx.Done():
			return nil
		}
	}}, func(p *pane, _ *agent, _ *counting) {
		p.tap(chooseIt)
		p.wait(time.Second)
		p.tap(installIt)
		p.wait(5 * time.Second)
		p.shows("an update is on its way already", "downloading and checking")
		p.wait(15 * time.Second)
		p.reads("The update did not work: made up")
		s.did(t, 0, isOut)
	})
}

func waits(ctx context.Context) error { <-ctx.Done(); return nil }

// What the user confirms is the release that they read about.
func TestAnotherReleaseIsNotInstalledInstead(t *testing.T) {
	t.Parallel()
	var s installer
	updating(t, &s, func(p *pane, _ *agent) {
		p.wait(59 * time.Minute)
		p.tap(chooseIt)
		s.set(core.Update{Version: "v0.3.0", This: "v0.1.0"}, nil, 0)
		p.wait(2 * time.Minute)
		p.shows("Lens v0.3.0 is out", "a newer release came, look again")
		p.hides("Install v0")
		p.key("enter")
		p.wait(time.Minute)
		s.did(t, 0)
	})
}

// A release can be taken back. Then no newer one came, and Lens does not say so.
func TestAReleaseThatIsGoneIsNotInstalled(t *testing.T) {
	t.Parallel()
	var s installer
	updating(t, &s, func(p *pane, _ *agent) {
		p.wait(59 * time.Minute)
		p.tap(chooseIt)
		s.set(core.Update{}, nil, 0)
		p.wait(2 * time.Minute)
		p.shows("that release is no longer there")
		p.hides("a newer release came")
		p.hides("v0.2.0")
		p.key("enter")
		p.wait(time.Minute)
		s.did(t, 0)
	})
}

// late is a terminal that takes long to type.
type late struct{ silent }

func (l late) SendIf(ctx context.Context, id core.PaneID, seen core.Seen, part core.Part, in core.Input) (core.Outcome, error) {
	select {
	case <-time.After(8 * time.Second):
	case <-ctx.Done():
		return core.Failed, ctx.Err()
	}
	return l.silent.SendIf(ctx, id, seen, part, in)
}

// Invariant 4: another page takes the first tap away, also while an answer is on its way.
func TestInvariant4TheFirstTapEndsWithThePageWhileAnAnswerIsSent(t *testing.T) {
	t.Parallel()
	s := installer{has: isOut}
	inWorldAs(t, world.RealQuestion, app.App{Newer: s.newer, Install: s.install, Try: s.try}, func(term silent) core.Terminal { return late{term} }, func(p *pane, w *world.World) {
		p.tap(p.button(screen.Choose, "2"))
		p.wait(time.Second)
		p.tap(p.button(screen.Confirm, "2"))
		p.tap(home)
		p.wait(time.Second)
		p.tap(chooseIt)
		p.shows("Install v0.2.0")
		p.wait(time.Second)
		p.tap(screen.Action{Kind: screen.OpenSession, Session: asker})
		p.wait(time.Second)
		p.tap(home)
		p.wait(time.Second)
		if got := typed(w); got != "" {
			t.Fatalf("the answer was sent already: %q", got)
		}
		p.hides("Install v0.2.0")
		p.shows("Lens v0.2.0 is out")
		p.key("enter")
		p.wait(time.Minute)
		s.did(t, 0)
		if got := typed(w); got != "2" { // and the answer still arrives
			t.Errorf("typed %q, want 2", got)
		}
	})
}

// A finger that is down keeps the page as it is, also when the download ends.
func TestTheResultWaitsForAFinger(t *testing.T) {
	t.Parallel()
	s := installer{wrong: errors.New("made up")}
	updating(t, &s, func(p *pane, _ *agent) {
		p.tap(chooseIt)
		p.wait(time.Second)
		p.tap(installIt)
		p.wait(5 * time.Second)
		x, y := p.find(openA)
		p.send(at(tty.Press, x, y))
		p.wait(6 * time.Second)
		p.shows("downloading and checking")
		p.send(at(tty.Release, x, y))
		p.reads("a said this.", "The update did not work: made up")
	})
}
