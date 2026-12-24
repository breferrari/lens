package screen

import (
	"cmp"
	"slices"

	"github.com/breferrari/lens/internal/core"
)

// Ask is the question of an agent.
type Ask struct {
	Request  core.Request
	Pictures []Shown // one for each option
	Answered string  // what was typed for it, or ""
	Who      string  // the session that asks, if it is known
}

// Shown is a picture to choose, or why it cannot be seen. Without both it is being read.
type Shown struct {
	Image *core.Image
	Why   string
}

// ask is the page of such a question. A tap marks an option, and the bar sends it.
func (f *Frame) ask(v View) {
	r := v.Ask.Request
	who := oneLine(cmp.Or(v.Ask.Who, "an agent"))
	pictures := slices.ContainsFunc(r.Options, func(o core.Option) bool { return o.Picture != "" })
	switch {
	case barHeight(f.H) == 1:
		f.head(r.Ask, who+" asks · tap one, then send it", "")
	case pictures:
		f.head(r.Ask, who+" asks", "")
	default:
		f.head(who, "has a question", "")
		var list []option
		for i := range r.Options {
			words := r.Answer(i)
			list = append(list, option{title: r.Options[i].Name(), do: Action{Kind: Choose, Answer: words}, marked: words == v.Ask.Answered})
		}
		f.choices(loud(plain(r.Ask)), v.Scroll, list, v.Chosen)
		return
	}

	n, room := len(r.Options), f.room()
	across := 1
	if pictures && f.W >= n*24 {
		across = n
	}
	w := (f.W - 1 - across) / across
	h := room
	if across == 1 {
		h = max(3, min(5, (room+1)/n-1))
		if pictures {
			h = max(8, (room+1)/n-1) // less shows nothing, and they can scroll
		}
	}
	if w < 5 || room < 1 {
		return
	}
	if barHeight(f.H) > 1 { // no taller than its picture
		most := 0
		cw, ch := v.cell()
		for i := range r.Options {
			if m := v.Ask.Pictures[i].Image; m != nil && m.W > 0 {
				most = max(most, len(names(r, i, w))+2+((w-4)*cw*m.H+m.W*ch-1)/(m.W*ch))
			} else {
				most = h
			}
		}
		h = min(h, max(5, most))
		if across > 1 {
			f.end = f.top + h
		}
	}
	var tall []int
	all := 0
	for i := range r.Options {
		t := min(room, max(h, len(names(r, i, w))))
		tall = append(tall, t)
		all += t + 1
	}
	if across > 1 {
		all = room + 1
	}
	from := f.scrolled(v.Scroll, all-1, room, room-2)
	x, y := 1, f.top-from
	for i := range r.Options {
		if y >= f.top && y+tall[i] <= f.top+room { // one that is not there whole is not there at all
			f.choice(v, i, x, y, w, tall[i])
		}
		if across > 1 {
			x += w + 1
		} else {
			y += tall[i] + 1
		}
	}
}

// names is the whole text of an option, in rows.
func names(r core.Request, i, w int) []string { return wrap(r.Options[i].Name(), w-4) }

func (f *Frame) choice(v View, i, x, y, w, h int) {
	r, shown := v.Ask.Request, v.Ask.Pictures[i]
	words := r.Answer(i)
	mark, bg, top := "○ ", tileBG, keyBG
	if words == v.Chosen || words == v.Ask.Answered {
		mark, bg, top = "● ", hotBG, hotBG
	}
	var lines []line
	for _, l := range names(r, i, w) {
		lines = append(lines, line{mark + l, Style{Bold: true}})
		mark = "  "
	}
	if r.Options[i].Picture == "" {
		f.tile(x, y, w, h, bg, lines, Action{Kind: Choose, Answer: words})
		return
	}
	if barHeight(f.H) > 1 {
		edge := rules
		if bg == hotBG {
			edge = calm
		}
		f.outline(x, y, w, h, edge)
		for k, l := range lines {
			f.put(x+2, y+1+k, clip(l.text, w-4), strong)
		}
		f.put(x+2, y+1, string([]rune(lines[0].text)[:1]), Style{FG: edge})
		for k, l := range wrap(core.Readable(shown.Why), w-4) {
			if n := len(lines) + 2 + k; n < h-1 {
				f.put(x+2, y+n, l, soft)
			}
		}
		f.place(v, shown.Image, x+2, y+1+len(lines), w-4, h-2-len(lines))
		f.Taps = append(f.Taps, Tap{X: x, Y: y, W: w, H: h, Do: Action{Kind: Choose, Answer: words}})
		return
	}
	f.block(x, y, w, h, bg, nil, false)
	n := min(len(lines), h)
	for k, l := range lines[:n] {
		f.fill(x, y+k, w, top, l, false)
	}
	for k, l := range wrap(core.Readable(shown.Why), w-2) {
		if n+1+k < h {
			f.fill(x, y+n+1+k, w, bg, line{l, dim}, false)
		}
	}
	f.place(v, shown.Image, x+1, y+n, w-2, h-n-1)
	f.Taps = append(f.Taps, Tap{X: x, Y: y, W: w, H: h, Do: Action{Kind: Choose, Answer: words}})
}
