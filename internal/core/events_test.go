package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

// Invariant 6: however a copied text is printed, also inside something else, only its length is seen.
func TestInvariant6PrintingACopiedTextGivesItsLength(t *testing.T) {
	t.Parallel()
	const secret = "hunter2 é"
	c := NewCopied(secret)
	e := Event{Kind: TextCopied, Text: c}
	private := struct {
		c Copied
		e *Event
	}{c, &e}
	var said strings.Builder
	for _, x := range []any{c, &c, e, &e, private, []Copied{c}, map[string]Event{"a": e}, errors.Join(fmt.Errorf("%v", c))} {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"} {
			fmt.Fprintf(&said, verb+"\n", x)
		}
		slog.New(slog.NewTextHandler(&said, nil)).Info("heard", "it", x)
		if b, err := json.Marshal(x); err == nil {
			said.Write(b)
		}
	}
	for _, leak := range []string{"hunter", "68756e746572", "[104 117"} {
		if strings.Contains(strings.ToLower(said.String()), leak) {
			t.Errorf("%q is in what was printed:\n%s", leak, said.String())
		}
	}
	for want, c := range map[string]Copied{"9 characters": c, "1 character": NewCopied("é"), "0 characters": {}} {
		if got := fmt.Sprint(c); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	if c.Text() != secret {
		t.Errorf("the text itself is %d bytes long", len(c.Text()))
	}
}
