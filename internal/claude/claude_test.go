package claude

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// put writes a session that runs, because its process is this test.
func put(t testing.TB, dir string, change map[string]any, lines ...string) {
	t.Helper()
	f := map[string]any{"pid": os.Getpid(), "sessionId": "s-1", "cwd": "/made/up.shop", "kind": "interactive", "name": "shop", "status": "idle", "statusUpdatedAt": 1000, "promptedAt": 2000}
	maps.Copy(f, change)
	b, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		filepath.Join(dir, "sessions", strconv.Itoa(f["pid"].(int))+".json"): string(b),
		filepath.Join(dir, "projects", "-made-up-shop", "s-1.jsonl"):         strings.Join(lines, "\n"),
	} {
		if err := os.MkdirAll(filepath.Dir(name), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func says(text string) string {
	b, _ := json.Marshal(map[string]any{"type": "assistant", "message": map[string]any{"content": []any{map[string]string{"type": "text", "text": text}}}}) // strings always encode
	return string(b)
}

func TestSessions(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		change map[string]any
		lines  []string
		want   core.Session
	}{
		"at rest":              {nil, []string{says("first"), says("last"), `{"type":"user"}`}, core.Session{Name: "shop", State: core.AtRest, Last: "last"}},
		"working":              {map[string]any{"status": "busy"}, nil, core.Session{Name: "shop", State: core.Working}},
		"a command runs on":    {map[string]any{"status": "shell"}, nil, core.Session{Name: "shop", State: core.Working}},
		"a question":           {map[string]any{"status": "waiting", "waitingFor": "input needed"}, nil, core.Session{Name: "shop", State: core.Asking, Want: "has a question"}},
		"a permission":         {map[string]any{"status": "waiting", "waitingFor": "permission prompt"}, nil, core.Session{Name: "shop", State: core.Asking, Want: "wants permission"}},
		"a state nobody knows": {map[string]any{"status": "dreaming"}, nil, core.Session{Name: "shop"}},
		"without a name":       {map[string]any{"name": ""}, nil, core.Session{Name: "up.shop", State: core.AtRest}},
		"control codes":        {map[string]any{"name": "sh\x1b[31mop"}, []string{says("a\x1b]0;x\x07b")}, core.Session{Name: "shop", State: core.AtRest, Last: "ab"}},
		"a line cut short":     {nil, []string{says("kept"), says("cut")[:40]}, core.Session{Name: "shop", State: core.AtRest, Last: "kept"}},
		"from a subagent":      {nil, []string{says("mine"), strings.Replace(says("its"), `{`, `{"isSidechain":true,`, 1)}, core.Session{Name: "shop", State: core.AtRest, Last: "mine"}},
		"a long talk":          {nil, []string{strings.Repeat("x", tail), says("end")}, core.Session{Name: "shop", State: core.AtRest, Last: "end"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			put(t, dir, c.change, c.lines...)
			got, err := Agent{Dir: dir}.Sessions(t.Context())
			if err != nil || len(got) != 1 {
				t.Fatalf("got %v, %v", got, err)
			}
			if g := got[0]; g.Name != c.want.Name || g.State != c.want.State || g.Last != c.want.Last || g.Want != c.want.Want || g.PID != os.Getpid() {
				t.Errorf("got %+v, want %+v", g, c.want)
			}
		})
	}
}

func TestSessionsThatAreNotListed(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]map[string]any{"not interactive": {"kind": "print"}, "ended": {"pid": 99999999}, "no process": {"pid": 0}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			put(t, dir, change)
			if got, err := (Agent{Dir: dir}).Sessions(t.Context()); err != nil || len(got) != 0 {
				t.Errorf("got %v, %v", got, err)
			}
		})
	}
}

func TestTheConversationMovedToAnotherFolder(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	put(t, dir, map[string]any{"cwd": "/somewhere/else"}, says("found"))
	got, err := Agent{Dir: dir}.Sessions(t.Context())
	if err != nil || len(got) != 1 || got[0].Last != "found" {
		t.Errorf("got %+v, %v", got, err)
	}
}

// Invariant 8: what cannot be read is reported, and the rest is still shown.
func TestInvariant8UnreadableSessionsAreReported(t *testing.T) {
	t.Parallel()
	if _, err := (Agent{Dir: t.TempDir()}).Sessions(t.Context()); err == nil {
		t.Error("without a sessions folder there is no error")
	}
	dir := t.TempDir()
	put(t, dir, nil, says("hi"))
	if err := os.WriteFile(filepath.Join(dir, "sessions", "5.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Agent{Dir: dir}.Sessions(t.Context())
	if err == nil || len(got) != 1 {
		t.Errorf("got %d sessions and error %v, want 1 and an error", len(got), err)
	}
}

// Lens looks every two seconds, all day, and a conversation can be long.
// Between two texts of a real session there were up to 8 MB, mostly pictures.
func TestTheLastWordsAreFoundHoweverLongAgo(t *testing.T) {
	t.Parallel()
	picture := `{"type":"user","message":{"content":[{"type":"tool_result","content":[{"type":"image","source":{"data":"` + strings.Repeat("A", tail*3/2) + `"}}]}]}}`
	call := `{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Read","input":{}}]}}`
	dir := t.TempDir()
	a := New(dir)
	for _, x := range []struct {
		name, want string
		lines      []string
	}{
		{"nothing said yet", "", []string{call, picture}},
		{"long ago", "words", []string{call, picture, says("before"), says("words"), call, picture, call, picture, call}},
		{"more pictures came", "words", []string{call, picture, says("before"), says("words"), call, picture, call, picture, call, picture}},
		{"it spoke again", "new", []string{call, picture, says("before"), says("words"), call, picture, call, picture, call, picture, says("new"), call}},
		{"a line was half there", "new", []string{call, picture, says("before"), says("words"), call, picture, call, picture, call, picture, says("new"), call, says("later")[:30]}},
		{"now it is whole", "later", []string{call, picture, says("before"), says("words"), call, picture, call, picture, call, picture, says("new"), call, says("later")}},
	} {
		put(t, dir, nil, x.lines...)
		for which, agent := range map[string]Agent{"that remembers": a, "that does not": {Dir: dir}} {
			if s, err := agent.Sessions(t.Context()); err != nil || len(s) != 1 || s[0].Last != x.want {
				t.Errorf("%s, an agent %s: got %v, %v, want %q", x.name, which, s, err, x.want)
			}
		}
	}
}

func TestAConversationIsReadAgainOnlyWhenItChanged(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	say := func(s string) string {
		return `{"type":"assistant","message":{"content":[{"type":"text","text":"` + s + `"}]}}`
	}
	put(t, dir, nil, say("one"))
	a := New(dir)
	last := func() string {
		t.Helper()
		s, err := a.Sessions(t.Context())
		if err != nil || len(s) != 1 {
			t.Fatalf("got %v, %v", s, err)
		}
		return s[0].Last
	}
	if got := last(); got != "one" {
		t.Fatalf("got %q", got)
	}
	talk := filepath.Join(dir, "projects", "-made-up-shop", "s-1.jsonl")
	i, err := os.Stat(talk)
	if err != nil {
		t.Fatal(err)
	}

	// Another text of the same length, with the old time: nobody can see that it changed, so it is not read.
	put(t, dir, nil, say("two"))
	if err := os.Chtimes(talk, i.ModTime(), i.ModTime()); err != nil {
		t.Fatal(err)
	}
	if got := last(); got != "one" {
		t.Errorf("it was read again: %q", got)
	}
	for text, at := range map[string]time.Time{"six": i.ModTime().Add(time.Nanosecond), "a longer one": i.ModTime()} {
		put(t, dir, nil, say(text))
		if err := os.Chtimes(talk, at, at); err != nil {
			t.Fatal(err)
		}
		if got := last(); got != text {
			t.Errorf("got %q, want %q", got, text)
		}
	}

	// What is not running any more is not kept.
	if err := os.Remove(filepath.Join(dir, "sessions", strconv.Itoa(os.Getpid())+".json")); err != nil {
		t.Fatal(err)
	}
	if s, err := a.Sessions(t.Context()); err != nil || len(s) != 0 {
		t.Fatalf("got %v, %v", s, err)
	}
	if n := len(a.kept.talks); n != 0 {
		t.Errorf("it keeps %d conversations of ended sessions", n)
	}
}
