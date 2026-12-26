package app_test

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/backlog"
	"github.com/breferrari/lens/internal/claude"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/git"
	"github.com/breferrari/lens/internal/github"
	"github.com/breferrari/lens/internal/reader"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/rex/rextest"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/tty"
	"github.com/breferrari/lens/internal/update"
	"github.com/breferrari/lens/internal/world"
	"github.com/breferrari/lens/internal/world/reference"
)

// kinds is every action that internal/screen names, from its source. So a new one cannot be forgotten here.
func kinds(t *testing.T) (out []screen.ActionKind) {
	t.Helper()
	files, err := filepath.Glob("../screen/*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("found no source: %v", err)
	}
	for _, f := range files {
		tree, err := parser.ParseFile(token.NewFileSet(), f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for n := range ast.Preorder(tree) {
			v, ok := n.(*ast.ValueSpec)
			if !ok {
				continue
			}
			if name, ok := v.Type.(*ast.Ident); !ok || name.Name != "ActionKind" {
				continue
			}
			for _, x := range v.Values {
				s, err := strconv.Unquote(x.(*ast.BasicLit).Value)
				if err != nil {
					t.Fatal(err)
				}
				out = append(out, screen.ActionKind(s))
			}
		}
	}
	return out
}

// left is the goroutines that Lens started and that still run.
func left() (out []string) {
	b := make([]byte, 1<<20)
	n := runtime.Stack(b, true)
	for ; n == len(b); n = runtime.Stack(b, true) { // it was cut off, and what is left behind could be in the rest
		b = make([]byte, 2*len(b))
	}
	for g := range strings.SplitSeq(string(b[:n]), "\n\n") {
		if _, by, ok := strings.Cut(g, "created by "); ok && strings.HasPrefix(by, "github.com/breferrari/lens/internal/") && !strings.HasPrefix(by, "github.com/breferrari/lens/internal/app_test.") {
			out = append(out, g)
		}
	}
	return out
}

// outside is Rex whose Events run outside the bubble of a test: a clock that is not real stands still for as long as
// something in the bubble reads from a process, and that one is read until Lens ends.
type outside struct {
	rex.Terminal
	begin chan struct{}
	stop  chan context.CancelFunc
	ended chan error
	news  atomic.Int32
	runs  atomic.Bool
}

func newOutside(t *testing.T, term rex.Terminal) *outside {
	o := &outside{Terminal: term, begin: make(chan struct{}), stop: make(chan context.CancelFunc), ended: make(chan error)}
	go func() {
		for range o.begin {
			ctx, stop := context.WithCancel(context.Background())
			o.stop <- stop
			o.runs.Store(true)
			err := o.Terminal.Events(ctx, func(core.Event) { o.news.Add(1) })
			o.runs.Store(false)
			o.ended <- err
		}
	}()
	t.Cleanup(func() { close(o.begin) })
	return o
}

func (o *outside) Events(ctx context.Context, to func(core.Event)) error {
	o.begin <- struct{}{}
	stop := <-o.stop
	for ctx.Err() == nil {
		for ; o.news.Load() > 0; o.news.Add(-1) {
			to(core.Event{Kind: core.StatusChanged})
		}
		select {
		case <-time.After(100 * time.Millisecond):
		case <-ctx.Done():
		}
	}
	stop()
	return <-o.ended
}

// Lens runs all day, so what it starts has to end. This does everything that can be done in it, with its real parts.
// It is not parallel, because it looks at all that runs.
func TestNothingIsLeftRunning(t *testing.T) { // not parallel: it looks at all that runs in this program, and may only see its own Lens
	w, err := world.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if err := w.Show("storefront", world.RealQuestion); err != nil {
		t.Fatal(err)
	}
	hash := lastCommit(t, w, "shop-api")
	// GitHub does not know the repository of most of these, so they stay chips.
	w.Program("docs-site").Draw("See #34, ada/cat#11, ada/cat#12, ada/cat#13, ada/cat#14, ada/cat#15, ada/cat#16, ada/cat#17, ada/cat#18, ada/cat#19, ada/cat#20, ada/cat#21, ada/cat#22, ada/cat#23, ada/cat#24, ada/cat#25, src/search.ts and " + hash.Name)
	// One session names a folder with one file in it, and scripts stand in for bat and magick.
	said, err := filepath.Glob(filepath.Join(w.Home, ".claude/projects/*docs-site/*.jsonl"))
	if err != nil || len(said) != 1 {
		t.Fatalf("found %q, %v", said, err)
	}
	bat, magick := filepath.Join(w.Home, "bat"), filepath.Join(w.Home, "magick")
	album := filepath.Join(w.Home, "pictures")
	for file, text := range map[string]string{
		said[0]: `{"type":"assistant","message":{"content":[{"type":"text","text":"See parts.d for more, #42, [[Guest carts]], [[how long carts are kept]] and the commit ` + hash.Name + `."}]}}` + "\n",
		filepath.Join(w.Home, "dev/docs-site/parts.d/a.ts"): "export const a = 1\n",
		bat:                                    "#!/bin/sh\ncat\n",
		magick:                                 "#!/bin/sh\ncat\n",
		filepath.Join(album, "01 Morning.png"): reference.Album()["01 Morning.png"],
	} {
		if err := errors.Join(os.MkdirAll(filepath.Dir(file), 0o700), os.WriteFile(file, []byte(text), 0o700)); err != nil {
			t.Fatal(err)
		}
	}
	files, env := reader.Files{Home: w.Home, Bat: bat, Pictures: &reader.Pictures{Magick: magick}}, w.Env()
	repos := git.Repos{Env: env, Lines: files.Code}
	hub := github.Client{Command: filepath.Join(w.Bin, "gh"), Env: env, Code: filepath.Join(w.Home, "dev"), Markdown: reader.Markdown, Distinct: repos.Distinct}
	vault := notesIn(t, w.Home, files)
	term := newOutside(t, rex.Terminal{Command: filepath.Join(w.Bin, rextest.Name), Env: w.Env()})
	synctest.Test(t, func(t *testing.T) {
		p := &pane{t: t, w: 50, h: 40}
		requests := make(chan core.Request)
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		ended := make(chan error, 1)
		pictures := reader.Album{Files: files, Dir: album}
		go func() {
			ended <- app.App{
				Terminal: term,
				Agent:    claude.Agent{Dir: filepath.Join(w.Home, ".claude")},
				Openers:  map[core.RefKind]core.Opener{core.RefFile: files, core.RefIssue: manyFiles{hub}, core.RefDiff: hub, core.RefCommit: repos, core.RefChanges: repos, core.RefPictures: pictures, core.RefNote: vault, core.RefSearch: vault},
				Pictures: pictures.Count,
				Browse:   func(context.Context, string) error { return nil },
				Requests: func(ctx context.Context, take func(core.Request) error) error {
					for {
						select {
						case r := <-requests:
							if err := take(r); err != nil {
								return err
							}
						case <-ctx.Done():
							return nil
						}
					}
				},

				Repositories: func(ctx context.Context, folders []string) ([]core.Repo, error) {
					list, err := repos.Repositories(ctx, folders)
					for i := range list {
						list[i].Folders = append(list[i].Folders, folders...) // so there is more than one session to choose from
					}
					return list, err
				},
				Trees:  repos.Trees,
				Boards: new(backlog.Reader).Boards,
				Pulls: func(ctx context.Context, r core.Repo) ([]core.Pull, error) { // more than Home shows at first
					list, err := hub.Pulls(ctx, r)
					return slices.Repeat(list, 5), err
				},
				Numbers: hub.Numbers,
				Newer:   func(context.Context) (core.Update, error) { return isOut, nil },
				Install: func(ctx context.Context, u core.Update) (core.Installed, error) { // no release has files, so it fails after gh ran
					_, err := update.Install(ctx, u.Version, update.Options{Program: bat, Running: u.This, Download: func(ctx context.Context, version, dir string, names []string) error {
						return hub.Download(ctx, "breferrari/lens", version, dir, names)
					}})
					return core.Installed{}, err
				},
				News: func(ctx context.Context, _, to string) ([]core.News, error) { // the same, so Lens says nothing of notes
					_, err := update.News(ctx, to, update.Options{Download: func(ctx context.Context, version, dir string, names []string) error {
						return hub.Download(ctx, "breferrari/lens", version, dir, names)
					}})
					return nil, err
				},
				Came:    core.Came{Version: "v0.1.0", From: "v0.0.9", Was: "v0.0.9"},
				Try:     func(context.Context) error { return nil },
				Known:   app.Known{File: files.Find, Commits: repos.Commits, Project: hub.Project, Notes: vault.Names},
				Options: p.options(), Still: true,
				PID: os.Getpid(),
			}.Run(ctx)
		}()

		done := map[screen.ActionKind]bool{}
		first := func(what string, does func(screen.Action) bool) {
			t.Helper()
			time.Sleep(3 * time.Second) // past the last move, and past a look
			for _, a := range p.now().Taps {
				if does(a.Do) {
					p.send(tty.Event{Kind: tty.Press, X: a.X, Y: a.Y}, tty.Event{Kind: tty.Release, X: a.X, Y: a.Y})
					done[a.Do.Kind] = true
					return
				}
			}
			t.Fatalf("nothing on the screen does %q:\n%s", what, p.now())
		}
		tap := func(list ...screen.ActionKind) {
			t.Helper()
			for _, k := range list {
				if key := map[screen.ActionKind]string{screen.PageUp: "page up", screen.PageDown: "page down"}[k]; key != "" { // they have no button
					time.Sleep(3 * time.Second) // as for a tap
					p.key(key)
					done[k] = true
					continue
				}
				first(string(k), func(a screen.Action) bool { return a.Kind == k })
			}
		}
		open := func(k core.RefKind) {
			t.Helper()
			first("open a "+string(k), func(a screen.Action) bool { return a.Ref.Kind == k })
		}
		// A new kind of screen goes in here: open it and leave it again.
		tap(screen.PageDown, screen.PageUp, screen.OpenSession, screen.GoBack, screen.GoNext, screen.GoHome,
			screen.FillWindow, screen.Restore, screen.ToggleFollow)
		works := func() {
			t.Helper()
			for !strings.Contains(p.now().String(), "docs-site") {
				tap(screen.PageDown)
			}
			first("open docs-site", func(a screen.Action) bool { return a.Session == "docs-site-0000" })
		}
		works()
		for !p.has(screen.OpenRef) {
			tap(screen.PageDown)
		}
		tap(screen.OpenRef)
		p.shows("parts.d/", "a.ts")
		tap(screen.OpenRef)
		p.shows("export const a")
		tap(screen.GoBack, screen.GoBack)
		open(core.RefIssue)
		p.shows("can be merged")
		tap(screen.OpenWeb)
		for !p.has(screen.AllFiles) {
			tap(screen.PageDown)
		}
		tap(screen.AllFiles)
		open(core.RefDiff)
		p.shows("after")
		tap(screen.GoBack)
		tap(screen.Which)
		p.shows("choose the session")
		tap(screen.GoBack, screen.GoBack)
		first("open a note", func(a screen.Action) bool { return a.Ref == note("Guest carts") })
		p.shows("They live in the browser.")
		tap(screen.GoBack)
		first("search the notes", func(a screen.Action) bool { return a.Ref == note("how long carts are kept") })
		p.shows("in your notes")
		tap(screen.GoBack)
		open(core.RefCommit)
		p.shows("commit in docs-site")
		tap(screen.GoBack, screen.GoHome)
		for !p.has(screen.OpenEarlier) {
			tap(screen.PageDown)
		}
		tap(screen.OpenEarlier, screen.GoBack)
		rest := func(b screen.Tap) bool { return b.Do.Kind == screen.AllMentions }
		for range 20 {
			if slices.ContainsFunc(p.now().Taps, rest) {
				break
			}
			tap(screen.PageUp)
		}
		tap(screen.AllMentions)
		p.key("h")
		for !slices.ContainsFunc(p.now().Taps, func(b screen.Tap) bool { return b.Do.Ref.Kind == core.RefTrees }) {
			tap(screen.PageDown)
		}
		open(core.RefTrees)
		p.shows(" worktrees", "Browse the files")
		open(core.RefChanges)
		p.shows("## ")
		tap(screen.GoBack, screen.GoHome)
		for !p.has(screen.OpenBoard) {
			tap(screen.PageDown)
		}
		tap(screen.OpenBoard, screen.OpenColumn)
		p.shows("from 4 worktrees", "To Do 2", "WEB-9")
		tap(screen.OpenTask, screen.GoBack, screen.GoHome)
		for !slices.ContainsFunc(p.now().Taps, func(b screen.Tap) bool { return b.Do.Ref.Kind == core.RefPictures }) {
			tap(screen.PageDown)
		}
		open(core.RefPictures)
		p.shows("Pictures", "Morning")
		tap(screen.OpenRef)
		if p.shows("~/pictures/01 Morning.png"); len(p.now().Pictures) != 1 {
			t.Error("the picture is not there")
		}
		tap(screen.GoBack, screen.GoHome)
		for !strings.Contains(p.now().String(), "WAITING ON YOU") {
			tap(screen.PageUp)
		}
		for !strings.Contains(p.now().String(), "storefront  has a question") {
			tap(screen.PageDown)
		}
		first("open a question", func(a screen.Action) bool { return a.Session == "storefront-0000" })
		tap(screen.GoToPane)
		for !p.has(screen.Choose) {
			tap(screen.PageDown)
		}
		tap(screen.Choose, screen.Confirm)
		time.Sleep(3 * time.Second) // until Lens saw what became of it
		p.shows("sent to storefront")
		if err := w.Show("storefront", world.RealRest); err != nil {
			t.Fatal(err)
		}
		time.Sleep(3 * time.Second)
		for !strings.Contains(p.now().String(), "● storefront") {
			tap(screen.PageDown)
		}
		first("open a session at rest", func(a screen.Action) bool { return a.Session == "storefront-0000" })
		tap(screen.Write, screen.GoBack, screen.GoHome)
		requests <- core.Request{Pane: w.Block("storefront"), Ask: "Which one?", Options: []core.Option{{Text: "a"}, {Text: "b"}}}
		time.Sleep(3 * time.Second)
		tap(screen.Choose, screen.TypeOnly)
		time.Sleep(3 * time.Second)
		p.shows("put in its box, not sent")
		tap(screen.GoHome)
		requests <- core.Request{Show: filepath.Join(album, "01 Morning.png"), Title: "From an agent"}
		time.Sleep(3 * time.Second)
		p.shows("From an agent")
		requests <- core.Request{Pane: w.Block("docs-site"), Ask: "Which one?", Options: []core.Option{{Text: "a"}, {Text: "b", Picture: filepath.Join(album, "01 Morning.png")}}}
		time.Sleep(3 * time.Second)
		if p.shows("docs-site asks", "01 Morning"); len(p.now().Pictures) != 1 {
			t.Error("the picture to choose is not there")
		}
		tap(screen.Choose, screen.GoBack, screen.GoHome)
		for !strings.Contains(p.now().String(), "7 more pull requests") {
			tap(screen.PageDown)
		}
		tap(screen.AllPulls)
		for !strings.Contains(p.now().String(), "is out") {
			tap(screen.PageUp)
		}
		tap(screen.HideNews)
		done[screen.ReadNews] = true // one start has only one of the two: TestAfterAnUpdateHomeSaysSoUntilItWasRead does this one
		tap(screen.ChooseUpdate, screen.InstallUpdate)
		time.Sleep(3 * time.Second)
		p.reads("The update did not work: download v0.2.0:", "release not found")
		for !strings.Contains(p.now().String(), "LENS") { // the button is beside the name
			tap(screen.PageUp)
		}
		if !term.runs.Load() {
			t.Error("nobody listens to Rex, so this test would not see it left behind")
		}
		tap(screen.Quit, screen.Stay, screen.Quit, screen.Quit)
		for _, k := range kinds(t) {
			if !done[k] {
				t.Errorf("this test never does %q", k)
			}
		}
		if err := <-ended; err != nil {
			t.Error(err)
		}
		if term.runs.Load() {
			t.Error("the command that listens to Rex still runs")
		}
		for _, g := range left() {
			t.Errorf("still running:\n%s", g)
		}
	})
}

// manyFiles gives a pull request more files than its page shows at first.
type manyFiles struct{ github.Client }

func (m manyFiles) Open(ctx context.Context, r core.Ref, folders []string) (core.Document, error) {
	d, err := m.Client.Open(ctx, r, folders)
	if d.Paper != nil {
		d.Paper.Files = slices.Repeat(d.Paper.Files, 5)
		d.Paper.AllFiles = len(d.Paper.Files)
	}
	return d, err
}
