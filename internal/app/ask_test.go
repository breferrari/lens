package app_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/claude"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/reader"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/rex/rextest"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/terminaltest"
	"github.com/breferrari/lens/internal/world"
	"github.com/breferrari/lens/internal/world/reference"
)

const welcome = "2. Welcome, come in"

// agentAsks runs Lens on Home. send is what "lens ask" and "lens show" do.
func agentAsks(t *testing.T, kind world.Kind, test func(p *pane, w *world.World, send func(core.Request))) {
	t.Helper()
	if err := withTry(t, kind, nil, test); err != nil {
		t.Error(err)
	}
}

// withTry gives what Lens ended with. try is what tries the installed version.
func withTry(t *testing.T, kind world.Kind, try func(context.Context) error, test func(p *pane, w *world.World, send func(core.Request))) (ended error) {
	t.Helper()
	w, err := world.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if err := w.Show("storefront", kind); err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		p := &pane{t: t, w: 50, h: 40}
		ctx, stop := context.WithCancel(t.Context())
		end, sent := make(chan error, 1), make(chan core.Request)
		go func() {
			end <- app.App{
				Try:      try,
				Terminal: silent{rex.Terminal{Command: filepath.Join(w.Bin, rextest.Name), Env: w.Env()}},
				Agent:    claude.New(filepath.Join(w.Home, ".claude")),
				Openers:  map[core.RefKind]core.Opener{core.RefFile: reader.Files{Home: w.Home, Bat: "/nowhere", Pictures: &reader.Pictures{}}},
				Requests: func(ctx context.Context, take func(core.Request) error) error {
					for {
						select {
						case r := <-sent:
							if err := take(r); err != nil {
								return err
							}
						case <-ctx.Done():
							return nil
						}
					}
				},
				Options: p.options(), Still: true, Home: w.Home,
			}.Run(ctx)
		}()
		time.Sleep(3 * time.Second)
		test(p, w, func(r core.Request) {
			sent <- r
			time.Sleep(time.Second) // past the move
		})
		stop()
		ended = <-end
	})
	return ended
}

func sign(w *world.World) core.Request {
	return core.Request{Pane: w.Block("storefront"), Ask: "Which sign should we use?", Options: []core.Option{
		{Text: "Open"}, {Text: "Welcome,\n come in"}, {Text: "A long answer that says a lot more than would fit on one line of a narrow pane"},
	}}
}

func TestAnAgentGetsItsAnswerAfterTwoTaps(t *testing.T) {
	t.Parallel()
	agentAsks(t, world.RealRest, func(p *pane, w *world.World, send func(core.Request)) {
		send(sign(w))
		p.shows("Which sign should we use?", "storefront  has a question", "pick one, then send it", "○ Open", "○ Welcome, come in", "would fit on one line of a narrow pane")
		p.tap(p.button(screen.Choose, welcome))
		p.shows("● Welcome, come in", "types: "+welcome, "Put in box", "Send it")
		time.Sleep(3 * time.Second)
		if got := all(w); got != "" {
			t.Errorf("one tap typed %q", got)
		}
		p.tap(p.button(screen.Confirm, welcome))
		time.Sleep(3 * time.Second)
		if got := typed(w); got != welcome+"\r" || all(w) != got {
			t.Errorf("typed %q there, and %q in all", got, all(w))
		}
		p.shows("sent", "● Welcome, come in", "Follow")

		// It has its answer, so there is no second one.
		p.tap(p.button(screen.Choose, "1. Open"))
		p.shows("it has your answer", "○ Open")
		if p.has(screen.Confirm) {
			t.Error("a second answer can be sent")
		}
	})
	agentAsks(t, world.RealRest, func(p *pane, w *world.World, send func(core.Request)) {
		send(sign(w))
		p.key("2")
		time.Sleep(time.Second)
		p.tap(p.button(screen.TypeOnly, welcome))
		time.Sleep(3 * time.Second)
		if got := typed(w); got != welcome {
			t.Errorf("typed %q, want it without Enter", got)
		}
		p.shows("put in its box, not sent")
	})
}

// Invariant 13: an agent asks in the middle of its work, and gets the answer once that is over.
func TestInvariant13AnAnswerWaitsForTheEndOfTheWork(t *testing.T) {
	t.Parallel()
	agentAsks(t, world.Busy, func(p *pane, w *world.World, send func(core.Request)) {
		send(sign(w))
		p.tap(p.button(screen.Choose, welcome))
		p.shows("● Welcome, come in", "still working: it can be sent after that")
		p.key("enter")
		if p.has(screen.Confirm) || p.has(screen.TypeOnly) {
			t.Errorf("it can be sent:\n%s", p.now())
		}
		if err := w.Show("storefront", world.RealRest); err != nil {
			t.Fatal(err)
		}
		time.Sleep(30 * time.Second)
		p.shows("● Welcome, come in", "types: "+welcome)
		if got := all(w); got != "" {
			t.Errorf("%q was sent by itself", got)
		}
		p.tap(p.button(screen.Confirm, welcome))
		time.Sleep(3 * time.Second)
		if got := typed(w); got != welcome+"\r" {
			t.Errorf("typed %q", got)
		}
	})
}

// Invariants 2 and 3: never over a draft, and only into the pane that asked.
func TestInvariant2And3AnAnswerGoesNowhereElse(t *testing.T) {
	t.Parallel()
	agentAsks(t, world.RealRest, func(p *pane, w *world.World, send func(core.Request)) {
		send(sign(w))
		w.Program("storefront").Draw(strings.Repeat("─", 40) + "\n❯\u00a0hello\n" + strings.Repeat("─", 40) + "\x1b[2;8H")
		p.tap(p.button(screen.Choose, welcome))
		time.Sleep(time.Second)
		p.tap(p.button(screen.Confirm, welcome))
		time.Sleep(3 * time.Second)
		p.shows("it has an unsent draft: nothing was typed", "○ Welcome")
		if got := all(w); got != "" {
			t.Errorf("typed %q", got)
		}
	})
	for _, from := range []string{"", "block:nobody"} {
		agentAsks(t, world.RealRest, func(p *pane, w *world.World, send func(core.Request)) {
			r := sign(w)
			r.Pane = from
			send(r)
			p.shows("an agent  has a question")
			p.tap(p.button(screen.Choose, welcome))
			p.shows("the session that asked is not there")
			if p.has(screen.Confirm) {
				t.Errorf("it can be sent to %q:\n%s", from, p.now())
			}
		})
	}
}

// FR-028: neither show nor ask replaces a question that is being answered.
func TestAQuestionIsNeverReplaced(t *testing.T) {
	t.Parallel()
	file := func(t *testing.T, w *world.World) core.Request {
		t.Helper()
		at := filepath.Join(w.Home, "news.md")
		if err := os.WriteFile(at, []byte("Fresh from the agent.\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		return core.Request{Pane: w.Block("storefront"), Show: at, Title: "The news"}
	}
	agentAsks(t, world.RealQuestion, func(p *pane, w *world.World, send func(core.Request)) {
		p.tap(screen.Action{Kind: screen.OpenSession, Session: asker})
		time.Sleep(time.Second)
		p.tap(p.button(screen.Choose, "2"))
		time.Sleep(time.Second)
		send(file(t, w))
		p.shows("What should the empty cart show?", "● Their last order", "storefront shows something: it waits on Home")
		p.has(screen.Confirm)
		p.key("h")
		p.now()
		for !strings.Contains(p.now().String(), "The news") {
			p.key("page down")
		}
		p.shows("waits for you")
		time.Sleep(time.Second)
		p.tap(p.find1("The news"))
		time.Sleep(time.Second)
		p.shows("The news", "Fresh from the agent.")
	})
	agentAsks(t, world.RealRest, func(p *pane, w *world.World, send func(core.Request)) {
		send(sign(w))
		send(file(t, w))
		p.shows("Which sign should we use?", "it waits on Home")
		p.tap(p.button(screen.Choose, welcome))
		time.Sleep(time.Second)
		other := sign(w)
		other.Ask = "Another one?"
		send(other)
		p.shows("Which sign should we use?", "● Welcome", "types: "+welcome) // the words stay, whatever comes
		p.shows("storefront asks something: it waits on Home")

		p.key("h")
		p.now()
		time.Sleep(time.Second)
		send(file(t, w)) // on Home nothing is in the way
		p.shows("The news", "Fresh from the agent.")
		if err := os.Remove(filepath.Join(w.Home, "news.md")); err != nil {
			t.Fatal(err)
		}
		p.key("h")
		p.now()
		send(core.Request{Show: filepath.Join(w.Home, "news.md")})
		p.shows("news.md", "Could not be opened")
	})
}

// find1 is the entry of Home with a title.
func (p *pane) find1(title string) screen.Action {
	p.t.Helper()
	f := p.now()
	rows := strings.Split(f.String(), "\n")
	for _, b := range f.Taps {
		for y := b.Y; y < b.Y+b.H && y < len(rows); y++ {
			if b.Do.Kind == screen.OpenEarlier && strings.Contains(rows[y], title) {
				return b.Do
			}
		}
	}
	p.t.Fatalf("%q is not there:\n%s", title, f)
	return screen.Action{}
}

// Invariant 5: what an agent asks or shows is only text.
func TestInvariant5AQuestionActsOnNothing(t *testing.T) {
	t.Parallel()
	const bad = "a\x1b[2J\x1b]52;c;aGk=\x07b\u202ec\r\nd"
	agentAsks(t, world.RealRest, func(p *pane, w *world.World, send func(core.Request)) {
		send(core.Request{Pane: w.Block("storefront"), Ask: bad, Options: []core.Option{{Text: bad}, {Text: "/" + bad}, {Text: bad, Picture: "/nowhere/" + bad + ".png"}}})
		send(core.Request{Show: "/nowhere/" + bad, Title: bad})
		for range 2 {
			for _, row := range p.now().Rows {
				for _, c := range row {
					if c.Text != core.Readable(c.Text) {
						t.Fatalf("a cell holds %q", c.Text)
					}
				}
			}
			for _, b := range p.now().Taps {
				if b.Do.Answer != core.Readable(b.Do.Answer) || strings.ContainsAny(b.Do.Answer, "\r\n") {
					t.Errorf("a tap would type %q", b.Do.Answer)
				}
			}
			p.key("h")
			p.now()
		}
	})
}

func TestQuestionsLookLikeThePrototype(t *testing.T) {
	t.Parallel()
	home, files := shelf(t, false)
	pictures := core.Request{Ask: "Which picture fits best?"}
	var shown []screen.Shown
	for _, name := range []string{"01 Morning.png", "03 Evening.png", "05 Sea.png"} {
		at := filepath.Join(home, "pictures", name)
		d, err := files.Open(t.Context(), core.Ref{Kind: core.RefFile, Name: at}, nil)
		if err != nil || d.Image == nil {
			t.Fatal(d, err)
		}
		pictures.Options = append(pictures.Options, core.Option{Text: name, Picture: at})
		shown = append(shown, screen.Shown{Image: d.Image})
	}
	text := core.Request{Ask: "Which sign should we use?", Options: []core.Option{{Text: "Open"}, {Text: "Welcome, come in"}, {Text: "A long answer that says a lot more than would fit on one line of a narrow pane"}}}
	for name, c := range map[string]struct {
		r                core.Request
		chosen, answered string
	}{
		"ask-text": {r: text}, "ask-text-chosen": {r: text, chosen: welcome}, "ask-text-sent": {r: text, answered: welcome},
		"ask-pictures": {r: pictures}, "ask-pictures-chosen": {r: pictures, chosen: "2. 03 Evening"},
	} {
		for _, w := range reference.Widths {
			h := 0
			for _, l := range reference.Screens {
				if l.Name == name {
					h = l.Rows(w)
				}
			}
			s := shown
			if len(c.r.Options[0].Picture) == 0 {
				s = make([]screen.Shown, 3)
			}
			f := drawn(screen.View{Ask: &screen.Ask{Request: c.r, Pictures: s, Answered: c.answered}, Chosen: c.chosen, Can: able{}.Abilities(), CellW: cellW, CellH: cellH}, w, h)
			leave := []reference.Area{{Row: 2, Col: 1, Rows: 1, Cols: w}, {Row: below(h, w).Row - 1, Col: 1, Rows: 1, Cols: w}} // who asks, and the words
			if w == 50 && len(c.r.Options[0].Picture) == 0 {
				leave = append(leave, reference.Area{Row: 17, Col: 1, Rows: 3, Cols: w}) // the long answer is there whole
			}
			check(t, name, f, leave...)
		}
	}
}

// closing is a terminal whose list and answers a test sets, one list for each time that Lens asks.
type closing struct {
	terminaltest.Plain
	mu    sync.Mutex
	lists []listed // the last one stays
	read  core.Text
	fails error // of Read
}

type listed struct {
	panes []core.Pane
	err   error
	takes time.Duration
}

func (c *closing) Panes(ctx context.Context) ([]core.Pane, error) {
	c.mu.Lock()
	now := c.lists[0]
	if len(c.lists) > 1 {
		c.lists = c.lists[1:]
	}
	c.mu.Unlock()
	select {
	case <-time.After(now.takes):
		return now.panes, now.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (c *closing) Read(context.Context, []core.PaneID) ([]core.Text, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return []core.Text{c.read}, c.fails
}

// Invariant 7: Lens ends for another start only if it was in a pane, two lists do not have that any more, and the terminal
// says that it is gone. When in doubt it stays.
func TestInvariant7OnlyALensWhosePaneIsGoneEnds(t *testing.T) {
	t.Parallel()
	var (
		mine    = core.Pane{ID: "mine", PIDs: []int{7, 99}, Label: "Shop"}
		other   = core.Pane{ID: "other", PIDs: []int{8}}
		there   = listed{panes: []core.Pane{other, mine}}
		missing = listed{panes: []core.Pane{other}}
		gone    = core.Text{Err: core.ErrGone}
		at      = core.Elsewhere{Pane: "mine", Label: "Shop"}
		broken  = errors.New("made up")
	)
	for name, c := range map[string]struct {
		before listed
		lists  []listed
		read   core.Text
		fails  error
		want   error // nil means that it ends
	}{
		"closed":                         {there, []listed{missing}, gone, nil, nil},
		"in its pane":                    {there, []listed{there}, gone, nil, at},
		"missing in the first list only": {there, []listed{missing, there}, gone, nil, at},
		"the first list fails":           {there, []listed{{err: broken}, missing}, gone, nil, core.Elsewhere{}},
		"the second list fails":          {there, []listed{missing, {err: broken}}, gone, nil, core.Elsewhere{}},
		"the first list is empty":        {there, []listed{{}, missing}, gone, nil, core.Elsewhere{}},
		"the second list is empty":       {there, []listed{missing, {}}, gone, nil, core.Elsewhere{}},
		"its pane has a text":            {there, []listed{missing}, core.Text{Text: "hello"}, nil, core.Elsewhere{}},
		"its pane has another error":     {there, []listed{missing}, core.Text{Err: broken}, nil, core.Elsewhere{}},
		"its pane cannot be read":        {there, []listed{missing}, gone, broken, core.Elsewhere{}},
		"it never knew its pane":         {missing, []listed{missing}, gone, nil, core.Elsewhere{}},
		"it finds its pane only now":     {missing, []listed{there}, gone, nil, at},
		"the terminal hangs":             {there, []listed{{panes: missing.panes, takes: time.Hour}}, gone, nil, core.Elsewhere{}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				p, term := &pane{t: t, w: 50, h: 40}, &closing{lists: []listed{c.before}}
				ctx, stop := context.WithCancel(t.Context())
				defer stop()
				ended, says := make(chan error, 1), make(chan error, 1)
				var took time.Duration
				go func() {
					ended <- app.App{Terminal: term, Agent: &agent{}, Options: p.options(), PID: 99, Still: true,
						Requests: func(ctx context.Context, take func(core.Request) error) error {
							time.Sleep(time.Second)
							term.mu.Lock()
							term.lists, term.read, term.fails = c.lists, c.read, c.fails
							term.mu.Unlock()
							began := time.Now()
							err := take(core.Request{Start: true})
							took = time.Since(began)
							says <- err
							<-ctx.Done()
							return nil
						},
					}.Run(ctx)
				}()
				if err := <-says; !errors.Is(err, c.want) {
					t.Errorf("it says %#v, want %#v", err, c.want)
				}
				if took > 7*time.Second {
					t.Errorf("it took %v, and the other one waits for 10 s", took)
				}
				time.Sleep(time.Second)
				select {
				case err := <-ended:
					if c.want != nil || err != nil {
						t.Errorf("it ended with %v", err)
					}
				default:
					if c.want == nil {
						t.Error("it did not end")
					}
					stop()
					if err := <-ended; err != nil {
						t.Error(err)
					}
				}
			})
		})
	}
}
