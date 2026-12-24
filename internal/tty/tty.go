// Package tty is the terminal Lens itself is drawn in.
package tty

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
	"syscall"
	"unicode/utf8"
	"unsafe"

	"github.com/breferrari/lens/internal/screen"
)

// Terminal is the pane Lens is drawn in, while Lens has it.
type Terminal struct {
	in, out   *os.File
	before    syscall.Termios
	shown     *screen.Frame
	pictures  []screen.Placed       // those on it
	sent      map[*screen.Image]int // those it has, with the number each has there
	last      int                   // the last number given
	wake, end *os.File              // writing to end wakes a reader
	close     sync.Once
}

const (
	enter = "\x1b[?1049h\x1b[?25l\x1b[?1002h\x1b[?1006h\x1b[?2004h\x1b[2J"
	leave = clearPictures + "\x1b[0m\x1b[?2004l\x1b[?1006l\x1b[?1002l\x1b[?25h\x1b[?1049l"
)

// The kitty protocol for pictures. The terminal is asked not to answer, or its answer would look like keys.
const clearPictures = "\x1b_Ga=d,d=A,q=2\x1b\\"

// Open takes the pane over: keys and taps come at once and are not shown. Close gives it back as it was.
func Open(in, out *os.File) (*Terminal, error) {
	t := &Terminal{in: in, out: out}
	if err := control(in, syscall.TIOCGETA, unsafe.Pointer(&t.before)); err != nil {
		return nil, fmt.Errorf("lens needs a terminal: %w", err)
	}
	var err error
	if t.wake, t.end, err = os.Pipe(); err != nil {
		return nil, err
	}
	raw := t.before
	raw.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP | syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	raw.Oflag &^= syscall.OPOST
	raw.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	raw.Cflag = raw.Cflag&^(syscall.CSIZE|syscall.PARENB) | syscall.CS8
	raw.Cc[syscall.VMIN], raw.Cc[syscall.VTIME] = 1, 0
	if err := control(in, syscall.TIOCSETA, unsafe.Pointer(&raw)); err != nil {
		return nil, errors.Join(fmt.Errorf("take over the terminal: %w", err), t.wake.Close(), t.end.Close())
	}
	if _, err := io.WriteString(out, enter); err != nil {
		return nil, errors.Join(err, t.Close())
	}
	return t, nil
}

// Close gives the pane back. It may be called more than once, and after a crash.
func (t *Terminal) Close() (err error) {
	t.close.Do(func() {
		_, e := io.WriteString(t.out, leave)
		// Not TIOCSETAF, which waits until the terminal has read everything: a stuck one would hold Lens up.
		unread := int32(syscall.O_WRONLY) // FREAD in C: what was typed and not read, such as half a tap
		err = errors.Join(e, control(t.in, syscall.TIOCSETA, unsafe.Pointer(&t.before)), control(t.in, syscall.TIOCFLUSH, unsafe.Pointer(&unread)), t.end.Close())
	})
	return err
}

// Size is the width and height of the pane.
func (t *Terminal) Size() (w, h int, err error) {
	s, err := t.window()
	if err != nil {
		return 0, 0, fmt.Errorf("read the size of the terminal: %w", err)
	}
	return int(s.Col), int(s.Row), nil
}

// Cell is the size of one cell in pixels, or 0 if the terminal does not say.
func (t *Terminal) Cell() (w, h int) {
	s, err := t.window()
	if err != nil || s.Col == 0 || s.Row == 0 {
		return 0, 0
	}
	return int(s.X / s.Col), int(s.Y / s.Row)
}

type window struct{ Row, Col, X, Y uint16 }

func (t *Terminal) window() (s window, err error) {
	err = control(t.out, syscall.TIOCGWINSZ, unsafe.Pointer(&s))
	return s, err
}

func control(f *os.File, what uintptr, with unsafe.Pointer) error {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), what, uintptr(with)); e != 0 {
		return e
	}
	return nil
}

// Read hands over what the user does until the context ends, or gives io.EOF when the pane is gone.
func (t *Terminal) Read(ctx context.Context, to func(Event)) error {
	stop := context.AfterFunc(ctx, func() { _, _ = t.end.Write([]byte{0}) }) // it fails only when Close has woken the reader already
	defer stop()
	var (
		p   parser
		buf [4096]byte
	)
	in, wake := int(t.in.Fd()), int(t.wake.Fd())
	for ctx.Err() == nil {
		// Not a plain read: nothing could end that, and Go cannot wait for /dev/tty on macOS by itself.
		var ready syscall.FdSet
		ready.Bits[in/32] |= 1 << (in % 32)
		ready.Bits[wake/32] |= 1 << (wake % 32)
		if err := syscall.Select(max(in, wake)+1, &ready, nil, nil, nil); errors.Is(err, syscall.EINTR) {
			continue
		} else if err != nil {
			return fmt.Errorf("wait for a tap: %w", err)
		}
		if ready.Bits[wake/32]&(1<<(wake%32)) != 0 {
			return ctx.Err()
		}
		n, err := syscall.Read(in, buf[:])
		if errors.Is(err, syscall.EINTR) {
			continue
		}
		if n == 0 || errors.Is(err, syscall.EIO) {
			return io.EOF
		}
		if err != nil {
			return fmt.Errorf("read a tap: %w", err)
		}
		for _, e := range p.feed(buf[:n]) {
			to(e)
		}
	}
	return ctx.Err()
}

// Forget makes the next Draw write everything, because the terminal may have moved what was there.
func (t *Terminal) Forget() { t.shown = nil }

// Draw writes the cells that differ from the last frame, so nothing blinks. A picture that is not in the new frame goes
// before anything is written, and one that was not in the last frame comes after it.
func (t *Terminal) Draw(f *screen.Frame) error {
	old := t.shown
	s := changes(old, f)
	if old == nil || old.W != f.W || old.H != f.H { // the terminal is cleared, and forgets the pictures with it
		if len(t.sent) > 0 {
			s = clearPictures + s
		}
		t.sent, t.pictures = map[*screen.Image]int{}, nil
	}
	s = t.leaves(f) + s + t.comes(f)
	t.pictures = f.Pictures
	if s == "" {
		return nil
	}
	if _, err := io.WriteString(t.out, "\x1b[?2026h"+s+"\x1b[?2026l"); err != nil {
		t.shown = nil
		return fmt.Errorf("draw: %w", err)
	}
	t.shown = f
	return nil
}

func changes(old, f *screen.Frame) string {
	var b strings.Builder
	if old == nil || old.W != f.W || old.H != f.H {
		old = nil
		b.WriteString("\x1b[0m\x1b[2J")
	}
	now := screen.Style{}
	for y, r := range f.Rows {
		same := func(x int) bool { return old != nil && old.Rows[y][x] == r[x] }
		for x := 0; x < len(r); {
			end := x + 1
			for end < len(r) && r[end].Text == "" { // both halves of a wide character go together
				end++
			}
			changed := false
			for i := x; i < end; i++ {
				changed = changed || !same(i)
			}
			if !changed {
				x = end
				continue
			}
			for lost := true; x < len(r) && (x < end || !same(x)); x++ {
				if r[x].Text == "" {
					continue
				}
				if lost {
					fmt.Fprintf(&b, "\x1b[%d;%dH", y+1, x+1)
				}
				// The terminal may give such a character another width. Then only that place is wrong, not the rest of the row.
				lost = len(r[x].Text) > 1 && (utf8.RuneCountInString(r[x].Text) > 1 || x+1 < len(r) && r[x+1].Text == "")
				if r[x].Style != now {
					b.WriteString(code(r[x].Style))
					now = r[x].Style
				}
				b.WriteString(safe(r[x].Text))
			}
		}
	}
	if now != (screen.Style{}) {
		b.WriteString("\x1b[0m")
	}
	return b.String()
}

// leaves takes away the pictures that are not in the new frame.
func (t *Terminal) leaves(f *screen.Frame) string {
	var b strings.Builder
	for _, p := range t.pictures {
		id, ok := t.sent[p.Image]
		if !ok || slices.Contains(f.Pictures, p) {
			continue
		}
		if p.Stays || slices.ContainsFunc(f.Pictures, func(q screen.Placed) bool { return q.Image == p.Image }) {
			fmt.Fprintf(&b, "\x1b_Ga=d,d=i,i=%d,p=%d,q=2\x1b\\", id, place(f, p))
			continue
		}
		fmt.Fprintf(&b, "\x1b_Ga=d,d=I,i=%d,q=2\x1b\\", id) // the terminal need not keep it
		delete(t.sent, p.Image)
	}
	return b.String()
}

// comes puts the new pictures into their places. One that the terminal has is not sent again.
func (t *Terminal) comes(f *screen.Frame) string {
	var b strings.Builder
	for _, p := range f.Pictures {
		id, ok := t.sent[p.Image]
		if ok && slices.Contains(t.pictures, p) {
			continue
		}
		if ok {
			fmt.Fprintf(&b, "\x1b[%d;%dH\x1b_Ga=p,q=2,C=1,c=%d,r=%d,i=%d,p=%d\x1b\\", p.Y+1, p.X+1, p.W, p.H, id, place(f, p))
			continue
		}
		t.last++
		t.sent[p.Image] = t.last
		b.WriteString(send(p, fmt.Sprintf("i=%d,p=%d,", t.last, place(f, p))))
	}
	return b.String()
}

// place is a number for where a picture is, because the same one can be there twice.
func place(f *screen.Frame, p screen.Placed) int { return p.Y*f.W + p.X + 1 }

// send draws a picture in its place, in pieces as large as the protocol allows. Base64 has no letter that could act on
// the terminal.
func send(p screen.Placed, number string) string {
	const most = 4096
	var b strings.Builder
	fmt.Fprintf(&b, "\x1b[%d;%dH\x1b_Ga=T,f=100,q=2,C=1,c=%d,r=%d,%s", p.Y+1, p.X+1, p.W, p.H, number)
	data := base64.StdEncoding.EncodeToString(p.Image.PNG)
	for len(data) > most {
		b.WriteString("m=1;" + data[:most] + "\x1b\\\x1b_G")
		data = data[most:]
	}
	b.WriteString("m=0;" + data + "\x1b\\")
	return b.String()
}

// Print writes a whole frame.
func Print(w io.Writer, f *screen.Frame) error {
	var s strings.Builder
	s.WriteString(changes(nil, f))
	for _, p := range f.Pictures {
		s.WriteString(send(p, ""))
	}
	_, err := io.WriteString(w, s.String())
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
	if s.Italic {
		c += ";3"
	}
	if s.Underline {
		c += ";4"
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
