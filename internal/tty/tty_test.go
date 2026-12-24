package tty_test

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/tty"
	"github.com/breferrari/lens/internal/tty/ttytest"
	"github.com/breferrari/lens/internal/world/reference"
)

func frame(rows ...[]screen.Cell) *screen.Frame {
	return &screen.Frame{W: len(rows[0]), H: len(rows), Rows: rows}
}

// Invariant 5: even a cell that was filled wrongly cannot act on the terminal.
func TestInvariant5NothingFromACellActsOnTheTerminal(t *testing.T) {
	t.Parallel()
	got := tty.Content(frame([]screen.Cell{{Text: "\x1b]52;c;x\x07\u009b\x7f\n"}}))
	if strings.ContainsAny(got, "\x1b\x07\u009b\x7f\n") {
		t.Errorf("a control code got through: %q", got)
	}
}

func TestContent(t *testing.T) {
	t.Parallel()
	every := screen.Style{Bold: true, Dim: true, Italic: true, Underline: true}
	red := screen.Style{FG: screen.Color{Kind: screen.Exact, R: 255}}
	for name, c := range map[string]struct {
		cells []screen.Cell
		want  string
	}{
		"plain":                 {[]screen.Cell{{Text: "a"}, {Text: "b"}}, "ab"},
		"a colour that ends":    {[]screen.Cell{{Text: "a", Style: red}, {Text: "b"}}, "\x1b[0;38;2;255;0;0ma\x1b[0mb"},
		"one that does not":     {[]screen.Cell{{Text: "a", Style: red}}, "\x1b[0;38;2;255;0;0ma\x1b[0m"},
		"every look":            {[]screen.Cell{{Text: "a", Style: every}}, "\x1b[0;1;2;3;4ma\x1b[0m"},
		"wide":                  {[]screen.Cell{{Text: "日"}, {}, {Text: "b"}}, "日b"},
		"joined":                {[]screen.Cell{{Text: "👩‍💻"}, {}, {Text: "b"}}, "👩‍💻b"},
		"one it counts as less": {[]screen.Cell{{Text: "⸺"}, {}, {Text: "b"}}, "⸺ b"},
		"one it counts as more": {[]screen.Cell{{Text: "\u115f"}, {Text: "b"}}, "·b"},
	} {
		got := tty.Content(frame(c.cells))
		if got != c.want {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
		if w := lipgloss.Width(got); w != len(c.cells) {
			t.Errorf("%s: %d columns, want %d", name, w, len(c.cells))
		}
	}
}

// asked is a program that keeps what the user did.
type asked struct {
	got  chan tty.Event
	stop string
}

func (asked) Init() tea.Cmd  { return nil }
func (asked) View() tea.View { return tea.NewView("") }
func (a asked) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	for _, e := range tty.Events(msg) {
		if e.Name == a.stop {
			return a, tea.Quit
		}
		a.got <- e
	}
	return a, nil
}

// What the terminal sends goes through Bubble Tea, as it does in use.
func TestKeysAndTaps(t *testing.T) {
	t.Parallel()
	k := func(names ...string) (out []tty.Event) {
		for _, n := range names {
			out = append(out, tty.Event{Name: n})
		}
		return out
	}
	for in, want := range map[string][]tty.Event{
		"hé1":                      k("h", "é", "1"),
		"\r\x7f\x03 ":              k("enter", "backspace", "ctrl-c", "space"),
		"\x1b[A\x1b[B\x1b[C\x1b[D": k("up", "down", "right", "left"),
		"\x1b[5~\x1b[6~":           k("page up", "page down"),
		"\x1b[<0;5;7M\x1b[<32;5;9M\x1b[<0;5;9m": {
			{Kind: tty.Press, X: 4, Y: 6}, {Kind: tty.Drag, X: 4, Y: 8}, {Kind: tty.Release, X: 4, Y: 8}},
		"\x1b[<64;1;1M\x1b[<65;1;1M":    {{Kind: tty.Wheel, By: -3}, {Kind: tty.Wheel, By: 3}},
		"\x1b[<2;5;7M\x1b[<2;5;7m":      nil, // the other buttons
		"\x01q":                         k("q"),
		"\x1b[200~1\r\x1b[Aq\x1b[201~h": append([]tty.Event{{Kind: tty.Paste, Name: "1\r\x1b[Aq"}}, k("h")...), // pasted text presses nothing
		"\x1b[200~" + strings.Repeat("a", 16<<10+1) + "\x1b[201~h": append([]tty.Event{{Kind: tty.Paste}}, k("h")...),
		"日👍🏽": k("日", "👍", "🏽"),
	} {
		t.Run("", func(t *testing.T) {
			t.Parallel()
			outside, inside := ttytest.New(t)
			go func() { _, _ = io.Copy(io.Discard, outside) }()
			a := asked{make(chan tty.Event, 100), "~"}
			go func() {
				time.Sleep(200 * time.Millisecond) // until the pane is raw. Else the terminal changes some keys
				for part := range slices.Chunk([]byte(in+"~"), 512) {
					_, _ = outside.Write(part)
				}
			}()
			if _, err := tea.NewProgram(a, tea.WithContext(t.Context()), tea.WithInput(tty.Input(inside, func() {})), tea.WithOutput(inside), tea.WithoutSignalHandler()).Run(); err != nil {
				t.Fatal(err)
			}
			close(a.got)
			var got []tty.Event
			for e := range a.got {
				got = append(got, e)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%.60q gave %.300v, want %.300v", in, got, want)
			}
		})
	}
}

func TestInputTellsWhenThePaneIsGone(t *testing.T) {
	t.Parallel()
	outside, inside := ttytest.New(t)
	gone := make(chan bool, 9)
	in := tty.Input(inside, func() { gone <- true })
	if err := outside.Close(); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := in.Read(make([]byte, 9)); err == nil {
			t.Fatal("it reads on")
		}
	}
	if len(gone) != 1 {
		t.Errorf("it told so %d times", len(gone))
	}
}

func TestCheck(t *testing.T) {
	t.Parallel()
	_, inside := ttytest.New(t)
	if err := tty.Check(inside); err != nil {
		t.Errorf("a pane is not a terminal: %v", err)
	}
	none, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = none.Close() }()
	if tty.Check(none) == nil {
		t.Error("/dev/null is a terminal")
	}
}

func TestPictures(t *testing.T) {
	t.Parallel()
	made := func(c byte) *core.Image {
		var b bytes.Buffer
		i := image.NewGray(image.Rect(0, 0, 2, 2))
		i.Pix[0] = c
		if err := png.Encode(&b, i); err != nil {
			t.Fatal(err)
		}
		return &core.Image{PNG: b.Bytes(), W: 2, H: 2}
	}
	a, b := made(1), made(2)
	f := frame([]screen.Cell{{Text: "a"}})
	var p tty.Pictures
	view := func(l ...screen.Placed) []tea.Image {
		f.Pictures = l
		return p.View(f).Images
	}
	first := view(screen.Placed{X: 3, Y: 4, W: 5, H: 6, Image: a}, screen.Placed{Image: a}, screen.Placed{Image: b})
	if len(first) != 3 || first[0].Key != first[1].Key || first[0].Key == first[2].Key {
		t.Fatalf("one picture has one key, got %+v", first)
	}
	if i := first[0]; i.X != 3 || i.Y != 4 || i.Width != 5 || i.Height != 6 {
		t.Errorf("it is at the wrong place: %+v", i)
	}
	if again := view(screen.Placed{X: 9, Image: a}); again[0].Key != first[0].Key {
		t.Error("a picture that moved is sent again")
	}
	if len(view(screen.Placed{Image: &core.Image{PNG: []byte("no")}})) != 0 {
		t.Error("a broken picture is shown")
	}
}

// pages is a program that shows the frames it is sent.
type pages struct{ frame *screen.Frame }

func (pages) Init() tea.Cmd { return nil }
func (p pages) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if f, ok := msg.(*screen.Frame); ok {
		p.frame = f
	}
	return p, nil
}
func (p pages) View() tea.View {
	if p.frame == nil {
		return tea.NewView("")
	}
	return new(tty.Pictures).View(p.frame)
}

// written is what a program wrote so far.
type written struct {
	sync.Mutex
	text []byte // no Buffer: io.Copy would go around the lock
}

func (w *written) Write(b []byte) (int, error) {
	w.Lock()
	defer w.Unlock()
	w.text = append(w.text, b...)
	return len(b), nil
}

func (w *written) all() string {
	w.Lock()
	defer w.Unlock()
	return string(w.text)
}

// Bubble Tea moves what scrolls instead of drawing it again, with other codes for one row, for several, and for each
// direction. The terminal of the tests has to understand them all, whenever they come.
func TestWhatScrollsIsDrawnRight(t *testing.T) {
	t.Parallel()
	const w, h = 30, 24
	page := func(from int) *screen.Frame {
		f := &screen.Frame{W: w, H: h}
		for y := range h {
			text := fmt.Sprintf("row %d has its own words %d", from+y, (from+y)*7919%1000)
			if y < 2 || y >= h-4 { // the header and the bar stay
				text = fmt.Sprintf("fixed %d", y)
			}
			r := make([]screen.Cell, w)
			for x := range r {
				r[x].Text = " "
				if x < len(text) {
					r[x].Text = text[x : x+1]
				}
			}
			f.Rows = append(f.Rows, r)
		}
		return f
	}
	var out written
	outside, inside := ttytest.New(t)
	go func() { _, _ = io.Copy(&out, outside) }()
	p := tea.NewProgram(pages{}, tea.WithContext(t.Context()), tea.WithInput(inside), tea.WithOutput(inside), tea.WithWindowSize(w, h),
		tea.WithoutSignalHandler(), tea.WithEnvironment([]string{"TERM=xterm-256color", "COLORTERM=truecolor", "TERM_PROGRAM=rex"}))
	ended := make(chan error, 1)
	go func() { _, err := p.Run(); ended <- err }()
	at := 100
	for _, by := range []int{0, 1, 1, -1, -1, 2, -2, 5, -5, 1, -1, 12, -12, 40, -1, 1} {
		at += by
		f := page(at)
		p.Send(f)
		for limit := time.Now().Add(20 * time.Second); ; time.Sleep(5 * time.Millisecond) {
			term := reference.NewTerminal(w, h)
			if _, err := io.WriteString(term, out.all()); err != nil {
				t.Fatalf("after going %d rows: %v", by, err)
			}
			want := reference.NewTerminal(w, h)
			if err := ttytest.Print(want, f); err != nil {
				t.Fatal(err)
			}
			got := term.Screen()
			if reflect.DeepEqual(got.Lines(), want.Screen().Lines()) {
				break
			}
			if time.Now().After(limit) {
				t.Fatalf("after going %d rows it shows\n%s\nwant\n%s", by, strings.Join(got.Lines(), "\n"), strings.Join(want.Screen().Lines(), "\n"))
			}
		}
	}
	p.Quit()
	if err := <-ended; err != nil {
		t.Error(err)
	}
	if !strings.Contains(out.all(), "\x1bM") {
		t.Error("nothing scrolled back by one row, so this shows nothing about it")
	}
}
