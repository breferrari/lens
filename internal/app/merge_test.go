package app_test

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/claude"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/rex/rextest"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/world"
)

const whatIsLeft = "What is left before #42 can merge? Short answer."

// one is a GitHub with one pull request, in a repository to which some of the sessions belong.
type one struct {
	mu   sync.Mutex
	pull core.Pull
	in   []string // the names of their folders
}

func (o *one) set(stage core.Stage, state string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.pull.Stage, o.pull.State = stage, state
}

func (o *one) now() core.Pull {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.pull
}

func (o *one) repositories(_ context.Context, folders []string) ([]core.Repo, error) {
	r := core.Repo{Dir: "/shop/.git", Name: "shop"}
	for _, f := range folders {
		if slices.Contains(o.in, filepath.Base(f)) {
			r.Folders = append(r.Folders, f)
		}
	}
	return []core.Repo{r}, nil
}

func (o *one) pulls(context.Context, core.Repo) ([]core.Pull, error) {
	return []core.Pull{o.now()}, nil
}

func (o *one) Open(_ context.Context, r core.Ref, _ []string) (core.Document, error) {
	q := o.now()
	return core.Document{Ref: r, Title: "#42 " + q.Title, Sub: "acme/shop pull request", Pull: &q, Text: []core.Paragraph{{Spans: []core.Span{{Text: "It keeps the cart."}}}}}, nil
}

// merging opens the page of a pull request in the invented world. storefront is what the test wants, and shop-api rests.
func merging(t *testing.T, kind world.Kind, in []string, test func(p *pane, w *world.World, o *one)) {
	t.Helper()
	w, err := world.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	for name, k := range map[string]world.Kind{"storefront": kind, "shop-api": world.RealRest} {
		if err := w.Show(name, k); err != nil {
			t.Fatal(err)
		}
	}
	o := &one{in: in, pull: pull("acme/shop", 42, core.Ready, "can be merged")}
	synctest.Test(t, func(t *testing.T) {
		p := &pane{t: t, w: 50, h: 40}
		ctx, stop := context.WithCancel(t.Context())
		ended := make(chan error, 1)
		go func() {
			ended <- app.App{
				Terminal:     silent{rex.Terminal{Command: filepath.Join(w.Bin, rextest.Name), Env: w.Env()}},
				Agent:        claude.New(filepath.Join(w.Home, ".claude")),
				Openers:      map[core.RefKind]core.Opener{core.RefIssue: o},
				Repositories: o.repositories, Pulls: o.pulls,
				Options: p.options(), Still: true, Home: w.Home,
			}.Run(ctx)
		}()
		time.Sleep(3 * time.Second)
		p.tap(screen.Action{Kind: screen.OpenRef, Ref: o.pull.Ref})
		time.Sleep(time.Second)
		test(p, w, o)
		stop()
		if err := <-ended; err != nil {
			t.Error(err)
		}
	})
}

func all(w *world.World) string {
	return typed(w) + w.Program("shop-api").Typed() + w.Program("docs-site").Typed()
}

func (p *pane) action(kind screen.ActionKind, answer, session string) screen.Action {
	p.t.Helper()
	for _, b := range p.now().Taps {
		if b.Do.Kind == kind && b.Do.Answer == answer && b.Do.Session == session {
			return b.Do
		}
	}
	p.t.Fatalf("nothing does %q %q in %q:\n%s", kind, answer, session, p.now())
	return screen.Action{}
}

// Invariant 4: the button that sends names the pull request by its number, and the session. Invariant 3: two taps.
func TestInvariant4MergeNamesNumberAndSession(t *testing.T) {
	t.Parallel()
	merging(t, world.RealRest, []string{"storefront"}, func(p *pane, w *world.World, _ *one) {
		p.shows("Merge #42", "What's left?", "Go to pane")
		p.tap(p.button(screen.Choose, "Merge #42."))
		p.shows("Merge #42", "types: Merge #42.", "Merge #42 in storefront")
		time.Sleep(3 * time.Second)
		if got := all(w); got != "" {
			t.Errorf("one tap typed %q", got)
		}
		p.tap(p.action(screen.Confirm, "Merge #42.", asker))
		time.Sleep(3 * time.Second)
		if got := typed(w); got != "Merge #42.\r" || all(w) != got {
			t.Errorf("typed %q there, and %q in all", got, all(w))
		}
		p.shows("sent")
	})
	merging(t, world.RealRest, []string{"storefront"}, func(p *pane, w *world.World, _ *one) {
		p.key("2")
		time.Sleep(time.Second)
		p.shows("types: What is left before #42 can merge?\n  Short answer.", "Send it to storefront") // whole, at phone width
		p.key("enter")
		time.Sleep(3 * time.Second)
		if got := typed(w); got != whatIsLeft+"\r" {
			t.Errorf("typed %q", got)
		}
	})
}

func TestWithTwoSessionsTheUserChooses(t *testing.T) {
	t.Parallel()
	merging(t, world.RealRest, []string{"storefront", "shop-api"}, func(p *pane, w *world.World, _ *one) {
		p.shows("Go to pane")
		if p.has(screen.Choose) {
			t.Fatalf("a session was chosen by Lens:\n%s", p.now())
		}
		p.tap(p.button(screen.Which, "Merge #42."))
		p.shows("choose the session", "○ shop-api", "○ storefront", "~/dev/storefront")
		if p.has(screen.Confirm) {
			t.Error("it can be sent without a session")
		}
		p.tap(screen.Action{Kind: screen.GoBack}) // out of the list, not out of the page
		p.shows("It keeps the cart.", "What's left?")
		time.Sleep(time.Second)

		p.tap(p.button(screen.Which, "Merge #42."))
		time.Sleep(time.Second)
		p.tap(p.action(screen.Choose, "Merge #42.", "shop-api-0000"))
		p.tap(screen.Action{Kind: screen.GoBack})
		time.Sleep(time.Second)
		p.tap(p.button(screen.Which, whatIsLeft))
		time.Sleep(time.Second)
		p.tap(p.action(screen.Choose, whatIsLeft, "shop-api-0000"))
		p.shows("types: What is left before #42 can merge?\n  Short answer.") // nothing of the tile above is in it
		p.tap(screen.Action{Kind: screen.GoBack})
		time.Sleep(time.Second)
		p.tap(p.button(screen.Which, "Merge #42."))
		time.Sleep(time.Second)
		p.tap(p.action(screen.Choose, "Merge #42.", "shop-api-0000"))
		p.shows("● shop-api", "○ storefront", "types: Merge #42.", "Merge #42 in shop-api")
		time.Sleep(time.Second)
		p.tap(p.action(screen.Choose, "Merge #42.", asker)) // or the other one
		p.shows("○ shop-api", "● storefront", "Merge #42 in storefront")
		time.Sleep(time.Second)
		p.tap(p.action(screen.Confirm, "Merge #42.", asker))
		time.Sleep(3 * time.Second)
		if got := typed(w); got != "Merge #42.\r" || all(w) != got {
			t.Errorf("typed %q there, and %q in all", got, all(w))
		}
		p.shows("sent", "What's left?")
	})
}

func TestNobodyToAskMeansNoButton(t *testing.T) {
	t.Parallel()
	merging(t, world.RealRest, nil, func(p *pane, _ *world.World, _ *one) {
		p.shows("can be merged · no session open for it")
		for _, k := range []screen.ActionKind{screen.Choose, screen.Which, screen.GoToPane} {
			if p.has(k) {
				t.Errorf("%q is there:\n%s", k, p.now())
			}
		}
	})
}

func TestOnlyWhatCanBeMergedOffersIt(t *testing.T) {
	t.Parallel()
	merging(t, world.RealRest, []string{"storefront"}, func(p *pane, w *world.World, o *one) {
		p.tap(p.button(screen.Choose, "Merge #42."))
		time.Sleep(time.Second)
		do := p.action(screen.Confirm, "Merge #42.", asker)
		o.set(core.Conflicts, "has conflicts") // the page finds out by itself
		time.Sleep(65 * time.Second)
		p.shows("#42: has conflicts", "What's left?")
		p.hides("Merge #42")
		if p.has(screen.Confirm) {
			t.Errorf("%v is still there", do)
		}
		o.set(core.Ready, "can be merged")
		time.Sleep(65 * time.Second)
		p.shows("Merge #42")
		if got := all(w); got != "" {
			t.Errorf("typed %q", got)
		}
	})
}

// Invariants 2 and 13 hold here as on the page of a session.
func TestInvariant2And13NoMergeOverADraftOrWhileItWorks(t *testing.T) {
	t.Parallel()
	merging(t, world.RealRest, []string{"storefront"}, func(p *pane, w *world.World, _ *one) {
		w.Program("storefront").Draw(strings.Repeat("─", 40) + "\n❯\u00a0hello\n" + strings.Repeat("─", 40) + "\x1b[2;8H")
		p.tap(p.button(screen.Choose, "Merge #42."))
		time.Sleep(time.Second)
		p.tap(p.action(screen.Confirm, "Merge #42.", asker))
		time.Sleep(3 * time.Second)
		p.shows("it has an unsent draft: nothing was typed")
		if got := all(w); got != "" {
			t.Errorf("typed %q", got)
		}
	})
	for kind, why := range map[world.Kind]string{world.Busy: "working: this comes back when it is at rest", world.RealQuestion: "it has a question open: answer that first"} {
		merging(t, kind, []string{"storefront"}, func(p *pane, _ *world.World, _ *one) {
			p.tap(p.button(screen.Choose, "Merge #42."))
			p.shows(why)
			if p.has(screen.Confirm) {
				t.Errorf("it can be sent:\n%s", p.now())
			}
		})
	}
}

// "What's left?" changes nothing, so it may go to a session that works. Not to one that asks: there it could be an answer.
func TestWhatIsLeftReachesASessionThatWorks(t *testing.T) {
	t.Parallel()
	merging(t, world.RealWork, []string{"storefront"}, func(p *pane, w *world.World, _ *one) {
		p.tap(p.button(screen.Choose, whatIsLeft))
		p.shows("Send it to storefront")
		time.Sleep(3 * time.Second)
		if got := all(w); got != "" {
			t.Errorf("one tap typed %q", got)
		}
		w.Program("storefront").Works() // its record changes with each step
		p.tap(p.action(screen.Confirm, whatIsLeft, asker))
		time.Sleep(3 * time.Second)
		if got := typed(w); got != whatIsLeft+"\r" || all(w) != got {
			t.Errorf("typed %q there, and %q in all", got, all(w))
		}
		p.shows("sent to")
	})
	merging(t, world.RealWork, []string{"storefront"}, func(p *pane, w *world.World, _ *one) {
		p.tap(p.button(screen.Choose, whatIsLeft))
		if err := w.Show("storefront", world.RealQuestion); err != nil {
			t.Fatal(err)
		}
		time.Sleep(3 * time.Second)
		if p.has(screen.Confirm) {
			t.Errorf("it can be sent to a session that asks:\n%s", p.now())
		}
		if got := all(w); got != "" {
			t.Errorf("typed %q", got)
		}
	})
}

// The button always names the whole session, however long its name is, or there is none.
func TestInvariant4ALongNameIsNotCut(t *testing.T) {
	t.Parallel()
	s := session("a", core.AtRest)
	s.Folder, s.PID = "/shop", 1
	q := pull("acme/shop", 12345, core.Ready, "can be merged")
	for n := 5; n < 70; n++ {
		s.Name = strings.Repeat("x", n-1) + "z"
		p := core.Picture{Repos: []core.Repo{{Folders: []string{"/shop"}, Pulls: core.Source[[]core.Pull]{Value: []core.Pull{q}}}}}
		p.Sessions.Value = core.Place([]core.Session{s}, []core.Pane{{ID: "p", PIDs: []int{1}, Records: []core.Record{{ID: "1", State: s.State, PID: 1}}}}, able{}.Abilities())
		for _, size := range [][2]int{{30, 30}, {50, 40}, {50, 16}, {104, 44}} {
			f := screen.Draw(screen.View{Picture: p, Can: able{}.Abilities(), Doc: &core.Document{Ref: q.Ref, Pull: &q}, Chosen: "Merge #12345.", For: "a"}, size[0], size[1])
			can := slices.ContainsFunc(f.Taps, func(b screen.Tap) bool { return b.Do.Kind == screen.Confirm })
			text := strings.Join(strings.Fields(f.String()), " ") // the button has more than one row if it has to
			whole := strings.Contains(strings.ReplaceAll(text, " ", ""), "Merge#12345in"+s.Name) || strings.Contains(f.String(), "in "+s.Name) && strings.Contains(f.String(), "➤ Merge #12345")
			if can != whole {
				t.Fatalf("a name of %d letters at %v: it can be sent: %v, it is whole: %v\n%s", n, size, can, whole, f)
			}
			if !can && n <= 20 && size[0] >= 50 {
				t.Errorf("a name of %d letters has no room at %v", n, size)
			}
		}
	}
}
