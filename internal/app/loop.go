package app

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/record"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/tty"
)

const (
	settle   = 350 * time.Millisecond // how long a finger may still be on its way to what was there before
	again    = 2 * time.Second        // between looks at the sessions
	allPane  = 20 * time.Second       // between looks at the terminal when no session changed
	gap      = 500 * time.Millisecond // the least between two looks at the terminal, however much it tells
	relisten = 10 * time.Second       // before listening to the terminal again after that failed twice
	hears    = 12 * time.Second       // listening for so long means that the terminal is there: Rex gives up after 10
	retree   = 30 * time.Second       // between looks at the worktrees
	repull   = 60 * time.Second       // between looks at the pull requests
	repast   = 10 * time.Minute       // between looks at the pull requests that are not open any more
	reroom   = time.Hour              // between measures of the room that a worktree takes
	renewer  = 10 * time.Minute       // between looks for a newer release
	unnewer  = 10 * time.Minute       // the same after one that failed: not sooner, because the normal wait is short
	recount  = 30 * time.Second       // between looks into the folder of pictures
	lost     = 10 * time.Second       // a finger that is silent for so long was lifted where nobody saw it
	keep     = 60                     // pages to go back to
)

// App is Lens in its pane.
type App struct {
	Terminal core.Terminal
	Agent    core.Agent
	Options  []tea.ProgramOption                // for Bubble Tea: where the keys come from
	Still    bool                               // nothing moves, so that a test sees what comes of a tap at once
	Openers  map[core.RefKind]core.Opener       // what opens each kind of thing that a text or a list names
	Pictures func(context.Context) (int, error) // counts those in the folder of pictures; nil if there is none
	// Requests hands over what agents send, until the context ends; nil if they cannot.
	// Try starts the installed version once and ends it, to see whether it can start. nil means that Lens cannot restart.
	Try      func(context.Context) error
	Note     string // to say at the start
	Failed   string // why the last update did not work, for its tile, if Lens starts again after one
	Requests func(ctx context.Context, take func(core.Request) error) error
	// Repositories tells which repository each folder belongs to. Pulls gives the open pull requests of one, and Trees its
	// worktrees. nil if nobody can.
	Repositories func(ctx context.Context, folders []string) ([]core.Repo, error)
	Pulls        func(context.Context, core.Repo) ([]core.Pull, error)
	Trees        func(context.Context, core.Repo) ([]core.Tree, error)
	// Numbers gives what GitHub says about these numbers and commits of a repository: one question for all. nil if nobody can.
	Numbers func(context.Context, core.Lookup) (core.Told, error)
	// Stands tells how the worktrees that are in the Repo stand to its server, Past gives the old pull requests of those
	// that nobody uses any more, and Room is what a folder takes on the disk. nil if nobody can.
	Stands func(context.Context, core.Repo) (core.Stands, error)
	Past   func(context.Context, core.Repo) ([]core.Past, error)
	Room   func(ctx context.Context, folder string) (int64, error)
	// Boards reads the tasks of the projects in a ground. nil if nobody can.
	Boards func(context.Context, core.Ground) ([]core.Board, error)
	// Edit makes a change to a task, and its error says why not in words for the user. Edits says whether there is a program
	// for that. nil if nobody can.
	Edit  func(context.Context, core.Edit) error
	Edits func() bool
	// Newer looks for a release that is newer than this Lens, and gives none if there is none. nil if that cannot be told.
	Newer func(context.Context) (core.Update, error)
	// Install puts a release in the place of this Lens, and says where the old one is. If it fails, nothing changed, and its
	// error says why in words for the user. It is called only after two taps, and never twice at once. nil if nobody can.
	Install func(context.Context, core.Update) (core.Installed, error)
	// News reads what the releases after a version say, up to another one, the newest first. from is a version as Go wrote it
	// into a Lens, or "" for this one. An error means that there is nothing that can be trusted. nil if nobody can.
	News     func(ctx context.Context, from, to string) ([]core.News, error)
	Came     core.Came                                               // the update that started this Lens, if one did
	Known    Known                                                   // what tells whether something is there that another pane names
	Watch    string                                                  // the session of the terminal whose panes are read; "" means the one Lens is in
	Folders  []string                                                // where a name is looked for after the folders of the panes
	Markdown func(string) []core.Paragraph                           // draws what a session said; nil means as plain text
	Home     string                                                  // the home folder, to shorten names
	PID      int                                                     // of Lens, to know its own pane
	Log      *record.Log                                             // what Lens decides is written there, once it is started; nil means nowhere
	About    []record.Fact                                           // what ran where, for the first line
	Record   bool                                                    // start it when Lens starts
	Device   func(context.Context, core.PaneID) (core.Device, error) // which app shows Lens; nil if nobody knows
	Browse   func(context.Context, string) error                     // shows an address in the browser; nil if nobody can
	Now      func() time.Time                                        // what the screens call now; nil means the clock
}

// finger is one that is down.
type finger struct {
	y0, y   int
	do      *screen.Tap // what it is on, or nil
	tooSoon bool
	drag    bool
	at      time.Time // last seen
}

// old is a frame that something has moved on from.
type old struct {
	frame *screen.Frame
	until time.Time
}

// loop is all the state there is. Only the goroutine of Run touches it.
type loop struct {
	App
	can      core.Abilities
	view     screen.View
	pages    []visit
	earlier  []*page // for Home, the newest first
	opened   int     // pages so far, for their numbers
	opening  opening
	at       int // the open page, or the one that Next opens from Home
	home     bool
	homeTop  int
	frame    *screen.Frame
	before   []old
	down     *finger
	later    []func() // what came while a finger was down
	found    Found
	looking  bool
	full     time.Time // when the terminal was asked last
	news     bool      // something changed since then
	soon     bool      // it is going to look at the news, which came too early
	quit     bool
	ended    error // what Run gives back
	w, h     int
	counted  time.Time            // when the pictures were counted last
	counts   bool                 // it is being done
	next     time.Time            // when to look for a newer release again
	newest   bool                 // it is being done
	pulled   time.Time            // when the pull requests were asked for last
	asked    time.Time            // and the repositories
	asking   int                  // how much of that still runs
	hub      int                  // how many questions about pull requests are not answered yet
	past     map[string]pastAsked // by the Dir of the repository
	measures bool                 // the room of a worktree is being measured
	chosen   *choice
	which    *string // set while the user chooses a session: what to say to it, or "" to go there
	said     said
	named    mentions
	looked   lookups
	tasked   tasked
	heard    heard
	tries    int                // to listen to the terminal
	picked   *core.Edit         // what the first tap on a line of a task marked
	editing  *core.Edit         // what is being changed
	sending  bool               // an answer is on its way
	stepping string             // the session whose dialog a step is going on in
	steps    int                // that were done in a dialog with several questions
	gave     map[string]answers // what was chosen in it here, by the id of the session
	writing  *writing
	drafts   map[string]screen.Field // what was written and not sent, by what it is for
	update   updating
	brought  brought
	trying   bool        // the installed version is being tried
	reload   bool        // it can start, and does when nothing is being sent
	placed   core.PaneID // the pane that Lens was in when the terminal had it in its list last
	room     bool        // the terminal has it no more, and another Lens wants to start
	start    func(func(context.Context) func())
	tell     func(tea.Msg) // from beside the loop
	drawn    tty.Pictures
	motion   motion
	logs     logs
}

// ErrReload is how Run ends when the installed version is to take its place.
var ErrReload = errors.New("start again")

// Updated is ErrReload after an update.
type Updated struct {
	Version string // the one that is installed now
	Back    string // how to go back, in words for the user
}

func (Updated) Error() string { return ErrReload.Error() }

// Is makes it one of them.
func (Updated) Is(err error) bool { return err == ErrReload }

// done is what is to happen when something beside the loop has ended.
type done func()

// Run shows Lens until the user quits, the context ends, or the pane is gone. Bubble Tea has the terminal and calls the
// loop with one message at a time, in the order they came.
func (a App) Run(ctx context.Context) error {
	ctx, stop := context.WithCancel(ctx)
	var running sync.WaitGroup
	l := &loop{App: a, can: a.Terminal.Abilities(), home: true, looked: newLookups()}
	defer func() { // after everything else has ended, so that the last calls have their lines
		if !errors.Is(l.ended, ErrReload) { // whoever restarts it writes that
			l.Log.Stop("the end of Lens")
		}
	}()
	defer running.Wait()
	defer stop()

	l.view.Note, l.view.Beat, l.view.Moves = a.Note, 1, !a.Still
	l.update.why = a.Failed
	l.brought.came = a.Came.Version != ""
	if l.Now == nil {
		l.Now = time.Now
	}
	p := tea.NewProgram(l, append([]tea.ProgramOption{tea.WithContext(ctx), tea.WithoutSignalHandler()}, a.Options...)...)
	l.tell = p.Send
	if l.Log != nil {
		l.Log.Broken = func(err error) {
			p.Send(done(func() { l.view.Note = "nothing is recorded any more: " + err.Error() }))
		}
	}
	l.start = func(work func(context.Context) func()) {
		running.Go(func() { p.Send(done(guard(ctx, work))) })
	}
	if _, err := p.Run(); err != nil && (ctx.Err() == nil || errors.Is(err, tea.ErrProgramPanic)) {
		return err
	}
	return l.ended
}

// Init starts what goes on beside the loop.
func (l *loop) Init() tea.Cmd {
	l.view.Follow = l.can.Why(core.Follow) == ""
	if l.view.Follow || l.can.Why(core.Status) == "" {
		l.listen(0)
	}
	l.serve()
	l.look()
	l.count()
	l.releases()
	l.learn()
	l.tick()
	l.keepMoving()
	return tea.RequestImageSupport
}

// tick comes back after a while. A timer of Bubble Tea would outlive Lens.
func (l *loop) tick() { l.after(again, l.regular) }

// regular is what Lens does all the time.
func (l *loop) regular() {
	l.tick()
	if l.down != nil && time.Since(l.down.at) > lost {
		l.lift()
	}
	l.look()
	l.device()
	l.count()
	l.releases()
	l.learn()
	l.repos()
	l.tasks()
	l.reread()
	l.mentioned()
}

// Update takes one message. Nothing that comes after the end is looked at: it could be an Enter.
func (l *loop) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if l.quit {
		return l, nil
	}
	defer l.jot()
	defer l.fell()
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		first := l.w == 0
		if l.w, l.h = m.Width, m.Height; first && l.Record { // not before, because its first line has the size
			l.record()
		}
		l.device()
	case tea.ColorProfileMsg:
		l.logs.colours = depths[m.Profile.String()]
		l.view.Few = l.logs.colours != "16 million" && l.logs.colours != "256"
	case tea.ImageSupportMsg:
		l.view.CellW, l.view.CellH = m.CellWidth, m.CellHeight
		if m.Protocol == tea.ImageProtocolHalfBlocks { // too coarse for an icon
			l.view.CellW, l.view.CellH = 0, 0
		}
	case done:
		m()
	case core.Request:
		l.calmly(func() { l.take(m) })
	case core.Event:
		l.view.Deaf = ""
		switch panes, own := l.places(); {
		case m.Kind == core.LayoutChanged && !slices.ContainsFunc(panes, func(p core.Pane) bool { return p.ID == own && p.Group == m.Group }):
			// whether Lens is zoomed is only told in its own session
		case m.Kind == core.StatusChanged, m.Kind == core.LayoutChanged:
			l.news = true
			l.catchUp()
		default:
			l.calmly(func() { l.follow(m) })
		}
	case tty.Event:
		l.input(m)
	default:
		for _, e := range tty.Events(msg) {
			if !l.quit {
				l.input(e)
			}
		}
	}
	if l.reload && !l.sending && l.editing == nil && l.writing == nil && !l.quit {
		if l.quit, l.ended = true, ErrReload; l.update.back != "" {
			l.ended = Updated{l.update.version, l.update.back}
		}
	}
	if l.room && !l.sending && l.editing == nil { // without a pane nobody can finish what they write
		l.quit = true
	}
	if l.quit {
		return l, tea.Quit
	}
	if l.w > 0 {
		l.comeIn() // before it is decided whether anything moves
	}
	l.keepMoving()
	return l, nil
}

// View draws what is open. A tap is matched with the frame that was drawn last.
func (l *loop) View() tea.View {
	defer l.fell()
	if l.w > 0 && l.h > 0 && !l.quit {
		l.draw()
	}
	if l.frame == nil {
		return tea.NewView("")
	}
	return l.drawn.View(l.frame)
}

// Frame is what was drawn last.
func (l *loop) Frame() *screen.Frame { return l.frame }

// fell writes a crash down, and lets it go on: Bubble Tea gives the pane back and says what it was.
func (l *loop) fell() {
	if r := recover(); r != nil {
		c := record.Fell(r)
		l.Log.Add("crash", c.Facts()...)
		panic(r)
	}
}

// guard turns a crash beside the loop into one inside it, where the pane is given back first.
func guard(ctx context.Context, work func(context.Context) func()) (done func()) {
	defer func() {
		if r := recover(); r != nil {
			c := record.Fell(r)
			done = func() { panic(c) }
		}
	}()
	return work(ctx)
}

// look asks what changed, one look at a time.
func (l *loop) look() {
	if l.looking {
		return
	}
	l.looking, l.view.Reading = true, l.view.Beat
	l.found.Open = l.openDialog()
	steps := l.steps
	last, all := l.found, l.news || time.Since(l.full) >= allPane
	if all {
		l.full, l.news = time.Now(), false
	}
	l.start(func(ctx context.Context) func() {
		found := Look(ctx, l.Terminal, l.Agent, last, all)
		return func() {
			found = l.newer(found, steps)
			l.looking, l.view.Reading, l.found = false, 0, found
			l.calmly(func() {
				Update(&l.view.Picture, found, l.can, l.PID, l.Now())
				if own := l.view.Picture.Own; own != "" {
					l.placed = own
					l.room = l.room && !all // closing it was undone. Without a new list this says nothing
				}
				l.recheck()
				l.saw()
			})
			l.repos()
			l.tasks()
			l.mentioned()
			l.catchUp()
		}
	})
}

// catchUp looks at what the terminal told, at once if the last look was not just now. A look that still runs comes back
// here when it ends.
func (l *loop) catchUp() {
	switch wait := gap - time.Since(l.full); {
	case !l.news:
	case wait > 0 && l.soon:
	case wait > 0:
		l.soon = true
		l.after(wait, func() {
			l.soon = false
			l.catchUp()
		})
	default:
		l.look()
	}
}

// listen lets the terminal say what happens. Without that Lens still looks every 2 seconds, but it hears of no copy. So
// it says when it does not listen, but not for one break: the first try after that comes soon. failed is how many tries
// failed since it heard anything.
func (l *loop) listen(failed int) {
	l.tries++
	try, began := l.tries, time.Now()
	l.start(func(ctx context.Context) func() {
		err := l.Terminal.Events(ctx, func(e core.Event) { l.tell(e) })
		held := time.Since(began) >= hears
		return func() {
			wait := relisten
			if failed++; held || failed == 1 {
				failed, wait = 1, again
			} else if err != nil {
				l.view.Deaf = err.Error()
			}
			l.after(wait, func() {
				l.listen(failed)
				l.news = true // nobody told what changed in between
				l.catchUp()
			})
		}
	})
	if failed > 0 {
		l.after(hears, func() {
			if l.tries == try {
				l.view.Deaf = ""
			}
		})
	}
}

// after does something later, unless Lens has ended by then.
func (l *loop) after(wait time.Duration, do func()) {
	l.start(func(ctx context.Context) func() {
		select {
		case <-time.After(wait):
		case <-ctx.Done():
		}
		return do
	})
}

// count asks how many pictures there are, while Home can be seen. It only reads a folder and starts no command.
func (l *loop) count() {
	if l.Pictures == nil || l.counts || !l.home || !l.counted.IsZero() && time.Since(l.counted) < recount {
		return
	}
	l.counts, l.counted = true, time.Now()
	l.start(func(ctx context.Context) func() {
		ctx, end := context.WithTimeout(ctx, patience)
		defer end()
		n, err := l.Pictures(ctx)
		if err != nil {
			err = errors.New(why(err))
		}
		return func() {
			l.counts = false
			l.calmly(func() { l.view.Picture.Pictures.Set(n, err, l.Now()) })
		}
	})
}

// releases looks for a newer release, when Lens starts and then seldom, while Home can be seen. It downloads nothing.
func (l *loop) releases() {
	if l.Newer == nil || l.newest || !l.home || l.update.doing != "" || time.Now().Before(l.next) {
		return
	}
	l.newest = true
	l.start(func(ctx context.Context) func() {
		ctx, end := context.WithTimeout(ctx, patience)
		defer end()
		u, err := l.Newer(ctx)
		if err != nil {
			err = errors.New(why(err))
		}
		return func() {
			l.newest, l.next = false, time.Now().Add(renewer)
			if err != nil {
				l.next = time.Now().Add(unnewer)
			}
			l.calmly(func() {
				if l.update.doing == "" { // the tile is about the one that is on its way
					l.view.Picture.Update.Set(u, err, l.Now())
				}
				l.learn()
			})
		}
	})
}

// calmly changes what is shown, but not under a finger.
func (l *loop) calmly(change func()) {
	if l.down != nil {
		l.later = append(l.later, change)
		return
	}
	change()
}

func (l *loop) lift() {
	l.down = nil
	for _, f := range l.later {
		f()
	}
	l.later = nil
}

func (l *loop) draw() {
	v := &l.view
	l.forgetsUpdate()
	v.Update = l.showUpdate()
	l.showNews()
	v.Can, v.Back, v.Next = l.can, !l.home || v.Update.Chosen != "" || v.News != nil, len(l.pages) > 0
	if !l.home {
		v.Next = l.at < len(l.pages)-1
	}
	l.show()
	v.Home, v.Chosen, v.For, v.Which, v.Sending = l.Home, "", "", l.which, l.sending
	v.NotYet = ""
	l.forgets()
	v.Marked, v.Editing, v.Replies = core.Edit{}, core.Edit{}, nil
	if l.picked != nil {
		v.Marked = *l.picked
	}
	if l.editing != nil {
		v.Editing = *l.editing
	}
	_, v.Records = l.Log.On()
	if l.chosen != nil {
		v.Chosen, v.For = l.chosen.key, l.chosen.session
		if v.Ask != nil {
			v.NotYet = l.unready(v.Ask, l.chosen.session)
		}
	}
	v.Elsewhere, v.OtherNotes = nil, nil
	if s, there := v.Picture.Session(v.Session); there {
		v.Elsewhere, v.OtherNotes = l.elsewhere(s, v.Picture.Prompts[s.ID])
	}
	v.Writing, v.Answers = nil, nil
	if w := l.writing; w != nil {
		if v.Writing, v.NotYet = &w.text, l.unwritten(w); w.prompt != nil {
			v.Answers = w.prompt
		}
		v.Replies = w.replies
	}
	f := screen.Draw(*v, l.w, l.h)
	l.shown(f.Scroll, f.Above)
	now := time.Now()
	l.before = slices.DeleteFunc(l.before, func(o old) bool { return !now.Before(o.until) })
	if l.frame != nil && !slices.Equal(l.frame.Taps, f.Taps) {
		l.before = append(l.before, old{l.frame, now.Add(settle)})
	}
	l.frame = f
}

func (l *loop) scroll() *int {
	if l.home && l.brought.page != nil {
		return &l.brought.page.scroll
	}
	if l.home {
		return &l.homeTop
	}
	return &l.pages[l.at].scroll
}

// tooSoon says whether a tap may be meant for what was there a moment ago. The bar stays in its place,
// so there only a button that became another one counts.
func (l *loop) tooSoon(x, y int) bool {
	now, at := time.Now(), l.frame.At(x, y)
	for _, o := range l.before {
		if !now.Before(o.until) {
			continue
		}
		was := o.frame.At(x, y)
		if at != nil && at.Bar && o.frame.H == l.frame.H && o.frame.W == l.frame.W {
			if was != nil && was.Do != at.Do || was == nil && at.Do.Kind == screen.InstallUpdate { // its page has just come
				return true
			}
		} else if !slices.Equal(content(o.frame), content(l.frame)) || o.frame.H != l.frame.H || o.frame.W != l.frame.W {
			return true
		}
	}
	return false
}

func content(f *screen.Frame) []screen.Tap {
	return slices.DeleteFunc(slices.Clone(f.Taps), func(t screen.Tap) bool { return t.Bar })
}

func (l *loop) input(e tty.Event) {
	if l.view.Quitting && e.Kind != tty.Press && e.Kind != tty.Release {
		if e.Kind == tty.Key {
			at := l.where()
			l.logs.last = nil
			l.asksToQuit(e.Name)
			l.pressed(e.Name, at)
		}
		return
	}
	switch e.Kind {
	case tty.Press:
		l.lift()
		l.down = &finger{y0: e.Y, y: e.Y, do: l.frame.At(e.X, e.Y), tooSoon: l.tooSoon(e.X, e.Y), at: time.Now()}
	case tty.Drag:
		if d := l.down; d != nil {
			d.at = time.Now()
			d.drag = d.drag || max(e.Y-d.y0, d.y0-e.Y) > 1
			if d.drag {
				*l.scroll() += d.y - e.Y
				d.y = e.Y
			}
		}
	case tty.Release:
		d := l.down
		if d == nil {
			return
		}
		l.down = nil
		defer l.lift() // the tap was meant for what was there before that
		switch {
		case d.drag:
			l.Log.Add("tap", record.Is("what", "scroll"), l.where())
		case d.tooSoon:
			l.Log.Add("tap", record.Is("what", "nothing"), l.where(), record.Is("why", "the page moved just then"), record.Count("x", e.X), record.Count("y", e.Y))
			l.view.Note, l.logs.note = "the list moved just then, tap again", ""
		case d.do != nil:
			l.Log.Add("tap", append(l.did(d.do.Do, l.where()), record.Count("x", e.X), record.Count("y", e.Y))...)
			l.do(d.do.Do)
		default:
			l.Log.Add("tap", record.Is("what", "nothing"), l.where(), record.Count("x", e.X), record.Count("y", e.Y))
		}
	case tty.Wheel:
		*l.scroll() += e.By
	case tty.Key:
		if l.writing != nil {
			l.Log.Add("key", record.Is("what", "writing"), l.where())
			l.edit(e.Name)
			return
		}
		at := l.where()
		l.logs.last = nil
		l.key(e.Name)
		l.pressed(e.Name, at)
	case tty.Paste: // anywhere else it could hold a "1" and an Enter
		l.Log.Add("key", record.Is("what", "paste"), l.where())
		l.paste(e.Name)
	}
}

func (l *loop) key(name string) {
	switch name {
	case "enter":
		l.press(func(a screen.Action) bool { return a.Kind == screen.Confirm || a.Kind == screen.InstallUpdate })
	case "h":
		l.do(screen.Action{Kind: screen.GoHome})
	case "left", "backspace":
		l.do(screen.Action{Kind: screen.GoBack})
	case "right":
		l.do(screen.Action{Kind: screen.GoNext})
	case "page up":
		l.do(screen.Action{Kind: screen.PageUp})
	case "page down", "space":
		l.do(screen.Action{Kind: screen.PageDown})
	case "w":
		l.press(func(a screen.Action) bool { return a.Kind == screen.Write })
	case "p":
		l.do(screen.Action{Kind: screen.ToggleFollow})
	case "q":
		l.do(screen.Action{Kind: screen.Quit})
	case "ctrl-c":
		l.quit = true
	case "up", "k":
		*l.scroll() -= l.frame.Step
	case "down", "j":
		*l.scroll() += l.frame.Step
	default:
		if name >= "1" && name <= "9" && len(name) == 1 {
			n := int(name[0] - '0')
			if !l.press(func(a screen.Action) bool {
				if l.question() != nil { // by its own number, because not all of them may be on the screen
					return a.Kind == screen.Choose && strings.HasPrefix(a.Answer, name+". ")
				}
				if a.Edit != (core.Edit{}) { // the lines of a task have places of their own
					return false
				}
				if a.Kind == screen.Choose && a.Prompt == "" || a.Kind == screen.Which { // a message has no key of its own, so they are counted
					n--
					return n == 0
				}
				return (a.Kind == screen.Choose || a.Kind == screen.Write) && a.Answer == name
			}) {
				l.entry(int(name[0] - '1'))
			}
		}
	}
}

func (l *loop) do(a screen.Action) {
	l.logs.last, l.logs.note = &a, "" // the same sentence again is news then
	l.view.Note = ""
	switch a.Kind {
	case screen.OpenSession:
		l.leave()
		l.open(l.session(a.Session))
	case screen.Choose:
		if a.Edit != (core.Edit{}) {
			l.mark(a.Edit)
			return
		}
		l.choose(a)
	case screen.Write:
		if a.Edit != (core.Edit{}) {
			l.answers(a.Edit)
			return
		}
		l.write(a)
	case screen.Confirm, screen.TypeOnly:
		if a.Edit != (core.Edit{}) {
			l.edits(a.Edit)
			return
		}
		if l.writing != nil {
			l.sendWritten(a)
			return
		}
		l.confirm(a)
	case screen.ChooseUpdate:
		l.chooseUpdate(a.Version)
	case screen.InstallUpdate:
		l.installUpdate(a.Version)
	case screen.ReadNews:
		l.readNews()
	case screen.HideNews:
		l.brought.came = false
	case screen.Which:
		if !l.sending {
			l.which = &a.Answer
		}
	case screen.GoToPane:
		if !l.sending {
			l.which = nil
		}
		l.goToPane(a.Session)
	case screen.OpenRef, screen.OpenBoard, screen.OpenTask:
		l.leave()
		l.read(a.Ref)
	case screen.OpenEarlier:
		l.leave()
		l.again(a.Page)
	case screen.OpenColumn:
		if l.board() != "" && l.pages[l.at].column != a.Page {
			l.pages[l.at].column, l.pages[l.at].scroll = a.Page, 0
		}
	case screen.GoHome:
		l.leave()
		l.home, l.homeTop, l.view.AllPulls, l.view.AllMentions = true, 0, false, false
	case screen.AllMentions:
		l.view.AllMentions = true
	case screen.AllPulls:
		l.view.AllPulls = true
	case screen.AllFiles:
		l.pages[l.at].files = true
	case screen.OpenWeb:
		l.browse()
	case screen.GoBack:
		if l.writing != nil {
			l.putAway()
			return
		}
		if l.which != nil && !l.sending {
			l.which, l.chosen = nil, nil
			return
		}
		if l.update.chosen != "" || l.home && l.brought.page != nil {
			l.update.chosen, l.brought.page = "", nil
			return
		}
		l.leave()
		if !l.home && l.at > 0 && !l.pages[l.at].entry {
			l.at--
			l.motion.back = true
		} else {
			l.home = true
		}
		l.refresh()
	case screen.GoNext:
		l.leave()
		if l.home {
			l.home = len(l.pages) == 0
		} else if l.at < len(l.pages)-1 {
			l.at++
		}
		l.refresh()
	case screen.PageUp:
		*l.scroll() -= l.frame.Back
	case screen.PageDown:
		*l.scroll() += l.frame.Page
	case screen.FillWindow, screen.Restore:
		l.zoom(a.Kind == screen.FillWindow)
	case screen.ToggleFollow:
		l.toggleFollow()
	case screen.Quit: // the first time it asks
		if !l.view.Quitting {
			l.view.Quitting, l.view.QuitAt = true, l.view.Beat
			return
		}
		l.quit = true
	case screen.Stay:
		l.view.Quitting = false
	}
}

const resized = time.Second // the longest that a terminal takes to give a pane its new size

// zoom fills the window with Lens, or restores the layout. What the button says next comes from the terminal.
func (l *loop) zoom(on bool) {
	own, name := l.view.Picture.Own, "Restore: "
	if on {
		name = "Zoom: "
	}
	if why := l.can.Why(core.Zoom); why != "" {
		l.view.Note = name + why
		return
	}
	if own == "" {
		l.view.Note = name + "Lens cannot tell which pane it is in."
		return
	}
	w, h := l.w, l.h
	l.start(func(ctx context.Context) func() {
		err := l.Terminal.Zoom(ctx, own, on)
		return func() {
			if err != nil {
				l.view.Note = name + err.Error()
				return
			}
			l.news = true // not every terminal tells it
			l.catchUp()
			l.after(resized, func() { // the new size comes by itself, a little later
				if l.w == w && l.h == h {
					l.view.Note = name + "this pane is as large as before"
				}
			})
		}
	})
}
