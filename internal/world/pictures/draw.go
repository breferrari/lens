package main

import (
	"fmt"
	"html"
	"strconv"
	"strings"

	"github.com/breferrari/lens/internal/world/reference"
)

// The colours of a pane that Lens leaves to the terminal.
const textColour, paneColour = "#cdd6f4", "#1e1e2e"

var named = map[string]string{
	"black": "#45475a", "red": "#f38ba8", "green": "#a6e3a1", "yellow": "#f9e2af", "blue": "#89b4fa", "magenta": "#f5c2e7", "cyan": "#89dceb", "white": "#bac2de",
	"bright-black": "#585b70", "bright-red": "#f38ba8", "bright-green": "#a6e3a1", "bright-yellow": "#f9e2af", "bright-blue": "#89b4fa", "bright-magenta": "#f5c2e7", "bright-cyan": "#89dceb", "bright-white": "#a6adc8",
}

func colour(c, otherwise string) string {
	n, err := strconv.Atoi(c)
	switch {
	case c == "":
		return otherwise
	case named[c] != "":
		return named[c]
	case err != nil:
		return c
	case n >= 232:
		return fmt.Sprintf("#%02x%02x%02[1]x", 8+(n-232)*10, 8+(n-232)*10)
	}
	of := func(x int) int {
		if x == 0 {
			return 0
		}
		return 55 + 40*x
	}
	n -= 16
	return fmt.Sprintf("#%02x%02x%02x", of(n/36), of(n/6%6), of(n%6))
}

// lines are the characters that reach from cell to cell. A font would leave gaps.
var lines = map[string]string{
	"─": "M0 10.5H10", "━": "M0 10.5H10", "│": "M5 0V21", "┃": "M5 0V21", "├": "M5 0V21M5 10.5H10", "┤": "M5 0V21M5 10.5H0",
	"╭": "M10 10.5Q5 10.5 5 15.5V21", "╮": "M0 10.5Q5 10.5 5 15.5V21", "╰": "M10 10.5Q5 10.5 5 5.5V0", "╯": "M0 10.5Q5 10.5 5 5.5V0",
}

var blocks = map[string][2]float64{"█": {0, cellH}, "▀": {0, cellH / 2.0}, "▄": {cellH / 2.0, cellH / 2.0}}

// cells draws a screen, with its corner at 0, 0.
func cells(b *strings.Builder, s reference.Screen, sent map[string][]byte) {
	for y, row := range s.Cells {
		type look struct{ fg, bg string }
		of := func(c reference.Cell) look {
			l := look{colour(c.FG, textColour), colour(c.BG, "")}
			if c.Inverse {
				l = look{colour(c.BG, paneColour), l.fg}
			}
			return l
		}
		for x := 0; x < len(row); {
			end, bg := x, of(row[x]).bg
			for end < len(row) && of(row[end]).bg == bg {
				end++
			}
			if bg != "" {
				fmt.Fprintf(b, `<rect x="%d" y="%d" width="%d" height="%d" fill="%s" shape-rendering="crispEdges"/>`, x*cellW, y*cellH, (end-x)*cellW, cellH, bg)
			}
			x = end
		}
		for x, c := range row {
			fg, more := of(c).fg, ""
			if c.Dim {
				more = ` opacity=".55"`
			}
			switch block, is := blocks[c.Text]; {
			case strings.TrimSpace(c.Text) == "", c.Text == string(reference.Part):
			case is:
				fmt.Fprintf(b, `<rect x="%d" y="%g" width="%g" height="%g" fill="%s"%s/>`, x*cellW, float64(y*cellH)+block[0], cellW+0.3, block[1]+0.3, fg, more)
			case lines[c.Text] != "":
				thick := 1.4
				if c.Text == "━" || c.Text == "┃" {
					thick = 3
				}
				fmt.Fprintf(b, `<path transform="translate(%d %d)" d="%s" fill="none" stroke="%s" stroke-width="%g"%s/>`, x*cellW, y*cellH, lines[c.Text], fg, thick, more)
			default:
				if c.Bold {
					more += ` font-weight="bold"`
				}
				if c.Italic {
					more += ` font-style="italic"`
				}
				fmt.Fprintf(b, `<text x="%d" y="%g" fill="%s"%s>%s</text>`, x*cellW, float64(y*cellH)+cellH*0.74, fg, more, html.EscapeString(c.Text))
			}
		}
	}
	icons(b, s, sent)
}

// icons draws the pictures whose parts are in the cells. The colour of a part is the number of its picture.
func icons(b *strings.Builder, s reference.Screen, sent map[string][]byte) {
	is := func(x, y int, fg string) bool {
		return y < len(s.Cells) && x < len(s.Cells[y]) && s.Cells[y][x].Text == string(reference.Part) && s.Cells[y][x].FG == fg
	}
	for y, row := range s.Cells {
		for x, c := range row {
			if c.Text != string(reference.Part) || x > 0 && is(x-1, y, c.FG) || y > 0 && is(x, y-1, c.FG) {
				continue
			}
			w, h := 1, 1
			for is(x+w, y, c.FG) {
				w++
			}
			for is(x, y+h, c.FG) {
				h++
			}
			fmt.Fprintf(b, `<image x="%d" y="%d" width="%d" height="%d" preserveAspectRatio="none" href="data:image/png;base64,%s"/>`, x*cellW, y*cellH, w*cellW, h*cellH, sent[number(c.FG)])
		}
	}
}

// number is what the colour of a cell has of the number of a picture: all but its highest byte.
func number(fg string) string {
	if n, err := strconv.ParseInt(strings.TrimPrefix(fg, "#"), 16, 64); err == nil && strings.HasPrefix(fg, "#") {
		return strconv.FormatInt(n, 10)
	}
	for i, c := range []string{"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white"} {
		switch fg {
		case c:
			return strconv.Itoa(i)
		case "bright-" + c:
			return strconv.Itoa(i + 8)
		}
	}
	return fg
}

// mark is the finger: a light disc that gets smaller and brighter as it taps.
func mark(b *strings.Builder, f film, frame moment) {
	if frame.seen <= 0 {
		return
	}
	fmt.Fprintf(b, `<circle cx="%.1f" cy="%.1f" r="%g" fill="#fff" fill-opacity="%.2f" stroke="#fff" stroke-width="1.6" stroke-opacity="%.2f"/>`,
		frame.finger.x*cellW, frame.finger.y*cellH, 19-3*frame.down, frame.seen*(0.38+0.2*frame.down), frame.seen*0.9)
}

// picture is an SVG of some panes beside each other, at one moment of each.
func picture(kind string, panes []film, at []moment) (svg string, width float64) {
	var b strings.Builder
	x, tall := 0.0, 0.0
	for i, f := range panes {
		w, h := float64(f.cols*cellW), float64(f.rows*cellH)
		var left, top float64
		if kind == "phone" {
			if i > 0 {
				x += 24
			}
			fmt.Fprintf(&b, `<rect x="%g" y="8" width="%g" height="%g" rx="44" fill="#0b0b10" stroke="#45475a" stroke-width="2"/><rect x="%g" y="18" width="%g" height="%g" rx="34" fill="%s"/>`, x+8, w+48, h+48, x+18, w+28, h+28, paneColour)
			left, top, x, tall = x+32, 32, x+w+48, max(tall, h+64)
		} else {
			fmt.Fprintf(&b, `<rect x="%g" y="10" width="%g" height="%g" rx="12" fill="%s" stroke="#45475a"/>`, x+10, w+40, h+40, paneColour)
			left, top, x, tall = x+30, 30, x+w+60, max(tall, h+60)
		}
		fmt.Fprintf(&b, `<g transform="translate(%g %g)">`, left, top)
		cells(&b, at[i].screen, at[i].sent)
		mark(&b, f, at[i])
		b.WriteString("</g>")
	}
	if kind == "phone" {
		x += 16
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%g" height="%g" viewBox="0 0 %[1]g %[2]g" font-family="Menlo" font-size="16.6">%s</svg>`, x, tall, b.String()), x
}
