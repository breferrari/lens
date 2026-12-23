// Package ttytest makes panes for tests, without a terminal program.
package ttytest

import (
	"os"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

func control(t *testing.T, f *os.File, what uintptr, with unsafe.Pointer) {
	t.Helper()
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), what, uintptr(with)); e != 0 {
		t.Fatal(e)
	}
}

// New gives both ends of a pane: what the terminal program holds, and what Lens gets. It has 50 columns and 40 rows.
func New(t *testing.T) (outside, inside *os.File) {
	t.Helper()
	outside, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	var name [128]byte
	control(t, outside, syscall.TIOCPTYGRANT, nil)
	control(t, outside, syscall.TIOCPTYUNLK, nil)
	control(t, outside, syscall.TIOCPTYGNAME, unsafe.Pointer(&name))
	inside, err = os.OpenFile(strings.TrimRight(string(name[:]), "\x00"), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = outside.Close(), inside.Close() }) // a test may have closed one of them
	Resize(t, inside, 50, 40)
	return outside, inside
}

// Resize gives a pane another size. It sends no signal.
func Resize(t *testing.T, f *os.File, w, h uint16) {
	t.Helper()
	ResizePixels(t, f, w, h, 0, 0)
}

// ResizePixels also says how large the pane is in pixels.
func ResizePixels(t *testing.T, f *os.File, w, h, x, y uint16) {
	t.Helper()
	size := struct{ Row, Col, X, Y uint16 }{h, w, x, y}
	control(t, f, syscall.TIOCSWINSZ, unsafe.Pointer(&size))
}

// Settings are the pane's own, to see whether they were put back.
func Settings(t *testing.T, f *os.File) (s syscall.Termios) {
	t.Helper()
	control(t, f, syscall.TIOCGETA, unsafe.Pointer(&s))
	return s
}
