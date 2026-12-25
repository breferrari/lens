// Command changelog makes what a release says from the files in changes/: CHANGELOG.md, or with -notes and -body the file
// of notes and the text of the release on GitHub. docs/releasing.md explains the files.
//
// A file that is written badly never stops a release. It says what is wrong and goes on.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"charm.land/lipgloss/v2"

	"github.com/breferrari/lens/internal/release"
)

const (
	folder   = "changes"
	headline = ".headline" // v1.2.3.headline
	columns  = 42          // for a text, in a pane of 46
	home     = "https://github.com/breferrari/lens"
)

func main() {
	if err := run(os.Stderr, ".", os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "changelog:", err)
		os.Exit(1)
	}
}

func run(warn io.Writer, dir string, args []string) error {
	flags := flag.NewFlagSet("changelog", flag.ContinueOnError)
	flags.SetOutput(warn)
	notes := flags.String("notes", "", "write the notes for Lens to this `file`")
	body := flags.String("body", "", "write the text of the release to this `file`")
	if err := flags.Parse(args); err != nil {
		return err
	}
	version := flags.Arg(0)
	if flags.NArg() != 1 || !release.IsVersion(version) || (*notes == "") != (*body == "") {
		return errors.New("say [-notes FILE -body FILE] v1.2.3")
	}
	c, err := collect(dir, version)
	if err != nil {
		return err
	}
	for _, w := range c.warnings {
		if _, err := fmt.Fprintln(warn, "- "+w); err != nil { // a list, on the page of a run on GitHub
			return err
		}
	}
	if *notes == "" {
		return os.WriteFile(filepath.Join(dir, "CHANGELOG.md"), []byte(c.changelog()), 0o644)
	}
	b, err := json.Marshal(release.NotesFile{Versions: c.versions})
	if err != nil {
		return err
	}
	if err := os.WriteFile(*notes, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.WriteFile(*body, []byte(c.body(version)), 0o644)
}

type changes struct {
	versions []release.Version // the newest first, and only those that say something
	before   string            // the release before this one, if there is one
	warnings []string
}

// collect reads the files as they are in the folder now. Only which version has a note comes from the tags: the first
// one that has its file. What no tag has yet belongs to the version that is asked for.
func collect(dir, version string) (c changes, err error) {
	c.versions = []release.Version{} // in JSON a list, also when it is empty
	tags, err := git(dir, "tag", "--list", "v*", "--merged", "HEAD", "--sort", "v:refname")
	if err != nil {
		return c, err
	}
	all, since := []string{}, map[string]string{}
	for tag := range strings.FieldsSeq(tags) {
		if !release.IsVersion(tag) {
			continue
		}
		all = append(all, tag)
		files, err := git(dir, "ls-tree", "-z", "--name-only", "refs/tags/"+tag, "--", folder+"/")
		if err != nil {
			return c, err
		}
		for f := range strings.SplitSeq(files, "\x00") {
			if name := strings.TrimPrefix(f, folder+"/"); since[name] == "" {
				since[name] = tag
			}
		}
	}
	if slices.Contains(all, version) {
		at, err := git(dir, "rev-list", "-n", "1", "HEAD", "^refs/tags/"+version)
		if err != nil {
			return c, err
		}
		if at != "" {
			return c, fmt.Errorf("%s is already the version of an older commit", version)
		}
	} else {
		all = append(all, version)
	}
	if i := slices.Index(all, version); i > 0 {
		c.before = all[i-1]
	}
	files, err := os.ReadDir(filepath.Join(dir, folder))
	if err != nil && !errors.Is(err, fs.ErrNotExist) { // there is no folder before the first note
		return c, err
	}
	said := map[string]*release.Version{}
	for _, v := range all {
		said[v] = &release.Version{Version: v}
	}
	for _, f := range files {
		name := f.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		v := since[name]
		if v == "" {
			v = version
		}
		warn := func(what string) {
			if v == version { // what is out already warned when it was new
				c.warnings = append(c.warnings, fmt.Sprintf("%q: %s", name, what))
			}
		}
		of, isHeadline := strings.CutSuffix(name, headline)
		switch {
		case f.IsDir() || !isHeadline && filepath.Ext(name) != ".txt":
			warn("left out, because a note is a file that ends in .txt")
			continue
		case isHeadline && said[of] == nil:
			warn("left out, because there is no such version")
			continue
		}
		text, err := os.ReadFile(filepath.Join(dir, folder, name))
		if err != nil {
			return c, err
		}
		if isHeadline {
			v = of
			said[of].Headline = release.OneLine(string(text))
			if lipgloss.Width(said[of].Headline) > columns {
				warn("longer than one line on a phone")
			}
			continue
		}
		n, wrong := note(text)
		if wrong != "" {
			warn(wrong)
		}
		if n.Text != "" {
			said[v].Notes = append(said[v].Notes, n)
		}
	}
	if said[version].Headline == "" {
		c.warnings = append(c.warnings, fmt.Sprintf("%s has no headline: write one into %s/%s%s", version, folder, version, headline))
	}
	for _, v := range slices.Backward(all) {
		if s := said[v]; s.Headline != "" || len(s.Notes) > 0 {
			slices.SortStableFunc(s.Notes, func(a, b release.Note) int { return place(a) - place(b) })
			c.versions = append(c.versions, *s)
		}
	}
	return c, nil
}

func git(dir string, args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return string(out), nil
}

// note reads one file, and says what is wrong with it. A note whose kind is not known keeps every word, and an empty one
// has no text.
func note(file []byte) (n release.Note, wrong string) {
	if !utf8.Valid(file) {
		return n, "left out, because it is not UTF-8 text"
	}
	all := release.OneLine(string(file))
	head, text, _ := strings.Cut(all, ":")
	kind, you, more := strings.Cut(head, ",")
	n.Kind = release.Kind(strings.ToLower(strings.TrimSpace(kind)))
	n.You = more && strings.EqualFold(strings.TrimSpace(you), "needs you")
	if !slices.Contains([]release.Kind{release.New, release.Better, release.Fixed}, n.Kind) || more && !n.You {
		n.Kind, text = release.Also, all
		wrong = `under "Also", because it does not begin with New:, Better: or Fixed:, or with "needs you" as in "New, needs you:"`
	}
	n.Text = strings.TrimSpace(text)
	switch {
	case n.Text == "":
		return release.Note{}, "left out, because it says nothing"
	case wrong == "" && lipgloss.Height(lipgloss.Wrap(n.Text, columns, "")) > 2:
		wrong = "longer than two lines on a phone"
	}
	return n, wrong
}

// headings are in the order in which they are shown.
var headings = []struct {
	kind release.Kind // none: what the user has to do, of any kind
	text string
}{{"", "You have to do something"}, {release.New, "New"}, {release.Better, "Better"}, {release.Fixed, "Fixed"}, {release.Also, "Also"}}

func place(n release.Note) int {
	for i, h := range headings {
		if n.You || h.kind == n.Kind {
			return i
		}
	}
	return len(headings)
}

func (c changes) changelog() string {
	var b strings.Builder
	b.WriteString("# Changelog\n\nBuilt from the files in `" + folder + "/`: change those, not this. A release that is not here has its notes [on GitHub](" + home + "/releases).\n")
	for _, v := range c.versions {
		b.WriteString("\n## " + v.Version + "\n\n" + markdown(v))
	}
	return b.String()
}

// body is the text of the release on GitHub.
func (c changes) body(version string) string {
	var parts []string
	if len(c.versions) > 0 && c.versions[0].Version == version {
		parts = append(parts, markdown(c.versions[0]))
	}
	if c.before != "" {
		parts = append(parts, "[Every change]("+home+"/compare/"+c.before+"..."+version+")\n")
	}
	return strings.Join(parts, "\n")
}

func markdown(v release.Version) string {
	var parts []string
	if v.Headline != "" {
		parts = append(parts, plain(v.Headline)+"\n")
	}
	for i, h := range headings {
		var list strings.Builder
		for _, n := range v.Notes {
			if place(n) == i {
				list.WriteString("- " + plain(n.Text) + "\n")
			}
		}
		if list.Len() > 0 {
			parts = append(parts, "### "+h.text+"\n\n"+list.String())
		}
	}
	return strings.Join(parts, "\n")
}

var (
	// GitHub tells a person about an @name, also behind a backslash. The invisible space after the @ keeps it from that.
	signs = strings.NewReplacer("@", "@&#8203;", `\`, `\\`, "`", "\\`", "*", `\*`, "_", `\_`, "[", `\[`, "]", `\]`, "<", `\<`, ">", `\>`, "#", `\#`, "|", `\|`, "~", `\~`, "&", `\&`, "$", `\$`)
	list  = regexp.MustCompile(`^(\d*)([-+.)=])`) // what makes a list or a heading at the start of a line
)

// plain is a text in Markdown that shows as it was written.
func plain(s string) string { return list.ReplaceAllString(signs.Replace(s), `$1\$2`) }
