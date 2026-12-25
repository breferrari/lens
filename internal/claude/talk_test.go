package claude

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

func at(clock string) time.Time {
	t, err := time.Parse(time.RFC3339, "2026-01-02T"+clock+"Z")
	if err != nil {
		panic(err)
	}
	return t
}

func prompted(clock, text string) string {
	return fmt.Sprintf(`{"type":"user","timestamp":"2026-01-02T%sZ","message":{"content":%q}}`, clock, text)
}

func used(model string, tokens int) string {
	return fmt.Sprintf(`{"type":"assistant","message":{"model":%q,"usage":{"input_tokens":4,"cache_creation_input_tokens":6,"cache_read_input_tokens":%d,"output_tokens":900},"content":[{"type":"tool_use","name":"Read","input":{}}]}}`, model, tokens-10)
}

const (
	ended     = `{"type":"system","subtype":"turn_duration","durationMs":1}`
	result    = `{"type":"user","timestamp":"2026-01-02T09:59:00Z","message":{"content":[{"type":"tool_result","content":"x"}]}}`
	compacted = `{"type":"system","subtype":"compact_boundary"}`
)

// How long it works is not how long ago somebody wrote to it: a session also begins by itself, when a command has ended.
func TestSinceWhenASessionWorks(t *testing.T) {
	t.Parallel()
	begin := prompted("09:00:00", "do it")
	for name, c := range map[string]struct {
		lines []string
		want  string
	}{
		"its first turn":         {[]string{begin, says("ok"), result}, "09:00:00"},
		"a second turn":          {[]string{begin, says("done"), ended, prompted("09:30:00", "<task-notification>x"), result, says("ok")}, "09:30:00"},
		"written to while busy":  {[]string{ended, begin, says("ok"), prompted("09:40:00", "and this"), result}, "09:00:00"},
		"interrupted before":     {[]string{begin, `{"type":"user","timestamp":"2026-01-02T09:05:00Z","message":{"content":[{"type":"text","text":"[Request interrupted by user]"}]}}`, prompted("09:50:00", "go on")}, "09:50:00"},
		"a command at rest":      {[]string{says("done"), ended, prompted("09:10:00", "<command-name>/model</command-name>"), prompted("09:10:01", "<local-command-stdout>ok"), prompted("09:50:00", "go on")}, "09:50:00"},
		"compacted while at it":  {[]string{ended, begin, compacted, `{"type":"user","isCompactSummary":true,"timestamp":"2026-01-02T09:20:00Z","message":{"content":"so far"}}`, says("ok")}, "09:00:00"},
		"compacted at rest":      {[]string{ended, compacted, `{"type":"user","isCompactSummary":true,"timestamp":"2026-01-02T09:20:00Z","message":{"content":"so far"}}`, prompted("09:50:00", "go on")}, "09:50:00"},
		"of a subagent":          {[]string{ended, `{"type":"user","isSidechain":true,"timestamp":"2026-01-02T09:20:00Z","message":{"content":"its"}}`}, ""},
		"only a command runs on": {[]string{begin, says("done"), ended}, ""},
		"no time":                {[]string{ended, `{"type":"user","message":{"content":"x"}}`}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var want time.Time
			if c.want != "" {
				want = at(c.want)
			}
			dir := t.TempDir()
			a := New(dir)
			for n := range c.lines { // it is looked at again after each line, and that must come to the same
				put(t, dir, map[string]any{"status": "busy"}, strings.Join(c.lines[:n+1], "\n")+"\n")
				one, err := a.Sessions(t.Context())
				two, err2 := Agent{Dir: dir}.Sessions(t.Context())
				if err != nil || err2 != nil || !one[0].Began.Equal(two[0].Began) {
					t.Fatalf("after %d lines: %v and %v, %v, %v", n+1, one, two, err, err2)
				}
				if n == len(c.lines)-1 && !one[0].Began.Equal(want) {
					t.Errorf("got %v, want %v", one[0].Began, want)
				}
			}
		})
	}
	dir := t.TempDir()
	put(t, dir, nil, begin, says("ok"))
	if s, err := (Agent{Dir: dir}).Sessions(t.Context()); err != nil || !s[0].Began.IsZero() {
		t.Errorf("at rest: %v, %v", s, err)
	}
}

// Claude Code counts what a request holds against the window at which it compacts, not against all that a model can take.
func TestHowFullTheContextIs(t *testing.T) {
	t.Parallel()
	const model = "claude-opus-5-6"
	for name, c := range map[string]struct {
		version, user, project string
		lines                  []string
		want                   int
	}{
		"half":                      {"2.1.357", "", "", []string{used(model, 100), used(model, 200_000)}, 50},
		"hardly anything":           {"2.1.357", "", "", []string{used(model, 20)}, 1},
		"nothing asked yet":         {"2.1.357", "", "", []string{prompted("09:00:00", "x")}, 0},
		"just compacted":            {"2.1.357", "", "", []string{used(model, 390_000), compacted}, 0},
		"and then went on":          {"2.1.357", "", "", []string{used(model, 390_000), compacted, used(model, 40_000)}, 10},
		"a word that is no answer":  {"2.1.357", "", "", []string{used(model, 200_000), used("<synthetic>", 10)}, 50},
		"a window for all":          {"2.1.357", `{"autoCompactWindow":800000}`, "", []string{used(model, 200_000)}, 25},
		"a window for the model":    {"2.1.357", `{"autoCompactWindow":800000,"modelSettings":{"claude-opus-5-6":{"autoCompactWindow":1000000}}}`, "", []string{used(model, 200_000)}, 20},
		"for another model":         {"2.1.357", `{"modelSettings":{"claude-opus-5-5":{"autoCompactWindow":1000000}}}`, "", []string{used(model, 200_000)}, 50},
		"the project says more":     {"2.1.357", `{"autoCompactWindow":800000}`, `{"autoCompactWindow":250000}`, []string{used(model, 200_000)}, 80},
		"it does not compact":       {"2.1.357", `{"autoCompactEnabled":false}`, "", []string{used(model, 200_000)}, 20},
		"set in a variable":         {"2.1.357", `{"env":{"CLAUDE_CODE_AUTO_COMPACT_WINDOW":"300k"}}`, "", []string{used(model, 200_000)}, 0},
		"a setting nobody can read": {"2.1.357", `{"autoCompactWindow":"much"}`, "", []string{used(model, 200_000)}, 0},
		"more than there can be":    {"2.1.357", "", "", []string{used(model, 500_000)}, 0},
		"an older program":          {"2.1.333", "", "", []string{used(model, 200_000)}, 0},
		"no version":                {"", "", "", []string{used(model, 200_000)}, 0},
		"a model nobody knows":      {"2.1.357", "", "", []string{used("my-own", 200_000)}, 0},
		"a small old model":         {"2.1.357", "", "", []string{used("claude-haiku-4-5-20251001", 100_000)}, 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir, folder := t.TempDir(), t.TempDir()
			for file, text := range map[string]string{filepath.Join(dir, "settings.json"): c.user, filepath.Join(folder, ".claude", "settings.json"): c.project} {
				if text == "" {
					continue
				}
				if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			a := New(dir)
			var s []core.Session
			for n := range c.lines {
				put(t, dir, map[string]any{"version": c.version, "cwd": folder}, strings.Join(c.lines[:n+1], "\n")+"\n")
				var err error
				if s, err = a.Sessions(t.Context()); err != nil {
					t.Fatal(err)
				}
			}
			if s[0].Full != c.want {
				t.Errorf("got %d, want %d", s[0].Full, c.want)
			}
		})
	}
}

func TestModelsWithAKnownWindow(t *testing.T) {
	t.Parallel()
	for model, want := range map[string]bool{
		"claude-opus-4-7": true, "claude-opus-4-8": true, "claude-opus-5": true, "claude-opus-5-6": true, "claude-sonnet-5": true, "claude-sonnet-5-6": true,
		"claude-haiku-5-5": true, "claude-fable-5": true, "claude-fable-5-2": true,
		"claude-opus-4-6": false, "claude-opus-4-20250514": false, "claude-sonnet-4-6": false, "claude-haiku-4-5-20251001": false, "claude-haiku-5": false, "gpt": false, "": false,
	} {
		if got := wide(model); got != want {
			t.Errorf("%q: got %v", model, got)
		}
	}
}

func TestTheAgentsOfASession(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	put(t, dir, map[string]any{"status": "busy"}, says("ok"))
	at := filepath.Join(dir, "projects", "-made-up-shop", "s-1", "subagents")
	if err := os.MkdirAll(at, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"agent-a1.meta.json", "agent-a1.jsonl", "agent-b2.jsonl", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(at, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	s, err := Agent{Dir: dir}.Sessions(t.Context())
	if err != nil || !slices.Equal(s[0].Helpers, []string{"a1", "b2"}) {
		t.Errorf("got %v, %v", s, err)
	}
}

// byHand is a prompt that the user wrote. All that others put into a conversation says so, or says nothing about it.
func byHand(clock, text string) string {
	return fmt.Sprintf(`{"type":"user","origin":{"kind":"human"},"timestamp":"2026-01-02T%sZ","message":{"content":%q}}`, clock, text)
}

func TestWhatTheUserAskedLast(t *testing.T) {
	t.Parallel()
	first := byHand("09:00:00", "do it")
	for name, c := range map[string]struct {
		lines []string
		text  string
		when  string
	}{
		"the last one":             {[]string{first, says("ok"), ended, byHand("09:30:00", "and this"), says("yes")}, "and this", "09:30:00"},
		"a message of another":     {[]string{first, says("ok"), ended, `{"type":"user","origin":{"kind":"peer"},"timestamp":"2026-01-02T09:20:00Z","message":{"content":"hello"}}`, says("yes"), ended}, "do it", "09:00:00"},
		"a command that ended":     {[]string{first, says("ok"), ended, prompted("09:20:00", "<task-notification>x"), says("yes")}, "do it", "09:00:00"},
		"in parts":                 {[]string{`{"type":"user","origin":{"kind":"human"},"timestamp":"2026-01-02T09:00:00Z","message":{"content":[{"type":"image"},{"type":"text","text":"like this"}]}}`}, "like this", "09:00:00"},
		"a skill":                  {[]string{first, byHand("09:20:00", "<command-message>x</command-message>")}, "do it", "09:00:00"},
		"nobody says who it is by": {[]string{prompted("09:00:00", "x"), says("ok")}, "", ""},
		"of a subagent":            {[]string{first, `{"type":"user","isSidechain":true,"origin":{"kind":"human"},"timestamp":"2026-01-02T09:20:00Z","message":{"content":"its"}}`}, "do it", "09:00:00"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			a := New(dir)
			for n := range c.lines { // it is looked at again after each line, and that must come to the same
				put(t, dir, nil, strings.Join(c.lines[:n+1], "\n")+"\n")
				one, err := a.Sessions(t.Context())
				two, err2 := Agent{Dir: dir}.Sessions(t.Context())
				if err != nil || err2 != nil || one[0].Asked != two[0].Asked || !one[0].AskedAt.Equal(two[0].AskedAt) {
					t.Fatalf("after %d lines: %+v and %+v, %v, %v", n+1, one, two, err, err2)
				}
				if n < len(c.lines)-1 {
					continue
				}
				var want time.Time
				if c.when != "" {
					want = at(c.when)
				}
				if one[0].Asked != c.text || !one[0].AskedAt.Equal(want) {
					t.Errorf("got %q at %v, want %q at %v", one[0].Asked, one[0].AskedAt, c.text, want)
				}
			}
		})
	}
}

func TestTheNameOfAModel(t *testing.T) {
	t.Parallel()
	for id, want := range map[string]string{"claude-opus-5-6": "Opus 5.6", "claude-haiku-4-5-20251001": "Haiku 4.5", "claude-sonnet-5": "Sonnet 5", "my-own": "my-own", "": ""} {
		if got := modelName(id); got != want {
			t.Errorf("%q is %q, want %q", id, got, want)
		}
	}
}
