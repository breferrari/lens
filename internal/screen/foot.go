package screen

import (
	"cmp"

	"github.com/breferrari/lens/internal/core"
)

// foot is what stands below a page: what the user writes, what is going to be typed, and the button that sends it. A
// pane of a few rows has no room for it, and there the bar does that.
type foot struct {
	hint    string   // instead of all the rest
	words   []string // what will be typed
	field   []string // the rows of the field
	x, y    int      // the cursor in it
	name    []string // of the button that sends
	do      Action
	on      bool
	typeIt  Action // the button beside it, for the box
	why     string // why nothing can be sent
	reserve bool   // it keeps its rows when there is only a hint, so that nothing jumps when something is chosen
}

func (f *Frame) footOf(v View) (t foot, there bool) {
	if barHeight(f.H) == 1 {
		return t, false
	}
	who := cmp.Or(v.Session, v.For)
	s, _ := v.Picture.Session(who)
	name := "Send it"
	t.on, t.why = !v.Sending && v.NotYet == "", v.NotYet
	t.do = Action{Kind: Confirm, Session: who, Answer: v.Chosen}
	switch {
	case v.Writing != nil:
		all := true
		if f.inside(v) {
			name = "Choose it"
		} else {
			t.field, t.y, t.x, all = f.written(v)
		}
		t.do.Answer = v.Writing.Words()
		if v.Answers != nil {
			t.do.Prompt = v.Answers.Page()
		}
		if !all {
			t.why = "too long to show here in full"
		}
		t.on = t.on && all && t.do.Answer != ""
	case v.Chosen != "" && who != "" && v.Ask == nil && v.Doc == nil && s.State == core.Asking:
		p := v.Picture.Prompts[who]
		name, t.do.Prompt = step(p, v.Chosen), p.Page()
	case v.Chosen != "" && (who != "" || v.Ask != nil):
		t.words = wrap("types: "+oneLine(v.Chosen), f.W-4)
		if len(t.words) > max(2, f.H/3) {
			t.words, t.on, t.why = nil, false, "this pane is too narrow to show the words"
		}
		if v.Ask != nil {
			t.typeIt = Action{Kind: TypeOnly, Session: who, Answer: v.Chosen}
		} else if v.Doc != nil && v.Doc.Pull != nil {
			name = "Send it to " + s.Name
			for _, m := range v.Doc.Pull.Messages() {
				if m.Words == v.Chosen && m.Target != "" {
					name = m.Target + " in " + s.Name
				}
			}
		}
	case v.Ask != nil && v.Ask.Answered == "":
		return foot{hint: "pick one, then send it", reserve: true}, true
	case v.Session != "" && s.State == core.Asking:
		if p, why := v.Picture.Asked(s); why == "" && len(p.Answers) > 0 {
			return foot{hint: "pick one, then send it", reserve: true}, true
		} else if p.Moves && s.MayType() {
			return foot{hint: "the other questions can be opened here", reserve: true}, true
		}
		return t, false
	default:
		return t, false
	}
	if v.Sending {
		name = "sending…"
	}
	t.name = wrap("➤  "+oneLine(name), f.W-6)
	return t, true
}

// rows is how many the foot takes, with the gap above it.
func (t foot) rows(h int) (n int) {
	if t.hint != "" {
		return 2 + t.pad(h)*2
	}
	if len(t.field) > 0 {
		n = len(t.field) + 2
	}
	if len(t.words) > 0 {
		n += len(t.words) + t.pad(h)
	}
	return 1 + n + len(t.name) + 3*t.pad(h)
}

// pad is the air above and below the name of the button.
func (foot) pad(h int) int {
	if h < 28 {
		return 0
	}
	return 1
}

// draw puts the foot below what the page has, or at the end of the page if that is full.
func (t foot) draw(f *Frame, v View) {
	y := f.floor() - t.rows(f.H) + 1
	if f.end > 0 {
		y = min(y, f.end+1)
	}
	if t.hint != "" {
		f.put((f.W-Width(t.hint))/2, y, t.hint, soft)
		return
	}
	if len(t.field) > 0 {
		f.outline(1, y, f.W-2, len(t.field)+2, calm)
		for i, r := range t.field {
			f.put(3, y+1+i, r, normal)
		}
		if v.Writing.Before+v.Writing.After == "" {
			hint := "write to it"
			if v.Answers != nil {
				hint = "write your answer"
			}
			f.put(4, y+1, clip(hint, f.W-8), soft)
		}
		if c := 3 + t.x; c < f.W {
			f.Rows[y+1+t.y][c].Style = Style{FG: ink, BG: calm}
		}
		y += len(t.field) + 2
	}
	for i, l := range t.words {
		look := normal
		f.put(2, y+i, l, look)
		if i == 0 {
			f.put(2, y, "types:", soft)
		}
	}
	if len(t.words) > 0 {
		y += len(t.words) + t.pad(f.H)
	}
	at := span{1, f.W - 2}
	h := len(t.name) + 2*t.pad(f.H)
	if t.typeIt != (Action{}) {
		two := spread(2, f.W, []int{0, 1})
		at = two[1]
		f.button(two[0], y, h, []string{"Put in box"}, Style{FG: textFG, BG: chipBG, Bold: true}, t.on, t.typeIt)
	}
	f.button(at, y, h, t.name, Style{FG: ink, BG: mix(good, calm, pulse(v.Beat)*0.5), Bold: true}, t.on, t.do)
}

func (f *Frame) button(at span, y, h int, name []string, look Style, on bool, do Action) {
	if !on {
		look = Style{FG: offFG, BG: chipBG}
	}
	var lines []line
	for _, n := range name {
		lines = append(lines, line{n, look})
	}
	f.block(at.x, y, at.w, h, look.BG, lines, true)
	if on {
		f.Taps = append(f.Taps, Tap{X: at.x, Y: y, W: at.w, H: h, Do: do, Bar: true})
	}
}
