package backlog

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		p := filepath.Join(dir, name)
		if err := errors.Join(os.MkdirAll(filepath.Dir(p), 0o700), os.WriteFile(p, []byte(text), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
}

func at(t *testing.T, s string) time.Time {
	t.Helper()
	out, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// The files in testdata/shop were written by Backlog.md 2.0.6, but for the README and the one with a conflict.
func TestLoadReadsWhatBacklogWrote(t *testing.T) {
	t.Parallel()
	p, err := Load("testdata/shop")
	if err != nil {
		t.Fatal(err)
	}
	if want := (Config{Name: "Parcel shop", Folder: "backlog", Statuses: []string{"To Do", "In Progress", "Review", "Done"}}); !reflect.DeepEqual(p.Config, want) {
		t.Errorf("got %+v, want %+v", p.Config, want)
	}
	var ids []string
	for _, k := range p.Tasks {
		ids = append(ids, k.ID+" "+k.Status)
	}
	if got, want := strings.Join(ids, ", "), "SHOP-1 In Progress, SHOP-1.1 Review, SHOP-2 To Do, SHOP-3 Done"; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	k := p.Tasks[0]
	order := 1000.0
	want := Task{
		ID: "SHOP-1", Status: "In Progress", Priority: "high", Assignees: []string{"@ana", "@bo"}, Labels: []string{"basket", "mail"}, Order: &order,
		Title:     `Say in the basket that a parcel is late: the carrier told us so, and "soon" is no answer for people who wait for it`,
		Created:   at(t, "2026-12-24T21:56:10Z"),
		Updated:   at(t, "2026-12-24T21:56:21.112Z"),
		Moved:     at(t, "2026-12-24T21:56:13.130Z"),
		Criteria:  []Item{{1, "The basket shows the new day", true}, {2, "Without a new day it says that the carrier did not tell us", false}},
		Finishing: []Item{{1, "The help page says it too", false}},
		Sections: []Section{
			{"Description", "People write to us because the basket says nothing.\n\n## What they see today\n\nA date that is over.\n\n```\n## not a heading\n```"},
			{"Implementation Plan", "1. Ask the carrier\n2. Show the day"},
			{"Implementation Notes", "The carrier answers in two forms."},
			{"Comments", "author: @bo\ncreated: 2026-12-24T21:56:16Z\n\n---\n\nWhich day counts?\n\n---"},
			{"Questions & answers", "### Q1\n\nAsked 2026-12-24T21:56:21Z\n\n> Which time zone?"},
		},
	}
	if !reflect.DeepEqual(k, want) {
		t.Errorf("got  %+v\nwant %+v", k, want)
	}
	if p.Tasks[1].Parent != "SHOP-1" || !reflect.DeepEqual(p.Tasks[2].Needs, []string{"SHOP-1"}) || p.Tasks[3].Section("Final Summary") != "It weighs." {
		t.Errorf("got %+v", p.Tasks[1:])
	}
}

// Backlog.md leaves out such a file without a word. A README beside the tasks is none, so it is no failure.
func TestInvariant8ATaskThatCannotBeReadIsNamed(t *testing.T) {
	t.Parallel()
	p, err := Load("testdata/shop")
	if err != nil || len(p.Unread) != 1 || p.Unread[0].File != "shop-4 - Send-it-back.md" || !errors.Is(p.Unread[0].Err, errConflict) {
		t.Errorf("got %v, %v", p.Unread, err)
	}
}

func TestInvariant5NothingInATaskReachesTheTerminal(t *testing.T) {
	t.Parallel()
	k, err := ParseTask([]byte("---\nid: SHOP-1\ntitle: \"a\\e[2J\\u202eb\\nc\"\nstatus: \"\\e]0;x\\aDone\"\nassignee: [\"\\e[1mana\"]\n---\n## Des\x1b[2Jcription\n\nx\x1b[31my\n\n## Acceptance Criteria\n- [ ] #1 o\x1b[Hne\n"))
	if err != nil {
		t.Fatal(err)
	}
	if k.Title != "ab c" || k.Status != "Done" || k.Assignees[0] != "ana" || k.Section("Description") != "xy" || k.Criteria[0].Text != "one" {
		t.Errorf("got %+v", k)
	}
	c, err := ParseConfig([]byte("project_name: \"a\\e[2Jb\"\nstatuses: [\"\\e[1mOpen\", Done]\n"))
	if err != nil || c.Name != "ab" || c.Statuses[0] != "Open" {
		t.Errorf("got %+v, %v", c, err)
	}
}

func TestATitleInEveryForm(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ yaml, want string }{
		"plain":                   {"title: Weigh a parcel", "Weigh a parcel"},
		"with a remark":           {"title: Weigh a parcel  # later", "Weigh a parcel"},
		"with a number sign":      {"title: Close #42", "Close"},
		"a number sign in a word": {"title: a#b", "a#b"},
		"with an address":         {"title: See https://example.com", "See https://example.com"},
		"folded, plain":           {"title: Weigh\n  a\n  parcel", "Weigh a parcel"},
		"folded":                  {"title: >-\n  Weigh a: \"big\"\n  # parcel", `Weigh a: "big" # parcel`},
		"folded, with a slash":    {"title: >-\n  \"a\" \\\n  b", `"a" \ b`},
		"folded with an end":      {"title: >\n    Weigh\n    a parcel\n\nid: SHOP-1", "Weigh a parcel"},
		"kept lines":              {"title: |-\n  Weigh\n  a parcel", "Weigh a parcel"},
		"single quotes":           {"title: 'Ana''s: parcel' # x", "Ana's: parcel"},
		"single quotes, folded":   {"title: 'Weigh\n  a parcel'", "Weigh a parcel"},
		"double quotes":           {`title: "say \"soon\" \u00e9 \x41 \\ \ud83d\udce6"`, `say "soon" é A \ 📦`},
		"double quotes, folded":   {"title: \"Weigh a \\\n  parcel\n  now\"", "Weigh a parcel now"},
		"on the next line":        {"title:\n  Weigh a parcel", "Weigh a parcel"},
		"of a Windows editor":     {"title: >-\r\n  Weigh\r\n  a parcel\r", "Weigh a parcel"},
		"none":                    {"title:", "SHOP-1"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			k, err := ParseTask([]byte("---\nid: SHOP-1\n" + c.yaml + "\nstatus: Done\n---\n"))
			if err != nil || k.Title != c.want || k.Status != "Done" {
				t.Errorf("got %q and %q, %v; want %q", k.Title, k.Status, err, c.want)
			}
		})
	}
}

func TestAListInEveryForm(t *testing.T) {
	t.Parallel()
	for yaml, want := range map[string][]string{
		"labels: []":                              nil,
		"labels:":                                 nil,
		"labels: web":                             {"web"},
		"labels: [web, \"a, b\", 'c''d'] # x":     {"web", "a, b", "c'd"},
		"labels: [\n  web,\n  mail,\n]":           {"web", "mail"},
		"labels:\n  - web # x\n  - 'a: b'\n":      {"web", "a: b"},
		"labels:\n- web\n# x\n- mail":             {"web", "mail"},
		"labels:\n  - >-\n    long\n    one\n  -": {"long one"},
	} {
		k, err := ParseTask([]byte("---\nid: SHOP-1\n" + yaml + "\nstatus: Done\n---\n"))
		if err != nil || !reflect.DeepEqual(k.Labels, want) || k.Status != "Done" {
			t.Errorf("%q: got %q, %v; want %q", yaml, k.Labels, err, want)
		}
	}
}

func TestWhatIsNoTaskSaysWhy(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ text, why string }{
		"empty":                   {"", "no header"},
		"no header":               {"# Weigh a parcel\n", "no header"},
		"a header without an end": {"---\nid: SHOP-1\ntitle: x\n", "its header has no end"},
		"no id":                   {"---\ntitle: x\n---\n", "no id"},
		"an odd id":               {"---\nid: ../x\n---\n", "no id"},
		"a line that is nothing":  {"---\nid: SHOP-1\nwhat\n---\n", "line 3"},
		"two values in one":       {"---\nid: SHOP-1\ntitle: Broken: colon\n---\n", "title"},
		"a quote without an end":  {"---\nid: SHOP-1\ntitle: \"x\nstatus: Done\n---\n", "title"},
		"text after a quote":      {"---\nid: SHOP-1\ntitle: \"x\" y\n---\n", "title"},
		"a list without an end":   {"---\nid: SHOP-1\nlabels: [a, b\nstatus: Done\n---\n", "labels"},
		"an alias":                {"---\nid: SHOP-1\ntitle: *x\n---\n", "title"},
		"a map for a title":       {"---\nid: SHOP-1\ntitle: {a: b}\n---\n", "title"},
		"an odd escape":           {"---\nid: SHOP-1\ntitle: \"\\q\"\n---\n", "title"},
		"half an escape":          {"---\nid: SHOP-1\ntitle: \"\\u12\"\n---\n", "title"},
		"a conflict in its text":  {"---\nid: SHOP-1\n---\n<<<<<<< HEAD\na\n=======\nb\n>>>>>>> x\n", "conflict"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := ParseTask([]byte(c.text)); err == nil || !strings.Contains(err.Error(), c.why) {
				t.Errorf("got %v, want something about %q", err, c.why)
			}
		})
	}
	// What Lens does not use may be anything.
	if _, err := ParseTask([]byte("---\nid: SHOP-1\nmine: *x\nother: {a: b}\n? odd\n---\n")); err == nil {
		t.Error("a line that is no key was passed over")
	}
	if k, err := ParseTask([]byte("---\nid: shop-1\nmine: *x\nother: {a: b}\n---\n")); err != nil || k.ID != "SHOP-1" {
		t.Errorf("got %+v, %v", k, err)
	}
}

// A task that a person wrote has none of the marks around its parts.
func TestATaskWrittenByHand(t *testing.T) {
	t.Parallel()
	k, err := ParseTask([]byte("\ufeff---\nid: SHOP-9\ntitle: x\n---\nLoose words\n\n## Description\n\nWhy\n```\n## code\n```\n### Small\n\n" +
		"## Acceptance criteria\n\n- [X] up\n* [ ] #7 a long\n  one\n- no box\n\n## Risks\n\nNone\n"))
	if err != nil {
		t.Fatal(err)
	}
	if want := []Section{{"", "Loose words"}, {"Description", "Why\n```\n## code\n```\n### Small"}, {"Risks", "None"}}; !reflect.DeepEqual(k.Sections, want) {
		t.Errorf("got %q, want %q", k.Sections, want)
	}
	if want := []Item{{1, "up", true}, {7, "a long one", false}}; !reflect.DeepEqual(k.Criteria, want) {
		t.Errorf("got %v, want %v", k.Criteria, want)
	}
}

func TestAMarkWithoutAnEndHidesNothing(t *testing.T) {
	t.Parallel()
	const code = "```\n<!-- AC:BEGIN -->\n```"
	k, err := ParseTask([]byte("---\nid: SHOP-9\n---\n## Description\n<!-- SECTION:DESCRIPTION:BEGIN -->\nWhy\n" + code + "\n\n## Risks\n\nNone\n"))
	if want := []Section{{"Description", "Why\n" + code}, {"Risks", "None"}}; err != nil || !reflect.DeepEqual(k.Sections, want) {
		t.Errorf("got %q, %v; want %q", k.Sections, err, want)
	}
}

// When a task moved decides which of its copies in several worktrees is right.
func TestWhenATaskMoved(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ yaml, want string }{
		"its own time":         {"updated_date: '2026-03-03T00:00:00Z'\nfield_updated_at:\n  status: '2026-02-02T00:00:00.5Z'\n", "2026-02-02T00:00:00.5Z"},
		"only others have one": {"updated_date: '2026-03-03T00:00:00Z'\nfield_updated_at:\n  content: '2026-02-02T00:00:00Z'\n", "2026-01-01T00:00:00Z"},
		"an older Backlog.md":  {"updated_date: '2026-03-03 10:20'\n", "2026-03-03T10:20:00Z"},
		"never changed":        {"", "2026-01-01T00:00:00Z"},
	} {
		k, err := ParseTask([]byte("---\nid: SHOP-1\ncreated_date: 2026-01-01\n" + c.yaml + "---\n"))
		if err != nil || !k.Moved.Equal(at(t, c.want)) {
			t.Errorf("%s: got %v, %v; want %s", name, k.Moved, err, c.want)
		}
	}
}

func TestStages(t *testing.T) {
	t.Parallel()
	c := Config{Statuses: []string{"To Do", "In Progress", "Review", "Done"}}
	for status, want := range map[string]struct {
		column int
		stage  Stage
	}{"to do": {0, ToDo}, "In Progress": {1, Active}, " review ": {2, Active}, "DONE": {3, Done}, "Nowhere": {-1, NoStage}, "": {-1, NoStage}} {
		if column := c.Column(status); column != want.column || c.Stage(status) != want.stage {
			t.Errorf("%q: got %d and %q, want %d and %q", status, column, c.Stage(status), want.column, want.stage)
		}
	}
	if one := (Config{Statuses: []string{"Open"}}); one.Stage("open") != ToDo {
		t.Errorf("the only status is %q", one.Stage("open"))
	}
}

func TestWhereTheFolderIs(t *testing.T) {
	t.Parallel()
	const task = "---\nid: ODD-1\ntitle: x\nstatus: Done\n---\n"
	for name, c := range map[string]struct {
		files map[string]string
		want  string // the folder, or what the error says
	}{
		"backlog":              {map[string]string{"backlog/config.yml": "project_name: a\n", "backlog/tasks/odd-1 - x.md": task}, "backlog"},
		"hidden":               {map[string]string{".backlog/config.yml": "project_name: a\n", ".backlog/tasks/odd-1 - x.md": task}, ".backlog"},
		"named in the project": {map[string]string{"backlog.config.yml": "backlog_directory: \"docs/work\"\n", "docs/work/tasks/odd-1 - x.md": task}, "docs/work"},
		"project without it":   {map[string]string{"backlog.config.yml": "project_name: a\n", "backlog/tasks/odd-1 - x.md": task}, "backlog"},
		"outside":              {map[string]string{"backlog.config.yml": "backlog_directory: ../x\n"}, "outside"},
		"broken":               {map[string]string{"backlog/config.yml": "statuses: [a\n"}, "statuses"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			write(t, dir, c.files)
			switch p, err := Load(dir); {
			case err != nil && !strings.Contains(err.Error(), c.want), errors.Is(err, fs.ErrNotExist):
				t.Errorf("got %v, want %q", err, c.want)
			case err == nil && (p.Config.Folder != c.want || len(p.Tasks) != 1 || len(p.Config.Statuses) != 3):
				t.Errorf("got %+v", p)
			}
		})
	}
	// A folder that is only called backlog belongs to somebody else.
	dir := t.TempDir()
	write(t, dir, map[string]string{"backlog/tasks/odd-1 - x.md": task})
	if _, err := Load(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("got %v", err)
	}
	// A new project has no task yet, and that is no failure.
	dir = t.TempDir()
	write(t, dir, map[string]string{"backlog/config.yml": "projects: [\"./api\", ./web]\n"})
	if p, err := Load(dir); err != nil || len(p.Tasks) != 0 || !reflect.DeepEqual(p.Config.Projects, []string{"./api", "./web"}) {
		t.Errorf("got %+v, %v", p, err)
	}
}

func TestInvariant8AFolderThatCannotBeRead(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, dir, map[string]string{"backlog/config.yml": "", "backlog/tasks": "no folder", "b/backlog/config.yml": "", "b/backlog/tasks/odd-1.md": strings.Repeat("x", limit+1)})
	if p, err := Load(dir); err == nil {
		t.Errorf("got %+v and no error", p)
	}
	if err := os.Mkdir(filepath.Join(dir, "b/backlog/tasks/odd-2.md"), 0o700); err != nil {
		t.Fatal(err)
	}
	if p, err := Load(filepath.Join(dir, "b")); err != nil || len(p.Unread) != 2 {
		t.Errorf("got %+v, %v", p, err)
	}
}

// The order is that of the board, and not that of the names of the files.
func TestTheOrderOfTheBoard(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	files := map[string]string{"backlog/config.yml": ""}
	for name, order := range map[string]string{"ODD-1": "", "ODD-10": "", "ODD-2": "", "ODD-2.1": "", "ODD-3": "ordinal: 2000", "ODD-4": "ordinal: 1000.5"} {
		files["backlog/tasks/"+strings.ToLower(name)+" - x.md"] = "---\nid: " + name + "\n" + order + "\n---\n"
	}
	write(t, dir, files)
	p, err := Load(dir)
	var got []string
	for _, k := range p.Tasks {
		got = append(got, k.ID)
	}
	if want := []string{"ODD-4", "ODD-3", "ODD-1", "ODD-2", "ODD-2.1", "ODD-10"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, %v; want %v", got, err, want)
	}
}

func FuzzParseTask(f *testing.F) {
	files, err := filepath.Glob("testdata/shop/backlog/tasks/*.md")
	if err != nil || len(files) == 0 {
		f.Fatal("no files to begin with")
	}
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(b)
	}
	f.Add([]byte("---\nid: A-1\ntitle: \"\\u12\nlabels: [a,\n- >\n---\n## \n- [ ] \n"))
	f.Fuzz(func(t *testing.T, b []byte) {
		k, err := ParseTask(b)
		if err == nil && !id.MatchString(k.ID) {
			t.Errorf("a task without an id: %+v", k)
		}
		if strings.ContainsRune(k.Title+k.Status, 0x1b) {
			t.Errorf("a code came through: %q", k.Title)
		}
	})
}
