package screen

// block is some rows of a page that belong together. A list can be cut between two of its entries.
type block struct {
	from, to int
	list     []stretch
}

// stretch is the rows of one entry of a list, in one of the cards that stand beside each other.
type stretch struct{ from, to, x, w int }

func (e stretch) cut(first, last int) bool {
	return e.from < first && first < e.to || e.from < last && last < e.to
}

// next is where the first entry begins that is whole from a row on, and prev where the last one ends that is whole up to
// a row. In a card beside it one can be cut there. That one is left out.
func (b block) next(row int) int {
	at := b.to
	for _, e := range b.list {
		if e.from >= row {
			at = min(at, e.from)
		}
	}
	return at
}

func (b block) prev(row int) int {
	at := b.from
	for _, e := range b.list {
		if e.to <= row {
			at = max(at, e.to)
		}
	}
	return at
}

const least = 3 // rows of a block that can be cut: its edge and two entries

// layout is a page that may be longer than its room.
type layout struct {
	rows    int
	blocks  []block
	heading map[int]bool   // the rows with one
	empty   func(int) bool // whether nothing stands in a row
	alike   bool           // no card matters more than another, so the first one is like all
}

// window gives the rows of a page to show, and says how far it can still go and what a page up and a page down are.
// The scroll itself may be at any row, so that a finger can move it by one. What is shown begins with something whole,
// never with an empty row or what is left of a card, and it ends with something whole.
func (f *Frame) window(p layout, scroll, room, page int) (first, last int) {
	for p.rows > 0 && p.empty(p.rows-1) {
		p.rows--
	}
	f.Scroll = max(0, min(scroll, p.rows-room))
	first, last = p.part(f.Scroll, room)
	f.Up, f.Down = first > 0, last < p.rows
	from, _ := p.across(last) // it is not there whole, so the next page begins with it
	f.Page = max(1, min(max(4, page), from-f.Scroll))
	_, to := p.across(first)
	f.Back = 0
	for _, goal := range []int{to, first} { // as far as it goes without passing something over
		for by := max(0, first-max(4, page)); by < f.Scroll && f.Back == 0; by++ {
			if _, end := p.part(by, room); end >= goal {
				f.Back = f.Scroll - by
			}
		}
	}
	f.Back = max(1, f.Back)
	return first, last
}

// across gives the first and the last row of what a cut at y goes through. In two cards side by side, one can end there
// while the other goes on.
func (p layout) across(y int) (from, to int) {
	from, to = y, y
	for _, b := range p.blocks {
		for _, e := range b.list {
			if e.cut(0, y) {
				from, to = min(from, e.from), max(to, e.to)
			}
		}
	}
	return from, to
}

// part is what is shown from a row on. A block that is not there whole is not there at all, unless it is longer than the
// room, and neither is a heading with nothing below it. The first card is there in any case when Home opens: failures
// above it must not hide that somebody waits.
func (p layout) part(by, room int) (first, last int) {
	first = by
	can := func(b block) bool { return b.list != nil || b.to-b.from > room }
	for _, b := range p.blocks {
		if b.from >= by || by >= b.to {
			continue
		}
		if can(b) && b.to-by >= least {
			if b.list != nil {
				first = b.next(by)
			}
			continue
		}
		if first = b.to; by < p.rows-room && 2*(by-b.from) < b.to-b.from { // more than half of it is still there
			if first = b.from; p.heading[first-1] {
				first--
			}
		}
	}
	for first > 0 && first < p.rows && p.empty(first) {
		first++
	}
	last = min(first+room, p.rows)
	cards := 0
	for _, b := range p.blocks {
		if b.from > 0 { // not the header
			cards++
		}
		if b.list != nil && b.from < last && last < b.to {
			last = b.prev(last)
		}
		if b.from < last && last < b.to && !((can(b) || by == 0 && cards == 1 && !p.alike) && last-b.from >= least) {
			last = b.from
		}
	}
	if last < p.rows && p.heading[last-1] {
		last--
	}
	return first, max(first, last)
}
