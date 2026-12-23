// Package tty is the terminal Lens itself is drawn in.
package tty

import (
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"
	"unsafe"

	"github.com/breferrari/lens/internal/screen"
)

// Size is the width and height of a terminal.
func Size(f *os.File) (w, h int, err error) {
	var s struct{ Row, Col, X, Y uint16 }
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), syscall.TIOCGWINSZ, uintptr(unsafe.Pointer(&s))); e != 0 {
		return 0, 0, fmt.Errorf("read the size of the terminal: %w", e)
	}
	return int(s.Col), int(s.Row), nil
}

// Print writes a whole frame, line by line.
func Print(w io.Writer, f *screen.Frame) error {
	var b strings.Builder
	for y, r := range f.Rows {
		if y > 0 {
			b.WriteString("\r\n")
		}
		now := screen.Style{}
		for _, c := range r {
			if c.Style != now {
				b.WriteString(code(c.Style))
				now = c.Style
			}
			b.WriteString(safe(c.Text))
		}
		b.WriteString("\x1b[0m")
	}
	_, err := io.WriteString(w, b.String()+"\r\n")
	return err
}

// safe is the last guard of invariant 5: nothing from a cell can act on the terminal.
func safe(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r >= 0x7f && r <= 0x9f {
			return ' '
		}
		return r
	}, s)
}

func code(s screen.Style) string {
	c := "\x1b[0"
	if s.Bold {
		c += ";1"
	}
	if s.Dim {
		c += ";2"
	}
	return c + color(s.FG, 3) + color(s.BG, 4) + "m"
}

func color(c screen.Color, layer int) string {
	switch c.Kind {
	case screen.Palette:
		return fmt.Sprintf(";%d8;5;%d", layer, c.R)
	case screen.Exact:
		return fmt.Sprintf(";%d8;2;%d;%d;%d", layer, c.R, c.G, c.B)
	}
	return ""
}
