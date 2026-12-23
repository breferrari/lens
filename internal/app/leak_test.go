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
	"strconv"
	"strings"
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
	"github.com/breferrari/lens/internal/tty"
	"github.com/breferrari/lens/internal/world"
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
	for g := range strings.SplitSeq(string(b[:runtime.Stack(b, true)]), "\n\n") {
		if _, by, ok := strings.Cut(g, "created by "); ok && strings.HasPrefix(by, "github.com/breferrari/lens/internal/") && !strings.HasPrefix(by, "github.com/breferrari/lens/internal/app_test.") {
			out = append(out, g)
		}
	}
	return out
}

// Lens runs all day, so what it starts has to end. This does everything that can be done in it, with its real parts.
// It is not parallel, because it looks at all that runs.
func TestNothingIsLeftRunning(t *testing.T) {
	w, err := world.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	// The first session names a folder with one file in it, and a script stands in for bat.
	said, err := filepath.Glob(filepath.Join(w.Home, ".claude/projects/*shop-api/*.jsonl"))
	if err != nil || len(said) != 1 {
		t.Fatalf("found %q, %v", said, err)
	}
	bat := filepath.Join(w.Home, "bat")
	for file, text := range map[string]string{
		said[0]: `{"type":"assistant","message":{"content":[{"type":"text","text":"See parts.d for more."}]}}` + "\n",
		filepath.Join(w.Home, "dev/shop-api/parts.d/a.ts"): "export const a = 1\n",
		bat: "#!/bin/sh\ncat\n",
	} {
		if err := errors.Join(os.MkdirAll(filepath.Dir(file), 0o700), os.WriteFile(file, []byte(text), 0o700)); err != nil {
			t.Fatal(err)
		}
	}
	synctest.Test(t, func(t *testing.T) {
		p := &pane{t: t, events: make(chan tty.Event), w: 50, h: 20}
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		ended := make(chan error, 1)
		go func() {
			ended <- app.App{
				Terminal: rex.Terminal{Command: filepath.Join(w.Bin, rextest.Name), Env: w.Env()},
				Agent:    claude.Agent{Dir: filepath.Join(w.Home, ".claude")},
				Openers:  map[core.RefKind]core.Opener{core.RefFile: reader.Files{Home: w.Home, Bat: bat}},
				Pane:     p,
			}.Run(ctx)
		}()

		done := map[screen.ActionKind]bool{}
		tap := func(list ...screen.ActionKind) {
			t.Helper()
			for _, k := range list {
				time.Sleep(3 * time.Second) // past the last move, and past a look
				var at *screen.Tap
				for _, a := range p.now().Taps {
					if a.Do.Kind == k {
						at = &a
						break
					}
				}
				if at == nil {
					t.Fatalf("nothing on the screen does %q:\n%s", k, p.now())
				}
				p.send(tty.Event{Kind: tty.Press, X: at.X, Y: at.Y}, tty.Event{Kind: tty.Release, X: at.X, Y: at.Y})
				done[k] = true
			}
		}
		// A new kind of screen goes in here: open it and leave it again.
		tap(screen.PageDown, screen.PageUp, screen.OpenSession, screen.GoBack, screen.GoNext, screen.GoHome,
			screen.FillWindow, screen.ToggleFollow)
		tap(screen.OpenSession, screen.OpenRef)
		p.shows("parts.d/", "a.ts")
		tap(screen.OpenRef)
		p.shows("export const a")
		tap(screen.GoBack, screen.GoBack, screen.GoHome)
		for !strings.Contains(p.now().String(), "opened earlier") {
			tap(screen.PageDown)
		}
		tap(screen.OpenEarlier, screen.GoBack)
		for !strings.Contains(p.now().String(), "Quit Lens") { // how long Home is changes with what is on it
			tap(screen.PageDown)
		}
		tap(screen.Quit)
		for _, k := range kinds(t) {
			if !done[k] {
				t.Errorf("this test never does %q", k)
			}
		}
		if err := <-ended; err != nil {
			t.Error(err)
		}
		for _, g := range left() {
			t.Errorf("still running:\n%s", g)
		}
	})
}
