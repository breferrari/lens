// Lens is a touch-first terminal pane that shows what your coding agents need from you.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/claude"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/tty"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "lens:", err)
		os.Exit(1)
	}
}

// run is the only place that names the terminal and the agent. For now it shows Home once and ends.
func run(args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("the Go version cannot do %q yet; use prototype/lens", args[0])
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	w, h, err := tty.Size(os.Stdout)
	if err != nil {
		return err
	}
	p := app.Look(context.Background(), rex.Terminal{}, claude.Agent{Dir: filepath.Join(home, ".claude")}, time.Now())
	return tty.Print(os.Stdout, screen.Home(p, w, h))
}
