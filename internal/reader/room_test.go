package reader

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestRoom(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	in := func(n string) string { return filepath.Join(dir, n) }
	if err := errors.Join(os.Mkdir(in("deep"), 0o700), os.WriteFile(in("deep/one"), make([]byte, 1<<20), 0o600)); err != nil {
		t.Fatal(err)
	}
	one, err := Room(t.Context(), dir)
	if err != nil || one < 1<<20 || one > 1<<20+1<<16 {
		t.Errorf("got %d, %v", one, err)
	}
	if err := os.Link(in("deep/one"), in("again")); err != nil { // the same file takes its room once
		t.Fatal(err)
	}
	if two, err := Room(t.Context(), dir); err != nil || two >= 2<<20 {
		t.Errorf("got %d, %v", two, err)
	}
	ended, end := context.WithCancel(t.Context())
	end()
	if n, err := Room(ended, dir); err == nil || n != 0 {
		t.Errorf("a part of it is %d, %v", n, err)
	}
}
