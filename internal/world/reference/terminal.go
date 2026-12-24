package reference

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Terminal turns what a program writes into a Screen. It knows only what Lens writes: placed text, colours,
// clearing, and pictures by the kitty protocol. Anything else is an error, so that no saved screen is wrong in
// silence. It is an io.Writer, so a screen can be drawn into it and then compared.
type Terminal struct {
	cells      [][]Cell
	pictures   []Picture
	cols, rows int
	row, col   int // from 1
	style      Style
	rest       []byte // the start of something that is not complete yet
}

// NewTerminal gives an empty screen.
func NewTerminal(cols, rows int) *Terminal {
	t := &Terminal{cols: cols, rows: rows}
	t.clear()
	return t
}

func (t *Terminal) clear() {
	t.cells, t.row, t.col = make([][]Cell, t.rows), 1, 1
	for i := range t.cells {
		t.cells[i] = make([]Cell, t.cols)
	}
}

// Resize gives the screen a new size from the next time the program clears it.
func (t *Terminal) Resize(cols, rows int) { t.cols, t.rows = cols, rows }

// Screen is a copy of what can be seen now.
func (t *Terminal) Screen() Screen {
	s := Screen{Pictures: append([]Picture(nil), t.pictures...)}
	for _, row := range t.cells {
		s.Cells = append(s.Cells, append([]Cell(nil), row...))
	}
	return s
}

var (
	control  = regexp.MustCompile(`^\x1b\[([0-9;?]*)([A-Za-z])`)
	graphics = regexp.MustCompile(`^\x1b_G([^;\x1b]*);?([^\x1b]*)\x1b\\`)
	started  = regexp.MustCompile(`^\x1b(\[[0-9;?]*|_(G[^\x1b]*\x1b?)?)?$`)
)

// Write takes output as it comes, also when it is cut in the middle of a letter or a code.
func (t *Terminal) Write(p []byte) (int, error) {
	b := append(t.rest, p...)
	t.rest = nil
	for len(b) > 0 {
		var err error
		n := 0
		if m := control.FindSubmatch(b); m != nil {
			n, err = len(m[0]), t.control(string(m[1]), m[2][0])
		} else if m := graphics.FindSubmatch(b); m != nil {
			n, err = len(m[0]), t.graphics(string(m[1]), string(m[2]))
		} else if started.Match(b) || !utf8.FullRune(b) {
			t.rest = append([]byte(nil), b...)
			break
		} else {
			var r rune
			r, n = utf8.DecodeRune(b)
			err = t.put(r)
		}
		if err != nil {
			return 0, err
		}
		b = b[n:]
	}
	return len(p), nil
}

// Lens counts these as two columns. None of the invented screens has one.
var wide = regexp.MustCompile(`[\x{1100}-\x{115f}\x{2e80}-\x{a4cf}\x{ac00}-\x{d7a3}\x{f900}-\x{faff}\x{ff00}-\x{ff60}\x{1f000}-\x{1faff}]`)

func (t *Terminal) put(r rune) error {
	switch r {
	case '\r':
		t.col = 1
		return nil
	case '\n': // nothing scrolls: text below the last row is an error
		t.row++
		return nil
	}
	if !unicode.IsPrint(r) || unicode.Is(unicode.M, r) || wide.MatchString(string(r)) {
		return fmt.Errorf("the terminal does not know how to draw %q", r)
	}
	if t.row < 1 || t.row > len(t.cells) || t.col < 1 || t.col > len(t.cells[0]) {
		return fmt.Errorf("%q was written outside the screen, at row %d, column %d", r, t.row, t.col)
	}
	t.cells[t.row-1][t.col-1] = Cell{string(r), t.style}
	t.col++
	return nil
}

func (t *Terminal) control(args string, kind byte) error {
	switch {
	case strings.HasPrefix(args, "?") && (kind == 'h' || kind == 'l'): // modes do not change what is drawn
		return nil
	case kind == 'J' && args == "2":
		t.clear()
		return nil
	case kind == 'H':
		if _, err := fmt.Sscanf(args, "%d;%d", &t.row, &t.col); err != nil {
			return fmt.Errorf("move the cursor to %q: %w", args, err)
		}
		return nil
	case kind == 'm':
		return t.sgr(args)
	}
	return fmt.Errorf("the terminal does not know the code %q", "\x1b["+args+string(kind))
}

var names = []string{"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white"}

func indexed(n int) string {
	switch {
	case n < 8:
		return names[n]
	case n < 16:
		return "bright-" + names[n-8]
	}
	return strconv.Itoa(n)
}

func (t *Terminal) sgr(args string) error {
	var codes []int
	for a := range strings.SplitSeq(args, ";") {
		n := 0
		if a != "" {
			var err error
			if n, err = strconv.Atoi(a); err != nil {
				return fmt.Errorf("read the style %q: %w", args, err)
			}
		}
		codes = append(codes, n)
	}
	for i := 0; i < len(codes); i++ {
		switch c := codes[i]; {
		case c == 0:
			t.style = Style{}
		case c == 1:
			t.style.Bold = true
		case c == 2:
			t.style.Dim = true
		case c == 3:
			t.style.Italic = true
		case c == 4:
			t.style.Underline = true
		case c == 7:
			t.style.Inverse = true
		case c == 22:
			t.style.Bold, t.style.Dim = false, false
		case c == 23:
			t.style.Italic = false
		case c == 24:
			t.style.Underline = false
		case c == 27:
			t.style.Inverse = false
		case c >= 30 && c <= 37:
			t.style.FG = indexed(c - 30)
		case c >= 90 && c <= 97:
			t.style.FG = indexed(c - 90 + 8)
		case c == 39:
			t.style.FG = ""
		case c >= 40 && c <= 47:
			t.style.BG = indexed(c - 40)
		case c >= 100 && c <= 107:
			t.style.BG = indexed(c - 100 + 8)
		case c == 49:
			t.style.BG = ""
		case c == 38 || c == 48:
			var colour string
			switch rest := codes[i+1:]; {
			case len(rest) >= 2 && rest[0] == 5 && rest[1] < 256:
				colour, i = indexed(rest[1]), i+2
			case len(rest) >= 4 && rest[0] == 2:
				colour, i = fmt.Sprintf("#%02x%02x%02x", rest[1], rest[2], rest[3]), i+4
			default:
				return fmt.Errorf("the terminal does not know the colour %q", args)
			}
			if c == 38 {
				t.style.FG = colour
			} else {
				t.style.BG = colour
			}
		default:
			return fmt.Errorf("the terminal does not know the style %q", args)
		}
	}
	return nil
}

func (t *Terminal) graphics(args, data string) error {
	set := map[string]string{}
	for a := range strings.SplitSeq(args, ",") {
		k, v, _ := strings.Cut(a, "=")
		set[k] = v
	}
	switch set["a"] {
	case "d":
		t.pictures = nil
		return nil
	case "": // more of the picture before
		return nil
	case "T":
	default:
		return fmt.Errorf("the terminal does not know the picture command %q", args)
	}
	const header = 24 // a PNG starts with its size
	b, err := base64.StdEncoding.DecodeString(data[:min(len(data), header/3*4)])
	if err != nil || len(b) < header {
		return fmt.Errorf("the picture %q is not a PNG", args)
	}
	p := Picture{Row: t.row, Col: t.col, Width: int(binary.BigEndian.Uint32(b[16:])), Height: int(binary.BigEndian.Uint32(b[20:]))}
	if p.Cols, err = strconv.Atoi(set["c"]); err == nil {
		p.Rows, err = strconv.Atoi(set["r"])
	}
	if err != nil {
		return fmt.Errorf("read the size of the picture %q: %w", args, err)
	}
	t.pictures = append(t.pictures, p)
	return nil
}
