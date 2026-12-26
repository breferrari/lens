package reader

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/world/reference"
)

// album is a home folder with the invented pictures, and a script in the place of both helpers. Without one of its
// own it gives back what it gets, which is a PNG here.
func album(t *testing.T, helper string) (dir string, a Album) {
	t.Helper()
	dir = t.TempDir()
	for name, text := range reference.Album() {
		put(t, filepath.Join(dir, "pictures", name), text)
	}
	at := script(t, helper)
	return dir, Album{Files: Files{Home: dir, Pictures: &Pictures{Magick: at, RSVG: at}}, Dir: filepath.Join(dir, "pictures")}
}

func drawn(w, h int) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range m.Pix { // smooth, because that is quick to pack
		m.Pix[i] = uint8(i / (4 * w) / 8)
	}
	return m
}

func encoded(t *testing.T, w, h int, as func(*bytes.Buffer, image.Image) error) string {
	t.Helper()
	var b bytes.Buffer
	if err := as(&b, drawn(w, h)); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func asPNG(b *bytes.Buffer, m image.Image) error  { return png.Encode(b, m) }
func asJPEG(b *bytes.Buffer, m image.Image) error { return jpeg.Encode(b, m, nil) }
func asGIF(b *bytes.Buffer, m image.Image) error  { return gif.Encode(b, m, nil) }

func openPictures(t *testing.T, a Album, name string) core.Document {
	t.Helper()
	d, err := a.Open(t.Context(), core.Ref{Kind: core.RefPictures, Name: name}, nil)
	if err != nil {
		t.Fatalf("open %q: %v", name, err)
	}
	return d
}

func TestAPictureOpens(t *testing.T) {
	t.Parallel()
	dir, a := album(t, "cat")
	d := open(t, a.Files, "~/pictures/01 Morning.png", 0)
	if d.Title != "01 Morning.png" || d.Sub != "~/pictures/01 Morning.png" || d.Image == nil || d.Image.W != 320 || d.Image.H != 200 {
		t.Errorf("got %q, %q, %+v", d.Title, d.Sub, d.Image)
	}
	// Out of a gallery it has the name that stood there, also when it is opened again.
	d = openPictures(t, a, filepath.Join(dir, "pictures/01 Morning.png"))
	if d.Title != "Morning" || d.Image == nil {
		t.Errorf("got %q, %+v", d.Title, d.Image)
	}
	if again := openPictures(t, a, d.Ref.Name); d.Ref.Kind != core.RefPictures || again.Title != "Morning" || again.Image != d.Image {
		t.Errorf("opened again as %+v it is %q, and the same picture: %v", d.Ref, again.Title, again.Image == d.Image)
	}
}

// The helpers get a list of arguments, and the name of the file is in none that they could take for something else.
func TestANameIsNeverAnOptionOfAHelper(t *testing.T) {
	t.Parallel()
	dir, a := album(t, `for x; do echo "$x"; done > "$0.args"; exit 1`)
	names := []string{"-write msl:x.png", "$(touch hit).png", "%d*?.png", "@list.png", "--output=hit.svg", "a;b.svg"}
	for _, n := range names {
		holds := "<svg/>"
		if strings.HasSuffix(n, ".png") {
			holds = encoded(t, 3, 2, asPNG)
		}
		put(t, filepath.Join(dir, "odd", n), holds)
		d := open(t, a.Files, n, 0, filepath.Join(dir, "odd"))
		if d.Image != nil || !strings.Contains(text(d), "failed") {
			t.Errorf("%s: got %+v", n, d)
		}
		b, err := os.ReadFile(a.Files.Pictures.Magick + ".args")
		if err != nil {
			t.Fatal(err)
		}
		args := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
		for i, x := range args {
			whole := i == len(args)-1 && x == filepath.Join(dir, "odd", n) && strings.HasSuffix(n, ".svg")
			if strings.Contains(x, strings.TrimSuffix(n, filepath.Ext(n))) && !whole {
				t.Errorf("%s: it is in the argument %q", n, x)
			}
		}
	}
}

func TestAFolderOfPicturesIsAGallery(t *testing.T) {
	t.Parallel()
	dir, a := album(t, "cat")
	d := open(t, a.Files, "~/pictures", 0)
	if !d.Gallery || d.Title != "pictures/" || len(d.Items) != 9 || d.Items[0].Title != "Morning" || d.Items[8].Image == nil || d.Items[8].Image.W != 350 {
		t.Fatalf("got %+v", d)
	}
	if want := (core.Ref{Kind: core.RefPictures, Name: filepath.Join(dir, "pictures/01 Morning.png")}); d.Items[0].Open != want {
		t.Errorf("the first opens %+v, want %+v", d.Items[0].Open, want)
	}
	if d := openPictures(t, a, ""); !d.Gallery || d.Title != "Pictures" || d.Sub != "~/pictures" {
		t.Errorf("from Home it is %q, %q", d.Title, d.Sub)
	} else if again := openPictures(t, a, d.Ref.Name); again.Title != "Pictures" {
		t.Errorf("when the user comes back it is %q", again.Title)
	}

	// Half of what is there is enough, and what is hidden does not count. What the gallery leaves out is said.
	put(t, filepath.Join(dir, "half/a.png"), encoded(t, 3, 2, asPNG))
	put(t, filepath.Join(dir, "half/notes.md"), "")
	put(t, filepath.Join(dir, "half/.hidden"), "")
	if d := open(t, a.Files, "~/half", 0); !d.Gallery || len(d.Items) != 1 || d.Sub != "1 more that is no picture · ~/half" {
		t.Errorf("half: got %+v", d)
	}
	put(t, filepath.Join(dir, "half/more/b.txt"), "")
	put(t, filepath.Join(dir, "half/folder.png/b.txt"), "") // not a picture, though it is called like one
	if d := open(t, a.Files, "~/half", 0); d.Gallery || len(d.Items) != 4 {
		t.Errorf("a quarter: got %+v", d)
	}
	a.Dir = filepath.Join(dir, "half") // the folder from the settings is a gallery as soon as it holds one
	if d := openPictures(t, a, ""); !d.Gallery || len(d.Items) != 1 || d.Sub != "3 more that are no pictures · ~/half" {
		t.Errorf("the folder of pictures: got %+v", d)
	}
}

func TestAGalleryHasALimitAndSaysSo(t *testing.T) {
	t.Parallel()
	dir, a := album(t, "cat")
	one := encoded(t, 3, 2, asPNG)
	for i := range 57 {
		put(t, filepath.Join(dir, "many", fmt.Sprintf("%02d.png", i)), one)
	}
	a.Dir = filepath.Join(dir, "many")
	d := openPictures(t, a, "")
	if len(d.Items) != 40 || d.Sub != "the first 40 of 57 · ~/many" || d.Items[0].Title != "00" {
		t.Errorf("got %d, %q, %q", len(d.Items), d.Sub, d.Items[0].Title)
	}
	if n, err := a.Count(t.Context()); n != 57 || err != nil {
		t.Errorf("counted %d, %v", n, err)
	}
}

func TestWithoutTheHelpersItSaysWhatIsMissing(t *testing.T) {
	t.Parallel()
	dir, a := album(t, "cat")
	a.Files.Pictures = &Pictures{Magick: filepath.Join(dir, "none"), RSVG: "lens-test-no-such-program"}
	put(t, filepath.Join(dir, "pictures/a.svg"), "<svg/>")
	for name, want := range map[string]string{"01 Morning.png": "magick is not installed", "a.svg": "rsvg-convert is not installed"} {
		if d := open(t, a.Files, name, 0, a.Dir); d.Image != nil || text(d) != "Cannot be drawn: "+want+"." {
			t.Errorf("%s: got %q", name, text(d))
		}
	}
	d := openPictures(t, a, "")
	if !d.Gallery || d.Items[0].Image != nil || d.Items[0].Sub != "magick is not installed" || d.Items[9].Sub != "rsvg-convert is not installed" {
		t.Errorf("the gallery: got %+v", d.Items)
	}
}

func TestWhatIsNoPictureIsNamed(t *testing.T) {
	t.Parallel()
	dir, a := album(t, `touch "$0.ran"; cat`)
	at := func(n string) string { return filepath.Join(dir, "odd", n) }
	put(t, at("text.png"), "push graphic-context\nimage over 0,0 0,0 'x'\n")
	put(t, at("script.jpg"), "<?xml version='1.0'?><image/>")
	put(t, at("empty.gif"), "")
	put(t, at("huge.tiff"), "II*\x00")
	if err := os.Truncate(at("huge.tiff"), heaviest+1); err != nil { // it takes no room on the disk
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"text.png": "it is no picture", "script.jpg": "it is no picture", "empty.gif": "it is empty", "huge.tiff": "it is too big (100.0 MB)",
	} {
		if d := open(t, a.Files, at(name), 0); d.Image != nil || text(d) != "Cannot be drawn: "+want+"." {
			t.Errorf("%s: got %q", name, text(d))
		}
	}
	if _, err := os.Stat(a.Files.Pictures.Magick + ".ran"); err == nil {
		t.Error("a helper got to see one of them")
	}
}

func TestAHelperThatFailsOrHangs(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ does, want string }{
		"fails":               {"exit 1", "magick failed"},
		"says nothing":        {"exit 0", "magick failed"},
		"says something else": {"echo hello", "magick failed"},
		"stops halfway":       {"head -c 60", "magick failed"},
		"hangs":               {"exec sleep 60", "magick took too long"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, a := album(t, c.does)
			if name == "hangs" {
				a.Files.Pictures.wait = 100 * time.Millisecond
			}
			if d := open(t, a.Files, "~/pictures/01 Morning.png", 0); d.Image != nil || text(d) != "Cannot be drawn: "+c.want+"." {
				t.Errorf("got %q", text(d))
			}
			if d := openPictures(t, a, ""); len(d.Items) != 9 || d.Items[8].Image != nil || d.Items[8].Sub != c.want {
				t.Errorf("the gallery: got %+v", d.Items)
			}
		})
	}
	// Nobody waits any more, so nothing goes on.
	_, a := album(t, "exec sleep 60")
	ctx, stop := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer stop()
	if _, err := a.Open(ctx, core.Ref{Kind: core.RefPictures}, nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got %v", err)
	}
}

// A helper may leave something running that still has its output. The picture is whole when it has ended.
func TestWhatAHelperLeavesRunningDoesNotLoseThePicture(t *testing.T) {
	t.Parallel()
	_, a := album(t, "(sleep 5 &)\nexec cat")
	if d := open(t, a.Files, "~/pictures/01 Morning.png", 0); d.Image == nil || d.Image.W != 320 {
		t.Errorf("got %q", text(d))
	}
}

func TestPicturesAreKept(t *testing.T) {
	t.Parallel()
	dir, a := album(t, `echo >> "$0.runs"; cat`)
	runs := func() int {
		b, err := os.ReadFile(a.Files.Pictures.Magick + ".runs")
		if err != nil {
			t.Fatal(err)
		}
		return len(b)
	}
	first := openPictures(t, a, "")
	second := openPictures(t, a, "")
	if runs() != 9 || first.Items[3].Image != second.Items[3].Image {
		t.Errorf("%d runs for 9 pictures, opened twice", runs())
	}
	at := filepath.Join(dir, "pictures/04 Night.png")
	put(t, at, encoded(t, 33, 22, asPNG))
	third := openPictures(t, a, "")
	if runs() != 10 || third.Items[3].Image == nil || third.Items[3].Image.W != 33 || third.Items[2].Image != first.Items[2].Image {
		t.Errorf("after one changed: %d runs, %+v", runs(), third.Items[3].Image)
	}

	// Not more than the limit. The one that was used last stays.
	p := &Pictures{}
	for i := range 5 {
		p.keep(key{path: fmt.Sprint(i)}, &core.Image{PNG: make([]byte, most4)})
		if p.kept(key{path: "0"}) == nil {
			t.Fatalf("after %d the first is gone, though it was just used", i+1)
		}
	}
	if len(p.made) != 4 || p.kept(key{path: "1"}) != nil || p.kept(key{path: "4"}) == nil {
		t.Errorf("%d are kept", len(p.made))
	}
}

const most4 = memory / 4

// Invariant 8: a folder that cannot be read is not shown as empty.
func TestInvariant8AFolderOfPicturesThatCannotBeRead(t *testing.T) {
	t.Parallel()
	dir, a := album(t, "cat")
	if n, err := a.Count(t.Context()); n != 9 || err != nil {
		t.Errorf("counted %d, %v", n, err)
	}
	closed := filepath.Join(dir, "closed")
	if err := os.Mkdir(closed, 0); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(dir, "file"), "")
	if err := os.Mkdir(filepath.Join(dir, "empty"), 0o700); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		dir   string
		unset bool
		want  string // of the error
	}{
		"may not be read":     {closed, false, "permission denied"},
		"the same by default": {closed, true, "permission denied"},
		"not a folder":        {filepath.Join(dir, "file"), false, "not a directory"},
		"not there":           {filepath.Join(dir, "none"), false, "there is no such folder"},
		"no default":          {filepath.Join(dir, "none"), true, ""},
		"empty":               {filepath.Join(dir, "empty"), false, ""},
	} {
		a.Dir, a.Unset = c.dir, c.unset
		n, err := a.Count(t.Context())
		if n != 0 || c.want == "" && err != nil || c.want != "" && (err == nil || err.Error() != c.want) {
			t.Errorf("%s: %d, %v, want %q", name, n, err, c.want)
		}
	}
	a.Dir = closed
	if d, err := a.Open(t.Context(), core.Ref{Kind: core.RefPictures}, nil); err == nil {
		t.Errorf("it opens as %+v", d)
	}
}

// A disk that does not answer is asked once and not again and again: nothing can end the first try.
func TestAStuckFolderOfPicturesIsAskedOnce(t *testing.T) {
	t.Parallel()
	_, a := album(t, "cat")
	a.Files.Pictures.counting.Lock() // the first try hangs
	if _, err := a.Count(t.Context()); err == nil || err.Error() != "the disk does not answer" {
		t.Errorf("got %v", err)
	}
	a.Files.Pictures.counting.Unlock()
	if n, err := a.Count(t.Context()); n != 9 || err != nil {
		t.Errorf("counted %d, %v", n, err)
	}
}

// With the real helpers, every format of the prototype opens and is made smaller. The system lets them write no file at
// all here, so there is none that could be left behind, not even if they were killed.
func TestTheRealHelpersDrawEveryFormat(t *testing.T) {
	for _, n := range []string{"magick", "rsvg-convert"} {
		if _, err := exec.LookPath(n); err != nil {
			t.Skip("this needs the real helpers:", err)
		}
	}
	t.Parallel()
	const sealed = `exec sandbox-exec -p '(version 1)(allow default)(deny file-write*)(allow file-write* (literal "/dev/null"))' `
	p := &Pictures{Magick: script(t, sealed+`magick "$@"`), RSVG: script(t, sealed+`rsvg-convert "$@"`), wait: time.Minute} // the machine may have a lot to do
	if err := exec.CommandContext(t.Context(), p.Magick, "-size", "9x9", "xc:red", filepath.Join(t.TempDir(), "a.png")).Run(); err == nil {
		t.Fatal("it could write a file, so this test shows nothing")
	}
	dir := t.TempDir()
	at := func(n string) string { return filepath.Join(dir, n) }
	put(t, at("a.png"), encoded(t, 2000, 1000, asPNG))
	put(t, at("a.jpg"), encoded(t, 2000, 1000, asJPEG))
	put(t, at("a.gif"), encoded(t, 2000, 1000, asGIF))
	put(t, at("wrong name.png"), encoded(t, 2000, 1000, asJPEG))
	put(t, at("a.svg"), `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100"><rect width="200" height="100" fill="red"/></svg>`)
	put(t, at("tall.svg"), `<svg xmlns="http://www.w3.org/2000/svg" width="1" height="100000"><rect width="1" height="9" fill="red"/></svg>`)
	put(t, at("small.png"), encoded(t, 30, 20, asPNG))
	for _, n := range []string{"a.webp", "a.heic", "a.tiff", "a.tif", "a.JPEG"} {
		if out, err := exec.CommandContext(t.Context(), "magick", at("a.png"), at(n)).CombinedOutput(); err != nil {
			t.Fatalf("make %s: %v: %s", n, err, out)
		}
	}
	whole, err := os.ReadFile(at("a.png"))
	if err != nil {
		t.Fatal(err)
	}
	put(t, at("broken.png"), string(whole[:len(whole)/3]))
	put(t, at("bomb.png"), encoded(t, 1, 1, func(b *bytes.Buffer, _ image.Image) error {
		return png.Encode(b, image.NewPaletted(image.Rect(0, 0, 20_000, 20_000), color.Palette{color.Black}))
	}))

	f := Files{Home: dir, Pictures: p}
	for name, size := range map[string][2]int{
		"a.png": {1600, 800}, "a.jpg": {1600, 800}, "a.JPEG": {1600, 800}, "a.gif": {1600, 800}, "a.webp": {1600, 800}, "a.heic": {1600, 800}, "a.tiff": {1600, 800},
		"a.tif": {1600, 800}, "a.svg": {1600, 800}, "wrong name.png": {1600, 800}, "small.png": {30, 20},
	} {
		d := open(t, f, name, 0, dir)
		if d.Image == nil || d.Image.W != size[0] || d.Image.H != size[1] {
			t.Errorf("%s: got %+v, %q", name, d.Image, text(d))
			continue
		}
		if _, err := png.Decode(bytes.NewReader(d.Image.PNG)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if d := open(t, f, "tall.svg", 0, dir); d.Image != nil && d.Image.H > 1600 {
		t.Errorf("a tall one has %d rows", d.Image.H)
	}
	for _, n := range []string{"broken.png", "bomb.png"} { // the second unpacks to more than the memory it may use
		if d := open(t, f, n, 0, dir); d.Image != nil || text(d) != "Cannot be drawn: magick failed." {
			t.Errorf("%s: %q", n, text(d))
		}
	}
	d := open(t, f, "~/", 0)
	for _, it := range d.Items {
		if it.Image != nil && (it.Image.W > 480 || it.Image.H > 480) {
			t.Errorf("%s is %d×%d in the gallery", it.Title, it.Image.W, it.Image.H)
		}
	}
}
