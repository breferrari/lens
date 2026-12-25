package app_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/tty"
)

// library is an opener whose documents a test makes up. Each takes a second to open.
type library struct {
	mu      sync.Mutex
	docs    map[string]core.Document
	errs    map[string]error
	folders []string
	stopped int // how many were told to stop
}

func (l *library) Open(ctx context.Context, r core.Ref, folders []string) (core.Document, error) {
	l.mu.Lock()
	l.folders = folders
	l.mu.Unlock()
	wait := time.Second
	if strings.HasPrefix(r.Name, "slow") {
		wait = time.Hour
	}
	select {
	case <-time.After(wait):
	case <-ctx.Done():
		l.mu.Lock()
		defer l.mu.Unlock()
		l.stopped++
		return core.Document{}, ctx.Err()
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.errs[r.Name]; err != nil {
		return core.Document{}, err
	}
	d, ok := l.docs[r.Name]
	if !ok {
		return d, fs.ErrNotExist
	}
	d.Ref = r
	return d, nil
}

func (l *library) set(name string, err error, text ...string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.errs[name], l.docs[name] = err, page(name, text...)
}

func page(title string, text ...string) core.Document {
	d := core.Document{Title: title}
	for _, t := range text {
		d.Text = append(d.Text, core.Paragraph{Spans: []core.Span{{Text: t}}, Cut: true})
	}
	return d
}

func numbered(n int) (out []string) {
	for i := range n {
		out = append(out, fmt.Sprintf("line %d;", i+1))
	}
	return out
}

func file(name string) core.Ref         { return core.Ref{Kind: core.RefFile, Name: name} }
func openRef(name string) screen.Action { return screen.Action{Kind: screen.OpenRef, Ref: file(name)} }

// read starts Lens with a session that names some files, and opens its page.
func read(t *testing.T, test func(p *pane, l *library, a *agent)) {
	t.Helper()
	l := &library{docs: map[string]core.Document{}, errs: map[string]error{}}
	l.set("a.md", nil, append([]string{"This is a, see c.md."}, numbered(100)...)...)
	l.set("b.md", nil, "This is b.")
	l.set("c.md", nil, "This is c.")
	list := core.Document{Title: "list/"}
	for i := range 20 {
		n := fmt.Sprintf("entry%d.md", i+1)
		list.Items = append(list.Items, core.Item{Title: n, Open: file(n)})
		l.set(n, nil, "This is entry "+n)
	}
	l.docs["list.d"] = list
	with := appWith(l)
	with.Folders = []string{"/notes"}
	runApp(t, with, func(p *pane, a *agent, c *counting) {
		s := session("a", core.Working)
		s.Folder, s.Last = "/work/a", "See a.md\n\n\nand b.md\n\n\nand slow.md\n\n\nand none.md\n\n\nand list.d"
		a.say(s, session("bb", core.Working))
		c.mu.Lock()
		c.List = append(c.List, core.Pane{ID: "other", Folder: "/work/other"}, core.Pane{ID: "third", Folder: "/work/a"})
		c.mu.Unlock()
		p.wait(22 * time.Second)
		p.tap(openA)
		p.wait(time.Second)
		test(p, l, a)
	})
}

func (p *pane) wait(d time.Duration) {
	time.Sleep(d)
	p.now()
}

func (p *pane) open(name string) {
	p.t.Helper()
	p.wait(time.Second) // past the last move
	p.tap(openRef(name))
	p.wait(2 * time.Second)
}

func TestOpenAFileThatASessionNamed(t *testing.T) {
	t.Parallel()
	read(t, func(p *pane, l *library, _ *agent) {
		p.tap(openRef("a.md"))
		p.shows("looking…", "See a.md")
		p.wait(2 * time.Second)
		p.shows("This is a")
		p.hides("looking…")
		// Its own folder, those of the other panes, and those from the settings. Not the one Lens is in.
		if want := []string{"/work/a", "/work/other", "/notes"}; !slices.Equal(l.folders, want) {
			t.Errorf("it was looked for in %q, want %q", l.folders, want)
		}
		p.open("c.md")
		p.shows("This is c.")
		if want := []string{"/work/other", "/work/a", "/notes", "."}; !slices.Equal(l.folders, want) {
			t.Errorf("a name in a file was looked for in %q, want %q", l.folders, want)
		}
	})
}

func TestBackAndNextComeToTheSamePlace(t *testing.T) {
	t.Parallel()
	read(t, func(p *pane, l *library, _ *agent) {
		p.key("j")
		p.open("a.md")
		p.key("j", "j", "j")
		p.shows("line 3;")
		p.hides("line 2;")
		p.key("k", "k", "k")
		p.open("c.md")
		p.key("left")
		p.shows("This is a") // at once, before it is read again
		p.key("page down")
		place := p.now().String()
		p.key("right")
		p.shows("This is c.")
		p.key("left")
		if got := p.now().String(); got != place {
			t.Errorf("it is at another place:\n%s\nwant\n%s", got, place)
		}
		l.set("a.md", nil, append([]string{"It changed."}, numbered(100)...)...)
		p.key("right", "left")
		p.wait(2 * time.Second)
		if got := p.now().String(); got != place {
			t.Errorf("reading it again moved it:\n%s\nwant\n%s", got, place)
		}
		p.key("page up")
		p.shows("It changed.")
		p.key("left")
		p.shows("See a.md")
		p.key("left")
		p.shows("SESSIONS")
	})
}

func TestAListOpensByKeyAndByTap(t *testing.T) {
	t.Parallel()
	read(t, func(p *pane, _ *library, _ *agent) {
		p.key("1") // no list, so nothing
		p.open("list.d")
		p.resize(50, 19, 0, 0) // room for eight of them
		p.shows("entry1.md", "entry8.md")
		p.key("down")
		p.shows("entry9.md") // one entry for one key
		p.hides("entry1.md")
		p.key("2")
		p.wait(2 * time.Second)
		p.shows("This is entry entry2.md")
		p.key("left")
		p.shows("entry9.md")
		p.hides("entry1.md")
		p.wait(time.Second)
		p.tap(openRef("entry9.md"))
		p.wait(2 * time.Second)
		p.shows("This is entry entry9.md")
	})
}

func TestAResultThatComesTooLateChangesNothing(t *testing.T) {
	t.Parallel()
	for name, away := range map[string]func(p *pane){
		"home":          func(p *pane) { p.key("h") },
		"back":          func(p *pane) { p.key("left") },
		"to another":    func(p *pane) { p.key("h"); p.wait(time.Second / 2); p.tap(openBB) },
		"to a new name": func(p *pane) { p.tap(openRef("b.md")); p.wait(1100 * time.Millisecond) },
	} {
		read(t, func(p *pane, l *library, _ *agent) {
			p.tap(openRef("slow.md"))
			l.set("slow.md", nil, "This is slow.")
			away(p)
			p.hides("looking…")
			still := func() string { return strings.ReplaceAll(p.now().String(), "1 min ago", "just now ") } // time goes on
			place := still()
			p.wait(time.Minute)
			if got := still(); got != place && name != "home" && name != "back" {
				t.Errorf("%s: it moved:\n%s\nfrom\n%s", name, got, place)
			}
			p.hides("This is slow.")
			p.hides("could not")
			if l.stopped != 1 {
				t.Errorf("%s: %d were stopped, want 1", name, l.stopped)
			}
		})
	}
	// A tap that comes while the finger was down counts, and not what arrived under it.
	read(t, func(p *pane, _ *library, _ *agent) {
		p.tap(openRef("a.md"))
		x, y := p.find(openRef("b.md"))
		p.send(at(tty.Press, x, y))
		p.wait(3 * time.Second)
		p.shows("See a.md") // nothing changes under a finger
		p.send(at(tty.Release, x, y))
		p.wait(2 * time.Second)
		p.shows("This is b.")
		p.key("left")
		p.shows("See a.md")
	})
}

func TestScrollingDoesNotStopWhatIsOpening(t *testing.T) {
	t.Parallel()
	read(t, func(p *pane, _ *library, _ *agent) {
		p.tap(openRef("a.md"))
		p.key("j", "k", "page down")
		p.wait(2 * time.Second)
		p.shows("This is a")
	})
}

func TestWhatCannotBeOpenedSaysSo(t *testing.T) {
	t.Parallel()
	read(t, func(p *pane, l *library, _ *agent) {
		p.open("none.md")
		p.shows("See a.md", "nothing found for none.md")
		l.set("b.md", errors.New("made up"))
		p.open("b.md")
		p.shows("See a.md", "could not open b.md: made up")
		p.tap(openRef("slow.md"))
		p.wait(time.Minute)
		p.shows("could not open slow.md: it took too long")
	})
}

// Invariant 8: a page that can no longer be read keeps what it showed, and says that this is not current.
func TestInvariant8APageThatCanNoLongerBeReadSaysSo(t *testing.T) {
	t.Parallel()
	read(t, func(p *pane, l *library, _ *agent) {
		p.open("a.md")
		p.open("c.md")
		l.set("a.md", fs.ErrNotExist)
		p.key("left")
		p.wait(2 * time.Second)
		p.shows("Could not be read again: it is gone", "This is a")
		p.key("page down", "page up")
		p.shows("Could not be read again: it is gone")
		l.set("a.md", nil, "This is a, once more.")
		p.key("right", "left")
		p.wait(2 * time.Second)
		p.shows("once more")
		p.hides("Could not")
	})
}

func TestHomeOpensAgainWhatWasOpenedEarlier(t *testing.T) {
	t.Parallel()
	read(t, func(p *pane, l *library, _ *agent) {
		p.open("a.md")
		p.key("page down")
		place := p.now().String()
		p.key("left")
		p.open("b.md") // which forgets the way forward to a.md, but not that it was open
		p.key("h")
		p.wait(time.Second)
		var earlier []screen.Action
		for _, b := range p.now().Taps {
			if b.Do.Kind == screen.OpenEarlier {
				earlier = append(earlier, b.Do)
			}
		}
		if len(earlier) != 3 { // b.md, a.md and the session
			t.Fatalf("%d are offered, want 3:\n%s", len(earlier), p.now())
		}
		p.shows("OPENED EARLIER", "· b.md  ", "· a.md  ", "◐ a  ", " just now ›\n", "working\n")
		p.tap(earlier[1])
		if got := p.now().String(); got != place {
			t.Errorf("it opens at another place:\n%s\nwant\n%s", got, place)
		}
		p.key("left")
		p.shows("SESSIONS") // where the user came from

		// Not more than six, and each thing once.
		for i := range 7 {
			p.key("h")
			p.wait(time.Second)
			p.tap(openA)
			p.wait(time.Second)
			p.open("list.d")
			p.key(fmt.Sprint(i + 1))
			p.wait(2 * time.Second)
		}
		p.key("h", "page down", "page down")
		n := 0
		for _, b := range p.now().Taps {
			if b.Do.Kind == screen.OpenEarlier {
				n++
			}
		}
		if text := p.now().String(); n != 6 || strings.Count(text, "list/") != 1 || !strings.Contains(text, "entry7.md") {
			t.Errorf("%d are offered, want 6:\n%s", n, p.now())
		}
	})
}

// Lens stays open all day, so it does not keep everything that was ever read.
func TestAPageFarBackIsReadAgain(t *testing.T) {
	t.Parallel()
	read(t, func(p *pane, l *library, _ *agent) {
		const deep = 14
		name := func(i int) string { return fmt.Sprintf("n%d.md", i) }
		for i := range deep + 1 {
			l.set(name(i), nil, append(append(numbered(20), "Next is "+name(i+1)), numbered(100)...)...)
		}
		l.set("a.md", nil, "Begin at n0.md.")
		p.open("a.md")
		for i := range deep {
			p.open(name(i))
			p.key("j", "j", "j")
			p.wait(time.Second)
		}
		for range deep - 1 {
			p.key("left")
		}
		p.shows("n0.md", "looking…")
		p.hides("line 5;")
		p.wait(2 * time.Second)
		p.shows("─\n\n  line 4;")
	})
}

func appWith(o core.Opener) app.App {
	return app.App{Openers: map[core.RefKind]core.Opener{core.RefFile: o}}
}

// Home opens the same page again, so it can stand in the order many times, near and far.
func TestAPageThatIsAlsoFarBackKeepsItsText(t *testing.T) {
	t.Parallel()
	read(t, func(p *pane, l *library, _ *agent) {
		p.open("a.md")
		p.key("left")
		p.open("b.md")
		l.set("b.md", errors.New("the disk is gone"))
		for i := range 14 { // the two take turns
			p.key("h")
			p.wait(time.Second)
			var earlier []screen.Action
			for _, b := range p.now().Taps {
				if b.Do.Kind == screen.OpenEarlier {
					earlier = append(earlier, b.Do)
				}
			}
			p.tap(earlier[1])
			p.wait(2 * time.Second)
			if i%2 == 1 {
				p.shows("This is b.", "the disk is gone")
			} else {
				p.shows("This is a")
			}
		}
	})
}

// Two files with one name are two things. The one that was opened again counts from then on.
func TestTwoPagesWithOneTitleAreBothOffered(t *testing.T) {
	t.Parallel()
	w, openers := projects(t)
	runApp(t, app.App{Openers: openers, Home: w.Home, Now: time.Now}, func(p *pane, a *agent, _ *counting) {
		one, two := filepath.Join(w.Home, "dev/shop-api/src/search.ts"), filepath.Join(w.Home, "dev/storefront/src/search.ts")
		s := session("a", core.Working)
		s.Last = one + "\n\n" + two
		a.say(s)
		p.wait(3 * time.Second)
		for _, name := range []string{one, two} {
			p.tap(openA)
			p.wait(time.Second)
			p.tap(openRef(name))
			p.wait(2 * time.Second)
			p.shows("export const search")
			p.key("h")
			p.wait(10 * time.Minute)
		}
		p.shows("· shop-api/src/search.ts ", "· storefront/src/search.ts ", "20 min ago ›", "10 min ago ›")
		p.tap(p.find1("20 min ago ›"))
		p.wait(time.Second)
		p.shows("~/dev/shop-api/src/search.ts")
		p.key("h")
		p.wait(2 * time.Second)
		p.shows("just now ›")
		p.hides("20 min ago ›")
	})
}

// What was read about a page is said also when its document is not in memory any more, but only what cannot change.
func TestWhatIsSaidAboutAPageThatWasOpen(t *testing.T) {
	t.Parallel()
	done, commit := page("#7 fix: count again"), page("abcdef012", "Weigh every parcel", "")
	done.Paper = &core.Paper{State: "MERGED"}
	closed := page("#8 feat: guess")
	closed.Paper = &core.Paper{State: "CLOSED"}
	l := &library{docs: map[string]core.Document{"acme/shop#7": done, "acme/shop#8": closed, "abcdef0123": commit}, errs: map[string]error{}}
	runApp(t, app.App{Openers: map[core.RefKind]core.Opener{core.RefIssue: l, core.RefCommit: l}}, func(p *pane, a *agent, _ *counting) {
		s := session("a", core.Working)
		s.Last = "acme/shop#7, acme/shop#8 and abcdef0123"
		a.say(s)
		p.wait(3 * time.Second)
		for _, r := range []core.Ref{number("acme/shop#7"), number("acme/shop#8"), {Kind: core.RefCommit, Name: "abcdef0123"}} {
			p.tap(openA)
			p.wait(time.Second)
			p.tap(openThis(r))
			p.wait(2 * time.Second)
			p.key("h")
			p.wait(time.Second)
		}
		p.shows("✓ #7 ", "fix: count again", "merged\n", "· #8 ", "feat: guess\n", "· abcdef012 ", "Weigh every parcel\n")
	})
}
