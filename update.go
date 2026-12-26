package main

import (
	"context"
	"fmt"
	"runtime/debug"
	"strings"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/github"
	"github.com/breferrari/lens/internal/release"
)

// newer looks for a release that is newer than this program, in the repository that it was built from. It is nil if the
// program does not know its version, because then nothing can be compared.
func newer(b *debug.BuildInfo, ok bool, hub github.Client) func(context.Context) (core.Update, error) {
	if !ok {
		return nil
	}
	this, known := release.ReadBuild(b.Main.Version)
	repo, there := strings.CutPrefix(b.Main.Path, "github.com/")
	if !known || !there {
		return nil
	}
	return func(ctx context.Context) (core.Update, error) {
		r, err := hub.Newest(ctx, repo)
		if err != nil || r.Version == "" {
			return core.Update{}, err
		}
		older, err := this.OlderThan(r.Version, r.Made)
		if err != nil {
			return core.Update{}, fmt.Errorf("the newest release: %w", err)
		}
		if !older {
			return core.Update{}, nil
		}
		return core.Update{Version: r.Version, This: this.String()}, nil
	}
}
