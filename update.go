package main

import (
	"context"
	"fmt"
	"runtime/debug"
	"strings"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/github"
	"github.com/breferrari/lens/internal/release"
	"github.com/breferrari/lens/internal/update"
)

// origin is where this program comes from, and whom it trusts for a new one.
type origin struct {
	build *debug.BuildInfo // what Go wrote into it, or nil
	keys  []release.Key    // nil means the ones that are built in. Only a test has others
}

// source is the repository that this program was built from, and its version. ok is false if it does not know them, because
// then no release can be compared with it.
func (o origin) source() (repo string, this release.Build, ok bool) {
	if o.build == nil {
		return "", this, false
	}
	this, known := release.ReadBuild(o.build.Main.Version)
	repo, there := strings.CutPrefix(o.build.Main.Path, "github.com/")
	return repo, this, known && there
}

// newer looks for a release that is newer than this program. It is nil if that cannot be told.
func newer(from origin, hub github.Client) func(context.Context) (core.Update, error) {
	repo, this, ok := from.source()
	if !ok {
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
		return core.Update{Version: r.Version, Made: r.Made, This: this.String()}, nil
	}
}

// install puts a release from the same repository in the place of this program. It is nil when newer is.
func install(from origin, hub github.Client, self string) func(context.Context, core.Update) (core.Installed, error) {
	repo, _, ok := from.source()
	if !ok {
		return nil
	}
	return func(ctx context.Context, u core.Update) (core.Installed, error) {
		r, err := update.Install(ctx, u.Version, update.Options{
			Program: self,
			Running: from.build.Main.Version,
			Made:    u.Made,
			Download: func(ctx context.Context, version, dir string, names []string) error {
				return hub.Download(ctx, repo, version, dir, names)
			},
			Keys: from.keys,
		})
		return core.Installed(r), err
	}
}
