package reader

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"image/png"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/whole"
)

const (
	large    = 1600        // pixels of a picture on a page of its own, at most: it has to stay light on a phone
	small    = 480         // and in a gallery
	fewest   = 40          // pictures that a gallery shows
	heaviest = 100_000_000 // bytes of a file that a helper gets
	memory   = 64_000_000  // bytes of pictures that are kept
	atOnce   = 3           // helpers that run beside each other
	slowest  = 10 * time.Second
)

// Pictures makes pictures that can be drawn, and keeps the latest ones, so that coming back to a gallery starts
// nothing. It is shared, and its zero value can be used.
//
// No picture is ever written to a file. So none can be left behind, however Lens ends.
type Pictures struct {
	Magick, RSVG string // the programs that draw; "" means magick and rsvg-convert

	wait     time.Duration // for them; 0 means the usual
	counting sync.Mutex
	mu       sync.Mutex // guards made
	made     []made     // the one used last comes last
}

// Album opens the folder of pictures, which is a gallery as soon as it holds one, and what is in a gallery.
type Album struct {
	Files Files
	Dir   string
	Unset bool // nobody chose Dir, so it is no failure if it is not there
}

// Open implements core.Opener.
func (a Album) Open(ctx context.Context, r core.Ref, folders []string) (core.Document, error) {
	if r.Name == "" {
		r.Name = a.Dir
	}
	d, err := a.Files.open(ctx, r, folders, true)
	if r.Name == a.Dir {
		d.Title = "Pictures"
	}
	return d, err
}

// Count says how many pictures the folder holds.
func (a Album) Count(ctx context.Context) (int, error) {
	p := a.Files.pictures()
	if !p.counting.TryLock() { // nothing can end a read that hangs, and there must not be more and more of them
		return 0, errors.New("the disk does not answer")
	}
	n, err := core.Within(ctx, func() (int, error) {
		defer p.counting.Unlock()
		c := content{path: a.Dir}
		err := c.list()
		return len(c.pictures), err
	})
	if errors.Is(err, fs.ErrNotExist) {
		if a.Unset {
			return 0, nil
		}
		return 0, errors.New("there is no such folder")
	}
	return n, err
}

func (f Files) pictures() *Pictures {
	if f.Pictures == nil {
		return &Pictures{}
	}
	return f.Pictures
}

// IsPicture says whether a name is that of a picture. The formats are those of the prototype.
var IsPicture = regexp.MustCompile(`(?i)\.(png|jpe?g|gif|webp|svg|heic|tiff?)$`).MatchString

var number = regexp.MustCompile(`^\d+ `)

// caption is what stands under a picture: its name without the number that sorts it.
func caption(name string) string {
	return core.Readable(strings.TrimSuffix(number.ReplaceAllString(name, ""), filepath.Ext(name)))
}

// gallery makes an entry of each picture. One that cannot be drawn says why.
func (f Files) gallery(ctx context.Context, dir string, names []string) []core.Item {
	ctx, stop := context.WithTimeout(ctx, slowest) // for all of them: what is late is missing, and the rest shows
	defer stop()
	out := make([]core.Item, len(names))
	places := make(chan struct{}, atOnce)
	var all sync.WaitGroup
	for i, n := range names {
		all.Go(func() {
			places <- struct{}{}
			defer func() { <-places }()
			path := filepath.Join(dir, n)
			picture, why := f.pictures().draw(ctx, path, small)
			out[i] = core.Item{Title: caption(n), Sub: why, Image: picture, Open: core.Ref{Kind: core.RefPictures, Name: path}}
		})
	}
	all.Wait()
	return out
}

// key names a picture of one size, as the file was then.
type key struct {
	path          string
	size, changed int64
	max           int
}

type made struct {
	key
	*core.Image
}

func (p *Pictures) kept(k key) *core.Image {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i, m := range p.made {
		if m.key == k {
			p.made = append(append(p.made[:i:i], p.made[i+1:]...), m)
			return m.Image
		}
	}
	return nil
}

func (p *Pictures) keep(k key, m *core.Image) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.made = append(p.made, made{k, m})
	all := 0
	for _, m := range p.made {
		all += len(m.PNG)
	}
	for ; all > memory; p.made = p.made[1:] {
		all -= len(p.made[0].PNG)
	}
}

// draw makes a PNG that is at most max pixels wide and high, or says why not.
func (p *Pictures) draw(ctx context.Context, path string, max int) (picture *core.Image, why string) {
	s, err := core.Within(ctx, func() (source, error) { return look(path) })
	if errors.Is(err, context.DeadlineExceeded) {
		return nil, "it took too long"
	}
	if err != nil {
		return nil, reason(err).Error()
	}
	defer func() { _ = s.file.Close() }() // nothing was written
	if s.why != "" {
		return nil, s.why
	}
	s.max = max
	if m := p.kept(s.key); m != nil {
		return m, ""
	}
	ctx, stop := context.WithTimeout(ctx, cmp.Or(p.wait, slowest))
	defer stop()
	program, c := "magick", p.magick(ctx, s)
	if s.format == "svg" {
		program, c = "rsvg-convert", p.rsvg(ctx, s)
	}
	b, _, err := whole.Output(c, 0, 0)
	if why := failure(ctx, program, err); why != "" {
		return nil, why
	}
	size, err := png.DecodeConfig(bytes.NewReader(b))
	if err != nil || size.Width > max || size.Height > max || !bytes.HasSuffix(b, []byte("IEND\xaeB`\x82")) {
		return nil, program + " failed"
	}
	m := &core.Image{PNG: b, W: size.Width, H: size.Height}
	p.keep(s.key, m)
	return m, ""
}

// magick gets the open file, and never its name: in a name it would read patterns, numbers and formats. The limits
// keep a picture that unpacks to something huge from filling the memory. It may write no file at all, not even a
// temporary one, which would stay there if it was killed.
func (p *Pictures) magick(ctx context.Context, s source) *exec.Cmd {
	c := exec.CommandContext(ctx, cmp.Or(p.Magick, "magick"),
		"-limit", "memory", "1GiB", "-limit", "disk", "0", "-limit", "thread", "2",
		"-limit", "time", "20", // seconds, for when nobody is left to stop it
		"-define", fmt.Sprintf("jpeg:size=%dx%d", 2*s.max, 2*s.max), // reads a large photo much faster
		s.format+":/dev/fd/0[0]", // the first one, if it moves
		"-resize", fmt.Sprintf("%dx%d>", s.max, s.max), "-strip", "-depth", "8", "png:-")
	c.Stdin = s.file
	c.Env = append(os.Environ(), "MAGICK_TEMPORARY_PATH="+os.DevNull)
	return c
}

// rsvg gets the name, because an SVG may show pictures that lie beside it. The path is whole, so it begins with a slash
// and is no option.
func (p *Pictures) rsvg(ctx context.Context, s source) *exec.Cmd {
	n := fmt.Sprint(s.max)
	return exec.CommandContext(ctx, cmp.Or(p.RSVG, "rsvg-convert"), "--format=png", "--keep-aspect-ratio", "--width="+n, "--height="+n, s.path)
}

// source is a picture on the disk.
type source struct {
	key
	file   *os.File
	format string
	why    string // it cannot be drawn
}

// look opens a picture and finds out what it is.
func look(path string) (s source, err error) {
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOCTTY, 0) // as in read
	if err != nil {
		return s, err
	}
	info, err := file.Stat()
	if err != nil {
		return s, errors.Join(err, file.Close())
	}
	s = source{file: file, path: path, size: info.Size(), changed: info.ModTime().UnixNano()}
	switch {
	case !info.Mode().IsRegular():
		s.why = "it is no file"
	case s.size == 0:
		s.why = "it is empty"
	case s.size > heaviest:
		s.why = fmt.Sprintf("it is too big (%.1f MB)", float64(s.size)/1e6)
	default:
		var start [12]byte
		n, _ := file.ReadAt(start[:], 0) // what could not be read is no picture
		if s.format = format(path, string(start[:n])); s.format == "" {
			s.why = "it is no picture"
		}
	}
	return s, nil
}

// format says how magick has to read a file. The first bytes decide it, because names are often wrong, and because
// magick also knows formats that are programs. Those never reach it.
func format(name, start string) string {
	if strings.EqualFold(filepath.Ext(name), ".svg") {
		return "svg"
	}
	for _, f := range []struct {
		at         int
		has, means string
	}{
		{0, "\x89PNG\r\n\x1a\n", "png"}, {0, "\xff\xd8\xff", "jpeg"}, {0, "GIF8", "gif"}, {8, "WEBP", "webp"}, {4, "ftyp", "heic"},
		{0, "II*\x00", "tiff"}, {0, "MM\x00*", "tiff"}, {0, "II+\x00", "tiff"}, {0, "MM\x00+", "tiff"},
	} {
		if len(start) > f.at && strings.HasPrefix(start[f.at:], f.has) {
			return f.means
		}
	}
	return ""
}
