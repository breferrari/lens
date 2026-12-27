package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	"github.com/breferrari/lens/internal/record"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/whole"
)

// lockVar hands the lock of the control socket to the version that takes over. It is not a setting.
const lockVar = "LENS_LOCK"

// built says which version this program is, and what it runs in, for the log.
func built(b *debug.BuildInfo, ok bool) []record.Fact {
	version, commit := "unknown", "unknown"
	if ok {
		version = b.Main.Version
		for _, s := range b.Settings {
			if s.Key == "vcs.revision" {
				commit = s.Value
			}
		}
	}
	return append([]record.Fact{record.Version("lens", version), record.Version("commit", commit)}, rex.About()...)
}

// version says which Lens this is. A new one is asked for it before it takes over, to see whether it starts at all.
func version(more []string) error {
	if len(more) > 0 {
		return usage(howToRest)
	}
	v := "unknown"
	if b, ok := debug.ReadBuildInfo(); ok {
		v = b.Main.Version
	}
	_, err := fmt.Println("lens", v)
	return err
}

// try starts the program that is installed now, only to ask for its version.
func try(ctx context.Context, self string) error {
	ctx, end := context.WithTimeout(ctx, 30*time.Second) // the system checks a new program at its first start
	defer end()
	c := exec.CommandContext(ctx, self, "version")
	_, said, err := whole.Output(c, 0, 0)
	switch line, _, _ := strings.Cut(strings.TrimSpace(string(said)), "\n"); {
	case err == nil:
		return nil
	case ctx.Err() != nil:
		return errors.New("it did not answer in time")
	case line != "":
		return errors.New(line)
	}
	return err
}

// replace turns this process into the program that is installed now, in the same pane and with the same settings. After an
// update it says which version was here before. It returns only if that fails.
func replace(self, kept, before string) error {
	env := append(os.Environ(), lockVar+"="+kept)
	if before != "" {
		env = append(env, updatedVar+"="+before)
	}
	return syscall.Exec(self, os.Args, env)
}
