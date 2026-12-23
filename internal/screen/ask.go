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
	f.head(r.Ask, oneLine(cmp.Or(v.Ask.Who, "an agent"))+" asks · tap one, then send it", "")

	n, room := len(r.Options), f.room()
	pictures := slices.ContainsFunc(r.Options, func(o core.Option) bool { return o.Picture != "" })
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
	x, y := 1, bodyTop-from
	for i := range r.Options {
		if y >= bodyTop && y+tall[i] <= bodyTop+room { // one that is not there whole is not there at all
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
