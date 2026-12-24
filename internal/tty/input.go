package tty

import (
	"bytes"
	"strconv"
	"strings"
	"unicode/utf8"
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

var (
	named = map[string]string{"A": "up", "B": "down", "C": "right", "D": "left", "5~": "page up", "6~": "page down"}
	plain = map[rune]string{'\r': "enter", 0x7f: "backspace", 0x08: "backspace", 0x03: "ctrl-c", ' ': "space"}
)

// parser turns what the terminal sends into events. A code may arrive in pieces, so it keeps what is not finished.
type parser struct {
	rest    []byte
	pasting bool
	pasted  []byte
	long    bool // more came than can be kept
}

const (
	pasteEnd = "\x1b[201~"
	mostText = 16 << 10 // bytes of a paste
)

func (p *parser) feed(b []byte) (out []Event) {
	p.rest = append(p.rest, b...)
	for len(p.rest) > 0 {
		if p.pasting { // pasted text is not a row of keys: it could hold a "1" and an Enter
			i := bytes.Index(p.rest, []byte(pasteEnd))
			end := i
			if i < 0 { // the end may have come in part
				end = max(0, len(p.rest)-len(pasteEnd)+1)
			}
			if p.long = p.long || len(p.pasted)+end > mostText; !p.long {
				p.pasted = append(p.pasted, p.rest[:end]...)
			}
			if i < 0 {
				p.rest = p.rest[end:]
				return out
			}
			e := Event{Kind: Paste, Name: string(p.pasted)}
			if p.long {
				e.Name = ""
			}
			p.rest, p.pasting, p.pasted, p.long = p.rest[i+len(pasteEnd):], false, nil, false
			out = append(out, e)
			continue
		}
		if p.rest[0] != 0x1b {
			if !utf8.FullRune(p.rest) {
				return out
			}
			r, n := utf8.DecodeRune(p.rest)
			p.rest = p.rest[n:]
			name := plain[r]
			if name == "" && r > ' ' && r != utf8.RuneError {
				name = string(r)
			}
			if name != "" {
				out = append(out, Event{Name: name})
			}
			continue
		}
		if len(p.rest) == 1 {
			return out
		}
		if p.rest[1] != '[' {
			p.rest = p.rest[1:]
			continue
		}
		end := bytes.IndexFunc(p.rest[2:], func(r rune) bool { return r < 0x20 || r > 0x3f })
		if end < 0 {
			if len(p.rest) > 64 { // no code is that long
				p.rest = nil
			}
			return out
		}
		if c := p.rest[2+end]; c < 0x40 || c > 0x7e { // broken off by something else
			p.rest = p.rest[2+end:]
			continue
		}
		code := string(p.rest[2 : 3+end])
		p.rest = p.rest[3+end:]
		if code == "200~" {
			p.pasting = true
		} else if name := named[code]; name != "" {
			out = append(out, Event{Name: name})
		} else if e, ok := finger(code); ok {
			out = append(out, e)
		}
	}
	return out
}

// finger reads "<button;column;rowM", or m when it is lifted.
func finger(code string) (Event, bool) {
	body, ok := strings.CutPrefix(code[:len(code)-1], "<")
	f := strings.Split(body, ";")
	if !ok || len(f) != 3 {
		return Event{}, false
	}
	var n [3]int
	for i, s := range f {
		v, err := strconv.Atoi(s)
		if err != nil {
			return Event{}, false
		}
		n[i] = v
	}
	e, up := Event{X: n[1] - 1, Y: n[2] - 1}, code[len(code)-1] == 'm'
	switch {
	case up && n[0] == 0:
		e.Kind = Release
	case up:
		return Event{}, false
	case n[0] == 0:
		e.Kind = Press
	case n[0] == 32:
		e.Kind = Drag
	case n[0] == 64:
		e.Kind, e.By = Wheel, -3
	case n[0] == 65:
		e.Kind, e.By = Wheel, 3
	default:
		return Event{}, false
	}
	return e, true
}
