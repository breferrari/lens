package main

import (
	"path/filepath"
	"runtime/debug"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/github"
)

// From the version in the program to what Home is told, with the invented GitHub.
func TestWhatThisLensIsToldAboutReleases(t *testing.T) {
	t.Parallel()
	w := made(t)
	hub := github.Client{Command: filepath.Join(w.Bin, "gh"), Env: w.Env()}
	about := func(version string) *debug.BuildInfo {
		return &debug.BuildInfo{Main: debug.Module{Path: "github.com/breferrari/lens", Version: version}}
	}
	says := func(version string, want core.Update) {
		t.Helper()
		if got, err := newer(about(version), true, hub)(t.Context()); err != nil || got != want {
			t.Errorf("%s: got %+v, %v, want %+v", version, got, err, want)
		}
	}
	says("v0.1.0", core.Update{}) // no release at all
	if err := w.Release("v0.2.0", time.Date(2026, 1, 3, 12, 0, 0, 0, time.UTC), nil); err != nil {
		t.Fatal(err)
	}
	says("v0.1.0", core.Update{Version: "v0.2.0", This: "v0.1.0"})
	says("v0.2.0", core.Update{})
	says("v0.1.1-0.20260102120000-0123456789ab", core.Update{Version: "v0.2.0", This: "built from the source"})
	says("v0.0.0-20260104120000-0123456789ab", core.Update{})
	says("v0.2.1-0.20260104120000-0123456789ab+dirty", core.Update{})

	if err := w.Release("nightly", time.Now(), nil); err != nil {
		t.Fatal(err)
	}
	if got, err := newer(about("v0.1.0"), true, hub)(t.Context()); err == nil || got != (core.Update{}) {
		t.Errorf("a release without a version: got %+v, %v", got, err)
	}

	// A program that does not know its version, or whose source is elsewhere, asks nobody.
	other := about("v0.1.0")
	other.Main.Path = "example.com/lens"
	for name, b := range map[string]*debug.BuildInfo{"(devel)": about("(devel)"), "none": about(""), "elsewhere": other, "nothing": nil} {
		if newer(b, b != nil, hub) != nil {
			t.Errorf("%s: it asks", name)
		}
	}
}
