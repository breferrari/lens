package main

import (
	"slices"
	"testing"
)

// Without these Lens draws with 256 colours in the invented world, and so not as it does in the real pane.
func TestTheCommandKnowsTheTerminal(t *testing.T) {
	t.Setenv("COLORTERM", "truecolor")
	t.Setenv("TERM_PROGRAM", "some terminal")
	t.Setenv("TERM_PROGRAM_VERSION", "1")
	if got := terminal(); !slices.Equal(got, []string{"COLORTERM=truecolor", "TERM_PROGRAM=some terminal", "TERM_PROGRAM_VERSION=1"}) {
		t.Errorf("got %q", got)
	}
}
