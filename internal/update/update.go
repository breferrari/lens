// Package update puts a release in the place of the Lens that is installed, once it is known to be real, and reads what a
// release says is new. It replaces nothing until Install is called, and never runs the program that it installs.
package update

import (
	"context"
	"debug/buildinfo"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/breferrari/lens/internal/release"
)

// Options says what is there, and how to get what is new.
type Options struct {
	Program string    // the installed file, or a link to it
	Running string    // the version of the Lens that runs, as Go wrote it into the program
	Made    time.Time // when the commit of the release was
	// Download puts the files of a release with these names into a folder. It need not fail if the release has not all of
	// them.
	Download func(ctx context.Context, version, dir string, names []string) error
	Keys     []release.Key // nil means the ones that are built into Lens

	versionOf func(file string) string // nil means versionIn
}

// Result says where the programs are now.
type Result struct {
	Program string // the new one
	Old     string // the one to go back to, by renaming it to Program
}

// build is the program for this computer in a release, as tools/build-release calls it.
var build = "lens-" + runtime.GOOS + "-" + strings.Replace(runtime.GOARCH, "amd64", "x86_64", 1)

// Install downloads a release, checks it and puts it in the place of the installed Lens. Call it only after a tap, and not
// twice at once. If it fails, nothing has changed, and the error says why in words for the user. Only if even putting the
// old one back fails, the new one stays, and the error says that and where the old one is.
func Install(ctx context.Context, version string, o Options) (Result, error) {
	if o.versionOf == nil {
		o.versionOf = versionIn
	}
	if o.Keys == nil {
		var err error
		if o.Keys, err = release.Keys(); err != nil {
			return Result{}, err
		}
	}
	this, known := release.ReadBuild(o.Running)
	if !known {
		return Result{}, errors.New("this Lens does not know its own version")
	}
	switch newer, err := this.OlderThan(version, o.Made); {
	case err != nil:
		return Result{}, fmt.Errorf("cannot tell whether the release is newer than this Lens: %w", err)
	case !newer:
		return Result{}, fmt.Errorf("%s is not newer than %s, which runs now", version, o.Running)
	}
	program, err := filepath.EvalSymlinks(o.Program)
	if err != nil {
		return Result{}, fmt.Errorf("find the Lens that is installed: %w", err)
	}
	// Somebody may have installed another one that does not run yet. If its version cannot be read, nothing is known against it.
	installed := o.versionOf(program)
	if there, known := release.ReadBuild(installed); known {
		switch newer, err := there.OlderThan(version, o.Made); {
		case err != nil:
			return Result{}, fmt.Errorf("cannot tell whether the release is newer than the Lens on disk: %w", err)
		case !newer:
			return Result{}, fmt.Errorf("the Lens on disk is already %s, so %s is not needed. To start it, run: lens reload", installed, version)
		}
	}
	// Beside the program, because only there a rename is one step. Nobody but the user can write into it.
	dir, err := os.MkdirTemp(filepath.Dir(program), ".lens-update-")
	if err != nil {
		return Result{}, fmt.Errorf("make a folder beside Lens: %w", err)
	}
	stuck := false
	defer func() {
		if !stuck {
			_ = os.RemoveAll(dir) // what is left of it is in nobody's way
		}
	}()
	content, err := fetch(ctx, version, dir, o)
	if err != nil {
		return Result{}, err
	}
	next, last := filepath.Join(dir, "new"), filepath.Join(dir, "old")
	if err := write(next, content, program); err != nil {
		return Result{}, fmt.Errorf("write the new Lens: %w", err)
	}

	r := Result{Program: program, Old: program + ".old"}
	// If the last update did not start, the old one still runs. The broken one must not take its place as the old one.
	stays := o.versionOf(program) != o.Running && o.versionOf(r.Old) == o.Running
	if err := os.Link(program, last); err != nil { // not a rename: at every moment there is a Lens in its place
		return Result{}, fmt.Errorf("keep the old Lens: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	if err := os.Rename(next, program); err != nil {
		return Result{}, fmt.Errorf("replace Lens: %w", err)
	}
	if stays {
		return r, nil
	}
	if err := os.Rename(last, r.Old); err != nil {
		if back := os.Rename(last, program); back != nil {
			stuck = true
			return Result{}, fmt.Errorf("the new Lens is installed, but the old one is left in %s: %w", last, back)
		}
		return Result{}, fmt.Errorf("keep the old Lens: %w", err)
	}
	return r, nil
}

// fetch downloads the build for this computer and gives what is in it, if it is the one that was signed for this version.
func fetch(ctx context.Context, version, dir string, o Options) ([]byte, error) {
	files, err := download(ctx, version, dir, build, o)
	if err != nil {
		return nil, err
	}
	if err := release.Verify(o.Keys, version, files[release.Sums], files[release.Signature]); err != nil {
		return nil, fmt.Errorf("%s cannot be trusted: %w", version, err)
	}
	if !slices.Contains(slices.Collect(strings.Lines(string(files[release.Sums]))), release.Sum(build, files[build])) {
		return nil, fmt.Errorf("%s cannot be trusted: %s is not the file that was signed", version, build)
	}
	return files[build], nil
}

// News gives what a release says about itself and those before it, if it is what was signed for this version. It downloads
// no program and changes nothing. It needs only Download and Keys.
func News(ctx context.Context, version string, o Options) ([]release.Version, error) {
	if o.Keys == nil {
		var err error
		if o.Keys, err = release.Keys(); err != nil {
			return nil, err
		}
	}
	dir, err := os.MkdirTemp("", "lens-notes-")
	if err != nil {
		return nil, fmt.Errorf("make a folder for the notes: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }() // what is left of it is in nobody's way
	files, err := download(ctx, version, dir, release.Notes, o)
	if err != nil {
		return nil, err
	}
	all, err := release.ReadNotes(o.Keys, version, files[release.Notes], files[release.Sums], files[release.Signature])
	if err != nil {
		return nil, fmt.Errorf("the notes of %s: %w", version, err)
	}
	return all, nil
}

// download brings one file of a release with the list of checksums and its signature. Nothing is checked yet.
func download(ctx context.Context, version, dir, file string, o Options) (map[string][]byte, error) {
	names := []string{file, release.Sums, release.Signature}
	if err := o.Download(ctx, version, dir, names); err != nil {
		return nil, fmt.Errorf("download %s: %w", version, err)
	}
	files := map[string][]byte{}
	for _, n := range names {
		b, err := os.ReadFile(filepath.Join(dir, n))
		if errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("the download of %s did not bring %s", version, n)
		}
		if err != nil {
			return nil, fmt.Errorf("read the download: %w", err)
		}
		files[n] = b
	}
	return files, nil
}

// write makes a program out of the bytes that were checked, so that no file can change in between. Who may run it is as
// with the one that is there.
func write(name string, content []byte, like string) error {
	i, err := os.Stat(like)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o700)
	if err != nil {
		return err
	}
	_, err = f.Write(content)
	return errors.Join(err, f.Chmod(i.Mode().Perm()), f.Sync(), f.Close())
}

// versionIn reads the version that Go wrote into a program, without running it. "" means that it has none.
func versionIn(file string) string {
	b, err := buildinfo.ReadFile(file)
	if err != nil {
		return ""
	}
	return b.Main.Version
}
