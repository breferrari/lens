package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/github"
	"github.com/breferrari/lens/internal/release"
	"github.com/breferrari/lens/internal/world"
)

// about is what Go writes into a Lens of some version.
func about(version string) *debug.BuildInfo {
	return &debug.BuildInfo{Main: debug.Module{Path: "github.com/breferrari/lens", Version: version}}
}

// From the version in the program to what Home is told, with the invented GitHub.
func TestWhatThisLensIsToldAboutReleases(t *testing.T) {
	t.Parallel()
	w := made(t)
	hub := github.Client{Command: filepath.Join(w.Bin, "gh"), Env: w.Env()}
	says := func(version string, want core.Update) {
		t.Helper()
		if got, err := newer(origin{build: about(version)}, hub)(t.Context()); err != nil || got != want {
			t.Errorf("%s: got %+v, %v, want %+v", version, got, err, want)
		}
	}
	says("v0.1.0", core.Update{}) // no release at all
	made := time.Date(2026, 1, 3, 12, 0, 0, 0, time.UTC)
	if err := w.Release("v0.2.0", made, nil); err != nil {
		t.Fatal(err)
	}
	says("v0.1.0", core.Update{Version: "v0.2.0", Made: made, This: "v0.1.0"})
	says("v0.2.0", core.Update{})
	says("v0.1.1-0.20260102120000-0123456789ab", core.Update{Version: "v0.2.0", Made: made, This: "built from the source"})
	says("v0.0.0-20260104120000-0123456789ab", core.Update{})
	says("v0.2.1-0.20260104120000-0123456789ab+dirty", core.Update{})

	if err := w.Release("nightly", time.Now(), nil); err != nil {
		t.Fatal(err)
	}
	if got, err := newer(origin{build: about("v0.1.0")}, hub)(t.Context()); err == nil || got != (core.Update{}) {
		t.Errorf("a release without a version: got %+v, %v", got, err)
	}

	// A program that does not know its version, or whose source is elsewhere, asks nobody.
	other := about("v0.1.0")
	other.Main.Path = "example.com/lens"
	for name, b := range map[string]*debug.BuildInfo{"(devel)": about("(devel)"), "none": about(""), "elsewhere": other, "nothing": nil} {
		if newer(origin{build: b}, hub) != nil || install(origin{build: b}, hub, "lens") != nil {
			t.Errorf("%s: it asks", name)
		}
	}
}

// offers makes v0.2.0 a release whose program is this script, signed with this key.
func offers(t *testing.T, w *world.World, private, script string) {
	t.Helper()
	name := "lens-" + runtime.GOOS + "-" + strings.Replace(runtime.GOARCH, "amd64", "x86_64", 1)
	content := []byte("#!/bin/sh\n" + script)
	sums := []byte(release.Sum(name, content))
	signature, err := release.Sign(private, "v0.2.0", sums)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{name: content, release.Sums: sums, release.Signature: signature}
	if err := w.Release("v0.2.0", time.Date(2026, 1, 3, 12, 0, 0, 0, time.UTC), files); err != nil {
		t.Fatal(err)
	}
}

// The new version passes its try, and is gone when it is to take over. The old one goes on, and its tile keeps how to go
// back, whatever is tapped.
func TestAnUpdateThatCannotTakeOverSaysHowToGoBack(t *testing.T) {
	t.Parallel()
	w, dir := made(t), short(t)
	real, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	program, err := os.ReadFile(real)
	if err != nil {
		t.Fatal(err)
	}
	self := filepath.Join(dir, "lens")
	if err := os.WriteFile(self, program, 0o755); err != nil {
		t.Fatal(err)
	}
	private, public, err := release.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	offers(t, w, private, "rm \"$0\"\n")
	socket := "LENS_SOCK=" + filepath.Join(dir, "s")
	l := startAt(t, w, self, "update", socket, "LENS_TEST_KEYS="+release.WriteKeys([]release.Key{{Name: "test", Public: public}}))
	l.whole() // the tile can be there before the tasks, which move it
	l.opens("Install v0.2.0", func() int { return l.rowOf("Lens v0.2.0 is out") })
	l.opens("but it could not", func() int { return l.rowOf("Install v0.2.0") })
	says := func(when string) {
		t.Helper()
		l.rowOf("but it could not", "update ›")
		text := strings.Join(strings.Fields(strings.NewReplacer("│", " ", "┃", " ").Replace(strings.Join(l.screen.Screen().Lines(), "\n"))), " ")
		_, tile, _ := strings.Cut(text, "UPDATE") // not the note above the bar
		if !strings.Contains(tile, "v0.2.0 is out v0.2.0 is installed, but it could not restart: no such file or directory. This is still the old one. To go back, run: mv ") {
			t.Errorf("%s it does not say how to go back:\n%s", when, text)
		}
	}
	says("at first")
	l.opens("Install v0.2.0", func() int { return l.rowOf("Lens v0.2.0 is out") })
	l.send("\x1b[D") // back
	says("after a tap")
	l.send("qq")
	if err := l.Wait(); err != nil {
		t.Error(err, l.said)
	}
}

// An installed Lens is updated with two taps: from a release that is not real, from one that does not start, and from a
// right one, which takes over in the same pane.
func TestLensUpdatesItself(t *testing.T) {
	t.Parallel()
	w, dir := made(t), short(t)
	real, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	old, err := os.ReadFile(real)
	if err != nil {
		t.Fatal(err)
	}
	self := filepath.Join(dir, "lens")
	if err := os.WriteFile(self, old, 0o755); err != nil {
		t.Fatal(err)
	}
	holds := func(file string, want []byte) {
		t.Helper()
		if got, err := os.ReadFile(file); err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s has %d bytes that are not the right ones, %v", filepath.Base(file), len(got), err)
		}
	}
	private, public, err := release.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	stranger, _, err := release.NewKey()
	if err != nil {
		t.Fatal(err)
	}

	offers(t, w, stranger, "touch \"$0.ran\"\n")
	l := startAt(t, w, self, "update", "LENS_SOCK="+filepath.Join(dir, "s"), "LENS_TEST_KEYS="+release.WriteKeys([]release.Key{{Name: "test", Public: public}}))
	l.whole() // the tile can be there before the tasks, which move it
	twice := func(then string) {
		t.Helper()
		l.opens("Install v0.2.0", func() int { return l.rowOf("Lens v0.2.0 is out") })
		l.opens(then, func() int { return l.rowOf("Install v0.2.0") })
	}
	twice("no key that Lens")
	holds(self, old)
	for _, name := range []string{self + ".old", self + ".ran"} {
		if _, err := os.Stat(name); err == nil {
			t.Errorf("%s is there", filepath.Base(name))
		}
	}

	offers(t, w, private, "echo made up >&2; exit 3\n")
	twice("cannot start")
	holds(self+".old", old)
	text := strings.Join(strings.Fields(strings.NewReplacer("│", " ", "┃", " ").Replace(strings.Join(l.screen.Screen().Lines(), "\n"))), " ")
	if !strings.Contains(text, "start: made up. This is still the old one. To go back, run: mv ") {
		t.Errorf("it does not say how to go back:\n%s", text)
	}
	if err := exec.CommandContext(t.Context(), "mv", self+".old", self).Run(); err != nil {
		t.Fatal(err)
	}
	holds(self, old)

	offers(t, w, private, fmt.Sprintf("[ \"$1\" = version ] || echo $$ >%q\nLENS_TEST_RUN=yes exec %q \"$@\"\n", self+".pid", real))
	l.opens("Install v0.2.0", func() int { return l.rowOf("Lens v0.2.0 is out") })
	time.Sleep(400 * time.Millisecond)
	l.send("\r")
	for limit := time.Now().Add(patient); ; time.Sleep(50 * time.Millisecond) {
		if b, err := os.ReadFile(self + ".pid"); err == nil && len(b) > 0 {
			if strings.TrimSpace(string(b)) != fmt.Sprint(l.Process.Pid) { // so it has the same pane
				t.Errorf("it is process %q, want %d", b, l.Process.Pid)
			}
			break
		}
		if time.Now().After(limit) {
			t.Fatalf("the new version did not come. The old one said %q", l.said)
		}
	}
	holds(self+".old", old)
	l.seen.Reset()
	l.waitFor("storefront")
	l.send("qq")
	if err := l.Wait(); err != nil {
		t.Error(err, l.said)
	}
}

// A new Lens that leaves something running, or a machine too busy to read in time, is still one that started.
func TestANewLensThatAnsweredIsNotCalledFailed(t *testing.T) {
	t.Parallel()
	for name, x := range map[string]struct{ script, want string }{
		"it started":      {"(sleep 5 &)\necho lens v0.2.0\n", ""},
		"it says why not": {"(sleep 5 &)\necho 'cannot start here' >&2\necho more >&2\nexit 1\n", "cannot start here"},
		"it says nothing": {"exit 3\n", "exit status 3"},
	} {
		self := filepath.Join(short(t), "lens")
		if err := os.WriteFile(self, []byte("#!/bin/sh\n"+x.script), 0o755); err != nil {
			t.Fatal(err)
		}
		err := try(t.Context(), self)
		if got := fmt.Sprint(err); (x.want == "") != (err == nil) || x.want != "" && got != x.want {
			t.Errorf("%s: %v, want %q", name, err, x.want)
		}
	}
}
