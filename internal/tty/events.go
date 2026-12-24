package tty

import (
	"errors"
	"io"
	"os"
	"sync"
	"syscall"
	"unicode"
	"unsafe"

	tea "charm.land/bubbletea/v2"
)

// Kind is what the user did.
type Kind int

const (
	Key Kind = iota
	Press
	Drag
	Release
	Wheel
	Paste // Name is the text, or empty if it was too long
)

// Event is one thing the user did.
type Event struct {
	Kind Kind
	Name string // of a key: the character, or a name such as "left"
	X, Y int    // of a finger, from 0
	By   int    // rows, for Wheel
}

var named = map[string]string{
	"up": "up", "down": "down", "left": "left", "right": "right", "pgup": "page up", "pgdown": "page down",
	"enter": "enter", "shift+enter": "enter", "backspace": "backspace", "ctrl+h": "backspace", "ctrl+c": "ctrl-c", "space": "space",
}

const mostText = 16 << 10 // bytes of a paste

// Events is what a message of Bubble Tea means to Lens. One message can hold several characters.
func Events(msg tea.Msg) (out []Event) {
	switch m := msg.(type) {
	case tea.KeyPressMsg:
		if name := named[m.String()]; name != "" {
			return []Event{{Name: name}}
		}
		for _, r := range m.Text {
			switch {
			case r == ' ':
				out = append(out, Event{Name: "space"})
			case !unicode.IsControl(r) && r != unicode.ReplacementChar:
				out = append(out, Event{Name: string(r)})
			}
		}
	case tea.PasteMsg:
		e := Event{Kind: Paste, Name: m.Content}
		if len(e.Name) > mostText {
			e.Name = ""
		}
		out = append(out, e)
	case tea.MouseClickMsg:
		if m.Button == tea.MouseLeft {
			out = append(out, Event{Kind: Press, X: m.X, Y: m.Y})
		}
	case tea.MouseMotionMsg:
		if m.Button == tea.MouseLeft {
			out = append(out, Event{Kind: Drag, X: m.X, Y: m.Y})
		}
	case tea.MouseReleaseMsg:
		if m.Button == tea.MouseLeft {
			out = append(out, Event{Kind: Release, X: m.X, Y: m.Y})
		}
	case tea.MouseWheelMsg:
		switch m.Button {
		case tea.MouseWheelUp:
			out = append(out, Event{Kind: Wheel, By: -3})
		case tea.MouseWheelDown:
			out = append(out, Event{Kind: Wheel, By: 3})
		}
	}
	return out
}

// Check gives an error if a file is not a terminal.
func Check(f *os.File) error {
	var now syscall.Termios
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), syscall.TIOCGETA, uintptr(unsafe.Pointer(&now))); e != 0 {
		return e
	}
	return nil
}

// input is the keyboard of a pane. Bubble Tea goes on when it ends, so it tells that the pane is gone.
type input struct {
	*os.File
	once sync.Once
	gone func()
}

// Input reads the keys and taps of a pane, and calls gone when there is no pane any more.
func Input(f *os.File, gone func()) io.Reader { return &input{File: f, gone: gone} }

func (i *input) Read(b []byte) (int, error) {
	n, err := i.File.Read(b)
	if errors.Is(err, io.EOF) {
		i.once.Do(i.gone)
	}
	return n, err
}
