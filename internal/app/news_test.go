package app_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/record"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/tty"
)

// teller has what releases say.
type teller struct {
	mu    sync.Mutex
	says  []core.News
	err   error
	takes time.Duration
	asked []string // from and to
}

func (n *teller) news(ctx context.Context, from, to string) ([]core.News, error) {
	n.mu.Lock()
	n.asked = append(n.asked, from+" to "+to)
	says, err, takes := n.says, n.err, n.takes
	n.mu.Unlock()
	select {
	case <-time.After(takes):
		return says, err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (n *teller) set(says []core.News, err error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.says, n.err = says, err
}

func (n *teller) was(t *testing.T, want ...string) {
	t.Helper()
	n.mu.Lock()
	defer n.mu.Unlock()
	if !slices.Equal(n.asked, want) {
		t.Errorf("it asked for %q, want %q", n.asked, want)
	}
}

var (
	said2 = core.News{Version: "v0.2.0", Headline: "Made up for a test", Notes: []core.Note{{Kind: "fixed", You: true, Text: "Set it again."}, {Kind: "new", Text: "A new thing."}}}
	said1 = core.News{Version: "v0.1.5", Notes: []core.Note{{Kind: "fixed", Text: "An older thing."}}}

	readIt   = screen.Action{Kind: screen.ReadNews, Version: "v0.2.0"}
	hideIt   = screen.Action{Kind: screen.HideNews, Version: "v0.2.0"}
	backFrom = screen.Action{Kind: screen.GoBack}
)

// withNotes is a Lens with a newer release that says what it brings.
func withNotes(t *testing.T, s *installer, n *teller, test func(p *pane)) {
	t.Helper()
	s.has = isOut
	runApp(t, app.App{Newer: s.newer, Install: s.install, Try: s.try, News: n.news}, func(p *pane, _ *agent, _ *counting) { test(p) })
}

func TestTheFirstTapOpensTheNotes(t *testing.T) {
	t.Parallel()
	var s installer
	n := teller{says: []core.News{said2, said1}}
	withNotes(t, &s, &n, func(p *pane) {
		p.wait(5 * time.Second)
		p.reads("Lens v0.2.0 is out · Made up for a test")
		n.was(t, " to v0.2.0") // once
		p.tap(chooseIt)
		p.reads("It replaces this one (v0.1.0), and Lens starts again in this pane.", "Set it again.", "A new thing.", "An older thing.", "Install v0.2.0")
		p.hides("SESSIONS")
		p.wait(3 * time.Hour)
		s.did(t, 0)

		// Back, Home and another page take the first tap away, and the page with it.
		p.tap(backFrom)
		p.hides("Install v0.2.0")
		p.shows("SESSIONS", "Lens v0.2.0 is out")
		p.key("enter")
		p.wait(time.Second)
		p.tap(chooseIt)
		p.wait(time.Second)
		p.tap(home)
		p.hides("Install v0.2.0")
		p.wait(time.Second)
		p.tap(openA)
		p.wait(time.Second)
		p.tap(backFrom)
		p.wait(time.Second)
		p.tap(chooseIt)
		p.wait(time.Second)
		p.tap(screen.Action{Kind: screen.GoNext})
		p.shows("a said this.")
		p.tap(backFrom)
		p.hides("Install v0.2.0")
		p.key("enter")
		p.wait(time.Minute)
		s.did(t, 0)

		p.tap(chooseIt)
		p.wait(time.Second)
		p.tap(installIt)
		p.shows("downloading and checking v0.2.0…", "SESSIONS")
		p.wait(time.Second)
		s.did(t, 0, isOut)
	})
}

// Invariant 12: a finger that came down twice confirms nothing here either.
func TestInvariant12ADoubleTapOnTheNotesInstallsNothing(t *testing.T) {
	t.Parallel()
	var s installer
	n := teller{says: []core.News{said2}}
	withNotes(t, &s, &n, func(p *pane) {
		p.wait(time.Second)
		p.tap(chooseIt)
		p.wait(100 * time.Millisecond)
		p.tap(installIt)
		p.shows("Install v0.2.0")
		p.wait(time.Minute)
		s.did(t, 0)
	})
}

func TestThePageOfNotesScrolls(t *testing.T) {
	t.Parallel()
	var s installer
	long := core.News{Version: "v0.2.0"}
	for range 40 {
		long.Notes = append(long.Notes, core.Note{Kind: "new", Text: "A thing."})
	}
	long.Notes = append(long.Notes, core.Note{Kind: "fixed", Text: "The last thing."})
	n := teller{says: []core.News{long}}
	withNotes(t, &s, &n, func(p *pane) {
		p.wait(time.Second)
		p.tap(chooseIt)
		p.shows("Install Lens v0.2.0?", "more ↓", "Install v0.2.0")
		p.hides("The last thing.")
		p.key("page down", "page down", "page down")
		p.shows("The last thing.", "Install v0.2.0")
		p.hides("Install Lens v0.2.0?")
		p.send(at(tty.Press, 5, 10), at(tty.Drag, 5, 30), at(tty.Release, 5, 30))
		p.hides("The last thing.")
		p.wait(time.Second)
		p.tap(backFrom) // Home is where it was
		p.shows("LENS", "Lens v0.2.0 is out")
		p.wait(time.Second)
		p.tap(chooseIt) // and the page begins at its start again
		p.shows("Install Lens v0.2.0?")
	})
}

// Without notes everything is as it was before there were any, and nothing says that they are missing.
func TestWithoutNotesTheUpdateIsAsBefore(t *testing.T) {
	t.Parallel()
	for name, n := range map[string]*teller{
		"not to be trusted": {err: errors.New("the notes are not the ones that were signed")},
		"none":              {},
		"slow":              {takes: time.Hour, says: []core.News{said2}},
	} {
		var s installer
		withNotes(t, &s, n, func(p *pane) {
			p.wait(30 * time.Second)
			p.shows("Lens v0.2.0 is out", "SESSIONS")
			for _, no := range []string{"out ·", "notes", "signed", "too long", "not read"} {
				p.hides(no)
			}
			p.tap(chooseIt)
			p.shows("Install v0.2.0", "SESSIONS") // on Home itself
			p.reads("It replaces this one (v0.1.0)")
			p.wait(time.Second)
			p.tap(installIt)
			p.wait(time.Second)
			s.did(t, 0, isOut)
		})
		if t.Failed() {
			t.Fatal(name)
		}
	}
}

// Notes that could not be read are looked for again with the next look for a release, and not sooner.
func TestNotesAreLookedForAgain(t *testing.T) {
	t.Parallel()
	var s installer
	n := teller{err: errors.New("GitHub did not answer")}
	withNotes(t, &s, &n, func(p *pane) {
		p.wait(9 * time.Minute)
		n.was(t, " to v0.2.0")
		p.hides("out ·")
		n.set([]core.News{said2}, nil)
		p.wait(2 * time.Minute)
		n.was(t, " to v0.2.0", " to v0.2.0")
		p.reads("is out · Made up for a test")
		p.wait(3 * time.Hour)
		n.was(t, " to v0.2.0", " to v0.2.0")
	})
}

// The notes that come while the user has tapped already do not move the page under them.
func TestNotesThatComeLateDoNotReplaceWhatIsRead(t *testing.T) {
	t.Parallel()
	var s installer
	n := teller{says: []core.News{said2}, takes: 5 * time.Second}
	withNotes(t, &s, &n, func(p *pane) {
		p.tap(chooseIt)
		p.wait(10 * time.Second)
		p.shows("Install v0.2.0", "SESSIONS")
		p.hides("A new thing.")
	})
}

// The notes belong to the release that the user read about.
func TestAnotherReleaseClosesTheNotes(t *testing.T) {
	t.Parallel()
	var s installer
	n := teller{says: []core.News{said2}}
	withNotes(t, &s, &n, func(p *pane) {
		p.wait(59 * time.Minute)
		p.tap(chooseIt)
		s.set(core.Update{Version: "v0.3.0", This: "v0.1.0"}, nil, 0)
		n.set([]core.News{{Version: "v0.3.0", Headline: "Another one"}, said2}, nil)
		p.wait(2 * time.Minute)
		p.shows("a newer release came, look again", "SESSIONS")
		p.reads("Lens v0.3.0 is out · Another one")
		p.hides("Install v0")
		n.was(t, " to v0.2.0", " to v0.3.0")
		p.key("enter")
		p.wait(time.Minute)
		s.did(t, 0)
	})
}

// after is a Lens that an update started.
func after(t *testing.T, n *teller, test func(p *pane)) {
	t.Helper()
	runApp(t, app.App{News: n.news, Came: core.Came{Version: "v0.2.0", From: "v0.1.0", Was: "v0.1.0"}}, func(p *pane, _ *agent, _ *counting) { test(p) })
}

func TestAfterAnUpdateHomeSaysSoUntilItWasRead(t *testing.T) {
	t.Parallel()
	n := teller{says: []core.News{said2, said1}}
	after(t, &n, func(p *pane) {
		p.wait(time.Hour)
		p.reads("✓ Updated to v0.2.0", "Made up for a test")
		n.was(t, "v0.1.0 to v0.2.0")
		p.tap(readIt)
		p.reads("Updated to v0.2.0", "It was v0.1.0 before.", "Set it again.", "An older thing.")
		p.hides("Install")
		p.hides("SESSIONS")
		p.wait(time.Second)
		p.tap(backFrom)
		p.shows("SESSIONS")
		p.hides("UPDATE")
		p.hides("Updated to")
	})
}

func TestTheLineAfterAnUpdateCanBePutAway(t *testing.T) {
	t.Parallel()
	for _, n := range []*teller{{says: []core.News{said2}}, {err: errors.New("made up")}, {}} {
		after(t, n, func(p *pane) {
			p.wait(time.Second)
			p.shows("✓ Updated to v0.2.0")
			p.hides("made up")
			p.tap(hideIt)
			p.hides("UPDATE")
			p.wait(time.Hour)
			p.hides("Updated to")
		})
	}
}

// Nobody told this Lens that an update started it, so it says nothing, whatever it could work out.
func TestAStartWithoutAnUpdateSaysNothingOfOne(t *testing.T) {
	t.Parallel()
	n := teller{says: []core.News{said2}}
	runApp(t, app.App{News: n.news}, func(p *pane, _ *agent, _ *counting) {
		p.wait(time.Hour)
		p.hides("UPDATE")
		n.was(t)
	})
}

// The log has counts and versions of the notes, and no word of them.
func TestTheLogHasNoTextOfTheNotes(t *testing.T) {
	t.Parallel()
	for want, n := range map[string]*teller{
		"news version=v0.2.0 outcome=read releases=2 notes=3\n": {says: []core.News{said2, said1}},
		"news version=v0.2.0 outcome=\"not read\"\n":            {err: errors.New("invalid character in zanzibar")},
	} {
		dir := t.TempDir()
		log := &record.Log{Dir: dir}
		s := installer{has: isOut}
		runApp(t, app.App{Newer: s.newer, Install: s.install, Try: s.try, News: n.news, Log: log, Record: true}, func(p *pane, _ *agent, _ *counting) {
			p.wait(5 * time.Second)
			p.tap(chooseIt)
			p.wait(time.Second)
			p.tap(backFrom)
		})
		b, err := os.ReadFile(filepath.Join(dir, "lens.log"))
		if err != nil {
			t.Fatal(err)
		}
		text := string(b)
		if !strings.Contains(text, want) {
			t.Errorf("%q is not in the log:\n%s", want, text)
		}
		for _, no := range []string{"Made up", "Set it", "new thing", "older", "zanzibar", "invalid"} {
			if strings.Contains(text, no) {
				t.Errorf("%q is in the log:\n%s", no, text)
			}
		}
		if n.err == nil && !strings.Contains(text, "opened page=\"what is new\" about=none") {
			t.Errorf("the page has no line:\n%s", text)
		}
	}
}

// What was read before the log began is in it too. The notes can be there before the terminal says how large the pane is,
// and the log begins with that.
func TestTheLogHasNotesThatWereReadBeforeItBegan(t *testing.T) {
	t.Parallel()
	for want, n := range map[string]*teller{
		"news version=v0.2.0 outcome=read releases=2 notes=3\n": {says: []core.News{said2, said1}},
		"news version=v0.2.0 outcome=\"not read\"\n":            {err: errors.New("made up")},
	} {
		dir := t.TempDir()
		s := installer{has: isOut}
		with := app.App{Newer: s.newer, Install: s.install, Try: s.try, News: n.news, Log: &record.Log{Dir: dir}, Record: true}
		runIn(t, &pane{w: 50, h: 40, sizeless: true}, &counting{}, with, func(p *pane, _ *agent, _ *counting) {
			p.wait(5 * time.Second)
			p.mu.Lock()
			p.sizeless = false
			p.mu.Unlock()
			p.resize(50, 40, 0, 0)
		}, func(t *testing.T, err error) {
			if err != nil {
				t.Error(err)
			}
		})
		b, err := os.ReadFile(filepath.Join(dir, "lens.log"))
		if err != nil {
			t.Fatal(err)
		}
		if text := string(b); strings.Count(text, want) != 1 {
			t.Errorf("%q is not once in the log:\n%s", want, text)
		}
	}
}
