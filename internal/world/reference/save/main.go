// Save makes the reference screens again: it runs the unchanged prototype in a new invented world for every
// screen, taps its way there, and saves what it drew. Run it by hand, from the root of the repository. It needs
// node, bat and magick.
//
//	go run ./internal/world/reference/save          make all screens again
//	go run ./internal/world/reference/save home     make only those with these names
//	go run ./internal/world/reference/save -check   compare with the saved files and change nothing
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/breferrari/lens/internal/world"
	"github.com/breferrari/lens/internal/world/reference"
)

func main() {
	world.StandIn()
	check := flag.Bool("check", false, "compare with the saved files and change nothing")
	flag.Parse()
	if err := run(*check, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "save:", err)
		os.Exit(1)
	}
}

func run(check bool, names []string) error {
	for _, n := range []string{"node", "git", "bat", "magick"} {
		if _, err := exec.LookPath(n); err != nil {
			return fmt.Errorf("the screens cannot be made: %w", err)
		}
	}
	prototype, err := filepath.Abs("prototype")
	if err != nil {
		return err
	}
	for _, n := range names {
		if !slices.ContainsFunc(reference.Screens, func(l reference.Listed) bool { return l.Name == n }) {
			return fmt.Errorf("no screen is called %q", n)
		}
	}
	var (
		all  sync.WaitGroup
		mu   sync.Mutex // guards errs
		errs []error
		n    int
	)
	places := make(chan struct{}, max(2, runtime.NumCPU()/2)) // each run starts dozens of commands
	for _, l := range reference.Screens {
		if len(names) > 0 && !slices.Contains(names, l.Name) {
			continue
		}
		for _, cols := range reference.Widths {
			n++
			all.Go(func() {
				places <- struct{}{}
				defer func() { <-places }()
				if err := one(check, prototype, l, cols); err != nil {
					mu.Lock()
					defer mu.Unlock()
					errs = append(errs, fmt.Errorf("%s at %d columns: %w", l.Name, cols, err))
				}
			})
		}
	}
	all.Wait()
	if errs != nil {
		return errors.Join(errs...)
	}
	if check {
		fmt.Println(n, "screens are as saved")
	} else {
		fmt.Println(n, "screens saved")
	}
	return nil
}

func one(check bool, prototype string, l reference.Listed, cols int) error {
	got, err := play(prototype, l, cols)
	if err != nil {
		return err
	}
	if check {
		want, err := reference.Load(l.Name, cols)
		if err != nil {
			return err
		}
		if d := reference.Diff(got, want); d != "" {
			return errors.New(d)
		}
		return nil
	}
	text, err := reference.Format(got)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join("internal/world/reference/testdata", fmt.Sprintf("%s-%d.txt", l.Name, cols)), []byte(text), 0o644)
}

func play(prototype string, l reference.Listed, cols int) (got reference.Screen, err error) {
	do, ok := scripts[l.Name]
	if !ok {
		return got, errors.New("nothing says how to reach it")
	}
	dir, err := os.MkdirTemp("", "lens-world-")
	if err != nil {
		return got, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	s, err := newStage(dir, prototype)
	if err != nil {
		return got, err
	}
	defer s.close()
	ctx, cancel := context.WithTimeout(context.Background(), patient)
	defer cancel()
	if do.before != nil {
		if err := do.before(ctx, s); err != nil {
			return got, err
		}
	}
	stop, err := s.run(ctx, cols, l.Rows(cols))
	if err != nil {
		return got, err
	}
	defer stop()
	for i, step := range do.then {
		if err := step(ctx, s); err != nil {
			return got, fmt.Errorf("step %d: %w", i+1, err)
		}
	}
	got = s.screen()
	if all := strings.Join(got.Lines(), "\n"); strings.Contains(all, filepath.Base(dir)) {
		return got, fmt.Errorf("the screen names a temporary folder:\n%s", all)
	}
	return got, nil
}
