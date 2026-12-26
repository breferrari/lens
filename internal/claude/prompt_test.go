package claude

import (
	"cmp"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
)

const captures = "../world/testdata/claude-code-2.1.357"

// why gives the reason for each refusal in index.json. The words there come from a throwaway script.
var why = map[string]string{
	"Rex does not say it is blocked":                notAsking,
	"the cursor is on the free text row":            onFreeText,
	"text has been typed into the prompt":           typed,
	"takes several answers":                         pickMany,
	"several questions in one":                      manyQuestions,
	"a permission of a kind it does not know":       plan,
	"the top of the prompt is not on screen":        notWhole,
	"part of the prompt is hidden":                  hidden,
	"the lines above do not fit":                    doesNotFit,
	"the terminal does not say which command it is": unknownKind,
}

// folder is where the sessions ran whose captures do not record it. It stands on their first screens.
const folder = "/invented/made-up-folder-made-up-folder-made-up-folder-made-u"

type capture struct {
	session core.Session
	seen    core.Seen
	offer   []string
	refuse  string
}

// load reads every capture, with the terminal's words translated as internal/rex does it.
func load(t testing.TB) map[string]capture {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(captures, "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	var index map[string]struct {
		SessionPID int
		CWD        string
		Above      int
		Records    []struct {
			State, Kind, Msg string
			UpdatedAt        string `json:"updated_at"`
			Owner            struct{ PID int }
		}
		Want struct {
			Offer  []string
			Refuse string
		}
	}
	if err := json.Unmarshal(b, &index); err != nil {
		t.Fatal(err)
	}
	states := map[string]core.State{"blocked": core.Asking, "working": core.Working, "idle": core.AtRest, "done": core.AtRest}
	out := map[string]capture{}
	for name, c := range index {
		text, err := os.ReadFile(filepath.Join(captures, name+".txt"))
		if err != nil {
			t.Fatal(err)
		}
		var r []core.Record
		for _, x := range c.Records {
			r = append(r, core.Record{ID: x.UpdatedAt, State: states[x.State], Kind: x.Kind, Msg: core.Clean(x.Msg), PID: x.Owner.PID})
		}
		out[name] = capture{
			session: core.Session{PID: c.SessionPID, Folder: cmp.Or(c.CWD, folder)},
			seen:    core.Seen{Pane: "p", Before: r, After: slices.Clone(r), Lines: screen(string(text)), Above: c.Above},
			offer:   c.Want.Offer, refuse: c.Want.Refuse,
		}
	}
	return out
}

func screen(text string) []core.Line {
	var out []core.Line
	for l := range strings.Lines(text) {
		l = strings.TrimSuffix(l, "\n")
		out = append(out, core.Line{Text: core.Clean(l), Raw: l})
	}
	return out
}

func texts(lines []core.Line) string {
	var out []string
	for _, l := range lines {
		out = append(out, l.Text)
	}
	return strings.Join(out, "\n")
}

func (c capture) read() core.Prompt { return Agent{}.Prompt(c.session, c.seen) }

// with gives the same capture with another screen.
func (c capture) with(text string) capture {
	c.seen.Lines = screen(text)
	return c
}

func offered(p core.Prompt) []string {
	var out []string
	for _, a := range p.Answers {
		out = append(out, a.Key+" "+a.Text)
	}
	return out
}

// refused checks a refusal: a reason, and nothing that could be typed.
func refused(t *testing.T, p core.Prompt, reason string) {
	t.Helper()
	if p.Refusal != reason || len(p.Answers) != 0 || p.Part != (core.Part{}) {
		t.Errorf("got %q, %q, part %v; want only the reason %q", p.Refusal, offered(p), p.Part, reason)
	}
}

func TestPromptOfEachCapture(t *testing.T) {
	t.Parallel()
	all := load(t)
	files, err := filepath.Glob(filepath.Join(captures, "*.txt"))
	if err != nil || len(files) != len(all) || len(all) == 0 {
		t.Fatalf("%d captures and %d in the index, %v", len(files), len(all), err)
	}
	for name, c := range all {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := c.read()
			if c.refuse != "" {
				if why[c.refuse] == "" {
					t.Fatalf("no reason stands for %q", c.refuse)
				}
				refused(t, p, why[c.refuse])
				return
			}
			if p.Refusal != "" || !slices.Equal(offered(p), c.offer) {
				t.Fatalf("got %q, %q; want %q", p.Refusal, offered(p), c.offer)
			}
			part, ok := p.Part.Of(p.Seen)
			if !ok || !strings.HasPrefix(part[0].Text, "────") || !strings.HasSuffix(part[len(part)-1].Text, "esc to cancel") {
				t.Errorf("the part is\n%s", texts(part))
			}
			if strings.Count(texts(part), "────") > strings.Count(part[0].Text, "────") {
				t.Errorf("the part holds more than one top line:\n%s", texts(part))
			}
		})
	}
}

func TestRequestHoldsWhatOnlyTheScreenShows(t *testing.T) {
	t.Parallel()
	all := load(t)
	for name, want := range map[string]string{
		"question":        "Ask · Empty cart\n\nWhat should the empty cart show?",
		"question-barred": "Ask · Snack\n\n│ Which snack should the imaginary team bring\n│ to the Friday offsite?",
		"permission":      "Bash command\nCreate empty file one.txt\n\ntouch one.txt\n\nDo you want to proceed?",
		"subagent":        "Bash command · from the general-purpose agent\nCreate empty file named sub1\n\ntouch sub1\n\nDo you want to proceed?",
		"edit":            "Edit file\nlist.txt\n\n1  one\n2 -two\n2 +2\n3  three\n\nDo you want to make this edit to list.txt?",
		"fetch":           "Fetch · from the web-fetch agent\nClaude wants to fetch content from example.com\n\nurl: https://example.com/\nprompt: title\n\nDo you want to allow Claude to fetch this content?",
		"search":          "Tool use\n│ Claude wants to search the web for: height of a giraffe\n\nWeb Search(\"height of a giraffe\")\n\n│ This tool: Web Search\nDo you want to proceed?",
		"mcp":             "Tool use\nshop — Set Price Tool: (MCP)\n\nproduct: \"Blue mug\"\nprice: 12\nnote: \"made up\"\n\nAbout the shop — Set Price Tool:\n│ Set the price of a made-up product\n\n│ This tool: shop — Set Price\nDo you want to proceed?",
	} {
		if got := all[name].read().Request; got != want {
			t.Errorf("%s:\n%s\nwant\n%s", name, got, want)
		}
	}
	if got := all["long-mcp"].read().Request; !strings.Contains(got, "ZEBRA") {
		t.Errorf("the end of a long argument is missing:\n%s", got)
	}
}

func TestQuestionShowsDescriptionsAndTheWayToThePane(t *testing.T) {
	t.Parallel()
	p := load(t)["question-barred"].read()
	want := []core.Answer{
		{Key: "1", Text: "Dried mango", More: "Chewy and sweet."},
		{Key: "2", Text: "Pão de queijo", More: "Warm cheese bread from the bakery down the street."},
		{Key: "3", Text: "Trail mix (nuts · seeds · dark chocolate)", More: "Packed in single-serving bags."},
	}
	if !slices.Equal(p.Answers, want) || !slices.Equal(p.ByHand, []string{"Type something else"}) {
		t.Errorf("got %+v and by hand %q", p.Answers, p.ByHand)
	}
}

// Invariant 2: nothing is offered where something was typed, or where a key would be typed as text.
func TestInvariant2NoOfferOverTypedText(t *testing.T) {
	t.Parallel()
	all := load(t)
	for _, name := range []string{"freetext-typed", "digit-in-freetext"} {
		refused(t, all[name].read(), typed)
	}
	for _, name := range []string{"freetext", "cursor-on-freetext"} {
		refused(t, all[name].read(), onFreeText)
	}
	moved := texts(all["freetext-typed"].seen.Lines)
	moved = strings.Replace(moved, "  ❯ 3. ", "    3. ", 1)
	moved = strings.Replace(moved, "    1. Open", "  ❯ 1. Open", 1)
	refused(t, all["freetext-typed"].with(moved).read(), typed)
	for _, name := range []string{"permission", "edit", "read-outside", "mcp", "search"} {
		c := all[name]
		for _, x := range []string{"Yes", "No"} {
			text := texts(c.seen.Lines)
			i := strings.LastIndex(text, ". "+x+"\n")
			refused(t, c.with(text[:i]+". "+x+", and wait"+text[i+2+len(x):]).read(), unreadable)
		}
	}
}

// Invariant 4: whatever grants more than this one request is marked, and says all that it grants.
func TestInvariant4LastingAnswersNameTheirWholeRule(t *testing.T) {
	t.Parallel()
	bash := []string{"always allow access to " + folder + " from this project", "switch to auto mode · auto mode handles these prompts for you"}
	edits := []string{"switch to accept edits (auto-approve file edits and common file commands) for this session (shift+tab)"}
	site := []string{"don't ask again for example.com"}
	outside := []string{"allow reading from /invented/made-up-folder-made-up-folder-made-up-folder-/outside during this session"}
	tool := []string{"don't ask again for shop - set_price (MCP) in this project"}
	search := []string{"don't ask again for Web Search in this project"}
	rules := map[string][]string{
		"permission": bash, "numbered-command": bash, "resumed": bash, "same-1": bash, "same-2": bash, "subagent": bash,
		"small-50x40": bash, "edit": edits, "edit-50": edits, "write": edits, "write-50": edits, "overwrite": edits, "overwrite-50": edits,
		"fetch": site, "fetch-50": site, "read-outside": outside, "read-outside-50": outside,
		"mcp": tool, "mcp-50": tool, "long-mcp": tool, "search": search, "search-50": search,
		"empty-line": edits, "long-file": edits, "long-change": edits, "note-variable": bash[1:], "note-folder": bash[1:],
		"search-wide": {"don't ask again for Web Search commands in /invented/a-made-up-folder/shop"},
		"mcp-wide":    {"don't ask again for shop — Set Price commands in /invented/a-made-up-folder/shop"},
		"question":    nil, "question-barred": nil, "question-planning": nil,
	}
	for name, c := range load(t) {
		if c.refuse != "" {
			continue
		}
		want, known := rules[name]
		if !known {
			t.Errorf("%s: this test does not know its rules", name)
		}
		var got []string
		for _, a := range c.read().Answers {
			once := rules[name] == nil || a.Text == "Yes" || a.Text == "No" || strings.HasPrefix(a.Text, "No, ")
			if a.Lasting == once || a.Lasting != (a.Rule != "") {
				t.Errorf("%s: %+v", name, a)
			}
			if a.Lasting {
				got = append(got, a.Rule)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}

// Each of these would be offered if Lens looked less closely at what it learned from the 100 prompts.
func TestInvariant2DamagedNewFormsAreNotOffered(t *testing.T) {
	t.Parallel()
	all := load(t)
	for _, c := range []struct{ name, capture, from, to, want string }{
		{"a line of the file is gone", "empty-line", "  2 \n", "", hidden},
		{"another note", "note-variable", "be checked before it runs", "be undone", unreadable},
		{"no note, and a row less", "note-variable", " A variable in this command can't be checked before it runs\n", "\n", unreadable},
		{"another answer in between", "note-variable", "Yes, and switch to auto mode · auto mode handles these prompts for you", "Yes, and always allow access to /invented from this project", unreadable},
	} {
		text := texts(all[c.capture].seen.Lines)
		if strings.Count(text, c.from) != 1 {
			t.Fatalf("%s: the capture has changed", c.name)
		}
		if p := all[c.capture].with(strings.Replace(text, c.from, c.to, 1)).read(); p.Refusal != c.want || len(p.Answers) > 0 {
			t.Errorf("%s: got %q, %q", c.name, p.Refusal, offered(p))
		}
	}
	for _, c := range []struct{ capture, from, to string }{
		{"search-wide", "commands in /invented/a-made-up-folder/shop", "commands in /invented/a-made-up-folder"},
		{"search-wide", "for Web Search commands", "for Web Fetch commands"},
		{"mcp-wide", "again for shop — Set Price", "again for shop — Set Prices"},
	} {
		text := texts(all[c.capture].seen.Lines)
		p := all[c.capture].with(strings.Replace(text, c.from, c.to, 1)).read()
		if len(p.Answers) != 2 || len(p.ByHand) != 1 {
			t.Errorf("%s with %q: a rule that is not known is offered: %q, %q", c.capture, c.to, p.Refusal, offered(p))
		}
	}
}

// Invariant 4: a permission whose whole rule is not known is not offered, and stays visible.
func TestInvariant4UnknownRuleIsNotOffered(t *testing.T) {
	t.Parallel()
	all := load(t)
	for name, c := range map[string]struct{ capture, old, new, held string }{
		"a rule nobody knows":      {"permission", "Yes, and switch to auto mode · auto mode handles these prompts for you", "Yes, and never ask again", "Yes, and never ask again"},
		"a folder cut short":       {"permission", "-made-u\n", "-ma…\n", ""},
		"a folder without a place": {"permission", folder, "this folder", "Yes, and always allow access to this folder from this project"},
		"another site":             {"fetch", "again for example.com", "again for example.org", "Yes, and don't ask again for example.org"},
		"every site":               {"fetch", "again for example.com", "again for any site", "Yes, and don't ask again for any site"},
		"another folder":           {"read-outside", "-/outside\n", "-\n", ""},
		"every tool":               {"mcp", "for this tool", "for any tool", "Yes, and don't ask again for any tool in this project"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			base := all[c.capture]
			text := texts(base.seen.Lines)
			i := strings.LastIndex(text, c.old)
			if i < 0 {
				t.Fatalf("%q is not in the capture", c.old)
			}
			p := base.with(text[:i] + c.new + text[i+len(c.old):]).read()
			if p.Refusal != "" || len(p.Answers) != len(base.offer)-1 || len(p.ByHand) != 1 || c.held != "" && p.ByHand[0] != c.held {
				t.Errorf("got %q, %q, by hand %q", p.Refusal, offered(p), p.ByHand)
			}
		})
	}
}

// Invariant 1: a look that spans two questions belongs to neither.
func TestInvariant1OnlyOneRecordThatHeldDuringTheLook(t *testing.T) {
	t.Parallel()
	c := load(t)["permission"]
	r := c.seen.Before[0]
	other := func(change func(*core.Record)) core.Record { x := r; change(&x); return x }
	next := other(func(r *core.Record) { r.ID = "later" })
	busy := core.Record{ID: "9", State: core.Working, PID: r.PID}
	for name, x := range map[string]struct {
		pid           int
		before, after []core.Record
		want          string
	}{
		"the same command asked again":    {r.PID, []core.Record{r}, []core.Record{next}, changed},
		"answered during the look":        {r.PID, []core.Record{r}, nil, changed},
		"asked during the look":           {r.PID, nil, []core.Record{r}, changed},
		"another text":                    {r.PID, []core.Record{r}, []core.Record{other(func(r *core.Record) { r.Msg += "x" })}, changed},
		"two ask at once":                 {r.PID, []core.Record{r, next}, []core.Record{r, next}, twoAtOnce},
		"another one asks after":          {r.PID, []core.Record{r}, []core.Record{r, next}, twoAtOnce},
		"another program asks":            {r.PID + 1, []core.Record{r}, []core.Record{r}, otherProgram},
		"no process number":               {0, []core.Record{other(func(r *core.Record) { r.PID = 0 })}, []core.Record{other(func(r *core.Record) { r.PID = 0 })}, otherProgram},
		"no id":                           {r.PID, []core.Record{other(func(r *core.Record) { r.ID = "" })}, []core.Record{other(func(r *core.Record) { r.ID = "" })}, changed},
		"no record":                       {r.PID, nil, nil, notAsking},
		"it works":                        {r.PID, []core.Record{busy}, []core.Record{busy}, notAsking},
		"a subagent goes on meanwhile":    {r.PID, []core.Record{r, busy}, []core.Record{{ID: "10", State: core.Working, PID: r.PID}, r}, ""},
		"a kind nobody knows":             {r.PID, []core.Record{other(func(r *core.Record) { r.Kind = "dream" })}, []core.Record{other(func(r *core.Record) { r.Kind = "dream" })}, unknownKind},
		"a tool nobody knows":             {r.PID, []core.Record{other(func(r *core.Record) { r.Msg = "approve Skill: x" })}, []core.Record{other(func(r *core.Record) { r.Msg = "approve Skill: x" })}, unknownKind},
		"another command than on screen":  {r.PID, []core.Record{other(func(r *core.Record) { r.Msg = "approve Bash: touch two.txt" })}, []core.Record{other(func(r *core.Record) { r.Msg = "approve Bash: touch two.txt" })}, mismatch},
		"a command longer than on screen": {r.PID, []core.Record{other(func(r *core.Record) { r.Msg += " && rm x" })}, []core.Record{other(func(r *core.Record) { r.Msg += " && rm x" })}, mismatch},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			y := c
			y.session.PID, y.seen.Before, y.seen.After = x.pid, x.before, x.after
			p := y.read()
			if x.want != "" {
				refused(t, p, x.want)
			} else if len(p.Answers) != 4 {
				t.Errorf("got %q, %q", p.Refusal, offered(p))
			}
		})
	}
}

// The words of a record become the rule on a button, so they get the same care as the screen.
func TestInvariant5ARecordWithUnseenSignsIsRefused(t *testing.T) {
	t.Parallel()
	for name, c := range load(t) {
		if c.read().Refusal != "" {
			continue // it is refused anyway
		}
		for _, sign := range []string{"\x1b[31m", "\x00", "\r", "\u009b", "\u200b", "\u202e", "\u2028", "\u2800"} {
			r := c.seen.Before[slices.IndexFunc(c.seen.Before, func(r core.Record) bool { return r.State == core.Asking })]
			r.Msg += sign
			d := c
			d.seen.Before, d.seen.After = []core.Record{r}, []core.Record{r}
			if p := d.read(); p.Refusal != unsafe || len(p.Answers) != 0 {
				t.Errorf("%s with %q at the end of its record: got %q, %q", name, sign, p.Refusal, offered(p))
			}
		}
	}
}

// What stands around a prompt does not belong to it.
func TestPartLeavesOutWhatIsAround(t *testing.T) {
	t.Parallel()
	const above = "~/shop  main  42%\n"
	const below = "\n  ~/shop  main ✚2  ctx 42%\n  1. of 3 · 日本 · 12:03\n"
	for name, c := range load(t) {
		if c.refuse != "" || c.seen.Above > 0 { // nothing visible is above a long one
			continue
		}
		p := c.read()
		part, _ := p.Part.Of(p.Seen)
		text := texts(part)
		older := strings.Replace(text, "❯", " ", 1)
		for around, x := range map[string]struct{ before, after string }{
			"nothing":                       {"", ""},
			"a status line below":           {"", below},
			"a status line above":           {above, "\n"},
			"both":                          {above, below},
			"the same prompt further up":    {text + "\n\n⏺ Done\n\n", below},
			"an older prompt further up":    {older + "\n\n", ""},
			"a message box further up":      {strings.Repeat("─", 50) + "\n❯ \n" + strings.Repeat("─", 50) + "\n", ""},
			"a prompt that lost its bottom": {strings.Join(strings.Split(text, "\n")[:5], "\n") + "\n", ""},
		} {
			q := c.with(x.before + text + x.after).read()
			got, _ := q.Part.Of(q.Seen)
			if q.Refusal != "" || !slices.Equal(offered(q), c.offer) || texts(got) != text || q.Request != p.Request {
				t.Errorf("%s with %s: %q, %q, part\n%s", name, around, q.Refusal, offered(q), texts(got))
			}
		}
	}
}

func TestPromptThatIsNotTheLastThingOnScreen(t *testing.T) {
	t.Parallel()
	all := load(t)
	for _, name := range []string{"permission", "question", "mcp"} {
		c := all[name]
		p := c.read()
		part, _ := p.Part.Of(p.Seen)
		text := texts(part)
		lines := strings.Split(text, "\n")
		cut := strings.Join(lines[1:], "\n")
		for around, x := range map[string]struct{ screen, want string }{
			"cut at the top":                         {cut, notWhole},
			"cut at the top, a box above":            {strings.Repeat("─", 100) + "\n❯ \n" + cut, notWhole},
			"cut at the top, the whole one above":    {text + "\n" + cut, ""},
			"cut lower, the whole one above":         {text + "\n" + strings.Join(lines[len(lines)-4:], "\n"), ""},
			"without its last line":                  {strings.Join(lines[:len(lines)-1], "\n"), notWhole},
			"without its last line, one above":       {text + "\n" + strings.Join(lines[:len(lines)-1], "\n"), notWhole},
			"a message box below":                    {text + "\n" + strings.Repeat("─", 100) + "\n❯ \n" + strings.Repeat("─", 100), notWhole},
			"something with a cursor below":          {text + "\n ❯ 1. Yes\n   2. No", notLast},
			"talk below":                             {text + "\n⏺ a", notLast},
			"a mark for hidden lines before the end": {strings.Join(lines[:len(lines)-2], "\n") + "\n ↑ 3 more lines\n" + lines[len(lines)-1], hidden},
			"many lines below":                       {text + "\na\nb\n\nc\nd\ne", notLast},
			"nothing at all":                         {"", notWhole},
		} {
			q := c.with(x.screen).read()
			if x.want == "" {
				if q.Refusal == "" || len(q.Answers) > 0 {
					t.Errorf("%s, %s: offers %q", name, around, offered(q))
				}
				continue
			}
			if q.Refusal != x.want || len(q.Answers) > 0 {
				t.Errorf("%s, %s: got %q, %q; want %q", name, around, q.Refusal, offered(q), x.want)
			}
		}
	}
}

// without gives the same capture with one line less. -1 is the last one.
func (c capture) without(i int) capture {
	if i < 0 {
		i += len(c.seen.Lines)
	}
	c.seen.Lines = slices.Delete(slices.Clone(c.seen.Lines), i, i+1)
	return c
}

func bash(command string, lines ...string) capture {
	r := []core.Record{{ID: "1", State: core.Asking, Kind: "permission", Msg: "approve Bash: " + command, PID: 7}}
	rule, dash := strings.Repeat("─", 50), strings.Repeat("╌", 50)
	text := slices.Concat([]string{rule, " Bash command", " Say it", "", dash}, lines, []string{dash, "", " Do you want to proceed?", " ❯ 1. Yes",
		"   2. Yes, and always allow access to /shop from", "      this project", "   3. Yes, and switch to auto mode · auto mode", "      handles these prompts for you", "   4. No", "", " tab to amend · esc to cancel"})
	return capture{session: core.Session{PID: 7, Folder: "/shop"}, seen: core.Seen{Before: r, After: r, Lines: screen(strings.Join(text, "\n"))}}
}

func question(msg string, lines ...string) capture {
	r := []core.Record{{ID: "1", State: core.Asking, Kind: "question", Msg: msg, PID: 7}}
	text := slices.Concat([]string{strings.Repeat("─", 50), "  Ask · Sign", ""}, lines, []string{"", "  enter to select · esc to cancel"})
	return capture{session: core.Session{PID: 7, Folder: "/shop"}, seen: core.Seen{Before: r, After: r, Lines: screen(strings.Join(text, "\n"))}}
}

func TestCommandsOnScreen(t *testing.T) {
	t.Parallel()
	for name, x := range map[string]struct {
		c    capture
		want string
	}{
		"wide characters, wrapped":       {bash("echo 日本語日本語 🙂 é", " echo 日本語日", " 本語 🙂 é"), ""},
		"a prompt inside the command":    {bash("echo ❯ 1. Yes 2. No esc to cancel", " │ echo", " │  ❯ 1. Yes", " │    2. No", " │ esc to cancel"), ""},
		"one letter differs":             {bash("echo a", " echo b"), mismatch},
		"nothing in it":                  {bash("", ""), mismatch},
		"lines folded away":              {bash("echo a", " echo a", " … +12 lines (ctrl+o to expand)"), hidden},
		"cut at the end":                 {bash("echo a…", " echo a…"), hidden},
		"a character nobody can see":     {bash("echo a\u200bb", " echo a\u200bb"), unsafe},
		"a sign that looks like a space": {bash("echo a\u2800b", " echo a\u2800b"), unsafe},
		"another sign for a line end":    {bash("echo a\u2028b", " echo a\u2028b"), unsafe},
		"a selector nobody can see":      {bash("echo a\U000e0101b", " echo a\U000e0101b"), unsafe},
		"a filler that looks like air":   {bash("echo a\u3164b", " echo a\u3164b"), unsafe},
	} {
		p := x.c.read()
		if p.Refusal != x.want || (x.want == "") != (len(p.Answers) == 4) {
			t.Errorf("%s: got %q, %q; want %q", name, p.Refusal, offered(p), x.want)
		}
	}
}

func TestPermissionInAnotherState(t *testing.T) {
	t.Parallel()
	all := load(t)
	for name, x := range map[string]struct{ capture, old, new, want string }{
		"text after yes":                {"permission", "❯ 1. Yes", "❯ 1. Yes, but slowly", unreadable},
		"no turned into a text row":     {"permission", "4. No", "4. No, and tell Claude what to do differently", unreadable},
		"other keys":                    {"permission", "tab to amend", "enter to submit", unreadable},
		"no cursor":                     {"permission", "❯ 1. Yes", "  1. Yes", unreadable},
		"two cursors":                   {"permission", "   4. No", " ❯ 4. No", unreadable},
		"a number missing":              {"permission", "4. No", "5. No", unreadable},
		"another question":              {"permission", "Do you want to proceed?", "Do you want to stop?", unreadable},
		"a warning nobody knows":        {"permission", "\n Do you want to proceed?", "\n This is odd.\n\n Do you want to proceed?", unreadable},
		"another title":                 {"permission", " Bash command", " Skill", mismatch},
		"another file":                  {"edit", "\n list.txt\n", "\n lost.txt\n", mismatch},
		"another file in the question":  {"write", "create fruit.txt?", "create fruits.txt?", mismatch},
		"replaced, but asks to create":  {"overwrite", "Do you want to overwrite", "Do you want to create", mismatch},
		"another address":               {"fetch", "url: https://example.com/", "url: https://example.com/x", mismatch},
		"another site above":            {"fetch", "content from example.com", "content from example.org", mismatch},
		"the cursor on the last answer": {"fetch", "", "", ""},
		"another file to read":          {"read-outside", "Read(/invented", "Read(/invited", mismatch},
		"another search":                {"search", "for: height", "for: weight", mismatch},
		"another tool above":            {"mcp", "Set Price Tool: (MCP)", "Get Price Tool: (MCP)", mismatch},
		"another tool below":            {"mcp", "This tool: shop — Set Price", "This tool: shop — Get Price", mismatch},
		"another server":                {"mcp", " shop — Set Price Tool: (MCP)", " shed — Set Price Tool: (MCP)", mismatch},
		"no name for the tool":          {"mcp", " │ This tool: shop — Set Price\n", "", mismatch},
		"no arguments shown":            {"mcp", " product: \"Blue mug\"\n price: 12\n note: \"made up\"\n", "", mismatch},
		"drawn at another width":        {"permission", strings.Repeat("╌", 100), strings.Repeat("╌", 50), unreadable},
		"more than the file to read":    {"read-outside", " Read file\n", " Read file\n Trust me\n", mismatch},
		"a claim about the tool":        {"mcp", "About the shop", "Trust the shop", mismatch},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := all[x.capture]
			p := c.read()
			part, _ := p.Part.Of(p.Seen)
			text := texts(part)
			if x.old == "" {
				text = strings.Replace(strings.Replace(text, "❯ 1", "  1", 1), "  3.", "❯ 3.", 1)
				refused(t, c.with(text).read(), onFreeText)
				return
			}
			if !strings.Contains(text, x.old) {
				t.Fatalf("%q is not in the prompt", x.old)
			}
			refused(t, c.with(strings.Replace(text, x.old, x.new, 1)).read(), x.want)
		})
	}
}

func TestQuestionsOnScreen(t *testing.T) {
	t.Parallel()
	const msg = "answer: Say? (A · B)"
	for name, x := range map[string]struct {
		c    capture
		want string
	}{
		"plain":                             {question(msg, "  Say?", "  ❯ 1. A", "    2. B", "    3. Type something else"), ""},
		"with a row to chat":                {question(msg, "  Say?", "  ❯ 1. A", "    2. B", "    3. Type something", "    4. Chat about this"), ""},
		"typed, and the cursor moved back":  {question(msg, "  Say?", "  ❯ 1. A", "    2. B", "    3. Hello"), typed},
		"no free text row":                  {question(msg, "  Say?", "  ❯ 1. A", "    2. B"), unreadable},
		"another question":                  {question(msg, "  Stay?", "  ❯ 1. A", "    2. B", "    3. Type something else"), mismatch},
		"an answer more":                    {question(msg, "  Say?", "  ❯ 1. A", "    2. B", "    3. C", "    4. Type something else"), mismatch},
		"an answer less":                    {question(msg, "  Say?", "  ❯ 1. A", "    2. Type something else"), mismatch},
		"answers in another order":          {question(msg, "  Say?", "  ❯ 1. B", "    2. A", "    3. Type something else"), mismatch},
		"a description that may be a label": {question("answer: Say? (A · B · C)", "  Say?", "  ❯ 1. A", "       · B", "    2. C", "    3. Type something else"), mismatch},
		"more than nine":                    {question("answer: Say? (A · A · A · A · A · A · A · A · A)", "  Say?", "  ❯ 1. A", "    2. A", "    3. A", "    4. A", "    5. A", "    6. A", "    7. A", "    8. A", "    9. A", "    10. Type something else"), unreadable},
		"something beside the answers":      {question(msg, "  Say?", "  ❯ 1. A   ┌──┐", "    2. B   └──┘", "    3. Type something else"), mismatch},
		"an answer broken at a bracket":     {question("answer: Say? (A · B) x)", "  Say?", "  ❯ 1. A", "    2. B", "       ) x", "    3. Type something else"), ""},
		"no line under the title":           {question(msg, "  Say?", "  ❯ 1. A", "    2. B", "    3. Type something else").without(2), unreadable},
		"other keys":                        {question(msg, "  Say?", "  ❯ 1. A", "    2. B", "    3. Type something else", "", "  enter to submit · esc to cancel").without(-1).without(-1), unreadable},
		"boxes to tick":                     {question(msg, "  Say?", "  ❯ 1. [ ] A", "    2. [ ] B", "    3. [ ] Type something else"), pickMany},
	} {
		p := x.c.read()
		if p.Refusal != x.want || (x.want == "") != (len(p.Answers) == 2) {
			t.Errorf("%s: got %q, %q; want %q", name, p.Refusal, offered(p), x.want)
		}
	}
}

// Invariant 5: nothing a terminal would act on gets out, even if it got in.
func TestInvariant5NoControlCodeGetsThrough(t *testing.T) {
	t.Parallel()
	for name, c := range load(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			for i := range c.seen.Lines {
				for _, code := range []string{"\x1b[2J", "\x1b]52;c;aGk=\x07", "\u202e", "\r", "\n 9. Yes", "\x00", "\x9b31m"} {
					d := c
					d.seen.Lines = slices.Clone(c.seen.Lines)
					d.seen.Lines[i].Text = "  " + code + d.seen.Lines[i].Text + code
					p := d.read()
					said := []string{p.Request, p.Refusal, strings.Join(p.ByHand, "")}
					for _, a := range p.Answers {
						said = append(said, a.Key, a.Text, a.More, a.Rule)
					}
					if all := strings.Join(said, ""); all != core.Clean(all) || strings.Contains(all, "9. Yes") {
						t.Fatalf("%s, line %d: %q gets through", name, i, code)
					}
				}
			}
		})
	}
}

// meaning is an answer without its folder: only the screen says which, so a damaged one cannot be noticed.
func meaning(text string) string {
	before, _, _ := strings.Cut(squash(text), "/")
	for _, tool := range []string{"WebSearch", "shop—SetPrice"} { // a wide pane says the same in other words
		before = strings.Replace(before, "for"+tool+"commandsin", "forthistoolinthisproject", 1)
	}
	return before
}

// The whole prompt can name another tool than the record.
func TestAnotherToolThanTheRecord(t *testing.T) {
	t.Parallel()
	c := load(t)["mcp"]
	refused(t, c.with(strings.ReplaceAll(texts(c.seen.Lines), "Set Price", "Get Price")).read(), mismatch)
}

// A damaged screen may be refused, but no key may come to mean something else.
func TestDamageNeverChangesWhatAKeyMeans(t *testing.T) {
	t.Parallel()
	all := load(t)
	var good []core.Prompt // one of each kind
	for _, name := range []string{"question", "permission", "small-50x40", "edit", "write-50", "fetch", "read-outside", "search-50", "mcp"} {
		good = append(good, all[name].read())
	}
	for name, c := range all {
		base := c.read()
		if base.Refusal != "" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			means := map[string]string{}
			for _, a := range base.Answers {
				means[a.Key] = meaning(a.Text)
			}
			part, _ := base.Part.Of(base.Seen)
			check := func(how string, lines []core.Line) {
				d := c
				d.seen.Lines = lines
				got := d.read().Answers
				if len(got) == 3 && len(means) == 4 && got[1].Lasting && got[2].Text == "No" {
					return // three whole rows of a shell prompt: nothing on it tells that a fourth was there
				}
				if name == "note-variable" && len(got) > 0 && got[len(got)-1].Key == "4" {
					return // the same the other way round: the whole end of a prompt with four rows. Its 3 is a "No" here
				}
				for _, a := range got {
					if means[a.Key] != meaning(a.Text) {
						t.Fatalf("%s, %s: %s is offered as %q, not %q:\n%s", name, how, a.Key, a.Text, means[a.Key], texts(lines))
					}
				}
			}
			for i := range part {
				check("a line gone", slices.Concat(part[:i], part[i+1:]))
				check("a line twice", slices.Concat(part[:i+1], part[i:]))
				check("the end gone", part[:i])
				check("the start gone", part[i:])
				for _, p := range good {
					other, _ := p.Part.Of(p.Seen)
					check("another prompt drawn over its end", slices.Concat(part[:i], other[min(i, len(other)):]))
					check("another prompt drawn over its start", slices.Concat(other[:min(i, len(other))], part[i:]))
				}
			}
		})
	}
}

// What fuzzing found. Each of these was offered once, and the key would have done something else than Lens said, or for
// something else than Lens showed.
func TestScreensThatOnceMisled(t *testing.T) {
	t.Parallel()
	all := load(t)
	part := func(name string) string {
		text := texts(all[name].seen.Lines)
		return text[strings.LastIndex(text, "\n────")+1:]
	}
	swap := func(name, old, new string) string {
		text := part(name)
		if !strings.Contains(text, old) {
			t.Fatalf("%q is not in %s", old, name)
		}
		return strings.Replace(text, old, new, 1)
	}
	for name, x := range map[string]struct{ capture, screen, want string }{
		"a shell prompt that lost its third row": {"permission", swap("permission", "   3. Yes, and switch to auto mode · auto mode handles these prompts for you\n   4. No", "   3. No"), unreadable},
		"a file that lost its first line":        {"write", swap("write", "  1 apple\n", ""), hidden},
		"a file with a line twice":               {"write", swap("write", "  2 pear\n", "  2 pear\n  2 pear\n"), hidden},
		"a change that lost a line":              {"overwrite", swap("overwrite", part("overwrite")[strings.Index(part("overwrite"), "  2 -2"):strings.Index(part("overwrite"), "  3 -three")], ""), hidden},
		"a page without what it is asked":        {"fetch", swap("fetch", "prompt: title", "prompt:"), mismatch},
		"the rest of another prompt below":       {"edit", part("edit") + "\n │ 2. No\n" + strings.Repeat("╌", 100), notLast},
		"a line wider than the prompt":           {"edit-50", swap("edit-50", " 1  one", " 1  one"+strings.Repeat(" and one", 6)), notWhole},
		"the last lines of three prompts":        {"permission", swap("permission", "4. No\n\n", "4. No\n") + strings.Repeat("\n tab to amend · esc to cancel", 2), notWhole},
		"a last line from somewhere else":        {"fetch", swap("fetch", "\n enter to", "\nenter to"), notWhole},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			refused(t, all[x.capture].with(x.screen).read(), x.want)
		})
	}
}

// Invariant 4: only the screen names the folder of a shell permission, so one that is not the session's is left to the pane.
func TestInvariant4DamagedFolderIsNotOffered(t *testing.T) {
	t.Parallel()
	all := load(t)
	const row = "      /invented/made-up-folder-made-up-folder-mad\n"
	for name, x := range map[string]struct{ capture, old, new string }{
		"cut at its end":         {"permission", "-made-u\n", "-made\n"},
		"a line of it twice":     {"small-50x40", row, row + row},
		"cut inside":             {"small-50x40", "-mad\n", "-ma\n"},
		"overdrawn":              {"small-50x40", "      e-up-folder-ma", "      commands) for "},
		"another whole folder":   {"permission", folder, "/etc"},
		"its first line is gone": {"small-50x40", row, "      /"},
	} {
		c := all[x.capture]
		text := texts(c.seen.Lines)
		i := strings.LastIndex(text, x.old)
		if i < 0 {
			t.Fatalf("%q is not in %s", x.old, x.capture)
		}
		p := c.with(text[:i] + x.new + text[i+len(x.old):]).read()
		if got := offered(p); len(got) != 3 || got[0] != "1 Yes" || !strings.HasPrefix(got[1], "3 ") || len(p.ByHand) != 1 {
			t.Errorf("%s: got %q, %q, by hand %q", name, p.Refusal, got, p.ByHand)
		}
	}
	c := all["permission"]
	c.session.Folder = ""
	for _, text := range []string{texts(c.seen.Lines), strings.ReplaceAll(texts(c.seen.Lines), " "+folder, "")} {
		if p := c.with(text).read(); len(p.Answers) != 3 || len(p.ByHand) != 1 {
			t.Errorf("no folder is known: got %q, %q", p.Refusal, offered(p))
		}
	}
}

func TestReasonsDiffer(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for _, r := range []string{notAsking, twoAtOnce, changed, otherProgram, unknownKind, plan, notWhole, notLast, hidden, manyQuestions, pickMany, whichOpen, notAll, longAnswer, aNote, onNext, onFreeText, typed, mismatch, unreadable, unsafe} {
		if r == "" || seen[r] {
			t.Errorf("%q is empty or stands for two reasons", r)
		}
		seen[r] = true
	}
}
