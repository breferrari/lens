// Package notes finds the user's notes by their names, and by what is in them with qmd. It only reads.
package notes

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode"

	"github.com/breferrari/lens/internal/core"
)

// By the prototype's rule, fewer letters or more words than these are not worth a search.
const (
	fewest = 3
	most   = 14
)

// Folder is a folder of notes in Markdown.
type Folder struct {
	Dir     string      // in full; "" means that there are no notes
	Index   string      // qmd's name for its index of them; "" means that they cannot be searched
	Command string      // "" means qmd, wherever the PATH has it
	Files   core.Opener // opens a note once it is found
}

// Open implements core.Opener for core.RefNote and core.RefSearch. The folder is read each time, so a new note is found.
func (f Folder) Open(ctx context.Context, r core.Ref, _ []string) (core.Document, error) {
	switch {
	case f.Dir == "":
	case r.Kind == core.RefNote:
		return f.byName(ctx, r.Name)
	case r.Kind == core.RefSearch && f.Index != "":
		return f.search(ctx, r)
	}
	return core.Document{}, fs.ErrNotExist
}

func (f Folder) byName(ctx context.Context, name string) (core.Document, error) {
	all, failed := f.list(ctx)
	if n := named(all, name); n != "" {
		return f.Files.Open(ctx, f.ref(n), nil)
	}
	return core.Document{}, cmp.Or(failed, fs.ErrNotExist)
}

// ref opens a note, by its path in the folder.
func (f Folder) ref(note string) core.Ref {
	return core.Ref{Kind: core.RefFile, Name: filepath.Join(f.Dir, note)}
}

// named gives the first note by a name, which may begin with folders, or "". Every project has a README, so that alone
// is the name of none.
func named(all []string, name string) string {
	name = bare(strings.ToLower(name))
	if name == "" || name == "readme" {
		return ""
	}
	return ending(all, name, func(n string) string { return strings.ToLower(bare(n)) })
}

// ending gives the note whose path is or ends with this one, both in the same writing.
func ending(all []string, want string, write func(string) string) string {
	i := slices.IndexFunc(all, func(n string) bool { return strings.HasSuffix("/"+write(n), "/"+want) })
	if i < 0 {
		return ""
	}
	return all[i]
}

func bare(note string) string { return strings.TrimSuffix(note, ".md") }

// list gives the paths of all notes in the folder, those nearest to the top first. If a part of it could not be read,
// there is an error beside what the others hold.
func (f Folder) list(ctx context.Context) ([]string, error) {
	type found struct {
		notes  []string
		failed error
	}
	got, err := core.Within(ctx, func() (l found, err error) {
		err = fs.WalkDir(os.DirFS(f.Dir), ".", func(at string, e fs.DirEntry, err error) error { // this follows a link to the folder
			switch name := path.Base(at); {
			case ctx.Err() != nil:
				return ctx.Err()
			case err != nil && at == ".":
				return err
			case err != nil:
				l.failed = cmp.Or(l.failed, fmt.Errorf("%s: %w", core.Readable(at), reason(err)))
			case at != "." && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "node_modules")):
				if e.IsDir() {
					return fs.SkipDir
				}
			case !e.IsDir() && strings.HasSuffix(name, ".md"):
				l.notes = append(l.notes, at)
			}
			return nil
		})
		return l, err
	})
	switch {
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.ENOTDIR):
		return nil, errors.New("LENS_NOTES: no folder") // not wrapped: no note is missing
	case err != nil:
		return nil, reason(err)
	}
	slices.SortStableFunc(got.notes, func(a, b string) int { return strings.Count(a, "/") - strings.Count(b, "/") })
	return got.notes, got.failed
}

// Names gives the names of all notes, but not README, which says nothing. If a part of the folder could not be read,
// there is an error beside the others.
func (f Folder) Names(ctx context.Context) (names []string, err error) {
	if f.Dir == "" {
		return nil, nil
	}
	all, err := f.list(ctx)
	for _, n := range all {
		if n = bare(path.Base(n)); !strings.EqualFold(n, "readme") {
			names = append(names, n)
		}
	}
	return names, err
}

// reason is an error without the path.
func reason(err error) error {
	if p, ok := errors.AsType[*fs.PathError](err); ok {
		return p.Err
	}
	return err
}

// hit is a note in the words of qmd. Title is the first heading in it, or its name if there is none.
type hit struct{ File, Title, Snippet string }

func (f Folder) search(ctx context.Context, r core.Ref) (core.Document, error) {
	words := strings.Fields(strings.Map(func(c rune) rune { // so it cannot be an option either
		if unicode.IsLetter(c) || unicode.IsNumber(c) || c == '_' || c == '.' {
			return c
		}
		return ' '
	}, r.Name))
	text := []rune(strings.Join(words, " "))
	if len(text) < fewest || len(words) > most {
		return core.Document{}, fs.ErrNotExist
	}
	hits, err := f.ask(ctx, string(text))
	if err != nil {
		return core.Document{}, err
	}
	if len(hits) == 0 {
		return core.Document{}, fs.ErrNotExist
	}
	all, failed := f.list(ctx)
	d := core.Document{Ref: r, Title: `"` + string(text[:min(60, len(text))]) + `"`, Sub: "in your notes"}
	for _, h := range hits {
		if n := h.in(all); n != "" {
			d.Items = append(d.Items, core.Item{Title: core.Readable(bare(path.Base(n))), Sub: h.about(), Open: f.ref(n)})
		}
	}
	switch more := len(hits) - len(d.Items); {
	case len(d.Items) == 0:
		return core.Document{}, cmp.Or(failed, errors.New("qmd has other notes"))
	case more == 1:
		d.Note = "1 more is not in LENS_NOTES"
	case more > 1:
		d.Note = fmt.Sprintf("%d more are not in LENS_NOTES", more)
	}
	return d, nil
}

// in finds the note that is meant. The prototype went by the title, and so lost every note with a heading of its own.
func (h hit) in(all []string) string {
	file, ok := strings.CutPrefix(h.File, "qmd://")
	if !ok {
		return named(all, h.Title)
	}
	file, _, _ = strings.Cut(file, "?")
	_, file, _ = strings.Cut(file, "/") // the name of a collection, which is a folder that qmd was given
	file = plain(file)
	if n := ending(all, file, plain); n != "" || file == "" {
		return n
	}
	for _, n := range all { // that folder may also be around this one
		if strings.HasSuffix(file, "/"+plain(n)) {
			return n
		}
	}
	return ""
}

// plain writes a path so that it can be compared with qmd's, which has a dash for everything but letters and digits, and
// the number of a sign such as an emoji.
func plain(note string) string {
	var b strings.Builder
	for _, c := range bare(note) {
		switch {
		case unicode.IsLetter(c), unicode.IsNumber(c), c == '/':
			b.WriteRune(unicode.ToLower(c))
		case unicode.In(c, unicode.So, unicode.Sk):
			fmt.Fprintf(&b, "%x", c)
		}
	}
	return b.String()
}

var (
	place       = regexp.MustCompile(`^@@.*?@@[^\n]*\n`)
	description = regexp.MustCompile(`^.*?description:\s*["']?`)
)

// about is the piece of the note that qmd shows, on one line.
func (h hit) about() string {
	s := strings.Join(strings.Fields(place.ReplaceAllString(core.Readable(h.Snippet), "")), " ")
	r := []rune(description.ReplaceAllString(s, ""))
	return string(r[:min(200, len(r))])
}

// ask runs qmd. It searches for words and uses no model.
func (f Folder) ask(ctx context.Context, text string) (hits []hit, err error) {
	c := exec.CommandContext(ctx, cmp.Or(f.Command, "qmd"), "--index", f.Index, "search", text, "--json", "-n", "8")
	c.WaitDelay = time.Second
	var out, errs bytes.Buffer
	c.Stdout, c.Stderr = &out, &errs
	err = c.Run()
	switch _, ended := errors.AsType[*exec.ExitError](err); {
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case errors.Is(err, exec.ErrNotFound):
		return nil, errors.New("qmd is not installed")
	case ended:
		return nil, failure(errs.String())
	case err != nil:
		return nil, fmt.Errorf("run qmd: %v", err) // not wrapped: a missing program is not a missing note
	}
	if json.Unmarshal(out.Bytes(), &hits) != nil { // what is wrong with it helps nobody who reads a screen
		return nil, errors.New("qmd's answer could not be read")
	}
	return hits, nil
}

var thrown = regexp.MustCompile(`(?m)^\w*Error: (.+)$`)

// failure is what qmd said when it failed. Before an error of its own it prints a piece of its program.
func failure(said string) error {
	said = strings.TrimSpace(core.Readable(said))
	first, _, _ := strings.Cut(said, "\n")
	if m := thrown.FindStringSubmatch(said); m != nil {
		first = m[1]
	}
	if first == "" {
		return errors.New("qmd failed")
	}
	return errors.New("qmd failed: " + first)
}
