package main

import (
	"testing"

	"github.com/breferrari/lens/internal/world/reference"
)

// The list and the ways to reach the screens are in two places, so neither may have more than the other.
func TestEveryListedScreenCanBeReached(t *testing.T) {
	t.Parallel()
	listed := map[string]bool{}
	for _, l := range reference.Screens {
		if _, ok := scripts[l.Name]; !ok {
			t.Errorf("nothing says how to reach %s", l.Name)
		}
		listed[l.Name] = true
	}
	for name := range scripts {
		if !listed[name] {
			t.Errorf("%s is not in the list", name)
		}
	}
}
