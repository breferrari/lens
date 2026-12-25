package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/release"
)

func TestOneNote(t *testing.T) {
	long := strings.Repeat("word ", 20) + "end."
	for _, c := range []struct {
		text   string
		want   release.Note
		warned bool
	}{
		{"New: Lens says more.\n", release.Note{Kind: release.New, Text: "Lens says more."}, false},
		{"bETTER ,  Needs  You : Set it: again.", release.Note{Kind: release.Better, You: true, Text: "Set it: again."}, false},
		{"Fixed: One\r\n  sentence\x1b[2J.\n\n", release.Note{Kind: release.Fixed, Text: "One sentence."}, false},
		{"New: " + long, release.Note{Kind: release.New, Text: long}, true},
		{"Changed: It is so.", release.Note{Kind: release.Also, Text: "Changed: It is so."}, true},
		{"Changed, needs you: Do it.", release.Note{Kind: release.Also, You: true, Text: "Changed, needs you: Do it."}, true},
		{"New, need you: Do it.", release.Note{Kind: release.Also, Text: "New, need you: Do it."}, true},
		{"No kind at all.", release.Note{Kind: release.Also, Text: "No kind at all."}, true},
		{"", release.Note{}, true},
		{"New: \n", release.Note{}, true},
		{"New: \xff", release.Note{}, true},
	} {
		got, wrong := note([]byte(c.text))
		if got != c.want || (wrong != "") != c.warned {
			t.Errorf("%q: got %+v, %q", c.text, got, wrong)
		}
	}
}

func TestTextIsNoMarkdown(t *testing.T) {
	for in, want := range map[string]string{
		"Ask @someone.":            "Ask @&#8203;someone.",
		"<b> *x* _y_ `z` [a](b) &": "\\<b\\> \\*x\\* \\_y\\_ \\`z\\` \\[a\\](b) \\&",
		"- a list":                 "\\- a list",
		"12. a list":               "12\\. a list",
		"built-in, 1.5 times":      "built-in, 1.5 times",
	} {
		if got := plain(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

// repo is a scratch repository with a commit and no tag.
type repo struct {
	t   *testing.T
	dir string
}

func newRepo(t *testing.T) repo {
	t.Helper()
	r := repo{t, t.TempDir()}
	r.git("init", "-q")
	r.save("a commit")
	return r
}

func (r repo) git(args ...string) {
	r.t.Helper()
	c := exec.Command("git", append([]string{"-c", "user.name=x", "-c", "user.email=x@example.com", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)...)
	c.Dir = r.dir
	if out, err := c.CombinedOutput(); err != nil {
		r.t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

func (r repo) write(name, text string) {
	r.t.Helper()
	p := filepath.Join(r.dir, folder, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r repo) save(message string) {
	r.t.Helper()
	r.git("add", "-A")
	r.git("commit", "-q", "--allow-empty", "-m", message)
}

func TestANoteBelongsToTheFirstReleaseThatHasIt(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.git("tag", "v0.1.0") // from before there were notes
	r.write("b.txt", "Fixed: B.")
	r.write("a.txt", "New: A.")
	r.write("v0.9.0.headline", "Nine")
	r.save("two")
	r.git("tag", "v0.9.0")
	r.git("tag", "v0.9.0-rc1") // no release
	r.write("c.txt", "New: C.")
	r.write("d.txt", "Fixed, needs you: D.")
	r.write("e.txt", "Better: E.")
	r.write("f.txt", "F.")
	r.write("b.txt", "Fixed: B, corrected.") // it stays where it was
	r.write("v0.10.0.headline", "Ten")
	// before the tag, with files that are in no commit yet, and after it: the same
	for _, step := range []string{"before", "after"} {
		if step == "after" {
			r.save("more")
			r.git("tag", "v0.10.0")
		}
		got, err := collect(r.dir, "v0.10.0")
		if err != nil {
			t.Fatal(err)
		}
		if len(got.versions) != 2 || got.before != "v0.9.0" {
			t.Fatalf("%s: got %+v", step, got)
		}
		var texts []string
		for _, v := range got.versions {
			texts = append(texts, v.Version, v.Headline)
			for _, n := range v.Notes {
				texts = append(texts, n.Text)
			}
		}
		want := []string{"v0.10.0", "Ten", "D.", "C.", "E.", "F.", "v0.9.0", "Nine", "A.", "B, corrected."}
		if !slices.Equal(texts, want) {
			t.Errorf("%s: got %q, want %q", step, texts, want)
		}
		if len(got.warnings) != 1 || !strings.Contains(got.warnings[0], "f.txt") {
			t.Errorf("%s: got the warnings %q", step, got.warnings)
		}
	}
	r.save("one more")
	if _, err := collect(r.dir, "v0.10.0"); err == nil {
		t.Error("a version was taken that is already another commit")
	}
}

func TestWhatIsWrongWithTheFilesStopsNothing(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	got, err := collect(r.dir, "v0.1.0")
	if err != nil || len(got.versions) != 0 || got.before != "" || len(got.warnings) != 1 { // no headline
		t.Errorf("without a folder: got %+v, %v", got, err)
	}
	r.write("a.md", "New: A.")
	r.write("empty.txt", "")
	r.write("deeper/b.txt", "New: B.")
	r.write(".DS_Store", "x")
	r.write("v0.3.0.headline", "Not this version")
	got, err = collect(r.dir, "v0.1.0")
	if err != nil || len(got.versions) != 0 {
		t.Errorf("got %+v, %v", got, err)
	}
	all := strings.Join(got.warnings, "\n")
	for _, name := range []string{"a.md", "empty.txt", "deeper", "v0.3.0.headline", "v0.1.0.headline"} {
		if !strings.Contains(all, name) {
			t.Errorf("no warning about %s in\n%s", name, all)
		}
	}
	if len(got.warnings) != 5 {
		t.Errorf("got the warnings\n%s", all)
	}
}

func TestTheThreeFiles(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.git("tag", "v0.1.0")
	r.write("a.txt", "New: Tell @someone.")
	r.write("b.txt", "Better, needs you: Set it again.")
	r.write("v0.2.0.headline", "It tells")
	notes, body := filepath.Join(r.dir, "notes.json"), filepath.Join(r.dir, "body.md")
	var said strings.Builder
	if err := run(&said, r.dir, []string{"v0.2.0"}); err != nil {
		t.Fatal(err)
	}
	if err := run(&said, r.dir, []string{"-notes", notes, "-body", body, "v0.2.0"}); err != nil {
		t.Fatal(err)
	}
	if said.Len() > 0 {
		t.Errorf("it warned: %s", said.String())
	}
	read := func(p string) string {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	const text = "It tells\n\n### You have to do something\n\n- Set it again.\n\n### New\n\n- Tell @&#8203;someone.\n"
	if got := read(filepath.Join(r.dir, "CHANGELOG.md")); !strings.HasSuffix(got, "\n\n## v0.2.0\n\n"+text) || !strings.HasPrefix(got, "# Changelog\n") {
		t.Errorf("CHANGELOG.md is\n%s", got)
	}
	if got, want := read(body), text+"\n[Every change](https://github.com/breferrari/lens/compare/v0.1.0...v0.2.0)\n"; got != want {
		t.Errorf("the text of the release is\n%s\nwant\n%s", got, want)
	}
	var f release.NotesFile
	if err := json.Unmarshal([]byte(read(notes)), &f); err != nil || len(f.Versions) != 1 || f.Versions[0].Notes[1].Text != "Tell @someone." {
		t.Errorf("got %+v, %v", f, err)
	}
	for _, args := range [][]string{nil, {"0.2.0"}, {"-notes", notes, "v0.2.0"}} {
		if err := run(&said, r.dir, args); err == nil {
			t.Errorf("%q was taken", args)
		}
	}
}
