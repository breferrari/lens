package claude

import (
	"strings"
	"testing"
)

// BenchmarkSessions is one look at a session with a long conversation that did not change.
func BenchmarkSessions(b *testing.B) {
	dir := b.TempDir()
	lines := []string{`{"type":"assistant","message":{"role":"assistant","content":[{"type":"text","text":"hello"}]}}`}
	for range 220 { // it has used tools since: what it says is far back
		lines = append(lines, `{"type":"assistant","message":{"role":"assistant","content":[{"type":"tool_use","input":{"text":"`+strings.Repeat("x", 3000)+`"}}]}}`)
	}
	put(b, dir, nil, lines...)
	a := New(dir)
	for b.Loop() {
		s, err := a.Sessions(b.Context())
		if err != nil || len(s) != 1 || s[0].Last != "hello" {
			b.Fatal(s, err)
		}
	}
}
