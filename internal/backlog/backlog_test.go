package backlog

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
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

// load reads one folder alone, with its settings.
func load(dir string) (core.Copy, Config) { return new(Reader).copy(dir) }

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
	p, config := load("testdata/shop")
	if p.Err != nil {
		t.Fatal(p.Err)
	}
	if want := (Config{Name: "Parcel shop", Folder: "backlog", Statuses: []string{"To Do", "In Progress", "Review", "Done"}}); !reflect.DeepEqual(config, want) {
		t.Errorf("got %+v, want %+v", config, want)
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
	want := core.Task{
		File: "shop-1 - Say-in-the-basket-that-a-parcel-is-late-the-carrier-told-us-so-and-soon-is-no-answer-for-people-who-wait-for-it.md",
		ID:   "SHOP-1", Status: "In Progress", Priority: "high", Assignees: []string{"@ana", "@bo"}, Labels: []string{"basket", "mail"}, Order: &order,
		Title:   `Say in the basket that a parcel is late: the carrier told us so, and "soon" is no answer for people who wait for it`,
		Created: at(t, "2026-12-24T21:56:10Z"),
		Updated: at(t, "2026-12-24T21:56:21.112Z"),
		Moved:   at(t, "2026-12-24T21:56:13.130Z"), Given: at(t, "2026-12-24T21:56:13.130Z"),
		Criteria:  []core.Check{{Number: 1, Place: 1, Text: "The basket shows the new day", Checked: true}, {Number: 2, Place: 2, Text: "Without a new day it says that the carrier did not tell us"}},
		Finishing: []core.Check{{Number: 1, Place: 1, Text: "The help page says it too"}},
		Parts: []core.Passage{
			{Name: "Description", Text: "People write to us because the basket says nothing.\n\n## What they see today\n\nA date that is over.\n\n```\n## not a heading\n```"},
			{Name: "Implementation Plan", Text: "1. Ask the carrier\n2. Show the day"},
			{Name: "Implementation Notes", Text: "The carrier answers in two forms."},
			{Name: "Comments", Text: "author: @bo\ncreated: 2026-12-24T21:56:16Z\n\n---\n\nWhich day counts?\n\n---"},
			{Name: "Questions & answers", Text: "### Q1\n\nAsked 2026-12-24T21:56:21Z\n\n> Which time zone?"},
		},
		Asks: []core.Question{{Number: 1, Text: "Which time zone?", At: at(t, "2026-12-24T21:56:21Z")}},
	}
	want.Path = "testdata/shop/backlog/tasks/" + want.File
	if !reflect.DeepEqual(k, want) {
		t.Errorf("got  %+v\nwant %+v", k, want)
	}
	if p.Tasks[1].Parent != "SHOP-1" || !reflect.DeepEqual(p.Tasks[2].Needs, []string{"SHOP-1"}) || p.Tasks[3].Passage("Final Summary") != "It weighs." {
		t.Errorf("got %+v", p.Tasks[1:])
	}
}

// Backlog.md leaves out such a file without a word. A README beside the tasks is none, so it is no failure.
func TestInvariant8ATaskThatCannotBeReadIsNamed(t *testing.T) {
	t.Parallel()
	p, _ := load("testdata/shop")
	if p.Err != nil || len(p.Unread) != 1 || p.Unread[0].Name != "shop-4 - Send-it-back.md" || !errors.Is(p.Unread[0].Err, errConflict) {
		t.Errorf("got %v, %v", p.Unread, p.Err)
	}
}

func TestInvariant5NothingInATaskReachesTheTerminal(t *testing.T) {
	t.Parallel()
	k, err := ParseTask([]byte("---\nid: SHOP-1\ntitle: \"a\\e[2J\\u202eb\\nc\"\nstatus: \"\\e]0;x\\aDone\"\nassignee: [\"\\e[1mana\"]\n---\n## Des\x1b[2Jcription\n\nx\x1b[31my\n\n## Acceptance Criteria\n- [ ] #1 o\x1b[Hne\n"))
	if err != nil {
		t.Fatal(err)
	}
	if k.Title != "ab c" || k.Status != "Done" || k.Assignees[0] != "ana" || k.Passage("Description") != "xy" || k.Criteria[0].Text != "one" {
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
	if want := []core.Passage{{Name: "", Text: "Loose words"}, {Name: "Description", Text: "Why\n```\n## code\n```\n### Small"}, {Name: "Acceptance criteria", Text: "- no box"}, {Name: "Risks", Text: "None"}}; !reflect.DeepEqual(k.Parts, want) {
		t.Errorf("got %q, want %q", k.Parts, want)
	}
	if want := []core.Check{{Number: 1, Place: 1, Text: "up", Checked: true}, {Number: 7, Text: "a long one"}}; !reflect.DeepEqual(k.Criteria, want) {
		t.Errorf("got %v, want %v", k.Criteria, want)
	}
}

func TestAMarkWithoutAnEndHidesNothing(t *testing.T) {
	t.Parallel()
	const code = "```\n<!-- AC:BEGIN -->\n```"
	k, err := ParseTask([]byte("---\nid: SHOP-9\n---\n## Description\n<!-- SECTION:DESCRIPTION:BEGIN -->\nWhy\n" + code + "\n\n## Risks\n\nNone\n"))
	if want := []core.Passage{{Name: "Description", Text: "Why\n" + code}, {Name: "Risks", Text: "None"}}; err != nil || !reflect.DeepEqual(k.Parts, want) {
		t.Errorf("got %q, %v; want %q", k.Parts, err, want)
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
			switch p, config := load(dir); {
			case p.Err != nil && !strings.Contains(p.Err.Error(), c.want):
				t.Errorf("got %v, want %q", p.Err, c.want)
			case p.Err == nil && (config.Folder != c.want || len(p.Tasks) != 1 || len(p.Statuses) != 3):
				t.Errorf("got %+v", p)
			}
		})
	}
	// A folder that is only called backlog belongs to somebody else.
	dir := t.TempDir()
	write(t, dir, map[string]string{"backlog/tasks/odd-1 - x.md": task})
	if p, _ := load(dir); !reflect.DeepEqual(p, core.Copy{}) {
		t.Errorf("got %+v", p)
	}
	// A new project has no task yet, and that is no failure.
	dir = t.TempDir()
	write(t, dir, map[string]string{"backlog/config.yml": "projects: [\"./api\", ./web]\n"})
	if p, config := load(dir); p.Err != nil || len(p.Tasks) != 0 || !reflect.DeepEqual(config.Projects, []string{"./api", "./web"}) {
		t.Errorf("got %+v, %+v", p, config)
	}
}

func TestInvariant8AFolderThatCannotBeRead(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, dir, map[string]string{"backlog/config.yml": "", "backlog/tasks": "no folder", "b/backlog/config.yml": "", "b/backlog/tasks/odd-1.md": "no header"})
	if p, _ := load(dir); p.Err == nil {
		t.Errorf("got %+v and no error", p)
	}
	if err := os.Mkdir(filepath.Join(dir, "b/backlog/tasks/odd-2.md"), 0o700); err != nil {
		t.Fatal(err)
	}
	if p, _ := load(filepath.Join(dir, "b")); p.Err != nil || len(p.Unread) != 2 {
		t.Errorf("got %+v", p)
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

// Nothing that somebody wrote is left out only because it is not where Backlog.md would write it.
func TestNothingOfATextIsLeftOut(t *testing.T) {
	t.Parallel()
	k, err := ParseTask([]byte("---\nid: A-1\n---\n## Implementation Notes\n\nfirst\n\n## Acceptance Criteria\n<!-- AC:BEGIN -->\nMust be fast.\n- [x] #1 one\n  goes on\n- two\n<!-- AC:END -->\n\n## Definition of Done\n\nwhen it works\n\n## Implementation Notes\n\nsecond\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := k.Passage("Implementation Notes"); got != "first\n\nsecond" {
		t.Errorf("the notes are %q", got)
	}
	if !reflect.DeepEqual(k.Criteria, []core.Check{{Number: 1, Place: 1, Text: "one goes on", Checked: true}}) || k.Passage("Acceptance Criteria") != "Must be fast.\n- two" || k.Passage("Definition of Done") != "when it works" {
		t.Errorf("got %+v and %+v", k.Criteria, k.Parts)
	}
	if k, _ = ParseTask([]byte("---\nid: A-1\n---\n## Acceptance Criteria\n<!-- AC:BEGIN -->\n- [ ] #1 one\n<!-- AC:END -->\n<!-- something -->\n")); len(k.Parts) != 0 {
		t.Errorf("there is more: %+v", k.Parts)
	}
}

func TestTheTimeOfWhoDoesIt(t *testing.T) {
	t.Parallel()
	at := func(s string) time.Time { v, _ := time.Parse(time.DateOnly, s); return v }
	for head, want := range map[string]time.Time{
		"field_updated_at:\n  status: 2026-02-01\n  assignee: 2026-03-01": at("2026-03-01"),
		"field_updated_at:\n  status: 2026-02-01":                         at("2026-02-01"),
		"updated_date: 2026-04-01":                                        at("2026-04-01"),
	} {
		k, err := ParseTask([]byte("---\nid: A-1\ncreated_date: 2026-01-01\n" + head + "\n---\n"))
		if err != nil || !k.Given.Equal(want) {
			t.Errorf("%q gives %v, %v", head, k.Given, err)
		}
	}
}

var listed = regexp.MustCompile(`^  (?:\[([A-Z]+)\] )?([A-Z]+-[\d.]+) - (.*?)(?: \(ac: (\d+)/(\d+)\))?$`)

// SC-002: Lens and Backlog.md say the same about a project. testdata/shop.txt is what "tools/backlog task list --plain"
// said in testdata/shop, so CI needs no npx. Save it again when the version in tools/backlog changes.
func TestLensSaysWhatBacklogSays(t *testing.T) {
	t.Parallel()
	saved, err := os.ReadFile("testdata/shop.txt")
	if err != nil {
		t.Fatal(err)
	}
	var want, got []string
	status := ""
	for l := range strings.Lines(string(saved)) {
		l = strings.TrimSuffix(l, "\n")
		if m := listed.FindStringSubmatch(l); m != nil {
			want = append(want, strings.Join([]string{status, m[2], m[3], strings.ToLower(m[1]), cmp.Or(m[4], "0"), cmp.Or(m[5], "0")}, "|"))
		} else if l != "" {
			status = strings.TrimSuffix(l, ":")
		}
	}
	c, _ := load("testdata/shop")
	for _, col := range core.Join("/shop", "shop", []core.Copy{c}).Columns() {
		for _, k := range col.Tasks {
			got = append(got, fmt.Sprintf("%s|%s|%s|%s|%d|%d", col.Name, k.ID, k.Title, k.Priority, k.Met(), len(k.Criteria)))
		}
	}
	if len(want) != 4 || !slices.Equal(got, want) {
		t.Errorf("Lens says\n%s\nand Backlog.md\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A question that has no answer says that the next step is not the agent's. The words of a question or an answer do not.
func TestTheOpenQuestionsOfATask(t *testing.T) {
	t.Parallel()
	const begin, end = "---\nid: A-1\n---\n## Questions & answers\n\n<!-- SECTION:QUESTIONS:BEGIN -->\n", "<!-- SECTION:QUESTIONS:END -->\n"
	for name, c := range map[string]struct {
		text string
		want []core.Question
	}{
		"open":             {begin + "### Q1\n\nAsked 2026-12-25T13:21:32Z\n\n> Is it wide enough?\n" + end, []core.Question{{Number: 1, Text: "Is it wide enough?", At: at(t, "2026-12-25T13:21:32Z")}}},
		"answered":         {begin + "### Q1\n\nAsked 2026-12-25T13:21:32Z\n\n> Is it wide enough?\n\nAnswered 2026-12-25T13:21:36Z\n\n> Yes.\n" + end, nil},
		"one of two":       {begin + "### Q1\n\nAsked 2026-12-25T13:21:32Z\n\n> One?\n\nAnswered 2026-12-25T13:21:36Z by @sam\n\n> Yes.\n\n### Q2\n\nAsked 2026-12-25T13:21:33Z by @sam\n\n> Which colour?\n>\n> Blue or green.\n" + end, []core.Question{{Number: 2, Text: "Which colour? Blue or green.", By: "@sam", At: at(t, "2026-12-25T13:21:33Z")}}},
		"it only says so":  {begin + "### Q1\n\nAsked 2026-12-25T13:21:32Z\n\n> What is this?\n>\n> Answered 2026-12-25T13:21:36Z\n>\n> ### Q2\n" + end, []core.Question{{Number: 1, Text: "What is this? Answered 2026-12-25T13:21:36Z ### Q2", At: at(t, "2026-12-25T13:21:32Z")}}},
		"no time":          {begin + "### Q1\n\nAsked soon\n\n> Now?\n" + end, []core.Question{{Number: 1, Text: "Now?"}}},
		"one number twice": {begin + "### Q1\n\n> One?\n\n### Q1\n\n> Two?\n" + end, []core.Question{{Text: "One?"}, {Text: "Two?"}}},
		"no number":        {begin + "### Quick\n\n> One?\n" + end, []core.Question{{Text: "One?"}}},
		"no words":         {begin + "### Q1\n\nAsked 2026-12-25T13:21:32Z\n" + end, nil},
		"another part":     {"---\nid: A-1\n---\n## Description\n\n### Q1\n\nAsked 2026-12-25T13:21:32Z\n\n> Waits on you?\n", nil},
	} {
		if k, err := ParseTask([]byte(c.text)); err != nil || !slices.Equal(k.Asks, c.want) {
			t.Errorf("%s: got %+v, %v, want %+v", name, k.Asks, err, c.want)
		}
	}
}

// Backlog.md is told the place of a line, and it counts only the lines in its own form. These were tried with 2.0.6.
func TestThePlaceOfALineIsThatOfBacklog(t *testing.T) {
	t.Parallel()
	k, err := ParseTask([]byte("---\nid: A-1\n---\n## Acceptance Criteria\n- [ ] outside\n<!-- AC:BEGIN -->\n- [ ] #1 one\n  goes on\n  - [ ] #2 moved in\n* [ ] #3 a star\n- [ ]no space\n- [x]   #9 wide\n<!-- AC:END -->\n\n## Notes\n\n## Acceptance Criteria\n- [ ] #1 second\n\n## Definition of Done\n- [ ] #4 its own\n"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range slices.Concat(k.Criteria, k.Finishing) {
		got = append(got, fmt.Sprintf("%d %s", c.Place, c.Text))
	}
	if want := []string{"1 outside", "2 one goes on", "0 moved in", "0 a star", "3 wide", "4 second", "1 its own"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
