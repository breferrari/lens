// Package reader turns the name of a file or folder into a document.
package reader

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/breferrari/lens/internal/core"
)

const (
	limit  = 2_000_000 // bytes of a file that is drawn
	most   = 200       // entries of a folder that are listed
	before = 7         // lines above the one a file is opened at
)

// Files opens files and folders. It only reads.
type Files struct {
	Home string // what ~ stands for
	Bat  string // the program that colours code; "" means bat

	Pictures *Pictures // what draws pictures; nil means one that keeps nothing

	wait time.Duration // for bat; 0 means the usual
}

// Open implements core.Opener. A name may begin with ~, and with a line the file is shown as it was written.
func (f Files) Open(ctx context.Context, r core.Ref, folders []string) (core.Document, error) {
	return f.open(ctx, r, folders, false)
}

// open opens what is in an album in another way: a folder is a gallery as soon as it holds a picture, and a picture
// goes by its short name.
func (f Files) open(ctx context.Context, r core.Ref, folders []string, album bool) (core.Document, error) {
	got, err := within(ctx, func() (content, error) { return f.load(r.Name, folders) })
	if err != nil {
		return core.Document{}, err
	}
	name := filepath.Base(got.path)
	d := core.Document{Ref: core.Ref{Kind: r.Kind, Name: got.path}, Title: core.Readable(name), Sub: core.Readable(f.short(got.path))}
	switch n := len(got.pictures); {
	case n > 0 && (album || 2*n >= len(got.names)):
		d.Title = strings.TrimSuffix(d.Title, "/") + "/"
		if n > fewest {
			d.Sub += fmt.Sprintf(" · the first %d of %d", fewest, n)
			got.pictures = got.pictures[:fewest]
		}
		if more := len(got.names) - n; more == 1 {
			d.Sub += " · 1 more that is no picture"
		} else if more > 1 {
			d.Sub += fmt.Sprintf(" · %d more that are no pictures", more)
		}
		d.Gallery, d.Items = true, f.gallery(ctx, got.path, got.pictures)
	case got.picture:
		if album {
			d.Title = caption(name)
		}
		var why string
		if d.Image, why = f.pictures().draw(ctx, got.path, large); why != "" {
			d.Text = say("Cannot be drawn: " + why + ".")
		}
	case got.folder:
		d.Title = strings.TrimSuffix(d.Title, "/") + "/"
		if len(got.names) > most {
			d.Sub += fmt.Sprintf(" · the first %d of %d", most, len(got.names))
			got.names = got.names[:most]
		}
		for _, n := range got.names {
			d.Items = append(d.Items, core.Item{Title: core.Readable(n), Open: core.Ref{Kind: core.RefFile, Name: filepath.Join(got.path, n)}})
		}
		d.Text = say(got.instead)
	case got.instead != "":
		d.Text = say(got.instead)
	case strings.EqualFold(filepath.Ext(name), ".md") && r.Line == 0:
		d.Title = core.Readable(strings.TrimSuffix(name, ".md"))
		d.Text = Markdown(got.text)
	default:
		d.Ref.Line, d.Mark, d.Start = r.Line, r.Line, max(0, r.Line-1-before)
		if r.Line > 0 {
			d.Title = core.Ref{Name: d.Title, Line: r.Line}.String()
		}
		d.Text, d.Note = f.Code(ctx, name, core.Readable(got.text))
	}
	if err := ctx.Err(); err != nil { // nobody waits any more, or a helper had no time left
		return core.Document{}, err
	}
	return d, nil
}

func say(text string) []core.Paragraph {
	if text == "" {
		return nil
	}
	return []core.Paragraph{{Spans: []core.Span{{Text: text}}}}
}

// short is a path as people write it.
func (f Files) short(path string) string {
	if rest, ok := strings.CutPrefix(path, f.Home); ok && f.Home != "" && (rest == "" || rest[0] == '/') {
		return "~" + rest
	}
	return path
}

// within ends when the context does, also if the disk does not answer: nothing can interrupt a read of a server that is
// gone. What was left behind ends when the disk answers or gives up, and then nobody listens.
func within[T any](ctx context.Context, work func() (T, error)) (T, error) {
	type result struct {
		got T
		err error
	}
	done := make(chan result, 1)
	go func() {
		got, err := work()
		done <- result{got, err}
	}()
	select {
	case r := <-done:
		return r.got, r.err
	case <-ctx.Done():
		var none T
		return none, ctx.Err()
	}
}

// content is what the disk holds under a name.
type content struct {
	path     string
	folder   bool
	names    []string
	text     string
	picture  bool
	pictures []string // those of the names that are pictures
	instead  string   // one line, if there is nothing to draw
}

func (f Files) load(name string, folders []string) (content, error) {
	path, info, err := f.find(name, folders)
	if err != nil {
		return content{}, err
	}
	c := content{path: path}
	switch {
	case info.IsDir():
		err = c.list()
	case !info.Mode().IsRegular():
		c.instead = kind(info.Mode())
	case isPicture(path):
		c.picture = true
	default:
		err = c.read()
	}
	return c, err
}

// find gives the first thing by that name. As in the prototype, a name that begins with / is tried in the folders too,
// because on GitHub it means the top of the repository.
func (f Files) find(name string, folders []string) (path string, info fs.FileInfo, err error) {
	if name == "" {
		return "", nil, fs.ErrNotExist
	}
	if rest, ok := strings.CutPrefix(name, "~/"); ok {
		name = filepath.Join(f.Home, rest)
	}
	var tries []string
	if filepath.IsAbs(name) {
		tries = append(tries, filepath.Clean(name))
	}
	for _, d := range folders {
		if filepath.IsAbs(d) {
			tries = append(tries, filepath.Join(d, name))
		}
	}
	var failed error
	for _, p := range tries {
		info, err := os.Stat(p)
		if err == nil {
			return p, info, nil
		}
		if !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, syscall.ENOTDIR) {
			failed = cmp.Or(failed, reason(err))
		}
	}
	return "", nil, cmp.Or(failed, fs.ErrNotExist)
}

// reason is an error without the path, which is on the screen already or is too long for it.
func reason(err error) error {
	if p, ok := errors.AsType[*fs.PathError](err); ok {
		return p.Err
	}
	return err
}

func (c *content) list() error {
	all, err := os.ReadDir(c.path)
	if err != nil {
		return reason(err)
	}
	c.folder = true
	for _, e := range all {
		if !strings.HasPrefix(e.Name(), ".") {
			c.names = append(c.names, e.Name())
			if isPicture(e.Name()) && !e.IsDir() {
				c.pictures = append(c.pictures, e.Name())
			}
		}
	}
	switch {
	case len(all) == 0:
		c.instead = "An empty folder."
	case len(c.names) == 0:
		c.instead = "Only hidden files."
	}
	return nil
}

func (c *content) read() (err error) {
	// Something else may have taken its place since it was found. Without O_NONBLOCK, opening a pipe waits for a writer.
	file, err := os.OpenFile(c.path, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOCTTY, 0)
	if err != nil {
		return reason(err)
	}
	defer func() { _ = file.Close() }() // nothing was written
	info, err := file.Stat()
	if err != nil {
		return reason(err)
	}
	if !info.Mode().IsRegular() {
		c.instead = kind(info.Mode())
		return nil
	}
	b, size := []byte(nil), info.Size()
	if size <= limit {
		if b, err = io.ReadAll(io.LimitReader(file, limit+1)); err != nil { // it may be growing
			return reason(err)
		}
		size = int64(len(b))
	}
	switch text := string(b); {
	case size > limit:
		c.instead = fmt.Sprintf("Too big to draw here (%.1f MB).", float64(size)/1e6)
	case size == 0:
		c.instead = "An empty file."
	case strings.ContainsRune(text, 0):
		c.instead = "A binary file."
	default:
		c.text = text
	}
	return nil
}

func kind(m fs.FileMode) string {
	switch {
	case m&fs.ModeNamedPipe != 0:
		return "A named pipe, not a file to read."
	case m&fs.ModeSocket != 0:
		return "A socket, not a file to read."
	case m&fs.ModeDevice != 0:
		return "A device, not a file to read."
	}
	return "Not a file to read."
}
