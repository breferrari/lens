// Package tty is between Bubble Tea, which has the terminal, and the frames and events of Lens.
package tty

import (
	"bytes"
	"fmt"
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
	for y, r := range f.Rows {
		if y > 0 {
			b.WriteByte('\n')
		}
		now := screen.Style{}
		for x := 0; x < len(r); {
			w := 1
			for x+w < len(r) && r[x+w].Text == "" { // the other half of a wide character
				w++
			}
			if r[x].Style != now {
				now = r[x].Style
				b.WriteString(code(now))
			}
			b.WriteString(fit(safe(r[x].Text), w))
			x += w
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
