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
	NotYet      string           // why what is chosen cannot be sent now, or ""
	Writing     *Field           // what the user writes to Session
	Answers     *core.Prompt     // the question that Writing answers, or nil
	Which       *string          // set while the user chooses a session on the page of a pull request: what to say, or "" to go there
	Sending     bool             // it is on its way
	Doc         *core.Document   // what is open, if it is no session. Without both it is Home
	Fresh       bool             // it was just opened, so it starts where it says and not at Scroll
	Failed      string           // why it could not be read again
	Earlier     []Earlier        // for Home, the newest first
	AllPulls    bool             // Home shows every pull request, and not only the first ones
	AllMentions bool             // Home shows all that is mentioned, and not only what fits into its place
	Looking     bool             // something is being opened
	Scroll      int              // rows
	CellW       int              // the size of a cell in pixels, to keep the shape of a picture; 0 if it is not known
	CellH       int
	Back        bool // whether there is something to go back to
	Next        bool
	Follow      bool
	Deaf        string // why Lens cannot hear what is copied elsewhere at the moment
	Heard       string // what kind of text was copied elsewhere last, and how long it is
	Note        string // one line above the bar
}

// The actions of the bar and of Home. What a tile of its own does is beside OpenSession.
const (
	GoBack       ActionKind = "back"
	GoNext       ActionKind = "next"
	GoHome       ActionKind = "home"
	PageUp       ActionKind = "page up"
	PageDown     ActionKind = "page down"
	FillWindow   ActionKind = "fill the window"
	ToggleFollow ActionKind = "follow"
	Quit         ActionKind = "quit"
)

// Draw draws what is open, with the bar below it.
func Draw(v View, w, h int) *Frame {
	f := blank(w, h)
	if v.Writing != nil {
		rows, _, _, _ := f.written(v)
		f.taken = len(rows)
	}
	switch {
	case v.Ask != nil:
		f.ask(v)
	case v.Doc != nil:
		f.document(v)
	case v.Session != "":
		f.session(v)
	default:
		f.home(v)
	}
	f.bar(v)
	return f
}

func barHeight(w, h int) int {
	switch {
	case h < 18:
		return 1
	case w < 70:
		return 4
	}
	return 3
}

// scrolled keeps the scroll inside what there is, and says where one can still go.
func (f *Frame) scrolled(to, rows, room, page int) int {
	last := max(0, rows-room)
	f.Scroll, f.Page = max(0, min(to, last)), max(1, page)
	f.Up, f.Down = f.Scroll > 0, f.Scroll < last
	return f.Scroll
}

type button struct {
	icon, name string
	do         Action
	on, hot    bool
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

const backWide = 8 // columns of Back beside a button that needs the rest

var noteLook = Style{FG: Color{Kind: Palette, R: 3}}

func (f *Frame) bar(v View) {
	h := barHeight(f.W, f.H)
	y, narrow := f.H-h, f.W < 70
	note := v.Note
	if v.Looking {
		note = "looking…"
	}
	who := cmp.Or(v.Session, v.For)
	s, _ := v.Picture.Session(who)
	message := v.Writing == nil && v.Chosen != "" && (v.Ask != nil || v.Doc != nil || s.State != core.Asking)
	send := button{"➤", "Send it", Action{Kind: Confirm, Session: who, Answer: v.Chosen}, !v.Sending, true}
	typeIt := button{"✎", "Put in box", Action{Kind: TypeOnly, Session: who, Answer: v.Chosen}, !v.Sending, false}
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
		need := max(Width(send.icon), Width(send.name))
		if one := strings.TrimPrefix(send.icon, "➤ ") + " " + send.name; h == 4 && v.Doc != nil && v.Doc.Pull != nil && Width(one)+2 <= f.W-backWide-3 {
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
			note, send.on, typeIt.on = cmp.Or(note, v.NotYet), false, false
		case v.Sending:
		case wide && need > f.W-backWide-3, len(words) > max(2, f.room()/2), len(words) == 2 && h == 1:
			note, send.on, typeIt.on = "this pane is too narrow to show the words", false, false
		default:
			if note != "" { // it came by itself, and must not hide what a tap would send
				words = slices.Insert(words, 0, clip(note, f.W-2))
			}
			last := len(words) - 1
			f.over(y-1-last, last)
			for i, l := range words[:last] {
				f.put(1, y-1-last+i, l, noteLook)
			}
			note = words[last]
		}
	}
	if v.Writing != nil {
		if _, _, _, all := f.written(v); !all {
			note = cmp.Or(note, "too long to show here in full")
		}
		note = cmp.Or(note, v.NotYet, "Enter sends it. Back keeps it for later")
	}
	if note == "" && v.Which != nil {
		note = "choose the session"
	}
	if note == "" && v.Follow && v.Deaf != "" {
		note = "Follow: not listening, " + oneLine(v.Deaf)
	}
	if note == "" && v.Session != "" && s.State == core.Working && v.Can.Why(core.Send) == "" {
		f.put(1, y-1, clip(s.NoMessage(), f.W-2), dim)
	} else if note == "" && v.Heard != "" {
		f.put(1, y-1, clip("last heard: "+v.Heard, f.W-2), dim)
	} else {
		f.put(1, y-1, clip(note, f.W-2), noteLook)
	}

	if v.Writing != nil {
		send.do.Answer = v.Writing.Words()
		if v.Answers != nil {
			send.do.Prompt = v.Answers.ID()
		}
		send.on = f.field(v) && v.NotYet == "" && !v.Sending && send.do.Answer != ""
	}

	home := button{"⌂", "Home", Action{Kind: GoHome}, v.Session != "" || v.Doc != nil || v.Ask != nil, false}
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
		case narrow:
			home.icon = fmt.Sprintf("⌂ %d", n)
		default:
			home.name = fmt.Sprintf("Home %d", n)
		}
	}
	list := []button{
		{"‹", "Back", Action{Kind: GoBack}, v.Back, false},
		{"›", "Next", Action{Kind: GoNext}, v.Next, false},
		home,
		{"▲", "Up", Action{Kind: PageUp}, f.Up, false},
		{"▼", "Down", Action{Kind: PageDown}, f.Down, false},
		{"⤢", "Full", Action{Kind: FillWindow}, v.Can.Why(core.Zoom) == "", false},
		{"○", "Follow", Action{Kind: ToggleFollow}, v.Can.Why(core.Follow) == "", v.Follow && v.Deaf == ""},
	}
	if v.Follow {
		list[6].icon = "●"
	}
	if v.Writing != nil {
		list = []button{list[0], send}
	} else if v.Chosen != "" && (who != "" || v.Ask != nil) { // only what matters now, as large as it can be
		switch {
		case wide:
			list = []button{list[0], send}
		case message && v.Ask != nil:
			list = []button{list[0], typeIt, send}
		case message:
			list = []button{list[0], send}
		default:
			send.name, send.do.Prompt = "Choose it", v.Picture.Prompts[who].ID()
			list = []button{list[0], send}
		}
	} else if f.W < 50 { // the least a finger can hit is 5 columns, so what is needed least goes: Follow, Next, Full, Up
		most := []ActionKind{GoBack, GoHome, PageDown, PageUp, FillWindow, GoNext}
		if h == 4 { // six columns each and one between them, but four for Up
			most = most[:max(0, min(len(most), max(f.W/7, min(3, (f.W-1)/6))))]
		}
		most = most[:max(0, min(len(most), (f.W-1)/6))]
		var kept []button
		for _, b := range list {
			if slices.Contains(most, b.do.Kind) {
				kept = append(kept, b)
			}
		}
		list = kept
	}
	var lengths []int
	for _, b := range list {
		lengths = append(lengths, len(b.name))
	}
	places := spread(len(list), f.W, lengths)
	if h == 4 && !two {
		places = middled(list, f.W)
	}
	if wide {
		places = []span{{1, backWide}, {backWide + 2, max(0, f.W-backWide-3)}}
		if h == 4 && !two && (places[1].w-Width(send.name))%2 != 0 {
			places[1].w--
		}
	}
	for i, at := range places {
		b := list[i]
		bg, icon, name := offBG, Style{Dim: true}, Style{Dim: true}
		if b.on {
			bg, icon, name = keyBG, Style{Bold: true}, Style{}
			if b.hot {
				bg = hotBG
			}
		}
		lines := []line{{b.icon + " " + b.name, icon}}
		if Width(lines[0].text) > at.w {
			lines[0].text = b.name
			if b.hot { // the number says more than the name
				lines[0].text = b.icon
			}
		}
		switch {
		case h == 4 && two:
			f.block(at.x, y, at.w, h, bg, []line{{b.icon, icon}, {b.name, name}}, true)
		case h == 4: // the row above it is empty, and takes a tap too
			f.block(at.x, y+1, at.w, h-1, bg, []line{{b.name, icon}}, true)
			if b.do.Kind == GoHome && badge != "" {
				f.put(at.x+at.w-1-Width(badge), y+1, badge, Style{BG: bg, Bold: true})
			}
		default:
			f.block(at.x, y, at.w, h, bg, lines, true)
		}
		// A missing ability still answers a tap, with the reason. The others have nothing to say.
		if b.on || b.do.Kind == FillWindow || b.do.Kind == ToggleFollow {
			f.Taps = append(f.Taps, Tap{X: at.x, Y: y, W: at.w, H: h, Do: b.do, Bar: true})
		}
	}
}

type span struct{ x, w int }

// middled gives each button a width that has its name exactly in the middle: even for an even number of letters, and odd
// for an odd one. What is left goes to the narrowest, two columns at a time. A last single column stays free at the edge.
func middled(list []button, w int) []span {
	out, left := make([]span, len(list)), w-2-(len(list)-1)
	for i, b := range list {
		out[i].w = Width(b.name) + 2
		left -= out[i].w
	}
	for ; left >= 2 && len(out) > 0; left -= 2 {
		out[slices.Index(out, slices.MinFunc(out, func(a, b span) int { return a.w - b.w }))].w += 2
	}
	for ; left < 0 && len(out) > 0; left += 2 { // narrower than anybody uses. The last one gives way before Back and Home
		i := 0
		for k := range out {
			if out[k].w >= out[i].w {
				i = k
			}
		}
		if out[i].w <= 2 {
			break
		}
		out[i].w -= 2
	}
	x := 1
	for i := range out {
		out[i].x = x
		x += out[i].w + 1
	}
	return out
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
