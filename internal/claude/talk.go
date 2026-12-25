package claude

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// talk is what a conversation said at the last look.
type talk struct {
	size    int64
	changed time.Time
	whole   int64 // where its last whole line ended: the next look begins there
	facts
}

// facts is what Lens wants to know from a conversation.
type facts struct {
	last   string    // the newest text for the user
	began  time.Time // when the turn began that has not ended yet
	model  string    // of the newest answer
	tokens int       // what was in its context, or 0 if that is not known, as after compacting

	asked   string // what the user wrote last
	askedAt time.Time

	answer string   // the name of the newest answer
	calls  []call   // what it began to use and has no result of, as far as that is certain
	given  []string // the calls that got a result

	over, sized, told bool // whether the end of a turn was found, whether tokens is known, and whether calls is complete
}

// call is a tool that an answer uses.
type call struct {
	id, tool string
	at       time.Time
}

var resultOf = regexp.MustCompile(`"tool_use_id":"([^"]+)"`)

const tail = 768 << 10 // how much of a conversation is read at a time, from its end

// talk reads what a session said. A conversation that is as it was before is not read again. It also gives the file.
func (a Agent) talk(f file, before, now map[string]talk) (t talk, name string, err error) {
	h, err := os.Open(filepath.Join(a.Dir, "projects", notWord.ReplaceAllString(f.CWD, "-"), f.SessionID+".jsonl"))
	if errors.Is(err, fs.ErrNotExist) {
		found, _ := filepath.Glob(filepath.Join(a.Dir, "projects", "*", f.SessionID+".jsonl")) // the pattern is ours, so it is valid
		if len(found) == 0 {
			return t, "", nil // it has not said anything yet
		}
		h, err = os.Open(found[0])
	}
	if err != nil {
		return t, "", err
	}
	defer func() { err = errors.Join(err, h.Close()) }()
	st, err := h.Stat()
	if err != nil {
		return t, h.Name(), err
	}
	was := before[h.Name()]
	if was.size == st.Size() && was.changed.Equal(st.ModTime()) {
		now[h.Name()] = was
		return was, h.Name(), nil
	}
	if was.size >= st.Size() { // it only grows, so this is another one
		was = talk{}
	}
	t = talk{size: st.Size(), changed: st.ModTime()}
	if t.facts, t.whole, err = newest(h, was.whole, t.size); err != nil {
		return talk{}, h.Name(), err
	}
	t.last = cmp.Or(t.last, was.last)
	if !t.over && !was.began.IsZero() {
		t.began = was.began
	}
	if !t.sized {
		t.model, t.tokens = was.model, was.tokens
	}
	if t.asked == "" {
		t.asked, t.askedAt = was.asked, was.askedAt
	}
	if !t.over && (t.answer == "" && !t.told || t.answer == was.answer) {
		t.answer, t.calls = was.answer, append(slices.Clone(was.calls), t.calls...)
	}
	t.calls = slices.DeleteFunc(t.calls, func(c call) bool { return slices.Contains(t.given, c.id) })
	t.given = nil
	now[h.Name()] = t
	return t, h.Name(), nil
}

// newest is what is known between two places in a conversation, and where its last whole line ends. It goes back until
// it has everything: between two texts there can be megabytes, because each picture that a session looks at is in there.
func newest(h io.ReaderAt, from, to int64) (f facts, whole int64, err error) {
	var rest []byte // the beginning of a line whose start is not read yet
	for whole = from; to > from && !f.complete(); {
		at := max(from, to-tail)
		b := make([]byte, to-at, to-at+int64(len(rest)))
		if _, err := h.ReadAt(b, at); err != nil {
			return facts{}, from, err
		}
		if end := bytes.LastIndexByte(b, '\n'); whole == from && end >= 0 {
			whole = at + int64(end) + 1
		}
		lines := bytes.Split(append(b, rest...), []byte("\n"))
		if to = at; to > from {
			rest, lines = bytes.Clone(lines[0]), lines[1:]
		}
		for _, line := range slices.Backward(lines) {
			if f.before(line); f.complete() {
				break
			}
		}
	}
	return f, whole, nil
}

func (f *facts) complete() bool { return f.last != "" && f.over && f.sized && f.asked != "" }

// What stands in a conversation as if the user had written it, but begins no turn.
var aside = []string{"<command-name>", "<local-command", "<bash-"}

// before adds what the line before all others says. A line cut in half, or of another kind, says nothing.
func (f *facts) before(line []byte) {
	has := func(word string) bool { return bytes.Contains(line, []byte(word)) }
	if !f.over && !f.told && has(`"tool_result"`) { // it is not read as a whole, because there can be a picture in it
		ids := resultOf.FindAllSubmatch(line, -1)
		for _, id := range ids {
			f.given = append(f.given, string(id[1]))
		}
		f.told = len(ids) == 0 // nobody can say which calls have ended
	}
	switch {
	case has(`"assistant"`) && (f.last == "" || !f.sized || !f.over && !f.told):
	case has(`"user"`) && (!f.over || f.asked == "" && has(`"human"`)) && !has(`"tool_result"`):
	case has(`"turn_duration"`), has(`"compact_boundary"`):
	default:
		return
	}
	var e struct {
		Type, Subtype, Timestamp      string
		IsSidechain, IsCompactSummary bool
		Origin                        struct{ Kind string }
		Message                       struct {
			ID      string
			Model   string
			Content json.RawMessage
			Usage   struct {
				Input   int `json:"input_tokens"`
				Written int `json:"cache_creation_input_tokens"`
				Read    int `json:"cache_read_input_tokens"`
			}
		}
	}
	if json.Unmarshal(line, &e) != nil || e.IsSidechain {
		return
	}
	switch {
	case e.Type == "system" && e.Subtype == "turn_duration":
		f.over = true
	case e.Type == "system" && e.Subtype == "compact_boundary":
		f.sized = true // what was in the context before does not count any more
	case e.Type == "assistant":
		if !f.over && !f.told {
			f.uses(e.Message.ID, e.Timestamp, e.Message.Content)
		}
		if f.last == "" {
			f.last = strings.TrimSpace(core.Clean(wrote(e.Message.Content)))
		}
		u := e.Message.Usage
		if n := u.Input + u.Written + u.Read; !f.sized && n > 0 && e.Message.Model != "<synthetic>" {
			f.model, f.tokens, f.sized = e.Message.Model, n, true
		}
	case e.Type == "user" && !e.IsCompactSummary:
		text := strings.TrimSpace(wrote(e.Message.Content))
		if own := e.Origin.Kind == "human" && !strings.HasPrefix(text, "<command-"); own && text != "" && f.asked == "" {
			f.asked = strings.TrimSpace(core.Clean(text))
			f.askedAt, _ = time.Parse(time.RFC3339, e.Timestamp)
		}
		if f.over {
			return
		}
		if strings.HasPrefix(text, "[Request interrupted by user") {
			f.over = true
			return
		}
		if at, err := time.Parse(time.RFC3339, e.Timestamp); err == nil && !slices.ContainsFunc(aside, func(a string) bool { return strings.HasPrefix(text, a) }) {
			f.began = at
		}
	}
}

// uses adds what a part of an answer uses. Claude Code sends the results of all calls of an answer before it gets the next
// one, so only the newest answer can have a call without a result.
func (f *facts) uses(answer, clock string, content json.RawMessage) {
	if answer == "" || f.answer != "" && f.answer != answer {
		f.told = true
		return
	}
	f.answer = answer
	var parts []struct{ Type, ID, Name string }
	at, err := time.Parse(time.RFC3339, clock)
	if json.Unmarshal(content, &parts) != nil || err != nil {
		return
	}
	for _, p := range parts {
		if p.Type == "tool_use" && p.ID != "" {
			f.calls = append(f.calls, call{p.ID, p.Name, at})
		}
	}
}

const long = time.Minute // a command that runs for so long is slow

// slow is from when on a session that works waits on something slow, or zero if nothing says that it does.
func (f file) slow(calls []call) (from time.Time) {
	since := time.UnixMilli(f.StatusUpdatedAt)
	if f.Status == "shell" {
		return since
	}
	for _, c := range calls {
		at := c.at
		if since.After(at) { // until then it waited for a permission
			at = since
		}
		switch c.tool {
		case "Bash":
			at = at.Add(long)
		case "Agent", "Task": // the second one is its older name
		default:
			continue
		}
		if from.IsZero() || at.Before(from) {
			from = at
		}
	}
	return from
}

// wrote is the text of a message, which is either all of it or in parts.
func wrote(content json.RawMessage) string {
	var text string
	if json.Unmarshal(content, &text) == nil {
		return text
	}
	var parts []struct{ Type, Text string }
	if json.Unmarshal(content, &parts) != nil {
		return ""
	}
	var t []string
	for _, p := range parts {
		if p.Type == "text" {
			t = append(t, p.Text)
		}
	}
	return strings.Join(t, "\n")
}

// helpers is every agent that a session ever started. The terminal knows them by the same names.
func helpers(conversation string) (out []string) {
	list, _ := os.ReadDir(filepath.Join(strings.TrimSuffix(conversation, ".jsonl"), "subagents")) // most have none
	for _, e := range list {
		name, isLog := strings.CutSuffix(e.Name(), ".jsonl")
		if id, ok := strings.CutPrefix(name, "agent-"); ok && isLog {
			out = append(out, id)
		}
	}
	return out
}
