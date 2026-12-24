package control

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// place is short, because the path of a socket may have only about 100 characters.
func place(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "lens")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
	})
	return filepath.Join(dir, "s")
}

func own(t *testing.T, path string) *Socket {
	t.Helper()
	s, err := Own(path)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestInvariant7TheSocketIsPrivate(t *testing.T) {
	path := place(t)
	s := own(t, path)
	for _, f := range []string{path, path + ".lock"} {
		if i, err := os.Stat(f); err != nil || i.Mode().Perm()&0o077 != 0 {
			t.Errorf("%s: others may use it: %v, %v", filepath.Base(f), i.Mode(), err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the socket is still there: %v", err)
	}

	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", "")
	p, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Path(); err != nil {
		t.Fatal(err)
	}
	if i, err := os.Stat(filepath.Dir(p)); err != nil || i.Mode().Perm() != 0o700 {
		t.Errorf("the folder is open to others: %v, %v", i.Mode(), err)
	}
}

func TestInvariant7OneLensOwnsTheSocket(t *testing.T) {
	path := place(t)
	first := own(t, path)
	if _, err := Own(path); !errors.Is(err, ErrRunning) {
		t.Errorf("a second one got %v", err)
	}
	if c, err := net.Dial("unix", path); err != nil {
		t.Errorf("the first one lost its socket: %v", err)
	} else if err := c.Close(); err != nil {
		t.Error(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	var (
		mu   sync.Mutex
		wins []*Socket
		all  sync.WaitGroup
	)
	for range 20 {
		all.Go(func() {
			if s, err := Own(path); err == nil {
				mu.Lock()
				defer mu.Unlock()
				wins = append(wins, s)
			} else if !errors.Is(err, ErrRunning) {
				t.Error(err)
			}
		})
	}
	all.Wait()
	if len(wins) != 1 {
		t.Fatalf("%d of 20 that started together own it, want 1", len(wins))
	}
	if err := wins[0].Close(); err != nil {
		t.Error(err)
	}
}

func TestInvariant7ASocketLeftByACrashIsReplaced(t *testing.T) {
	path := place(t)
	l, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	l.(*net.UnixListener).SetUnlinkOnClose(false)

	// It still answers, though it holds no lock: the prototype.
	if _, err := Own(path); !errors.Is(err, ErrRunning) {
		t.Errorf("a socket that answers was taken: %v", err)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(path); err != nil {
		t.Fatalf("the test needs a leftover socket: %v", err)
	}
	if err := own(t, path).Close(); err != nil {
		t.Error(err)
	}
}

func TestAFileThatIsNotASocketStays(t *testing.T) {
	path := place(t)
	if err := os.WriteFile(path, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Own(path); err == nil || errors.Is(err, ErrRunning) {
		t.Errorf("got %v", err)
	}
	if b, err := os.ReadFile(path); string(b) != "mine" {
		t.Errorf("the file is now %q, %v", b, err)
	}
}

// Invariant 7: between two versions nobody else gets the socket.
func TestInvariant7TheNextVersionTakesTheSocketOver(t *testing.T) {
	path := place(t)
	kept, err := own(t, path).Keep()
	if err != nil {
		t.Fatal(err)
	}
	for _, other := range []string{"", "0", "999", "x"} { // nothing, and what is not the lock
		if s, err := Again(path, other); !errors.Is(err, ErrRunning) {
			t.Fatalf("Again with %q gave %v, %v", other, s, err)
		}
	}
	s, err := Again(path, kept)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Own(path); !errors.Is(err, ErrRunning) {
		t.Errorf("a second one got %v", err)
	}
	if err := s.Close(); err != nil {
		t.Error(err)
	}
	if err := own(t, path).Close(); err != nil { // nothing holds the lock any more
		t.Error(err)
	}
}
