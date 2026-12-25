package screen

// block is some rows of a page that belong together. A list can be cut between two of its entries.
type block struct {
	from, to int
	list     bool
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
	f.Page = max(1, min(max(4, page), last-f.Scroll))
	f.Back = 1
	for by := max(0, first-max(4, page)); by < f.Scroll; by++ { // as far as it goes without passing something over
		if _, end := p.part(by, room); end >= first {
			f.Back = f.Scroll - by
			break
		}
	}
	return first, last
}

// part is what is shown from a row on. A block that is not there whole is not there at all, unless it is longer than the
// room, and neither is a heading with nothing below it. The first card is there in any case when Home opens: failures
// above it must not hide that somebody waits.
func (p layout) part(by, room int) (first, last int) {
	first = by
	can := func(b block) bool { return b.list || b.to-b.from > room }
	for _, b := range p.blocks {
		if b.from >= by || by >= b.to || can(b) && b.to-by >= least {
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
		if b.from < last && last < b.to && !((can(b) || by == 0 && cards == 1 && !p.alike) && last-b.from >= least) {
			last = b.from
		}
	}
	if last < p.rows && p.heading[last-1] {
		last--
	}
	return first, max(first, last)
}
