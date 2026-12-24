package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/breferrari/lens/internal/control"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/reader"
	"github.com/breferrari/lens/internal/rex"
)

// usage is an error of whoever typed the command, for which it ends with 2.
type usage string

func (u usage) Error() string { return "usage: " + string(u) }

const (
	howToShow = "lens show PATH [--title TEXT]"
	howToAsk  = `lens ask "QUESTION" OPTION OPTION...`
	howToRest = "lens reload or lens version, without more words"
)

// request makes what an agent wants out of the words of a command.
func request(args []string) (r core.Request, err error) {
	r.Pane = rex.Here()
	switch verb, rest := args[0], args[1:]; verb {
	case "show":
		if i := slices.Index(rest, "--title"); i >= 0 {
			if i+1 == len(rest) {
				return r, usage(howToShow)
			}
			r.Title, rest = rest[i+1], slices.Delete(slices.Clone(rest), i, i+2)
		}
		if len(rest) != 1 || rest[0] == "" {
			return r, usage(howToShow)
		}
		if r.Show, err = filepath.Abs(rest[0]); err != nil {
			return r, err
		}
		if _, err := os.Stat(r.Show); err != nil { // whoever asks for it is still there to read this
			return r, err
		}
	case "ask":
		if len(rest) < 3 {
			return r, usage(howToAsk)
		}
		r.Ask = rest[0]
		for _, text := range rest[1:] {
			o := core.Option{Text: text}
			if reader.IsPicture(text) {
				at, err := filepath.Abs(text)
				if err != nil {
					return r, err
				}
				if i, err := os.Stat(at); err == nil && i.Mode().IsRegular() { // otherwise it is a text that only ends so
					o.Picture = at
				}
			}
			r.Options = append(r.Options, o)
		}
	case "reload":
		if len(rest) > 0 {
			return r, usage(howToRest)
		}
		r.Reload = true
	default:
		return r, usage("lens, lens --debug, " + howToShow + ", " + howToAsk + ", lens reload or lens version")
	}
	if err := r.Wrong(); err != nil {
		return r, usage(err.Error())
	}
	return r, nil
}

// tell sends a request to the Lens that is running.
func tell(at string, args []string) error {
	r, err := request(args)
	if err != nil {
		return err
	}
	if err := control.Send(context.Background(), at, r); err != nil {
		return fmt.Errorf("%s: %w", args[0], err)
	}
	return nil
}

// code is what Lens ends with after an error.
func code(err error) int {
	if _, ok := errors.AsType[usage](err); ok {
		return 2
	}
	return 1
}
