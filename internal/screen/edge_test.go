package screen

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
)

var headingAlone = regexp.MustCompile(`^ [A-Z][A-Z ]+[ 0-9]* ─.*$`)

// broken names what the page shows a part of: a card without one of its ends, or a heading with nothing below it. A list
// may go on past the edge, if two of its entries are there: each of them is whole.
func broken(f *Frame) (out []string) {
	end := f.H - barHeight(f.H)
	at := func(x, y int) string {
		if y < 0 || y >= end {
			return ""
		}
		return f.Rows[y][x].Text
	}
	list := func(x, y int) bool {
		return slices.ContainsFunc(f.Taps, func(t Tap) bool { return t.X == x && t.Y == y && t.H == 1 })
	}
	last := ""
	for y := range end {
		var row strings.Builder
		for x := range f.W {
			row.WriteString(at(x, y))
			for _, c := range []struct {
				corner, other string
				by            int
			}{{"╭", "╰", 1}, {"╰", "╭", -1}} {
				if at(x, y) != c.corner {
					continue
				}
				n := 1
				for slices.Contains([]string{"│", "┃"}, at(x, y+n*c.by)) {
					n++
				}
				if at(x, y+n*c.by) != c.other && (n < 3 || !list(x, y+c.by)) {
					out = append(out, fmt.Sprintf("row %d, column %d: a card with %d rows and one end", y, x, n))
				}
			}
		}
		if s := strings.TrimRight(row.String(), " "); s != "" {
			last = s
		}
	}
	if headingAlone.MatchString(last) {
		out = append(out, "a heading alone: "+last)
	}
	return out
}

func many() View {
	v := likeThePrototype()
	v.Earlier = []Earlier{{Title: "Which picture?", Page: 1}, {Title: "Plan", Page: 2}}
	var long []core.Task
	for i := range 9 {
		long = append(long, job(fmt.Sprintf("LONG-%d", i), "In Progress", strings.Repeat("a long title ", i), i, 9))
	}
	v.Picture = withBoards(v.Picture, web, board("long", "x", long...))
	for i := range 9 {
		r := core.Repo{Name: fmt.Sprintf("project-%d", i), Dir: fmt.Sprint(i)}
		r.Trees.Set(make([]core.Tree, i+1), nil, v.Picture.Now)
		v.Picture.Repos = append(v.Picture.Repos, r)
	}
	return v
}

func longQuestion() View {
	v := asking()
	p := v.Picture.Prompts[v.Session]
	p.Answers = slices.Clone(p.Answers)
	for i := range 5 {
		p.Answers = append(p.Answers, core.Answer{Key: fmt.Sprint(i + 5), Text: fmt.Sprintf("Answer number %d", i+5), More: "With a word about it"})
	}
	v.Picture.Prompts = map[string]core.Prompt{v.Session: p}
	v.Chosen = ""
	return v
}

func scrolling() map[string]View {
	list := likeThePrototype()
	list.Doc = &core.Document{Title: "shelf/"}
	pictures := likeThePrototype()
	pictures.Doc = &core.Document{Title: "Pictures", Gallery: true}
	for i := range 40 {
		it := core.Item{Title: fmt.Sprintf("file %d", i), Open: core.Ref{Kind: core.RefFile, Name: fmt.Sprint(i)}}
		list.Doc.Items = append(list.Doc.Items, it)
		pictures.Doc.Items = append(pictures.Doc.Items, it)
	}
	told := likeThePrototype()
	told.Doc = &core.Document{Title: "shelf/", Items: slices.Clone(list.Doc.Items)}
	for i := range told.Doc.Items {
		told.Doc.Items[i].Sub = strings.Repeat("what is said about it ", 1+i%5)
	}
	ask := likeThePrototype()
	r := core.Request{Ask: "Which one?"}
	for i := range 7 {
		r.Options = append(r.Options, core.Option{Text: fmt.Sprintf("Answer %d", i)})
	}
	ask.Ask = &Ask{Request: r, Pictures: make([]Shown, len(r.Options))}
	b := board("long", "x", many().Picture.Boards()[0].Tasks[:6]...)
	return map[string]View{"a board": onBoard(b, 1), "a task": onTask(web, web.Tasks[2]), "Home": many(), "a question": longQuestion(), "a list": list, "a long list": told, "pictures": pictures, "lens ask": ask}
}

// everywhere draws each page that scrolls at some sizes, side by side.
func everywhere(t *testing.T, check func(t *testing.T, v View, w, h int)) {
	for name, v := range scrolling() {
		for _, w := range []int{46, 50, 66, 95} {
			t.Run(fmt.Sprintf("%s at %d columns", name, w), func(t *testing.T) {
				t.Parallel()
				if f := Draw(v, w, 20); !f.Up && !f.Down {
					t.Error("it does not scroll, so nothing is tested")
				}
				for _, h := range []int{18, 19, 21, 24, 28, 32, 40} {
					check(t, v, w, h)
				}
			})
		}
	}
}

func TestAPageDoesNotEndInsideACard(t *testing.T) {
	t.Parallel()
	everywhere(t, func(t *testing.T, v View, w, h int) {
		for v.Scroll = 0; ; v.Scroll++ {
			f := Draw(v, w, h)
			if b := broken(f); len(b) > 0 {
				t.Fatalf("%d rows, scrolled by %d: %q\n%s", h, v.Scroll, b, f)
			}
			if !f.Down {
				return
			}
		}
	})
}

// A page that is scrolled begins with something whole: not with an empty row, nor with what is left of a card.
func TestAScrolledPageBeginsWithSomething(t *testing.T) {
	t.Parallel()
	everywhere(t, func(t *testing.T, v View, w, h int) {
		for v.Scroll = 0; ; v.Scroll++ {
			f := Draw(v, w, h)
			first := strings.TrimRight(strings.Split(f.String(), "\n")[f.top], " ↑")
			if f.Up && first == "" {
				t.Fatalf("%d rows, scrolled by %d: the first row is empty\n%s", h, v.Scroll, f)
			}
			if !f.Down {
				return
			}
		}
	})
}

// What one page leaves out because it is cut must be whole on another, going down and going up.
func TestPagingPassesNothingOver(t *testing.T) {
	t.Parallel()
	everywhere(t, func(t *testing.T, v View, w, h int) {
		see := func(f *Frame, seen map[string]bool) {
			for _, a := range content(f) {
				seen[fmt.Sprintf("%+v", a.Do)] = true
			}
		}
		every, down, up := map[string]bool{}, map[string]bool{}, map[string]bool{}
		f := Draw(v, w, h)
		for see(f, every); f.Down; see(f, every) {
			v.Scroll = f.Scroll + 1
			f = Draw(v, w, h)
		}
		for see(f, up); f.Up; see(f, up) {
			v.Scroll = f.Scroll - f.Back
			f = Draw(v, w, h)
		}
		for see(f, down); f.Down; see(f, down) {
			v.Scroll = f.Scroll + f.Page
			f = Draw(v, w, h)
		}
		for a := range every {
			if !down[a] || !up[a] {
				t.Errorf("%d rows: paging does not show %s (down %v, up %v)", h, a, down[a], up[a])
			}
		}
	})
}

// Something says that more follows, at every size, also beside a note. It takes no tap.
func TestAPageSaysThatThereIsMore(t *testing.T) {
	t.Parallel()
	everywhere(t, func(t *testing.T, v View, w, h int) {
		for _, note := range []string{"", "short", strings.Repeat("a long note ", 20)} {
			for v.Note, v.Scroll = note, 0; ; v.Scroll += 3 {
				f := Draw(v, w, h)
				row := func(y int) string { return strings.Split(f.String(), "\n")[y] }
				if got := strings.HasSuffix(row(f.top), "↑"); got != f.Up {
					t.Fatalf("%d rows, scrolled by %d: up %v\n%s", h, v.Scroll, f.Up, f)
				}
				if at := []rune(row(f.top)); f.Up && strings.Contains(string(at), "──") && !strings.ContainsRune(" ─╮│", at[len(at)-2]) {
					t.Fatalf("the arrow is tight against a heading: %s", string(at))
				}
				if got := strings.HasSuffix(row(h-barHeight(h)-1), "↓"); got != f.Down || got && note == "" && !strings.Contains(f.String(), "more ↓") {
					t.Fatalf("%d rows, scrolled by %d, note %q: down %v\n%s", h, v.Scroll, note, f.Down, f)
				}
				if f.Up && f.At(w-1, f.top) != nil {
					t.Fatalf("the arrow does %+v", f.At(w-1, f.top).Do)
				}
				if !f.Down {
					break
				}
			}
		}
	})
}

// What Lens says may name a cause or what to do about it. It is there whole on every page, below what can be tapped.
func TestWhatLensSaysIsNeverCut(t *testing.T) {
	t.Parallel()
	const says = "not shown: the Rex app on this device did not let Lens change the tab. Turn on Remote Control in its settings, under General, then tap again"
	pages := scrolling()
	pages["write"] = View{Session: "s", Writing: &Field{Before: strings.Repeat("some words ", 12)}, Picture: core.Picture{Sessions: core.Source[[]core.Session]{Value: []core.Session{{ID: "s", Name: "shop", State: core.AtRest}}}}}
	for name, v := range pages {
		for _, w := range []int{40, 44, 46, 50} {
			for _, h := range []int{18, 24, 40} {
				v.Note = says
				f := Draw(v, w, h)
				if got := strings.Join(strings.Fields(f.String()), " "); !strings.Contains(got, says) {
					t.Errorf("%s at %d×%d: it is not there whole\n%s", name, w, h, f)
				}
				for _, a := range f.Taps {
					if a.Y < h-barHeight(h) && a.Y+a.H > f.floor() {
						t.Errorf("%s at %d×%d: %+v is under it", name, w, h, a)
					}
				}
			}
		}
	}
}
