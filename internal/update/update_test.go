package update

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/release"
)

// place is a folder with an installed Lens, and a release that can be downloaded. What is in a program here is a script
// that says its version, and leaves a file if anybody runs it.
type place struct {
	*testing.T
	dir     string
	private string
	files   map[string][]byte // of the release
	asked   [][]string        // the names of each download
	Options
}

func program(dir, version string) string {
	return "#!/bin/sh\ntouch '" + filepath.Join(dir, "it-ran") + "'\n# " + version + "\n"
}

// made has v1.2.0 installed and running, and a right release v1.3.0.
func made(t *testing.T) *place {
	t.Helper()
	private, public, err := release.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p := &place{T: t, dir: dir, private: private}
	p.Options = Options{
		Program: filepath.Join(dir, "lens"), Running: "v1.2.0", Made: time.Date(2026, 1, 3, 12, 0, 0, 0, time.UTC), Keys: []release.Key{{Name: "test", Public: public}},
		Download: func(_ context.Context, _, dir string, names []string) error {
			p.asked = append(p.asked, names)
			for _, n := range names {
				if b, ok := p.files[n]; ok {
					if err := os.WriteFile(filepath.Join(dir, n), b, 0o600); err != nil {
						return err
					}
				}
			}
			return nil
		},
		versionOf: func(file string) string {
			b, _ := os.ReadFile(file) // without a file there is no version
			_, v, _ := strings.Cut(string(b), "# ")
			return strings.TrimSpace(v)
		},
	}
	p.put("lens", program(dir, "v1.2.0"))
	p.offers("v1.3.0")
	return p
}

func (p *place) put(name, text string) {
	p.Helper()
	if err := os.WriteFile(filepath.Join(p.dir, name), []byte(text), 0o755); err != nil {
		p.Fatal(err)
	}
}

// offers makes a release that is right in every way.
func (p *place) offers(version string) {
	p.Helper()
	content := []byte(program(p.dir, version))
	sums := []byte(release.Sum("lens-darwin-other", nil) + release.Sum(build, content))
	signature, err := release.Sign(p.private, version, sums)
	if err != nil {
		p.Fatal(err)
	}
	p.files = map[string][]byte{build: content, release.Sums: sums, release.Signature: signature}
}

// has is every file in the folder, with what is in it and who may do what with it.
func (p *place) has() map[string]string {
	p.Helper()
	out := map[string]string{}
	list, err := os.ReadDir(p.dir)
	if err != nil {
		p.Fatal(err)
	}
	for _, e := range list {
		i, err := e.Info()
		if err != nil {
			p.Fatal(err)
		}
		b, _ := os.ReadFile(filepath.Join(p.dir, e.Name())) // a folder has no text
		out[e.Name()] = i.Mode().String() + " " + string(b)
	}
	return out
}

func (p *place) wants(files map[string]string) {
	p.Helper()
	want := map[string]string{}
	for name, version := range files {
		want[name] = "-rwxr-xr-x " + program(p.dir, version)
	}
	if got := p.has(); !maps.Equal(got, want) {
		p.Errorf("the folder has %q, want %q", got, want)
	}
}

func TestAReleaseIsInstalledAndTheOldOneIsKept(t *testing.T) {
	t.Parallel()
	p := made(t)
	got, err := Install(t.Context(), "v1.3.0", p.Options)
	if want := (Result{Program: p.Program, Old: p.Program + ".old"}); err != nil || got != want {
		t.Errorf("got %+v, %v, want %+v", got, err, want)
	}
	p.wants(map[string]string{"lens": "v1.3.0", "lens.old": "v1.2.0"}) // so nothing was run, and nothing else is left there
	if len(p.asked) != 1 || !slices.Equal(p.asked[0], []string{build, release.Sums, release.Signature}) {
		t.Errorf("it downloaded %q", p.asked)
	}

	// The next one, after a reload: only the last one is kept.
	p.offers("v1.4.0")
	p.Running = "v1.3.0"
	if _, err := Install(t.Context(), "v1.4.0", p.Options); err != nil {
		t.Error(err)
	}
	p.wants(map[string]string{"lens": "v1.4.0", "lens.old": "v1.3.0"})
}

// The new version did not start, so the old one still runs. The one to go back to is that, not the one that is broken.
func TestTheOneThatRunsStaysTheOldOne(t *testing.T) {
	t.Parallel()
	p := made(t)
	for _, v := range []string{"v1.3.0", "v1.3.1", "v1.4.0"} {
		p.offers(v)
		if got, err := Install(t.Context(), v, p.Options); err != nil || got.Old != p.Program+".old" {
			t.Errorf("%s: got %+v, %v", v, got, err)
		}
		p.wants(map[string]string{"lens": v, "lens.old": "v1.2.0"})
	}
}

func TestALinkToLensStaysALink(t *testing.T) {
	t.Parallel()
	p := made(t)
	link := filepath.Join(t.TempDir(), "lens")
	if err := os.Symlink(p.Program, link); err != nil {
		t.Fatal(err)
	}
	installed := p.Program
	p.Program = link
	if got, err := Install(t.Context(), "v1.3.0", p.Options); err != nil || got.Program != installed || got.Old != installed+".old" {
		t.Errorf("got %+v, %v", got, err)
	}
	if to, err := os.Readlink(link); err != nil || to != installed {
		t.Errorf("the link goes to %q, %v", to, err)
	}
	p.wants(map[string]string{"lens": "v1.3.0", "lens.old": "v1.2.0"})
}

func TestWhatIsNotRightChangesNothing(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		does func(p *place)
		want string
	}{
		"another build":        {func(p *place) { p.files[build] = []byte("#!/bin/sh\n") }, "is not the file that was signed"},
		"half a build":         {func(p *place) { p.files[build] = p.files[build][:20] }, "is not the file that was signed"},
		"no build":             {func(p *place) { delete(p.files, build) }, "did not bring " + build},
		"a build not listed":   {func(p *place) { p.signs(release.Sum("lens-darwin-other", p.files[build])) }, "is not the file that was signed"},
		"changed checksums":    {func(p *place) { p.files[release.Sums] = []byte(release.Sum(build, p.files[build])) }, "no key that Lens trusts"},
		"no checksums":         {func(p *place) { delete(p.files, release.Sums) }, "did not bring " + release.Sums},
		"no signature":         {func(p *place) { delete(p.files, release.Signature) }, "did not bring " + release.Signature},
		"an empty signature":   {func(p *place) { p.files[release.Signature] = nil }, "signature cannot be read"},
		"a key of a stranger":  {func(p *place) { p.private = made(p.T).private; p.offers("v1.3.0") }, "no key that Lens trusts"},
		"only built-in keys":   {func(p *place) { p.Keys = nil }, "no key that Lens trusts"},
		"an old one, renamed":  {func(p *place) { p.offers("v1.1.0") }, "no key that Lens trusts"},
		"a broken download":    {func(p *place) { p.fails(errors.New("GitHub did not answer")) }, "GitHub did not answer"},
		"no old one can be":    {func(p *place) { p.folder("lens.old") }, "keep the old"},
		"nothing is installed": {func(p *place) { p.Program = filepath.Join(p.dir, "nothing") }, "find the Lens that is installed"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := made(t)
			c.does(p)
			before := p.has()
			got, err := Install(t.Context(), "v1.3.0", p.Options)
			if err == nil || !strings.Contains(err.Error(), c.want) || got != (Result{}) {
				t.Errorf("got %+v, %v, want %q", got, err, c.want)
			}
			if after := p.has(); !maps.Equal(after, before) {
				t.Errorf("the folder has %q, want %q", after, before)
			}
		})
	}
}

// signs signs another list of checksums for the release.
func (p *place) signs(sums string) {
	p.Helper()
	s, err := release.Sign(p.private, "v1.3.0", []byte(sums))
	if err != nil {
		p.Fatal(err)
	}
	p.files[release.Sums], p.files[release.Signature] = []byte(sums), s
}

// fails lets the download break after it brought everything.
func (p *place) fails(err error) {
	whole := p.Download
	p.Download = func(ctx context.Context, version, dir string, names []string) error {
		return errors.Join(whole(ctx, version, dir, names), err)
	}
}

// folder puts a folder with something in it where a file is to go.
func (p *place) folder(name string) {
	p.Helper()
	if err := os.MkdirAll(filepath.Join(p.dir, name, "in it"), 0o700); err != nil {
		p.Fatal(err)
	}
}

func TestAStoppedUpdateChangesNothing(t *testing.T) {
	t.Parallel()
	p := made(t)
	ctx, stop := context.WithCancel(t.Context())
	whole := p.Download
	p.Download = func(c context.Context, version, dir string, names []string) error {
		defer stop()
		return whole(c, version, dir, names)
	}
	if _, err := Install(ctx, "v1.3.0", p.Options); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
	p.wants(map[string]string{"lens": "v1.2.0"})
}

// Its signature is right, and still nothing is even downloaded.
func TestAnOlderVersionIsRefused(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ version, running, want string }{
		{"v1.1.9", "v1.2.0", "v1.1.9 is not newer than v1.2.0"},
		{"v1.9.0", "v1.10.0", "v1.9.0 is not newer than v1.10.0"},
		{"v1.2.0", "v1.2.0", "v1.2.0 is not newer than v1.2.0"},
		{"v1.2.0", "v1.2.1-0.20260101100000-0123456789ab+dirty", "v1.2.0 is not newer than"},
		{"v1.2.0", "v0.0.0-20260104100000-0123456789ab", "v1.2.0 is not newer than"}, // from a clone without tags, after the release
		{"v1.3.0", "(devel)", "does not know its own version"},
	} {
		t.Run(fmt.Sprintf("%s on %s", c.version, c.running), func(t *testing.T) {
			t.Parallel()
			p := made(t)
			p.offers(c.version)
			p.Running = c.running
			if _, err := Install(t.Context(), c.version, p.Options); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("got %v, want %q", err, c.want)
			}
			if p.asked != nil {
				t.Errorf("it downloaded %q", p.asked)
			}
			p.wants(map[string]string{"lens": "v1.2.0"})
		})
	}
	p := made(t)
	if _, err := Install(t.Context(), "latest", p.Options); err == nil || p.asked != nil {
		t.Errorf("got %v, and it downloaded %q", err, p.asked)
	}
}

// Somebody installed another Lens and did not reload it yet. It is not replaced by one that is no newer.
func TestAnInstalledLensIsNotReplacedByAnOlderOne(t *testing.T) {
	t.Parallel()
	for installed, refused := range map[string]bool{
		"v1.4.0":                               true,
		"v1.3.0":                               true,
		"v1.3.1-0.20260104100000-0123456789ab": true, // from a commit after the release
		"v1.2.9":                               false,
		"":                                     false, // nobody can read it
		"(devel)":                              false,
	} {
		t.Run(installed, func(t *testing.T) {
			t.Parallel()
			p := made(t)
			p.put("lens", program(p.dir, installed))
			_, err := Install(t.Context(), "v1.3.0", p.Options)
			if !refused {
				if err != nil {
					t.Error(err)
				}
				p.wants(map[string]string{"lens": "v1.3.0", "lens.old": installed})
				return
			}
			if want := "the Lens on disk is already " + installed + ", so v1.3.0 is not needed. To start it, run: lens reload"; err == nil || err.Error() != want {
				t.Errorf("got %v, want %q", err, want)
			}
			if p.asked != nil {
				t.Errorf("it downloaded %q", p.asked)
			}
			p.wants(map[string]string{"lens": installed})
		})
	}
}

// The version of a program is read from its file, without running it.
func TestTheVersionInAFile(t *testing.T) {
	t.Parallel()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if got := versionIn(self); got == "" {
		t.Error("this program has no version")
	}
	if got := versionIn(filepath.Join(t.TempDir(), "nothing")); got != "" {
		t.Errorf("no file has the version %q", got)
	}
}

// tells puts a file of notes into the release, and signs the list with it.
func (p *place) tells(version, file string) {
	p.Helper()
	sums := append(slices.Clone(p.files[release.Sums]), release.Sum(release.Notes, []byte(file))...)
	signature, err := release.Sign(p.private, version, sums)
	if err != nil {
		p.Fatal(err)
	}
	p.files[release.Notes], p.files[release.Sums], p.files[release.Signature] = []byte(file), sums, signature
}

const notes = `{"versions":[{"version":"v1.3.0","headline":"Made up","notes":[{"kind":"new","text":"Something."}]},{"version":"v1.2.0"}]}`

// Notes are for looking only: no program is downloaded for them, and nothing changes beside Lens.
func TestTheNotesOfARelease(t *testing.T) {
	t.Parallel()
	p := made(t)
	p.tells("v1.3.0", notes)
	got, err := News(t.Context(), "v1.3.0", p.Options)
	if err != nil || len(got) != 2 || got[0].Headline != "Made up" || got[0].Notes[0].Text != "Something." {
		t.Errorf("got %+v, %v", got, err)
	}
	if len(p.asked) != 1 || !slices.Equal(p.asked[0], []string{release.Notes, release.Sums, release.Signature}) {
		t.Errorf("it downloaded %q", p.asked)
	}
	p.wants(map[string]string{"lens": "v1.2.0"})
}

func TestNotesThatAreNotSignedAreNotRead(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		does func(p *place)
		want string
	}{
		"a release without":   {func(p *place) { p.offers("v1.3.0") }, "did not bring " + release.Notes},
		"another file":        {func(p *place) { p.files[release.Notes] = []byte(notes + " ") }, "not the ones that were signed"},
		"not listed":          {func(p *place) { p.offers("v1.3.0"); p.files[release.Notes] = []byte(notes) }, "not the ones that were signed"},
		"no checksums":        {func(p *place) { delete(p.files, release.Sums) }, "did not bring " + release.Sums},
		"no signature":        {func(p *place) { delete(p.files, release.Signature) }, "did not bring " + release.Signature},
		"a key of a stranger": {func(p *place) { p.private = made(p.T).private; p.tells("v1.3.0", notes) }, "no key that Lens trusts"},
		"only built-in keys":  {func(p *place) { p.Keys = nil }, "no key that Lens trusts"},
		"of another version":  {func(p *place) { p.tells("v1.1.0", notes) }, "no key that Lens trusts"},
		"not JSON":            {func(p *place) { p.offers("v1.3.0"); p.tells("v1.3.0", "New: x") }, "read the notes"},
		"a broken download":   {func(p *place) { p.fails(errors.New("GitHub did not answer")) }, "GitHub did not answer"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := made(t)
			p.tells("v1.3.0", notes)
			c.does(p)
			if got, err := News(t.Context(), "v1.3.0", p.Options); err == nil || !strings.Contains(err.Error(), c.want) || got != nil {
				t.Errorf("got %+v, %v, want %q", got, err, c.want)
			}
		})
	}
}
