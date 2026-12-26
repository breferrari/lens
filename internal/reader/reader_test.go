package reader

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/world/reference"
)

// home is a folder with the invented files in "shelf", and a reader without bat.
func home(t *testing.T) (string, Files) {
	t.Helper()
	dir := t.TempDir()
	for name, text := range reference.Shelf() {
		put(t, filepath.Join(dir, "shelf", name), text)
	}
	return dir, Files{Home: dir, Bat: filepath.Join(dir, "no bat")}
}

func put(t *testing.T, file, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

// script puts a small program in the place of bat.
func script(t *testing.T, text string) string {
	t.Helper()
	at := filepath.Join(t.TempDir(), "bat")
	if err := os.WriteFile(at, []byte("#!/bin/sh\n"+text+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return at
}

func open(t *testing.T, f Files, name string, line int, folders ...string) core.Document {
	t.Helper()
	d, err := f.Open(t.Context(), core.Ref{Kind: core.RefFile, Name: name, Line: line}, folders)
	if err != nil {
		t.Fatalf("open %s: %v", name, err)
	}
	return d
}

func text(d core.Document) string {
	var l []string
	for _, p := range d.Text {
		s := ""
		for _, x := range p.Spans {
			s += x.Text
		}
		l = append(l, s)
	}
	return strings.Join(l, "\n")
}

func TestAFolderIsAList(t *testing.T) {
	t.Parallel()
	dir, f := home(t)
	put(t, filepath.Join(dir, "shelf/.hidden"), "")
	d := open(t, f, "~/shelf", 0)
	if d.Title != "shelf/" || d.Sub != "~/shelf" || len(d.Items) != len(reference.Shelf()) {
		t.Errorf("got %q, %q and %d entries", d.Title, d.Sub, len(d.Items))
	}
	if want := (core.Item{Title: "Links.md", Open: core.Ref{Kind: core.RefFile, Name: filepath.Join(dir, "shelf/Links.md")}}); d.Items[0] != want {
		t.Errorf("got %+v, want %+v", d.Items[0], want)
	}

	put(t, filepath.Join(dir, "bare/.hidden"), "")
	if d := open(t, f, "~/bare", 0); len(d.Items) > 0 || !strings.Contains(text(d), "hidden") {
		t.Errorf("a folder with nothing to list says %q", text(d))
	}
	for i := range most + 5 {
		put(t, filepath.Join(dir, "full", strings.Repeat("a", i+1)), "")
	}
	if d := open(t, f, "~/full", 0); len(d.Items) != most || d.Sub != "the first 200 of 205 · ~/full" {
		t.Errorf("got %d entries under %q", len(d.Items), d.Sub)
	}
}

func TestWhatIsNotDrawnIsNamed(t *testing.T) {
	t.Parallel()
	dir, f := home(t)
	put(t, filepath.Join(dir, "edge.txt"), strings.Repeat("a", 2_000_000))
	put(t, filepath.Join(dir, "empty.txt"), "")
	for name, want := range map[string]string{
		"~/shelf/large.txt": "Too big to draw here (2.3 MB).",
		"~/shelf/data.bin":  "A binary file.",
		"~/empty.txt":       "An empty file.",
	} {
		if d := open(t, f, name, 3); text(d) != want || d.Title != filepath.Base(name) || d.Mark != 0 {
			t.Errorf("%s: got %q, %q, mark %d", name, d.Title, text(d), d.Mark)
		}
	}
	if d := open(t, f, "~/edge.txt", 0); len(text(d)) != 2_000_000 {
		t.Errorf("a file of 2 MB is not drawn: %.40q", text(d))
	}
}

// Nothing answers at the other end of a named pipe, so a plain open or read would wait for ever.
func TestAPipeOrADeviceDoesNotHang(t *testing.T) {
	t.Parallel()
	dir, f := home(t)
	if err := syscall.Mkfifo(filepath.Join(dir, "a.pipe"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/dev/zero", filepath.Join(dir, "a.link")); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"~/a.pipe": "A named pipe", "/dev/zero": "A device", "~/a.link": "A device"} {
		if d := open(t, f, name, 0); !strings.Contains(text(d), want) {
			t.Errorf("%s: got %q, want %q", name, text(d), want)
		}
	}

	// It is there, but no name for a list of what one can read.
	if at, err := f.Find(t.Context(), "~/a.pipe", nil); at != "" || !errors.Is(err, core.ErrNoText) {
		t.Errorf("a pipe was found: %q, %v", at, err)
	}
	if at, err := f.Find(t.Context(), dir, nil); at != dir || err != nil {
		t.Errorf("a folder was not found: %q, %v", at, err)
	}

	// It may also take the place of a file after that was found.
	ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()
	c, err := core.Within(ctx, func() (content, error) {
		c := content{path: filepath.Join(dir, "a.pipe")}
		err := c.read()
		return c, err
	})
	if err != nil || !strings.Contains(c.instead, "A named pipe") {
		t.Errorf("read as a file: got %q, %v", c.instead, err)
	}
}

func TestAStuckDiskEndsWithTheTimeLimit(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	defer close(release)
	ctx, stop := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer stop()
	if _, err := core.Within(ctx, func() (int, error) { <-release; return 1, nil }); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got %v", err)
	}
}

func TestCodeAtALine(t *testing.T) {
	t.Parallel()
	_, f := home(t)
	f.Bat = script(t, "cat")
	for line, start := range map[int]int{0: 0, 3: 0, 8: 0, 30: 22} {
		d := open(t, f, "~/shelf/cart.ts", line)
		title := "cart.ts"
		if line > 0 {
			title = core.Ref{Name: title, Line: line}.String()
		}
		if d.Title != title || d.Mark != line || d.Start != start || d.Sub != "~/shelf/cart.ts" || !d.Text[0].Cut || d.Note != "" {
			t.Errorf("line %d: got %q %q, mark %d, start %d, note %q", line, d.Title, d.Sub, d.Mark, d.Start, d.Note)
		}
	}
	// A note at a line is shown as it was written, or the line would be another one.
	if d := open(t, f, "~/shelf/Links.md", 3); d.Title != "Links.md:3" || !strings.HasPrefix(text(d), "# Links") {
		t.Errorf("got %q: %q", d.Title, text(d))
	}
}

func TestBatGivesTheColours(t *testing.T) {
	t.Parallel()
	dir, f := home(t)
	saved := filepath.Join(dir, "colours")
	put(t, saved, reference.Colours)
	f.Bat = script(t, `printf '%s\n' "$@" > "`+dir+`/args"; cat > "`+dir+`/input"; cat "`+saved+`"`)
	d := open(t, f, "~/shelf/cart.ts", 0)
	number, word := core.Style{FG: core.Color{Kind: core.Palette, R: 246}}, core.Style{FG: core.Color{Kind: core.Palette, R: 203}}
	if got, want := d.Text[0].Spans[:3], []core.Span{{Text: "   1", Style: number}, {Text: " "}, {Text: "import", Style: word}}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if strings.Contains(text(d), "\x1b") || d.Note != "" {
		t.Errorf("codes are left, or a note: %q", d.Note)
	}
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil || string(input) != reference.Shelf()["cart.ts"] {
		t.Errorf("bat was given %.50q, %v", input, err)
	}

	// A name is never an option, and the text goes in without its codes.
	put(t, filepath.Join(dir, "--config-file=x.ts"), "a\x1b[2Jb\n")
	put(t, saved, "ab\n")
	open(t, f, filepath.Join(dir, "--config-file=x.ts"), 0)
	args, err := os.ReadFile(filepath.Join(dir, "args"))
	if err != nil || !strings.HasSuffix(string(args), "\n--file-name=--config-file=x.ts\n-\n") {
		t.Errorf("bat was run with %q, %v", args, err)
	}
	if input, err := os.ReadFile(filepath.Join(dir, "input")); err != nil || string(input) != "ab\n" {
		t.Errorf("bat was given %q, %v", input, err)
	}
}

// bat may leave something running that still has its output. The colours are whole when it has ended.
func TestWhatBatLeavesRunningDoesNotLoseTheColours(t *testing.T) {
	t.Parallel()
	_, f := home(t)
	f.Bat = script(t, "(sleep 5 &)\nexec cat")
	if d := open(t, f, "~/shelf/cart.ts", 0); d.Note != "" || text(d) != reference.Shelf()["cart.ts"] {
		t.Errorf("got note %q, text %.60q", d.Note, text(d))
	}
}

func TestWithoutBatCodeOpensWithoutColours(t *testing.T) {
	t.Parallel()
	_, f := home(t)
	want := reference.Shelf()["cart.ts"]
	for name, c := range map[string]struct{ bat, note string }{
		"not installed":       {f.Bat, "no colours: bat is not installed"},
		"it fails":            {script(t, "exit 3"), "no colours: bat failed"},
		"it leaves lines out": {script(t, "head -3"), "no colours: bat failed"},
		"it hangs":            {script(t, "exec sleep 60"), "no colours: bat took too long"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := Files{Home: f.Home, Bat: c.bat, wait: 200 * time.Millisecond}
			if name != "it hangs" {
				f.wait = 0
			}
			d := open(t, f, "~/shelf/cart.ts", 30)
			if text(d) != want || d.Note != c.note || d.Mark != 30 {
				t.Errorf("got note %q, mark %d, text %.60q", d.Note, d.Mark, text(d))
			}
		})
	}
}

// Invariant 5: nothing in a file acts on the terminal, whoever prints it.
func TestInvariant5NoCodeOfAFileIsLeft(t *testing.T) {
	t.Parallel()
	dir, f := home(t)
	const bad = "one\x1b]52;c;aGk=\x07 \x1b[2Jtwo \u202ethree\u200e\r\nfo\x9bur `a\x1b[31m` **b\u2066** \x00"
	evil := strings.TrimSuffix(bad, "\x00")
	put(t, filepath.Join(dir, "a.md"), evil)
	put(t, filepath.Join(dir, "a.ts"), evil)
	coloured := f
	coloured.Bat = script(t, `cat; printf '\033]0;title\007\033[5n\033[1;1H\033[1mlast'`)
	for name, d := range map[string]core.Document{
		"markdown": open(t, f, "~/a.md", 0), "code": open(t, f, "~/a.ts", 0), "through bat": open(t, coloured, "~/a.ts", 0),
	} {
		got := text(d)
		if core.Readable(got) != got {
			t.Errorf("%s: %q", name, got)
		}
		if !strings.Contains(got, "one two three\nfo") {
			t.Errorf("%s: the text is gone: %q", name, got)
		}
	}

	// A name can hold a code too. It stays in what opens the file, and is cleaned where it is shown.
	name := "a\x1b[2J\u202eb.txt"
	put(t, filepath.Join(dir, "odd", name), "x")
	d := open(t, f, "~/odd", 0)
	if d.Items[0].Title != "ab.txt" {
		t.Errorf("got %q", d.Items[0].Title)
	}
	if d := open(t, f, d.Items[0].Open.Name, 0); d.Title != "ab.txt" || d.Sub != "~/odd/ab.txt" || text(d) != "x" {
		t.Errorf("got %q, %q, %q", d.Title, d.Sub, text(d))
	}
}

func TestWhereANameIsLookedFor(t *testing.T) {
	t.Parallel()
	dir, f := home(t)
	for _, n := range []string{"one/a.txt", "two/a.txt", "two/b.txt", "out.txt", "one/-c.txt"} {
		put(t, filepath.Join(dir, n), n)
	}
	one, two := filepath.Join(dir, "one"), filepath.Join(dir, "two")
	for name, want := range map[string]string{
		"a.txt": "one/a.txt", "b.txt": "two/b.txt", "~/two/a.txt": "two/a.txt", two + "/a.txt": "two/a.txt",
		"../out.txt": "out.txt", // out of the project, and still opened: the second line says where it is
		"/b.txt":     "two/b.txt", "-c.txt": "one/-c.txt",
	} {
		d := open(t, f, name, 0, one, "", two)
		if text(d) != want || d.Sub != "~/"+want || d.Ref.Name != filepath.Join(dir, want) {
			t.Errorf("%s: got %q, %q, %+v", name, text(d), d.Sub, d.Ref)
		}
	}
	for _, name := range []string{"c.txt", "", "/nowhere/c.txt", "~other/a.txt"} {
		if _, err := f.Open(t.Context(), core.Ref{Kind: core.RefFile, Name: name}, []string{one}); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%q: got %v", name, err)
		}
	}
	// Where Lens was started says nothing about where a name comes from.
	if _, err := f.Open(t.Context(), core.Ref{Kind: core.RefFile, Name: "reader.go"}, nil); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a name was looked for in the folder Lens runs in: %v", err)
	}
}

func TestAFileThatMayNotBeRead(t *testing.T) {
	t.Parallel()
	dir, f := home(t)
	put(t, filepath.Join(dir, "a.txt"), "x")
	if err := os.Chmod(filepath.Join(dir, "a.txt"), 0); err != nil {
		t.Fatal(err)
	}
	_, err := f.Open(t.Context(), core.Ref{Kind: core.RefFile, Name: "~/a.txt"}, nil)
	if !errors.Is(err, fs.ErrPermission) || strings.Contains(err.Error(), dir) {
		t.Errorf("got %v", err)
	}
}
