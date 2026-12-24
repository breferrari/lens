package screen

import "github.com/breferrari/lens/internal/core"

// Placed is a picture and the cells it fills, counted from 0. Nothing else is drawn there.
type Placed struct {
	X, Y, W, H int
	Image      *core.Image
	Stays      bool // it comes again and again, so the terminal keeps it when it is gone from the screen
}

// place puts a picture into some room, as large as fits with its own shape.
func (f *Frame) place(v View, m *core.Image, x, y, w, h int) {
	if m == nil || m.W < 1 || m.H < 1 || w < 1 || h < 1 {
		return
	}
	cw, ch := v.cell()
	c, r := w, (w*cw*m.H+m.W*ch-1)/(m.W*ch) // rounded up
	if r > h {
		c, r = max(1, h*ch*m.W/(m.H*cw)), h
	}
	if barHeight(f.H) > 1 {
		x += (w - c) / 2
	}
	f.Pictures = append(f.Pictures, Placed{X: x, Y: y, W: c, H: r, Image: m})
}

// cell is the size of one in pixels. Without a word from the terminal it is the prototype's.
func (v View) cell() (w, h int) {
	if v.CellW < 1 || v.CellH < 1 {
		return 9, 18
	}
	return v.CellW, v.CellH
}

// gallery draws the pictures that fit, side by side. It scrolls like a list, by whole rows of them.
func (f *Frame) gallery(v View) {
	list, n := v.Doc.Items, 2
	switch {
	case f.W >= 120:
		n = 4
	case f.W >= 84:
		n = 3
	}
	w, room := (f.W-1-n)/n, f.room()
	if w < 3 || room < 2 {
		return
	}
	cw, ch := v.cell()
	h := min(max(3, int(float64(w*cw)*0.5125/float64(ch)+0.5)), room-1) // of the picture, with its name below it
	high := h + 2                                                       // and a gap
	fit := (room + 1) / high
	cards := barHeight(f.H) > 1
	if cards {
		h = min(max(3, int(float64((w-2)*cw)*0.5125/float64(ch)+0.5)), room-3)
		if h > 3 && room/(h+2) > room/(h+3) { // a little smaller, and one more row of them is seen
			h--
		}
		high = h + 3 // the outline and the name in it
		fit = max(1, room/high)
	}
	first := f.steps(v.Scroll, (len(list)+n-1)/n, fit, high) * n
	for i, it := range list[first:min(first+fit*n, len(list))] {
		x, y := 1+i%n*(w+1), f.top+i/n*high
		var why []string
		if cards {
			f.outline(x, y, w, high, rules)
			if it.Image == nil {
				for k, l := range wrap(core.Readable(it.Sub), w-4) {
					if k < h {
						f.put(x+2, y+1+k, l, soft)
					}
				}
			}
			f.put(x+2, y+1+h, clip(it.Title, w-4), strong)
			f.Taps = append(f.Taps, Tap{X: x, Y: y, W: w, H: high, Do: Action{Kind: OpenRef, Ref: it.Open}})
			f.place(v, it.Image, x+1, y+1, w-2, h)
			continue
		}
		if it.Image == nil {
			why = wrap(core.Readable(it.Sub), w-2)
			why = why[:min(len(why), h)]
		}
		for k := range h {
			var l line
			if at := k - (h-len(why))/2; at >= 0 && at < len(why) {
				l = line{why[at], dim}
			}
			f.fill(x, y+k, w, tileBG, l, false)
		}
		f.fill(x, y+h, w, keyBG, line{it.Title, Style{Bold: true}}, false)
		f.Taps = append(f.Taps, Tap{X: x, Y: y, W: w, H: h + 1, Do: Action{Kind: OpenRef, Ref: it.Open}})
		f.place(v, it.Image, x, y, w, h)
	}
}

// steps scrolls by whole entries that are some rows high, and gives the first one. A finger moves by rows, and they
// follow.
func (f *Frame) steps(scroll, entries, fit, high int) (first int) {
	f.scrolled(scroll, entries*high, fit*high, fit*high)
	first = (f.Scroll + high/2) / high
	f.Step, f.Up, f.Down = high, first > 0, first < entries-fit
	return first
}
