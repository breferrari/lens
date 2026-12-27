package screen

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

// View is all that decides what is drawn.
type View struct {
	Picture     core.Picture
	Can         core.Abilities
	Session     string           // the session whose page is open
	Said        []core.Paragraph // what it last said, if that is more than plain text
	Home        string           // the home folder, to shorten names
	Chosen      string           // the answer that is marked: its key, or the words of the message
	For         string           // the session that gets it, if its page is not the one that is open
	Ask         *Ask             // the question of an agent, if that is what is open
	Elsewhere   []string         // for the last page of a dialog: what the user has to know of each answer, such as that it is not from here
	OtherNotes  []string         // the same for the note below each answer
	NotYet      string           // why what is chosen cannot be sent now, or ""
	Writing     *Field           // what the user writes to Session
	Answers     *core.Prompt     // the question that Writing answers, or nil
	Edits       bool             // there is a Backlog.md that can change a task
	Marked      core.Edit        // the line of a task that is marked: a second tap changes it
	Editing     core.Edit        // what is being changed now
	Replies     *core.Edit       // the question of a task that Writing answers, or nil
	Update      Updating         // how far the update of Lens is
	Came        *Came            // for Home, that an update started this Lens, until the user has seen it
	News        *News            // what releases bring, if that is what is open
	Which       *string          // set while the user chooses a session on the page of a pull request: what to say, or "" to go there
	Sending     bool             // it is on its way
	Doc         *core.Document   // what is open, if it is no session. Without both it is Home
	Fresh       bool             // it was just opened, so it starts where it says and not at Scroll
	Failed      string           // why it could not be read again
	Earlier     []Earlier        // for Home, the newest first
	AllPulls    bool             // Home shows every pull request, and not only the first ones
	AllFiles    bool             // a pull request shows every file that it changes, and not only the first ones
	AllMentions bool             // Home shows all that is mentioned, and not only what fits into its place
	Looking     bool             // something is being opened
	Asking      int              // the frame since which GitHub is asked again about the pull requests, or 0
	Reading     int              // and since which the sessions are read again
	Scroll      int              // rows
	Above       int              // Frame.Above when this page was drawn last, or 0
	CellW       int              // the size of a cell in pixels, to keep the shape of a picture; 0 if it is not known
	CellH       int
	Back        bool // whether there is something to go back to
	Next        bool
	Follow      bool
	Deaf        string // why Lens cannot hear what is copied elsewhere at the moment
	Heard       string // what kind of text was copied elsewhere last, and how long it is
	Note        string // what Lens says above the bar
	Records     bool   // Lens writes down what it decides

	// What moves. All of it is counted in frames, so that a screen can be drawn without a clock.
	Moves    bool                    // whether there is motion at all
	Few      bool                    // the terminal has so few colours that none can fade into another
	Beat     int                     // the frame
	Entered  int                     // when Home was opened, or 0 if its cards are in their places
	Slide    int                     // how many columns the page still has to go to the left
	Toast    string                  // what went well just now
	Toasted  int                     // since when it is seen
	Quitting bool                    // the user is asked whether Lens ends
	QuitAt   int                     // since when
	Turned   map[Bar]map[string]Turn // the pieces of bars that changed just now, by their Keys
}

// Updating is how far the update of Lens is.
type Updating struct {
	Can    bool   // Lens can install a release
	Chosen string // the version that is marked: a second tap installs it
	Doing  string // what Lens does for it now, or ""
	Why    string // why the last one did not work, and how to go back, or ""

	Headline string // what the release says that it is about, or "" if Lens does not know
}

// The actions of the bar and of Home. What a tile of its own does is beside OpenSession.
const (
	GoBack       ActionKind = "back"
	GoNext       ActionKind = "next"
	GoHome       ActionKind = "home"
	PageUp       ActionKind = "page up"
	PageDown     ActionKind = "page down"
	FillWindow   ActionKind = "fill the window"
	Restore      ActionKind = "restore the layout" // the same button, while Lens fills the window
	ToggleFollow ActionKind = "follow"
	Quit         ActionKind = "quit"
)

// Draw draws what is open, with the bar below it.
func Draw(v View, w, h int) *Frame {
	f := blank(w, h)
	look := f.tell(v)
	below, there := f.footOf(v)
	switch {
	case there:
		f.taken = below.rows(h) - 1
	case v.Writing != nil:
		rows, _, _, _ := f.written(v)
		f.taken = len(rows)
	}
	if v.Ask == nil && f.papered(v) {
		_, rows := f.shelves(f.actsOf(v), f.paperRow())
		f.taken += rows
	}
	if v.Ask == nil && f.briefed(v) {
		if list := v.briefActs(); len(list) > 0 {
			_, rows := f.shelves(list, f.briefRow(v))
			f.taken += rows
		}
	}
	page, talks := f.talkOf(v)
	if len(page.acts) > 0 && page.under == 0 {
		_, rows := f.shelves(page.acts, f.abreastOf(len(page.acts)))
		f.taken += rows
	}
	if !v.elsewhere() && v.News != nil {
		_, rows := f.shelves(v.News.acts(), 1)
		f.taken += rows
	}
	switch {
	case v.Ask != nil:
		f.ask(v)
	case talks:
		f.talk(v, page)
	case v.Doc != nil:
		f.document(v)
	case v.Session != "":
		f.session(v)
	case v.News != nil:
		f.news(v)
	default:
		f.home(v)
	}
	if there {
		below.draw(f, v)
	}
	f.slide(v.Slide, f.floor())
	f.bar(v, look)
	if v.Quitting {
		f.askQuit(v)
	}
	if v.Records && len(f.Rows) > 0 && len(f.Rows[0]) > 0 && strings.TrimSpace(f.Rows[0][0].Text) == "" { // only the question before quitting may need it, in a tiny pane
		f.put(0, 0, "●", Style{FG: bad})
	}
	return f
}

// floor is the first row below the page: the one with the note.
func (f *Frame) floor() int { return f.H - barHeight(f.H) - max(1, len(f.note)) }

// tell breaks what Lens has to say into the rows above the bar, and says how it looks. It may name a cause, or what to
// do about it, so it is never cut: the page is shorter instead. Only a pane of a few rows keeps some of them for the page.
func (f *Frame) tell(v View) Style {
	who := cmp.Or(v.Session, v.For)
	s, _ := v.Picture.Session(who)
	small, look, note := barHeight(f.H) == 1, noteLook, v.Note
	if v.Looking {
		note = v.busy("looking…")
	}
	if v.Writing != nil {
		if _, _, _, all := f.written(v); !all {
			note = cmp.Or(note, "too long to show here in full")
		}
		note = cmp.Or(note, v.NotYet, "Enter sends it. Back keeps it for later")
	}
	if v.Chosen != "" && (!small || f.message(v)) {
		note = cmp.Or(note, v.NotYet)
	}
	if note == "" && v.Which != nil {
		note = "choose the session"
	}
	if note == "" && v.Follow && v.Deaf != "" {
		note = "Follow: not listening, " + oneLine(v.Deaf)
	}
	if note == "" && !v.toasts() && v.Session != "" && s.State == core.Working && s.MayType() {
		note, look = "working: it reads what you write when it can", dim
	}
	if note == "" {
		return look
	}
	f.note = wrap(oneLine(note), f.W-2)
	if most := max(1, f.H-barHeight(f.H)-bodyTop-least); len(f.note) > most {
		f.note = append(f.note[:most-1:most-1], clip(strings.Join(f.note[most-1:], " "), f.W-2))
	}
	return look
}

// message says whether the bar itself has the button that sends, for want of room above it.
func (f *Frame) message(v View) bool {
	s, _ := v.Picture.Session(cmp.Or(v.Session, v.For))
	return barHeight(f.H) == 1 && v.Writing == nil && v.Chosen != "" && (v.Ask != nil || v.Doc != nil || s.State != core.Asking)
}

// elsewhere says whether a page of a session, a document or a question is open.
func (v View) elsewhere() bool { return v.Session != "" || v.Doc != nil || v.Ask != nil }

func (v View) toasts() bool { return v.Toast != "" && v.Beat-v.Toasted < ToastBeats }

func barHeight(h int) int {
	if h < 18 {
		return 1
	}
	return 4
}

// scrolled keeps the scroll inside what there is, and says where one can still go.
func (f *Frame) scrolled(to, rows, room, page int) int {
	last := max(0, rows-room)
	f.Scroll, f.Page = max(0, min(to, last)), max(1, page)
	f.Up, f.Down, f.Back = f.Scroll > 0, f.Scroll < last, f.Page
	return f.Scroll
}

type button struct {
	icon, name string
	do         Action
	on, hot    bool
	sign       *sign // for a narrow pane
}

// bar holds a button for every key, big enough for a thumb.
// over clears some rows of the page, for something that matters more. What cannot be seen whole there takes no tap.
func (f *Frame) over(y, rows int) {
	for i := range rows {
		f.put(0, y+i, strings.Repeat(" ", f.W), Style{})
	}
	if rows > 1 { // the first one is the gap below the page
		f.Taps = slices.DeleteFunc(f.Taps, func(t Tap) bool { return t.Y+t.H > y })
	}
}

// cues say that there is more above and below. They are no buttons: a finger drags the page. The last column is always
// free, and a longer word stands beside the note above the bar if that leaves room.
func (f *Frame) cues(y int) {
	free := func(x, y int) bool {
		return x >= 0 && y >= 0 && !slices.ContainsFunc(f.Rows[y][x:], func(c Cell) bool { return c.Text != " " })
	}
	if f.Up && f.top < y && free(f.W-1, f.top) {
		f.put(f.W-1, f.top, "↑", soft)
	}
	const more = "more ↓"
	switch x := f.W - 1 - Width(more); {
	case !f.Down:
	case free(x-2, y):
		f.put(x, y, more, soft)
	case free(f.W-1, y):
		f.put(f.W-1, y, "↓", soft)
	}
}

const backWide = 8 // columns of Back beside a button that needs the rest

var noteLook = Style{FG: Color{Kind: Palette, R: 3}}

func (f *Frame) bar(v View, look Style) {
	h := barHeight(f.H)
	y := f.H - h
	who := cmp.Or(v.Session, v.For)
	s, _ := v.Picture.Session(who)
	message := f.message(v)
	send := button{"➤", "Send it", Action{Kind: Confirm, Session: who, Answer: v.Chosen}, !v.Sending, true, signSend}
	typeIt := button{"✎", "Put in box", Action{Kind: TypeOnly, Session: who, Answer: v.Chosen}, !v.Sending, false, signType}
	var two bool  // the button that sends needs two lines
	var wide bool // the button that sends needs more room than its share
	if message {
		if v.Doc != nil && v.Doc.Pull != nil { // it says what and where, because nothing else on the page does
			send.icon, send.name = "➤ Send it", "to "+oneLine(s.Name)
			for _, m := range v.Doc.Pull.Messages() {
				if m.Words == v.Chosen && m.Target != "" {
					send.icon, send.name = "➤ "+m.Target, "in "+oneLine(s.Name)
				}
			}
		}
		need, most := max(Width(send.icon), Width(send.name)), f.W-backWide-3
		if h == 4 { // no gap beside Back
			most++
		}
		if one := strings.TrimPrefix(send.icon, "➤ ") + " " + send.name; h == 4 && v.Doc != nil && v.Doc.Pull != nil && Width(one)+2 <= most {
			send.name, need = one, Width(one)
		} else if h == 4 {
			two = v.Doc != nil && v.Doc.Pull != nil
		} else {
			need = Width(send.icon + " " + send.name)
		}
		wide = v.Doc != nil && need > (f.W-4)/3
		words := wrap("types: "+oneLine(v.Chosen), f.W-2)
		switch {
		case v.NotYet != "":
			send.on, typeIt.on = false, false
		case v.Sending:
		case wide && need > most, len(words) > max(2, f.room()/2), len(words) == 2 && h == 1:
			f.note, send.on, typeIt.on = []string{clip("this pane is too narrow to show the words", f.W-2)}, false, false
		default:
			// what came by itself must not hide what a tap would send
			if f.note = append(f.note, words...); len(f.note) > 1 {
				f.over(y-len(f.note), len(f.note)-1)
			}
		}
	}
	x := 1
	if h > 1 && !slices.ContainsFunc(f.note, func(l string) bool { return Width(l) > f.W-4 }) {
		x = 2 // the margin of the page, but not at the cost of a word
	}
	for i, l := range f.note {
		f.put(x, y-len(f.note)+i, l, look)
	}
	switch faded := float64(v.Beat-v.Toasted) / ToastBeats; {
	case len(f.note) > 0:
	case v.toasts():
		text := clip("✓ "+v.Toast, f.W-2)
		f.put((f.W-Width(text))/2, y-1, text, Style{FG: mix(good, ink, faded*faded)})
	case v.Heard != "":
		f.put(1, y-1, clip("last heard: "+v.Heard, f.W-2), dim)
	}

	f.cues(y - 1)

	if v.Writing != nil {
		send.do = v.sends(send.do)
		send.on = h == 1 && f.field(v) && v.NotYet == "" && !v.Sending && v.Writing.Words() != ""
	}

	home := button{"⌂", "Home", Action{Kind: GoHome}, v.elsewhere() || v.News != nil, false, signHome}
	n := 0
	for _, s := range v.Picture.Sessions.Value {
		if s.Waiting() {
			n++
		}
	}
	var badge string // how many wait, in the corner of Home
	if home.on && n > 0 {
		home.hot = true
		switch {
		case h == 4 && n < 10:
			badge = fmt.Sprint(n)
		case h == 4:
			badge = "9+"
		default:
			home.icon = fmt.Sprintf("⌂ %d", n)
		}
	}
	zoom := button{"⤢", "Zoom", Action{Kind: FillWindow}, v.Can.Why(core.Zoom) == "", false, signZoom}
	if v.Picture.Zoomed {
		zoom.icon, zoom.name, zoom.do.Kind, zoom.hot, zoom.sign = "◢◤", "Restore", Restore, zoom.on, signRestore
	}
	list := []button{
		{"‹", "Back", Action{Kind: GoBack}, v.Back, false, signBack},
		{"›", "Next", Action{Kind: GoNext}, v.Next, false, signNext},
		home,
		zoom,
		{"○", "Follow", Action{Kind: ToggleFollow}, v.Can.Why(core.Follow) == "", v.Follow && v.Deaf == "", signIdle},
	}
	if v.Follow {
		list[4].icon, list[4].sign = "●", signFollow
	}
	most := []ActionKind{GoBack, GoHome, zoom.do.Kind, GoNext, ToggleFollow} // what is needed least comes last
	if v.Picture.Alone {                                                     // it is as large as it can be
		list = slices.Delete(list, 3, 4)
		most = slices.Delete(most, 2, 3)
	}
	if v.Writing != nil && h == 1 {
		list = []button{list[0], send}
	} else if h == 1 && v.Chosen != "" && (who != "" || v.Ask != nil) { // only what matters now, as large as it can be
		switch {
		case wide:
			list = []button{list[0], send}
		case message && v.Ask != nil:
			list = []button{list[0], typeIt, send}
		case message:
			list = []button{list[0], send}
		default:
			p := v.Picture.Prompts[who]
			send.name, send.do.Prompt = step(p, v.Chosen), p.Page()
			if need := Width(send.icon + " " + send.name); need > (f.W-3)/2 {
				if wide = true; need > f.W-backWide-3 { // the whole name stands above it
					f.note = wrap(send.name, f.W-2)
					if len(f.note) > 1 {
						f.over(y-len(f.note), len(f.note)-1)
					}
					for i, l := range f.note {
						f.put(1, y-len(f.note)+i, l, normal)
					}
					send.name = "Do it"
				}
			}
			list = []button{list[0], send}
		}
	} else if f.W < 32 { // the least a finger can hit is 5 columns, so what is needed least goes: Follow, Next, Zoom
		each := f.W - 1 // with the gap after it
		if h == 4 {
			each = f.W - 2 // no gaps
		}
		most = most[:max(0, min(len(most), each/6))]
		var kept []button
		for _, b := range list {
			if slices.Contains(most, b.do.Kind) {
				kept = append(kept, b)
			}
		}
		list = kept
	}
	if h == 4 {
		var places []span
		switch {
		case wide:
			places = []span{{1, backWide}, {1 + backWide, max(0, f.W-backWide-2)}}
			if !two && (places[1].w-Width(send.name))%2 != 0 {
				places[1].w--
			}
		case two:
			places = []span{{1, (f.W - 2) / 2}, {1 + (f.W-2)/2, f.W - 2 - (f.W-2)/2}}
		default:
			places = middled(list, f.W)
		}
		f.strip(v, list, places, badge, n > 0, two)
		return
	}
	var lengths []int
	for _, b := range list {
		lengths = append(lengths, len(b.name))
	}
	places := spread(len(list), f.W, lengths)
	if wide {
		places = []span{{1, backWide}, {backWide + 2, max(0, f.W-backWide-3)}}
	}
	for i, at := range places {
		b := list[i]
		bg, look := offBG, Style{Dim: true}
		if b.on {
			bg, look = keyBG, Style{Bold: true}
			if b.hot {
				bg = hotBG
			}
		}
		lines := []line{{b.icon + " " + b.name, look}}
		if Width(lines[0].text) > at.w {
			lines[0].text = b.name
			if b.hot && b.do.Kind == GoHome || Width(b.name) > at.w { // the number says more than the name, and half a name less
				lines[0].text = b.icon
			}
		}
		f.block(at.x, y, at.w, h, bg, lines, true)
		f.reach(b, at, y, h)
	}
}

// reach lets a tap on a button do what it is for.
func (f *Frame) reach(b button, at span, y, h int) {
	// A missing ability still answers a tap, with the reason. The others have nothing to say.
	if b.on || b.do.Kind == FillWindow || b.do.Kind == Restore || b.do.Kind == ToggleFollow {
		f.Taps = append(f.Taps, Tap{X: at.x, Y: y, W: at.w, H: h, Do: b.do, Bar: true})
	}
}

// strip draws the bar: an icon over each name, and a thin rule over them all. What is lit has a thick piece of the rule
// over it, in its colour. Warm means that something waits, and cyan that it is on.
func (f *Frame) strip(v View, list []button, places []span, badge string, waiting, two bool) {
	const h = 4
	y := f.H - h
	f.put(1, y, strings.Repeat("─", max(0, f.W-2)), Style{FG: rules})
	atHome := !v.elsewhere() && v.News == nil
	for i, at := range places {
		b := list[i]
		icon, name, bg, lit := faint, Style{FG: offFG}, Color{}, Color{}
		if b.on {
			icon, name = textFG, normal
		}
		switch {
		case b.do.Kind == GoHome && waiting:
			lit = warm
		case b.do.Kind == GoHome && atHome, (b.do.Kind == ToggleFollow || b.do.Kind == Restore) && b.on && b.hot:
			lit = calm
		case b.do.Kind == Confirm && b.on: // what types into a session is the only one with a fill
			icon, name, bg = ink, Style{FG: ink, Bold: true}, good
		case b.do.Kind == Confirm:
			bg = chipBG
		}
		if lit != (Color{}) {
			icon, name = lit, Style{FG: lit, Bold: true}
			f.put(at.x+1, y, strings.Repeat("━", max(0, at.w-2)), Style{FG: lit})
		}
		if bg != (Color{}) {
			f.block(at.x, y, at.w, h, bg, nil, true)
			name.BG = bg
		}
		var above string
		odd := Width(b.name) % 2
		switch {
		case two && b.do.Kind == Confirm: // what it does, and where on the next line
			above = b.icon
		case v.CellW > 0 && v.CellH > 0 && at.w >= 2+odd: // a terminal that does not know its pixels draws no pictures
			d := drawn{b.sign, icon, 2 + odd, v.CellW, v.CellH}
			f.Pictures = append(f.Pictures, Placed{X: at.x + (at.w-d.cells)/2, Y: y + 1, W: d.cells, H: 1, Image: d.image(), Stays: true})
		case Width(b.sign.pair)%2 != odd: // it would not stand in the middle
			above = b.icon
		default:
			above = b.sign.pair
		}
		above, text := clip(above, at.w), clip(b.name, at.w)
		f.put(at.x+(at.w-Width(above))/2, y+1, above, Style{FG: icon, BG: bg, Bold: name.Bold})
		f.put(at.x+(at.w-Width(text))/2, y+2, text, name)
		if b.do.Kind == GoHome && badge != "" { // away from the icon, unless the button is too narrow for that
			x := at.x + min(max(at.w-1-Width(badge), at.w/2+2), at.w-Width(badge))
			f.put(x, y+1, badge, Style{FG: warm, Bold: true})
		}
		f.reach(b, at, y, h)
	}
}

// span is a place in a row.
type span struct{ x, w int }

// middled gives each button a width that has its name exactly in the middle: even for an even number of letters, and odd
// for an odd one. What is left goes to the narrowest, two columns at a time, and to Home first, because it has a number.
// A last single column stays free at the edge.
func middled(list []button, w int) []span {
	out, left := make([]span, len(list)), w-2
	for i, b := range list {
		out[i].w = max(Width(b.name)+2, 6)
		left -= out[i].w
	}
	for ; left >= 2 && len(out) > 0; left -= 2 {
		i := 0
		for k := range out {
			if out[k].w < out[i].w || out[k].w == out[i].w && before(list[k], list[i]) {
				i = k
			}
		}
		out[i].w += 2
	}
	for left < 0 && len(out) > 0 { // too narrow for that. The widest gives way, and of two the last one, but Home after all
		i, by := -1, 0
		for k := range out {
			free := min(2, out[k].w-max(Width(list[k].name), 5)) // a name stays whole, and a finger needs 5
			if free > 0 && (i < 0 || out[k].w > out[i].w || out[k].w == out[i].w && list[k].do.Kind != GoHome) {
				i, by = k, free
			}
		}
		if i < 0 {
			break
		}
		out[i].w -= by
		left += by
	}
	x := 1
	for i := range out {
		out[i].x = x
		x += out[i].w
	}
	return out
}

// before says which of two buttons gets more room first: Home, then Zoom or Restore, and the rest from the left.
func before(a, b button) bool {
	first := []ActionKind{FillWindow, Restore, GoHome}
	return slices.Index(first, a.do.Kind) > slices.Index(first, b.do.Kind)
}

// spread gives n columns from margin to margin. Spare columns go to the longest names.
func spread(n, w int, lengths []int) []span {
	room := max(0, w-2-(n-1))
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return lengths[b] - lengths[a] })
	out := make([]span, n)
	for i, k := range order {
		out[k].w = room / n
		if i < room%n {
			out[k].w++
		}
	}
	for { // a name that is still too long takes from the one with the most to spare, as long as a finger can hit that
		most, least := 0, 0
		for i := range out {
			if out[i].w-lengths[i] > out[most].w-lengths[most] {
				most = i
			}
			if out[i].w-lengths[i] < out[least].w-lengths[least] {
				least = i
			}
		}
		if n == 0 || out[least].w >= lengths[least] || out[most].w <= max(lengths[most], 5) {
			break
		}
		out[most].w--
		out[least].w++
	}
	x := 1
	for i := range out {
		out[i].x = x
		x += out[i].w + 1
	}
	return out
}

func does(s core.Session) string {
	switch {
	case s.Question() != "":
		return "asked you something"
	case s.Waiting():
		return cmp.Or(s.Want, "waits for you")
	case s.State == core.Working:
		return "working"
	case s.State == core.Unknown:
		return "not known what it does"
	}
	return "finished"
}

// wrap breaks a text into lines of at most w columns, between words where it can.
func wrap(s string, w int) (out []string) {
	for l := range strings.SplitSeq(s, "\n") {
		for _, b := range breaks(l, w) {
			out = append(out, l[b[0]:b[1]])
		}
	}
	return out
}

// breaks says where the rows of one line begin and end, in bytes. Spaces at an end belong to no row.
func breaks(l string, w int) (out [][2]int) {
	if w < 1 {
		return nil
	}
	from, end, n, at := 0, 0, 0, 0 // the row so far, how wide it is, and the word
	for word := range strings.SplitAfterSeq(l, " ") {
		if n > 0 && n+Width(strings.TrimRight(word, " ")) > w {
			out, from, end, n = append(out, trimmed(l, from, end)), at, at, 0
		}
		i := at
		for p, c := range parts(word) {
			i += len(p)
			if n+c > w {
				if p == " " {
					continue
				}
				if n > 0 {
					out, from, n = append(out, trimmed(l, from, end)), i-len(p), 0
				}
			}
			n += c
			end = i
		}
		at += len(word)
	}
	return append(out, trimmed(l, from, min(end, len(l))))
}

func trimmed(l string, from, end int) [2]int {
	return [2]int{from, from + len(strings.TrimRight(l[from:end], " "))}
}
