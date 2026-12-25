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

	over, sized bool // whether the end of a turn was found, and whether tokens is known
}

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
	switch {
	case has(`"assistant"`) && (f.last == "" || !f.sized):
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
