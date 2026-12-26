package rextest

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Dialog is the program in a pane that asks several questions in one dialog. It draws them and takes keys as the
// captures in several-questions show, in a pane that is wide enough for every line. A test compares it with them.
type Dialog struct {
	Asks   []Ask
	At     int  // the page that is open, from 0. After the last question comes the one that submits
	Cursor int  // its row on that page. After the last row of a question that takes several answers comes "Next"
	After  Look // when the dialog is over. What the program says about it is put above its screen
}

// Ask is one question of a Dialog.
type Ask struct {
	Title, Text string
	Many        bool
	Rows        [][2]string // each answer with its description
	Picked      []int       // in the order they were chosen. The one after the last row is for the user's own words
	Own         string      // these
}

const (
	grey   = "\x1b[38;2;168;168;168m"
	violet = "\x1b[38;2;177;185;249m"
	green  = "\x1b[38;2;78;186;101m"
	off    = "\x1b[0m"
	tick   = "✔"
	other  = "Type something else"
)

func (d *Dialog) ask() *Ask {
	if d.At == len(d.Asks) {
		return nil
	}
	return &d.Asks[d.At]
}

// alone says whether it is one question that takes several answers. That has no page that submits, but a row.
func (d *Dialog) alone() bool { return len(d.Asks) == 1 && d.Asks[0].Many }

// writes says whether a key goes into the row for own words.
func (d *Dialog) writes() bool {
	a := d.ask()
	return a != nil && (d.Cursor == len(a.Rows) || a.Many && d.Cursor < len(a.Rows) && slices.Contains(a.Picked, len(a.Rows)))
}

func (d *Dialog) open(at int) {
	d.At, d.Cursor = max(0, min(at, len(d.Asks))), 0
	if a := d.ask(); a != nil && !a.Many && len(a.Picked) > 0 && a.Picked[0] < len(a.Rows) {
		d.Cursor = a.Picked[0]
	}
}

// key takes one key, or a text that arrives at once. It says how the dialog ended, if it did.
func (d *Dialog) key(k string) (submitted, over bool) {
	a := d.ask()
	n, err := strconv.Atoi(k)
	switch digit := err == nil && len(k) == 1 && n > 0; {
	case d.alone() && d.Cursor == len(a.Rows)+1:
		return true, k == "\r"
	case d.alone() && k == "\x1b[C" && !d.writes():
		d.Cursor = len(a.Rows) + 1
	case a == nil && k == "\x1b[D":
		d.open(d.At - 1)
	case a == nil && k == "1", a == nil && k == "\r" && d.Cursor == 0:
		return true, true
	case a == nil && k == "2":
		return false, true
	case a == nil:
	case k == "\r" && a.Many && d.Cursor <= len(a.Rows):
		d.Cursor = len(a.Rows) + 1
	case k == "\r" && a.Many:
		d.open(d.At + 1)
	case k == "\r" && d.Cursor == len(a.Rows):
		if a.Own != "" {
			a.Picked = []int{d.Cursor}
			d.open(d.At + 1)
		}
	case k == "\r":
		a.Picked = []int{d.Cursor}
		d.open(d.At + 1)
	case strings.HasPrefix(k, "\x1b") && d.writes(): // it moves in the text
	case k == "\x1b[D":
		d.open(d.At - 1)
	case k == "\x1b[C":
		d.open(d.At + 1)
	case d.writes():
		a.Own += k
		d.Cursor = len(a.Rows)
	case digit && n <= len(a.Rows)+1 && a.Many:
		if i := slices.Index(a.Picked, n-1); i >= 0 {
			a.Picked = slices.Delete(a.Picked, i, i+1)
		} else {
			a.Picked = append(a.Picked, n-1)
		}
	case digit && n <= len(a.Rows):
		a.Picked = []int{n - 1}
		d.open(d.At + 1)
	case digit && n == len(a.Rows)+1:
		d.Cursor = n - 1
	}
	return false, false
}

// note is the user's own words, if a listed answer took their place. The program keeps them.
func (a Ask) note() string {
	if a.Many || len(a.Picked) == 0 || a.Picked[0] == len(a.Rows) {
		return ""
	}
	return a.Own
}

func (a Ask) answer(join string) string {
	var out []string
	for _, i := range a.Picked {
		if i == len(a.Rows) {
			out = append(out, a.Own)
		} else {
			out = append(out, a.Rows[i][0])
		}
	}
	return strings.Join(out, join)
}

// msg is what the terminal is told: the first question only.
func (d *Dialog) msg() string {
	var labels []string
	for _, r := range d.Asks[0].Rows {
		labels = append(labels, r[0])
	}
	return "answer: " + d.Asks[0].Text + " (" + strings.Join(labels, " · ") + ")"
}

func (d *Dialog) screen() string {
	lines := []string{grey + strings.Repeat("─", 100) + off, ""}
	var head strings.Builder
	head.WriteString("  \x1b[1mAsk" + off + " ")
	for i := range len(d.Asks) + 1 {
		title := " Submit "
		if i < len(d.Asks) {
			title = " " + d.Asks[i].Title + " "
			if len(d.Asks[i].Picked) > 0 {
				title += tick + " "
			}
		}
		if i == d.At {
			title = "\x1b[1m\x1b[7m" + title + off
		}
		if i > 0 {
			head.WriteString(" ")
		}
		head.WriteString(title)
	}
	lines[1] = strings.TrimRight(head.String(), " ")
	if d.alone() {
		lines[1] = "  \x1b[1mAsk" + off + grey + " · " + off + d.Asks[0].Title
	}
	lines = append(lines, "")
	at := func(row int) string {
		if d.Cursor == row {
			return "  " + violet + "❯" + off + " "
		}
		return "    "
	}
	name := func(row int, text string) string {
		if d.Cursor == row {
			return violet + text + off
		}
		return text
	}
	keys, cursor := "enter to select", ""
	if a := d.ask(); a != nil {
		lines = append(lines, "  "+a.Text)
		in := "       "
		if a.Many {
			in, keys = in+"    ", "space to toggle"
		}
		for i := range len(a.Rows) + 1 {
			picked := slices.Contains(a.Picked, i)
			label, more := grey+other+off, ""
			if i < len(a.Rows) {
				label, more = name(i, a.Rows[i][0]), a.Rows[i][1]
			} else if a.Own != "" {
				label = a.Own
			} else if d.Cursor == i {
				label = "\x1b[2m" + other + off
			}
			row := at(i) + grey + strconv.Itoa(i+1) + "." + off + " "
			switch {
			case a.Many && picked:
				row += green + "[" + tick + "]" + off + " " + label
			case a.Many:
				row += "[ ] " + label
			case picked && i < len(a.Rows):
				row += green + a.Rows[i][0] + off + " " + green + tick + off
			case picked:
				row += label + " " + green + tick + off
			default:
				row += label
			}
			lines = append(lines, row)
			if d.Cursor == i && i == len(a.Rows) {
				cursor = fmt.Sprintf("\x1b[%d;%dH", len(lines), 8+len([]rune(a.Own)))
			}
			if more != "" {
				lines = append(lines, in+grey+more+off)
			}
		}
		switch last := len(a.Rows) + 1; {
		case a.Many:
			next := "Next"
			if d.alone() {
				next = "Submit"
			}
			lines = append(lines, at(last)+"   \x1b[1m"+name(last, next)+off)
			if d.Cursor == last {
				keys = "enter to confirm"
			} else if d.Cursor == len(a.Rows) {
				keys = "enter to confirm · ctrl+g to edit in Zed"
			}
		case d.Cursor == len(a.Rows):
			keys = "enter to submit · ctrl+g to edit in Zed"
		}
	} else {
		wide := 0
		for _, a := range d.Asks {
			wide = max(wide, len([]rune(a.Title)))
		}
		for _, a := range d.Asks {
			said := a.answer(", ")
			if said == "" {
				said = grey + "Not answered" + off
			}
			lines = append(lines, "  \x1b[1m"+a.Title+":"+off+strings.Repeat(" ", wide-len([]rune(a.Title))+2)+said)
			if note := a.note(); note != "" {
				lines = append(lines, strings.Repeat(" ", wide+5)+"Note: "+note)
			}
		}
		lines = append(lines, "", at(0)+grey+"1. "+off+name(0, "Submit answers"), at(1)+grey+"2. "+off+name(1, "Cancel"))
	}
	move := "←/→ to switch · "
	if keys != "enter to select" && keys != "space to toggle" { // elsewhere they do something else
		move = ""
	}
	if d.alone() { // as it was captured, in a narrow pane
		return strings.Join(append(lines, "", "  "+grey+keys+" · esc to cancel"+off), "\n") + cursor
	}
	return strings.Join(append(lines, "", "  "+grey+"↑/↓ to navigate · "+move+keys+" · esc to cancel"+off), "\n") + cursor
}

// press gives a key to the dialog in a pane, and draws what comes of it.
func (p *Pane) press(st *state, key string) error {
	d := p.Dialog
	submitted, over := d.key(key)
	if !over {
		p.Now.Screen = d.screen()
		return nil
	}
	said := "⏺ Declined to answer Claude's questions:"
	if submitted {
		said = "⏺ Answered Claude's questions:"
	}
	for i, a := range d.Asks {
		mark := "     · "
		if i == 0 {
			mark = "  ⎿ \u00a0· "
		}
		said += "\n" + mark + a.Text
		if submitted {
			said += " → " + a.answer(", ")
			if note := a.note(); note != "" {
				said += " · note: " + note
			}
			continue
		}
		var labels []string
		for _, r := range a.Rows {
			labels = append(labels, r[0])
		}
		said += " (" + strings.Join(labels, " / ") + ")"
	}
	p.Dialog, p.Now, p.Next = nil, d.After, d.After.Next
	p.Now.Screen = said + "\n\n" + p.Now.Screen
	st.stamp(&p.Now)
	defer func() { p.Now.Files = nil }()
	return p.Now.write()
}

// Press presses keys in a pane, as somebody does who sits at it. They are not among Keys.
func (s Store) Press(id string, keys ...string) error {
	return s.with(true, func(st *state) error {
		for _, p := range st.Panes {
			if p.ID != id {
				continue
			}
			for _, k := range keys {
				if p.Dialog == nil {
					return fmt.Errorf("no dialog in %q", id)
				}
				if err := p.press(st, k); err != nil {
					return err
				}
			}
			return nil
		}
		return fmt.Errorf("no pane %q", id)
	})
}
