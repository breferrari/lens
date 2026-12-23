// Lens is a touch-first terminal pane that shows what your coding agents need from you.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/claude"
	"github.com/breferrari/lens/internal/control"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/git"
	"github.com/breferrari/lens/internal/github"
	"github.com/breferrari/lens/internal/reader"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/tty"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "lens:", err)
		os.Exit(1)
	}
}

// run is the only place that names the terminal and the agent, and that reads settings.
func run(args []string) (err error) {
	if len(args) > 0 {
		return fmt.Errorf("the Go version cannot do %q yet; use prototype/lens", args[0])
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	at := os.Getenv("LENS_SOCK")
	if at == "" {
		if at, err = control.Path(); err != nil {
			return fmt.Errorf("find a place for the control socket: %w", err)
		}
	}
	socket, err := control.Own(at)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, socket.Close()) }()

	code := os.Getenv("LENS_CODE")
	if code == "" {
		code = filepath.Join(home, "dev")
	}
	files := reader.Files{Home: home}
	repos := git.Repos{Lines: files.Code}
	return show(app.App{
		Terminal: rex.Terminal{Dry: os.Getenv("LENS_DRY")},
		Agent:    claude.Agent{Dir: filepath.Join(home, ".claude")},
		Openers: map[core.RefKind]core.Opener{
			core.RefFile:   files,
			core.RefIssue:  github.Client{Code: code, Markdown: reader.Markdown, Distinct: repos.Distinct},
			core.RefCommit: repos,
		},
		Folders: []string{os.Getenv("LENS_NOTES"), code},
	})
}

// show runs Lens in this pane and gives the pane back, however it ends.
func show(a app.App) (err error) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	resized := make(chan os.Signal, 1)
	signal.Notify(resized, syscall.SIGWINCH)
	defer signal.Stop(resized)

	pane, err := tty.Open(os.Stdin, os.Stdout)
	if err != nil {
		return err
	}
	defer func() { // also after a crash, so that its text can be read and the pane can be used
		if e := pane.Close(); ctx.Err() == nil { // if Lens was told to end, the pane may be gone already
			err = errors.Join(err, e)
		}
	}()
	a.Pane, a.Resized, a.PID = pane, resized, os.Getpid()
	return a.Run(ctx)
}
