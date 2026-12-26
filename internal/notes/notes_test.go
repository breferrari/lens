package notes

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/reader"
)

// shelf is a folder with some notes, by their paths.
func shelf(t *testing.T, names ...string) Folder {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "notes")
	for _, n := range names {
		put(t, filepath.Join(dir, n), "This is "+n+".\n", 0o600)
	}
	return Folder{Dir: dir, Files: reader.Files{}}
}

func put(t *testing.T, file, text string, mode os.FileMode) {
	t.Helper()
	if err := errors.Join(os.MkdirAll(filepath.Dir(file), 0o700), os.WriteFile(file, []byte(text), mode)); err != nil {
		t.Fatal(err)
	}
}

// says is a folder that can be searched. A script stands in for qmd: it keeps what it was asked, one argument on each
// line, and answers with this.
func (f Folder) says(t *testing.T, answer, then string) (with Folder, asked func() []string) {
	t.Helper()
	dir := t.TempDir()
	put(t, filepath.Join(dir, "answer"), answer, 0o600)
	put(t, filepath.Join(dir, "qmd"), "#!/bin/sh\ncd '"+dir+"'\nprintf '%s\\n' \"$@\" > asked\ncat answer\n"+then+"\n", 0o700)
	f.Index, f.Command = "invented", filepath.Join(dir, "qmd")
	return f, func() []string {
		b, err := os.ReadFile(filepath.Join(dir, "asked"))
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	}
}

func note(name string) core.Ref   { return core.Ref{Kind: core.RefNote, Name: name} }
func search(text string) core.Ref { return core.Ref{Kind: core.RefSearch, Name: text} }

func TestANoteOpensByItsName(t *testing.T) {
	t.Parallel()
	f := shelf(t, "Guest carts.md", "shop/Plan.md", "shop/old/Plan.md", "z/Other.md", "a/b/Other.md", "shop/README.md",
		".trash/Gone.md", "node_modules/x/Module.md", "Picture.png", "a.md/Inside.md", "v1.2 plan.md")
	for name, want := range map[string]string{
		"Guest carts":      "Guest carts.md",
		"guest CARTS":      "Guest carts.md",
		"Guest carts.md":   "Guest carts.md",
		"Plan":             "shop/Plan.md", // the one nearest to the top
		"old/Plan":         "shop/old/Plan.md",
		"shop/plan":        "shop/Plan.md",
		"Other":            "z/Other.md",
		"Inside":           "a.md/Inside.md",
		"v1.2 plan":        "v1.2 plan.md",
		"shop/README":      "shop/README.md",
		"README":           "", // every folder has one, so this names none
		"a":                "", // a folder
		"carts":            "",
		"Gone":             "",
		"Module":           "",
		"Picture":          "",
		"":                 "",
		"../notes/Plan":    "",
		"/etc/Guest carts": "",
	} {
		d, err := f.Open(t.Context(), note(name), nil)
		if want == "" {
			if !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("%q: got %q, %v; it names no note", name, d.Ref.Name, err)
			}
			continue
		}
		if at := filepath.Join(f.Dir, want); err != nil || d.Ref != (core.Ref{Kind: core.RefFile, Name: at}) {
			t.Errorf("%q: got %v, %v, want %s", name, d.Ref, err, at)
		}
	}
	// One that was written while Lens runs is found too.
	put(t, filepath.Join(f.Dir, "New.md"), "new", 0o600)
	if _, err := f.Open(t.Context(), note("New"), nil); err != nil {
		t.Error(err)
	}
}

// The folder is often a link to where the notes really are.
func TestTheFolderMayBeALink(t *testing.T) {
	t.Parallel()
	f := shelf(t, "Guest carts.md")
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(f.Dir, link); err != nil {
		t.Fatal(err)
	}
	f.Dir = link
	if _, err := f.Open(t.Context(), note("Guest carts"), nil); err != nil {
		t.Error(err)
	}
}

const two = `[
{"file":"qmd://n/Carts-expire-after-thirty-days.md?index=invented","title":"A heading in it","snippet":"@@ -1,3 @@ (0 before, 2 after)\nA cart that\n nobody opens."},
{"file":"qmd://n/shop/Guest-carts-v1-2.md?index=invented","title":"Plan","snippet":"---\ndescription: \"Lives in the browser.\n"}
]`

func TestASearchListsTheNotes(t *testing.T) {
	t.Parallel()
	f, asked := shelf(t, "Carts expire after thirty days.md", "shop/Guest carts (v1.2).md", "Plan.md").says(t, two, "")
	r := search(`how "long" carts/are-kept?`)
	d, err := f.Open(t.Context(), r, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(asked(), "|"), "--index|invented|search|how long carts are kept|--json|-n|8"; got != want {
		t.Errorf("asked %q, want %q", got, want)
	}
	if d.Title != `"how long carts are kept"` || d.Sub != "in your notes" || d.Ref != r || len(d.Items) != 2 || d.Note != "" {
		t.Fatalf("got %+v", d)
	}
	for i, want := range []core.Item{
		// qmd's title is a heading in the note. The name is what the user knows it by.
		{Title: "Carts expire after thirty days", Sub: "A cart that nobody opens.", Open: core.Ref{Kind: core.RefFile, Name: filepath.Join(f.Dir, "Carts expire after thirty days.md")}},
		{Title: "Guest carts (v1.2)", Sub: "Lives in the browser.", Open: core.Ref{Kind: core.RefFile, Name: filepath.Join(f.Dir, "shop/Guest carts (v1.2).md")}},
	} {
		if d.Items[i] != want {
			t.Errorf("got %+v, want %+v", d.Items[i], want)
		}
	}
}

// What qmd calls a file, as it does it for the real names of files.
func TestHitsAreFoundInTheFolder(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, file, title string }{
		{"🍍 Fruit.md", "qmd://n/1f34d-Fruit.md?index=t", ""},
		{"_under.md", "qmd://n/under.md", ""},
		{"100% -- café's.md", "qmd://n/100-café-s.md?index=t", ""},
		{"sub/README.md", "qmd://n/sub/README.md?index=t", ""},
		{"sub/Plan.md", "qmd://n/Plan.md", ""},           // the index is of a folder in it
		{"sub/Plan.md", "qmd://n/notes/sub/Plan.md", ""}, // or of one around it
		{"sub/Plan.md", "", "plan"},                      // an answer without the file
	} {
		f, _ := shelf(t, c.name).says(t, `[{"file":"`+c.file+`","title":"`+c.title+`"}]`, "")
		d, err := f.Open(t.Context(), search("something"), nil)
		if err != nil || len(d.Items) != 1 || d.Items[0].Open.Name != filepath.Join(f.Dir, c.name) {
			t.Errorf("%s: got %+v, %v", c.file, d.Items, err)
		}
	}
}

func TestWhatIsNotSearchedFor(t *testing.T) {
	t.Parallel()
	f, asked := shelf(t, "Plan.md").says(t, two, "")
	for _, text := range []string{"", "#7", "--", "«»?!", strings.Repeat("word ", 15)} {
		if _, err := f.Open(t.Context(), search(text), nil); !errors.Is(err, fs.ErrNotExist) || asked() != nil {
			t.Errorf("%q: got %v, asked %q", text, err, asked())
		}
	}
}

// Without the settings there are no notes, and nothing speaks of them.
func TestWithoutTheSettings(t *testing.T) {
	t.Parallel()
	named := shelf(t, "Plan.md")
	searched, asked := named.says(t, two, "")
	searched.Dir = ""
	for _, c := range []struct {
		f Folder
		r core.Ref
	}{{Folder{}, note("Plan")}, {Folder{}, search("the plan")}, {named, search("the plan")}, {searched, search("the plan")}, {searched, note("Plan")}} {
		if _, err := c.f.Open(t.Context(), c.r, nil); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%+v, %v: got %v", c.f, c.r, err)
		}
	}
	if asked() != nil {
		t.Error("qmd was asked")
	}
}

// Invariant 5: a text is a text to qmd, whatever it looks like, and what qmd says has no codes in it.
func TestInvariant5ATextIsNoOptionAndAnAnswerHasNoCodes(t *testing.T) {
	t.Parallel()
	f, asked := shelf(t, "Plan\x1b[2J.md").says(t, `[{"file":"","title":"Plan\u001b[2J","snippet":"one\u001b]52;c;aGk=\u0007two\u202e\u009b31m\rthree"}]`, "")
	for text, want := range map[string]string{
		"--index=other":                   "index other",
		"-n 9 --full":                     "n 9 full",
		"$(touch x); `touch y` | z\n&& a": "touch x touch y z a",
	} {
		d, err := f.Open(t.Context(), search(text), nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := asked(); len(got) != 7 || got[3] != want {
			t.Errorf("%q: asked %q, want %q", text, got, want)
		}
		if i := d.Items[0]; i.Title != "Plan" || strings.ContainsAny(i.Sub, "\x1b\u009b\u202e\r\a") || !strings.HasPrefix(i.Sub, "onetwo") {
			t.Errorf("got %q and %q", i.Title, i.Sub)
		}
	}
}

// Invariant 8: "nothing found" is said only if somebody looked.
func TestInvariant8NotesThatCannotBeReadAreNotMissing(t *testing.T) {
	t.Parallel()
	good := shelf(t, "Plan.md", "closed/Secret.md")
	noFolder, aFile := good, good
	noFolder.Dir, aFile.Dir = filepath.Join(good.Dir, "nowhere"), filepath.Join(good.Dir, "Plan.md")
	for _, f := range []Folder{noFolder, aFile} {
		f, _ := f.says(t, two, "")
		for _, r := range []core.Ref{note("Plan"), search("the plan")} {
			if _, err := f.Open(t.Context(), r, nil); err == nil || err.Error() != "LENS_NOTES: no folder" {
				t.Errorf("%s, %v: got %v", f.Dir, r, err)
			}
		}
	}

	none := good
	none.Index, none.Command = "invented", "qmd-that-is-nowhere"
	if _, err := none.Open(t.Context(), search("the plan"), nil); err == nil || err.Error() != "qmd is not installed" {
		t.Errorf("got %v", err)
	}
	for _, c := range []struct{ answer, then, want string }{
		{"", "echo '/lib/x.js:69' >&2; echo '   ^' >&2; echo 'SqliteError: unable to \033[31mopen' >&2; exit 1", "qmd failed: unable to open"},
		{"", "echo 'no such thing' >&2; exit 1", "qmd failed: no such thing"},
		{"", "exit 1", "qmd failed"},
		{"No results found.", "", "qmd's answer could not be read"},
		{two, "", "qmd has other notes"}, // none of those is in the folder
	} {
		f, _ := good.says(t, c.answer, c.then)
		if d, err := f.Open(t.Context(), search("the plan"), nil); err == nil || err.Error() != c.want {
			t.Errorf("got %+v, %v, want %q", d, err, c.want)
		}
	}
	f, _ := good.says(t, `[{"file":"qmd://n/Plan.md"},{"file":"qmd://n/Else.md"}]`, "")
	if d, err := f.Open(t.Context(), search("the plan"), nil); err != nil || len(d.Items) != 1 || d.Note != "1 more is not in LENS_NOTES" {
		t.Errorf("got %+v, %v", d, err)
	}
	f, _ = good.says(t, "[]", "")
	if _, err := f.Open(t.Context(), search("the plan"), nil); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("nothing found: got %v", err)
	}

	// One folder that is closed takes nothing from the others.
	closed := filepath.Join(good.Dir, "closed")
	if err := os.Chmod(closed, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(closed, 0o700) }) // only to remove it
	if _, err := good.Open(t.Context(), note("Plan"), nil); err != nil {
		t.Error(err)
	}
	if _, err := good.Open(t.Context(), note("Secret"), nil); err == nil || err.Error() != "closed: permission denied" {
		t.Errorf("got %v", err)
	}
}

func TestASearchThatHangsEndsWithTheTimeLimit(t *testing.T) {
	t.Parallel()
	f, _ := shelf(t, "Plan.md").says(t, "", "exec sleep 600")
	ctx, stop := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer stop()
	if _, err := f.Open(ctx, search("the plan"), nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got %v", err)
	}
}

// qmd may leave something running that still has its output. What it found is whole when it has ended.
func TestWhatQmdLeavesRunningDoesNotLoseTheNotes(t *testing.T) {
	t.Parallel()
	f, _ := shelf(t, "Carts expire after thirty days.md", "shop/Guest carts (v1.2).md").says(t, two, "(sleep 5 &)")
	if d, err := f.Open(t.Context(), search("carts"), nil); err != nil || len(d.Items) != 2 {
		t.Errorf("got %+v, %v", d.Items, err)
	}
}
