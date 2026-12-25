package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

const cellW, cellH = 10, 21 // pixels, as Lens is told

func control(f *os.File, what uintptr, with unsafe.Pointer) error {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), what, uintptr(with)); e != 0 {
		return e
	}
	return nil
}

// open makes a pane: outside is what a terminal program holds, and inside is what Lens gets.
func open(cols, rows int) (outside, inside *os.File, err error) {
	if outside, err = os.OpenFile("/dev/ptmx", os.O_RDWR, 0); err != nil {
		return nil, nil, err
	}
	var name [128]byte
	size := struct{ Row, Col, X, Y uint16 }{uint16(rows), uint16(cols), uint16(cols * cellW), uint16(rows * cellH)}
	for _, c := range []struct {
		what uintptr
		with unsafe.Pointer
	}{{syscall.TIOCPTYGRANT, nil}, {syscall.TIOCPTYUNLK, nil}, {syscall.TIOCPTYGNAME, unsafe.Pointer(&name)}} {
		if err := control(outside, c.what, c.with); err != nil {
			return nil, nil, fmt.Errorf("make a pane: %w", err)
		}
	}
	inside, err = os.OpenFile(strings.TrimRight(string(name[:]), "\x00"), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err == nil { // only now it takes a size
		err = control(inside, syscall.TIOCSWINSZ, unsafe.Pointer(&size))
	}
	return outside, inside, err
}

// answer is what a terminal says to the questions of Bubble Tea: it draws a frame at once, and pictures too.
func answer(out []byte) (s string) {
	if bytes.Contains(out, []byte("\x1b[?2026$p")) {
		s += "\x1b[?2026;2$y\x1b[?2027;1$y"
	}
	if bytes.Contains(out, []byte("a=q")) {
		s += fmt.Sprintf("\x1b_Gi=7577;OK\x1b\\\x1b[6;%d;%dt\x1b[?62c", cellH, cellW)
	}
	return s
}
