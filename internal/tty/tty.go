// Package tty is between Bubble Tea, which has the terminal, and the frames and events of Lens.
package tty

import (
	"bytes"
	"image"
	_ "image/png" // every picture of a frame is one
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/breferrari/lens/internal/screen"
)

// Pictures are those of the last frame, ready to be drawn. The zero value has none.
type Pictures struct {
	last int
	have map[*screen.Image]tea.Image
}

// View is a frame as Bubble Tea draws it.
func (p *Pictures) View(f *screen.Frame) tea.View {
	v := tea.NewView(Content(f))
	v.AltScreen, v.MouseMode = true, tea.MouseModeCellMotion
	now := map[*screen.Image]tea.Image{}
	for _, at := range f.Pictures {
		i, known := now[at.Image]
		if !known {
			i, known = p.have[at.Image]
		}
		if !known {
			made, _, err := image.Decode(bytes.NewReader(at.Image.PNG))
			if err != nil {
				continue // the opener has read it before, so this does not happen
			}
			p.last++
			i = tea.Image{Image: made, Key: strconv.Itoa(p.last), Fit: tea.FitStretch}
		}
		now[at.Image] = i
		i.X, i.Y, i.Width, i.Height = at.X, at.Y, at.W, at.H
		v.Images = append(v.Images, i)
	}
	p.have = now
	return v
}

// Content is the text of a frame, with its looks.
func Content(f *screen.Frame) string {
	var b strings.Builder
	b.Grow(2 * f.W * f.H)
	var last struct { // a line is one character many times, and it is slow to measure
		text, out string
		w         int
	}
	for y, r := range f.Rows {
		if y > 0 {
			b.WriteByte('\n')
		}
		now, rest := screen.Style{}, 0
		for x, c := range r {
			if rest > 0 { // of a wide character
				rest--
				continue
			}
			if c.Style != now {
				now = c.Style
				b.WriteString(code(now))
			}
			w := 1
			for x+w < len(r) && r[x+w].Text == "" {
				w++
			}
			if text := c.Text; w == 1 && len(text) == 1 && text[0] >= ' ' && text[0] <= '~' { // most of them
				b.WriteByte(text[0])
				continue
			} else if text != last.text || w != last.w {
				last.text, last.out, last.w = text, fit(safe(text), w), w
			}
			b.WriteString(last.out)
			rest = w - 1
		}
		if now != (screen.Style{}) {
			b.WriteString("\x1b[0m")
		}
	}
	return b.String()
}

// fit keeps the rest of a row in its columns, also after one of the few characters that the library counts otherwise.
func fit(s string, w int) string {
	switch n := lipgloss.Width(s); {
	case n < w:
		return s + strings.Repeat(" ", w-n)
	case n > w:
		return strings.Repeat("·", w)
	}
	return s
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
	c := append(make([]byte, 0, 48), "\x1b[0"...)
	if s.Bold {
		c = append(c, ";1"...)
	}
	if s.Dim {
		c = append(c, ";2"...)
	}
	if s.Italic {
		c = append(c, ";3"...)
	}
	if s.Underline {
		c = append(c, ";4"...)
	}
	return string(append(color(color(c, s.FG, ";38"), s.BG, ";48"), 'm'))
}

func color(to []byte, c screen.Color, layer string) []byte {
	var numbers []uint8
	switch c.Kind {
	case screen.Palette:
		numbers = []uint8{5, c.R}
	case screen.Exact:
		numbers = []uint8{2, c.R, c.G, c.B}
	default:
		return to
	}
	to = append(to, layer...)
	for _, n := range numbers {
		to = strconv.AppendUint(append(to, ';'), uint64(n), 10)
	}
	return to
}
