// Lens is a touch-first terminal pane that shows what your coding agents need from you.
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/backlog"
	"github.com/breferrari/lens/internal/claude"
	"github.com/breferrari/lens/internal/control"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/git"
	"github.com/breferrari/lens/internal/github"
	"github.com/breferrari/lens/internal/notes"
	"github.com/breferrari/lens/internal/reader"
	"github.com/breferrari/lens/internal/record"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/tty"
)

func main() {
	b, _ := debug.ReadBuildInfo()
	runOrExit(os.Args[1:], origin{build: b})
}

func runOrExit(args []string, from origin) {
	if err := run(args, from); err != nil {
		fmt.Fprintln(os.Stderr, "lens:", err)
		os.Exit(code(err))
	}
}

// run is the only place that names the terminal and the agent, with lens, and that reads settings.
func run(args []string, from origin) (err error) {
	if len(args) > 0 && args[0] == "version" {
		return version(args[1:])
	}
	at := os.Getenv("LENS_SOCK")
	if at == "" {
		if at, err = control.Path(); err != nil {
			return fmt.Errorf("find a place for the control socket: %w", err)
		}
	}
	debug := len(args) == 1 && args[0] == "--debug"
	if len(args) > 0 && !debug {
		return tell(at, args)
	}
	self, err := os.Executable() // before anything is installed over it
	if err != nil {
		return fmt.Errorf("find the program of Lens: %w", err)
	}
	a, err := lens(self, from)
	if err != nil {
		return err
	}
	a.Record = debug
	kept, note := os.Getenv(lockVar), ""
	a.Came = came(from, os.Getenv(updatedVar))
	if err := errors.Join(os.Unsetenv(lockVar), os.Unsetenv(updatedVar)); err != nil { // they are for this start only
		return err
	}
	for {
		socket, err := control.Again(at, kept)
		if errors.Is(err, control.ErrRunning) && kept == "" {
			if socket, err = control.Instead(at); err != nil {
				return thither(a, err)
			}
		}
		if err != nil {
			return err
		}
		a.Requests, a.Note = socket.Serve, note
		ended := show(a)
		if !errors.Is(ended, app.ErrReload) {
			return errors.Join(ended, socket.Close())
		}
		a.Log.Stop("lens reload") // the next one is started with --debug too
		if kept, err = socket.Keep(); err != nil {
			return err
		}
		u, updated := errors.AsType[app.Updated](ended)
		var before string
		if updated {
			before = from.build.Main.Version
		}
		note, a.Came = "could not restart: "+replace(self, kept, before).Error(), core.Came{}
		if updated { // its tile keeps that, and a note is gone after a tap
			a.Failed, note = u.Version+" is installed, but it "+note+". This is still the old one. "+u.Back, ""
		}
	}
}

// lens puts the parts together.
func lens(self string, from origin) (a app.App, err error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return a, err
	}

	projects := os.Getenv("LENS_CODE")
	if projects == "" {
		projects = filepath.Join(home, "dev")
	}
	if projects, err = filepath.Abs(projects); err != nil {
		return a, fmt.Errorf("find the folder of projects: %w", err)
	}
	files := reader.Files{Home: home, Pictures: &reader.Pictures{}}
	album, err := pictures(files)
	if err != nil {
		return a, err
	}
	repos := git.Repos{Home: home, Lines: files.Code}
	hub := github.Client{Code: projects, Markdown: reader.Markdown, Distinct: repos.Distinct, Lines: files.Code}
	vault := notes.Folder{Dir: os.Getenv("LENS_NOTES"), Index: os.Getenv("LENS_QMD_INDEX"), Files: files}
	if vault.Dir != "" {
		if vault.Dir, err = filepath.Abs(vault.Dir); err != nil {
			return a, fmt.Errorf("find the folder of notes: %w", err)
		}
	}
	log := &record.Log{Dir: record.Dir(home)}
	terminal := rex.Terminal{Dry: os.Getenv("LENS_DRY"), Log: log}
	return app.App{
		Home:     home,
		Markdown: reader.Markdown,
		Terminal: terminal,
		Log:      log,
		About:    built(from.build, from.build != nil),
		Device:   terminal.Device,
		Agent:    claude.New(filepath.Join(home, ".claude")),
		Openers: map[core.RefKind]core.Opener{
			core.RefFile:     files,
			core.RefIssue:    hub,
			core.RefDiff:     hub,
			core.RefCommit:   repos,
			core.RefChanges:  repos,
			core.RefPictures: album,
			core.RefNote:     vault,
			core.RefSearch:   vault,
		},
		Browse: func(ctx context.Context, address string) error {
			return exec.CommandContext(ctx, "open", address).Run()
		},
		Pictures: album.Count,
		Known:    app.Known{File: files.Find, Commits: repos.Commits, Project: hub.Project, Notes: vault.Names},
		Watch:    os.Getenv("LENS_WATCH"),
		Try:      func(ctx context.Context) error { return try(ctx, self) },
		Folders:  []string{vault.Dir, projects},

		Repositories: repos.Repositories,
		Pulls:        hub.Pulls,
		Numbers:      hub.Numbers,
		Newer:        newer(from, hub),
		Install:      install(from, hub, self),
		News:         news(from, hub),
		Trees:        repos.Trees,
		Stands:       (&git.Stander{Repos: repos}).Stands,
		Past:         hub.Past,
		Room:         reader.Room,
		Boards:       new(backlog.Reader).Boards,
		Edit:         backlog.Command{}.Edit,
		Edits:        backlog.Command{}.There,
	}, nil
}

// pictures finds the folder of pictures: the one from the settings, or the one beside Lens.
func pictures(files reader.Files) (a reader.Album, err error) {
	a = reader.Album{Files: files, Dir: os.Getenv("LENS_PICTURES")}
	if a.Dir != "" {
		if a.Dir, err = filepath.Abs(a.Dir); err != nil {
			return a, fmt.Errorf("find the folder of pictures: %w", err)
		}
		return a, nil
	}
	a.Unset = true
	self, err := os.Executable()
	if err == nil {
		self, err = filepath.EvalSymlinks(self) // an installed program is often a link
	}
	if err != nil {
		return a, fmt.Errorf("find the folder of Lens: %w", err)
	}
	a.Dir = filepath.Join(filepath.Dir(self), "pictures")
	return a, nil
}

// show runs Lens in this pane and gives the pane back, however it ends.
func show(a app.App) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	for _, f := range []*os.File{os.Stdin, os.Stdout} {
		if err := tty.Check(f); err != nil {
			return fmt.Errorf("lens needs a terminal: %w", err)
		}
	}
	a.Options, a.PID = []tea.ProgramOption{tea.WithInput(tty.Input(os.Stdin, stop))}, os.Getpid()
	return a.Run(ctx)
}

// thither offers to go to the Lens that is running, if it is known where that is and where this one is: the terminal shows
// that pane in the app that shows this one. The error is why there is no second one.
func thither(a app.App, err error) error {
	at, ok := errors.AsType[core.Elsewhere](err)
	if !ok || at.Pane == "" || a.Terminal.Abilities().Why(core.Focus) != "" || tty.Check(os.Stdin) != nil || tty.Check(os.Stdout) != nil {
		return err
	}
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	panes, _ := a.Terminal.Panes(ctx) // without a list this pane is not known, which is all that counts here
	own := core.PaneOf(os.Getpid(), panes)
	if own == "" {
		return err
	}
	in := "another pane"
	if at.Label != "" {
		in = fmt.Sprintf("“%s”", at.Label)
	}
	fmt.Printf("Lens is already running in %s.\nPress Enter to go there, or Ctrl-C to stay.\n", in)
	if said, wrong := bufio.NewReader(os.Stdin).ReadString('\n'); wrong != nil || strings.TrimSpace(said) != "" {
		return err
	}
	ctx, stop = context.WithTimeout(context.Background(), 10*time.Second) // the user may have waited long
	defer stop()
	return a.Terminal.Focus(ctx, own, at.Pane)
}
