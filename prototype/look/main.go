// PROTOTYPE, throwaway. Question: how does Lens look and feel if it is drawn with Lip Gloss and Bubble Tea,
// free to evolve its look, with animation? Invented data. Nothing is read from this machine and nothing is typed.
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/harmonica"
	"github.com/charmbracelet/x/ansi"
)

var (
	base    color.Color = lipgloss.NoColor{}        // the terminal's own background, as the first Lens has it
	ink                 = lipgloss.Color("#1e1e2e") // dark text on a bright fill
	card    color.Color = lipgloss.NoColor{}
	stripBG             = lipgloss.Color("#24253a")
	hot                 = lipgloss.Color("#31568c")
	wait    color.Color = lipgloss.NoColor{}
	text                = lipgloss.Color("#cdd6f4")
	dim                 = lipgloss.Color("#7f849c")
	faint               = lipgloss.Color("#45475a")
	cyan                = lipgloss.Color("#89dceb")
	lilac               = lipgloss.Color("#cba6f7")
	green               = lipgloss.Color("#a6e3a1")
	yellow              = lipgloss.Color("#f9e2af")
	red                 = lipgloss.Color("#f38ba8")
	peach               = lipgloss.Color("#fab387")
	blue                = lipgloss.Color("#89b4fa")
)

type ask struct {
	who, kind, line, where string
	options                [][2]string
}

var asks = []ask{
	{"storefront", "has a question", "What should the empty cart show?", "~/dev/storefront",
		[][2]string{{"Products they might like", "Based on what they looked at last"}, {"Their last order", "One tap to buy it again"}, {"A friendly message", "Quickest to build"}, {"Type something else", "write it here"}}},
	{"shop-api", "wants permission", "npm run migrate", "~/dev/shop-api",
		[][2]string{{"Yes", "Run it once"}, {"Yes, and don't ask again", "For npm run in this project"}, {"No", "Say what to do instead"}}},
}

type rect struct{ x, y, w, h int }

func (r rect) has(x, y int) bool { return x >= r.x && x < r.x+r.w && y >= r.y && y < r.y+r.h }

type tick time.Time

type model struct {
	w, h     int
	page     int // 0 Home, 1 a question
	open     int // which ask
	chosen   int
	done     []bool
	off, vel float64 // the page slides in from the right
	spring   harmonica.Spring
	frame    int
	toast    string
	toastAt  int
	quitAt   int
	taps     map[string]rect
	icons    map[string]image.Image
	input    textinput.Model
	typing   bool
	scroll   int
	enter    int // the frame at which Home was opened, for the cards coming in
	bar      progress.Model
}

func (m model) Init() tea.Cmd { return next() }
func next() tea.Cmd {
	return tea.Tick(time.Second/30, func(t time.Time) tea.Msg { return tick(t) })
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok && m.armed() { // the question is open: it takes every key
		switch k.String() {
		case "q", "y", "enter", "ctrl+c":
			return m, tea.Quit
		}
		m.quitAt = 0
		return m, nil
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tick:
		m.frame++
		m.off, m.vel = m.spring.Update(m.off, m.vel, 0)
		return m, next()
	case tea.MouseWheelMsg:
		if m.page == 0 {
			if msg.Button == tea.MouseWheelDown {
				m.scroll += 2
			} else {
				m.scroll = max(0, m.scroll-2)
			}
		}
	case tea.KeyPressMsg:
		if m.typing {
			switch msg.String() {
			case "esc":
				m.typing = false
				m.input.Blur()
			case "enter":
				if m.input.Value() != "" {
					m.done[m.open] = true
					m.toast, m.toastAt = "sent to "+asks[m.open].who+": "+m.input.Value(), m.frame
					m.typing = false
					m = m.home()
				}
			default:
				var c tea.Cmd
				m.input, c = m.input.Update(msg)
				return m, c
			}
			return m, nil
		}
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "q":
			if m.armed() {
				return m, tea.Quit
			}
			m.quitAt = m.frame + 1
		case "esc", "h", "left":
			m = m.home()
		}
	case tea.MouseClickMsg:
		for name, r := range m.taps {
			if !r.has(msg.X, msg.Y) {
				continue
			}
			switch {
			case strings.HasPrefix(name, "ask"):
				m.page, m.open, m.chosen = 1, int(name[3]-'0'), -1
				m.off, m.vel = float64(m.w), 0
			case strings.HasPrefix(name, "opt"):
				m.chosen = int(name[3] - '0')
				m.typing = asks[m.open].options[m.chosen][0] == "Type something else"
				if m.typing {
					m.input.SetValue("")
					m.input.SetWidth(m.w - 10)
					return m, m.input.Focus()
				}
				m.input.Blur()
			case name == "choose" && m.chosen >= 0:
				m.done[m.open] = true
				said := asks[m.open].options[m.chosen][0]
				if m.typing {
					if said = m.input.Value(); said == "" {
						break
					}
				}
				m.typing = false
				m.toast, m.toastAt = "sent to "+asks[m.open].who+": "+said, m.frame
				m = m.home()
			case name == "Back" || name == "Home":
				m = m.home()
			case name == "quitnow":
				return m, tea.Quit
			case name == "stay":
				m.quitAt = 0
			case name == "quit":
				m.quitAt = m.frame + 1
			}
			break
		}
	}
	return m, nil
}

func (m model) home() model {
	if m.page != 0 {
		m.page, m.off, m.vel = 0, -float64(m.w)/2, 0
		m.enter, m.scroll = m.frame, 0
	}
	return m
}

// pulse goes from 0 to 1 and back, about once in two seconds.
func (m model) pulse() float64 { return (math.Sin(float64(m.frame)/30*math.Pi) + 1) / 2 }

func mix(a, b color.Color, t float64) color.Color { return lipgloss.Blend1D(21, a, b)[int(t*20)] }

// flow is the logo's gradient as a loop, so it can travel: cyan to lilac and back.
var flow = lipgloss.Blend1D(48, cyan, lilac, cyan)

// shade is the colour of column i of n at this frame. The band moves to the right, once round in about four seconds.
func shade(i, n, frame int) color.Color {
	at := float64(i)/float64(n)*24 - float64(frame)*0.4
	k := int(math.Floor(at)) % 48
	if k < 0 {
		k += 48
	}
	return flow[k]
}

func logo(frame int) string {
	rows := []string{"█   █▀▀ █▄ █ █▀▀", "█   █▀▀ █ ▀█ ▀▀█", "▀▀▀ ▀▀▀ ▀  ▀ ▀▀▀"}
	var out []string
	for _, r := range rows {
		var b strings.Builder
		for i, c := range []rune(r) {
			b.WriteString(lipgloss.NewStyle().Foreground(shade(i, 16, frame)).Render(string(c)))
		}
		out = append(out, b.String())
	}
	return strings.Join(out, "\n")
}

func small(frame int) string {
	var b strings.Builder
	for i, c := range "LENS" {
		b.WriteString(lipgloss.NewStyle().Foreground(shade(i*4, 16, frame)).Bold(true).Render(string(c)))
	}
	return b.String()
}

func heading(s string, n int, w int) string {
	left := lipgloss.NewStyle().Foreground(dim).Bold(true).Render(s)
	count := ""
	if n > 0 {
		count = lipgloss.NewStyle().Foreground(peach).Bold(true).Render(fmt.Sprintf("%d", n)) // a number, not a fill: a fill means it can be tapped
	}
	rule := lipgloss.NewStyle().Foreground(faint).Render(strings.Repeat("─", max(0, w-lipgloss.Width(left)-lipgloss.Width(count)-4)))
	return " " + left + " " + count + " " + rule
}

// box is a card: the fill reaches the border on every side. rows > 0 makes cards in one row equally tall.
func box(w int, edge color.Color, fill color.Color, body string, rows ...int) string {
	in := lipgloss.NewStyle().Width(w-2).Background(fill).Padding(0, 1)
	if len(rows) > 0 && rows[0] > 0 {
		in = in.Height(rows[0])
	}
	lines := strings.Split(body, "\n")
	for i, l := range lines { // each line carries the fill to the right edge
		lines[i] = l + lipgloss.NewStyle().Background(fill).Render(strings.Repeat(" ", max(0, w-4-lipgloss.Width(l))))
	}
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(edge).BorderBackground(base).Render(in.Render(strings.Join(lines, "\n")))
}

// ends puts one thing at each end of a line that is w columns wide.
// armed says that quit was asked for a moment ago: the second time does it, and after three seconds it is forgotten.
func (m *model) armed() bool { return m.quitAt > 0 }

// used is how wide a row is without the spaces that only fill it up.
func used(row string) int { return lipgloss.Width(strings.TrimRight(ansi.Strip(row), " ")) }

func ends(left, right string, w int) string {
	return left + strings.Repeat(" ", max(1, w-lipgloss.Width(left)-lipgloss.Width(right))) + right
}

func on(bg color.Color) lipgloss.Style { return lipgloss.NewStyle().Background(bg) }

// in is how far card k still is from its place: each starts a little after the one before it.
func (m model) in(k int) int {
	t := float64(m.frame-m.enter-k*2) / 8
	if t >= 1 {
		return 0
	}
	t = max(0, t)
	return int((1 - t) * (1 - t) * 10)
}

func (m *model) homeView() string {
	w := m.w
	var parts []string
	y := 0
	add := func(s string) { parts = append(parts, s); y += lipgloss.Height(s) }

	waiting := 0
	for _, d := range m.done {
		if !d {
			waiting++
		}
	}
	sum := lipgloss.NewStyle().Foreground(peach).Bold(true).Render(fmt.Sprintf("%d waiting on you", waiting)) + "\n" +
		lipgloss.NewStyle().Foreground(green).Render(fmt.Sprintf("%d ready to merge", 1+m.frame%330/240)) + lipgloss.NewStyle().Foreground(dim).Render(" · 1 session working")
	_ = on(base).Foreground(text).Bold(true).Render("Now") + "\n" +
		on(base).Foreground(dim).Render(fmt.Sprintf("%d waiting on you · 1 ready to merge", waiting))
	closeAt := func(head string) string {
		rows := strings.Split(head, "\n")
		k := min(1, len(rows)-1) // a word on the second row: the terminal's own close button sits right above
		chip := lipgloss.NewStyle().Foreground(lipgloss.Color("#9399b2")).Background(lipgloss.Color("#2a2b3c")).Render(" quit ")
		cw := lipgloss.Width(chip)
		for _, try := range []int{k, 0, len(rows) - 1} { // the first row with room for it: a chip never wraps
			if used(rows[try])+cw+3 <= w {
				k = try
				break
			}
		}
		rows[k] = ansi.Truncate(rows[k], used(rows[k]), "") + strings.Repeat(" ", max(1, w-2-cw-used(rows[k]))) + chip
		m.taps["quit"] = rect{w - 3 - cw, y, cw + 3, 3}
		return strings.Join(rows, "\n")
	}
	if w >= 60 {
		add(closeAt(lipgloss.JoinHorizontal(lipgloss.Top, "  ", logo(m.frame), "    ", sum)))
	} else {
		add(closeAt("  " + small(m.frame) + "  " + on(base).Foreground(dim).Render(fmt.Sprintf("%d waiting on you", waiting))))
	}
	add("")

	if waiting > 0 {
		add(heading("WAITING ON YOU", waiting, w))
		edge := mix(lipgloss.Darken(peach, 0.35), peach, m.pulse())
		cw := w - 2
		two := w >= 90
		if two {
			cw = (w - 3) / 2
		}
		var row []string
		x := 1
		for i, a := range asks {
			if m.done[i] {
				continue
			}
			mine := cw
			if two && x > 1 { // the second one takes what is left
				mine = w - 2 - cw - 1
			}
			dot := lipgloss.NewStyle().Foreground(edge).Background(wait).Render("●")
			body := dot + on(wait).Foreground(text).Bold(true).Render(" "+a.who) + on(wait).Foreground(blue).Render("  "+a.kind) + "\n" +
				on(wait).Foreground(text).Render(a.line) + "\n" + ends(on(wait).Foreground(dim).Render("waiting 2 min"), lipgloss.NewStyle().Foreground(ink).Background(peach).Bold(true).Render(" answer › "), mine-4)
			c := box(mine, edge, wait, body)
			if two {
				m.taps[fmt.Sprintf("ask%d", i)] = rect{x, y, cw, lipgloss.Height(c)}
				row = append(row, c, " ")
				x += cw + 1
			} else {
				m.taps[fmt.Sprintf("ask%d", i)] = rect{1, y, cw, lipgloss.Height(c)}
				add(lipgloss.NewStyle().MarginLeft(1 + m.in(i)).MaxWidth(w).Render(c))
			}
		}
		if two {
			add(lipgloss.NewStyle().MarginLeft(1).Render(lipgloss.JoinHorizontal(lipgloss.Top, row...)))
		}
		add("")
	}

	add(heading("PULL REQUESTS", 0, w-12) + lipgloss.NewStyle().Foreground(dim).Render(" as of 15:41"))
	type pr struct {
		c           color.Color
		head, title string
	}
	prs := []pr{{green, "✓ #42 can be merged", "fix: keep the cart after signing in"}, {yellow, "◌ #87 2 checks running", "feat: show delivery dates at checkout"}, {red, "✗ #81 1 check failing", "chore: update the icon set"}}
	cw := w - 2
	n := 1
	if w >= 90 {
		n = 3
		cw = (w - 4) / 3
	}
	last := w - 2 - 2*(cw+1) // the third card takes what is left, so the row ends with the others
	var row []string
	checks := min(1, float64(m.frame%330)/240) // the checks of #87 finish, stay green a moment, and begin again
	for k, p := range prs {
		if k == 1 && checks >= 1 {
			p.c, p.head = green, "✓ #87 can be merged"
		}
		wide := cw
		if n > 1 && k == 2 {
			wide = last
		}
		head := lipgloss.NewStyle().Foreground(p.c).Bold(true).Render(p.head)
		title := lipgloss.NewStyle().Width(wide - 4).Foreground(dim).Render(p.title)
		if r := []rune(p.title); n > 1 && len(r) > wide-4 {
			title = lipgloss.NewStyle().Foreground(dim).Render(string(r[:wide-5]) + "…")
		}
		body := head + "\n" + title
		tint := lipgloss.Darken(p.c, 0.55)
		repo := lipgloss.NewStyle().Foreground(lipgloss.Color("#9399b2")).Render([]string{"shop-api", "storefront", "storefront"}[k])
		switch {
		case p.c == green: // quieter than "answer": that one is the first thing to do
			body += "\n" + ends(repo, lipgloss.NewStyle().Foreground(green).Background(lipgloss.Darken(green, 0.72)).Bold(true).Render(" merge › "), wide-4)
		case k == 1:
			m.bar.SetWidth(wide - 4 - lipgloss.Width(repo) - 2)
			body += "\n" + repo + "  " + m.bar.ViewAs(checks)
		default:
			body += "\n" + ends(repo, lipgloss.NewStyle().Foreground(red).Background(lipgloss.Darken(red, 0.72)).Bold(true).Render(" open › "), wide-4)
		}
		c := box(cw, tint, card, body)
		if n > 1 {
			c = box(wide, tint, card, body, 3)
		}
		if n == 1 {
			add(lipgloss.NewStyle().MarginLeft(1 + m.in(2+k)).MaxWidth(w).Render(c))
		} else {
			row = append(row, c, " ")
		}
	}
	if n > 1 {
		add(lipgloss.NewStyle().MarginLeft(1).Render(lipgloss.JoinHorizontal(lipgloss.Top, row...)))
	}
	add("")

	add(heading("SESSIONS", 0, w))
	spin := []string{"◐", "◓", "◑", "◒"}[m.frame/5%4]
	body := lipgloss.NewStyle().Foreground(cyan).Background(card).Bold(true).Render(spin+" docs-site") + on(card).Foreground(dim).Render("  working · last prompt 4 min ago") + "\n" +
		on(card).Foreground(text).Render("The search page now loads in half the time.")
	add(lipgloss.NewStyle().MarginLeft(1 + m.in(5)).MaxWidth(w).Render(box(w-2, faint, card, body)))
	add("")
	add(heading("WORKTREES", 0, w))
	trees := [][3]string{{"docs-site", "1 worktree", "clean"}, {"shop-api", "3 worktrees", "1 with changes"}, {"storefront", "4 worktrees", "1 with changes"}}
	tw, per := w-2, 1
	if w >= 90 {
		per, tw = 3, (w-4)/3
	}
	var trow, list []string
	for k, t := range trees {
		c := text
		if t[2] != "clean" {
			c = yellow
		}
		body := lipgloss.NewStyle().Foreground(text).Bold(true).Render(t[0]) + lipgloss.NewStyle().Foreground(dim).Render("  "+t[1]) + "\n" +
			lipgloss.NewStyle().Foreground(c).Render(map[bool]string{true: "✓ ", false: "± "}[t[2] == "clean"]+t[2])
		wide := tw
		if per == 3 && k == 2 {
			wide = w - 2 - 2*(tw+1)
		}
		if per == 1 {
			name := lipgloss.NewStyle().Foreground(text).Bold(true).Width(12).Render(t[0])
			list = append(list, ends(name+lipgloss.NewStyle().Foreground(dim).Render(t[1]), lipgloss.NewStyle().Foreground(c).Width(16).Render(map[bool]string{true: "✓ ", false: "± "}[t[2] == "clean"]+t[2]), w-6))
		} else {
			trow = append(trow, box(wide, faint, card, body), " ")
		}
	}
	if per == 3 {
		add(lipgloss.NewStyle().MarginLeft(1).Render(lipgloss.JoinHorizontal(lipgloss.Top, trow...)))
	} else {
		add(lipgloss.NewStyle().MarginLeft(1 + m.in(6)).MaxWidth(w).Render(box(w-2, faint, card, strings.Join(list, "\n"))))
	}
	add("")
	add(heading("MENTIONED IN YOUR OTHER PANES", 0, w))
	chip := func(c color.Color, t string) string {
		return lipgloss.NewStyle().Foreground(c).Background(lipgloss.Color("#2a2b3c")).Render(" "+t+" ") + " "
	}
	add("")
	add("  " + chip(green, "#42") + chip(red, "#81") + chip(cyan, "cart/empty.tsx:18") + chip(text, "checkout.md"))
	return strings.Join(parts, "\n")
}

func (m *model) askView() string {
	a, w := asks[m.open], m.w
	var parts []string
	y := 0
	add := func(s string) { parts = append(parts, s); y += lipgloss.Height(s) }
	add("  " + lipgloss.NewStyle().Foreground(text).Bold(true).Render(a.who) + lipgloss.NewStyle().Foreground(dim).Render("  "+a.where+" · "+a.kind))
	add(" " + lipgloss.NewStyle().Foreground(faint).Render(strings.Repeat("─", max(0, w-2))))
	add("")
	add("  " + lipgloss.NewStyle().Foreground(text).Bold(true).Render(a.line))
	add("")
	for i, o := range a.options {
		edge, fill, mark := faint, card, "○"
		if i == m.chosen {
			edge, fill, mark = cyan, card, "●"
		}
		body := lipgloss.NewStyle().Foreground(edge).Background(fill).Render(mark) + on(fill).Foreground(text).Bold(true).Render(" "+o[0]) + "\n" +
			on(fill).Foreground(dim).Render("  "+o[1])
		if i == m.chosen {
			body = lipgloss.NewStyle().Foreground(cyan).Background(fill).Render(mark) + on(fill).Foreground(text).Bold(true).Render(" "+o[0]) + "\n" +
				on(fill).Foreground(blue).Render("  "+o[1])
			if m.typing {
				body = lipgloss.NewStyle().Foreground(cyan).Background(fill).Render(mark) + on(fill).Foreground(text).Bold(true).Render(" "+o[0]) + "\n" + "  " + m.input.View()
			}
		}
		c := box(w-2, edge, fill, body)
		if m.off < 1 {
			m.taps[fmt.Sprintf("opt%d", i)] = rect{1, y, w - 2, lipgloss.Height(c)}
		}
		add(lipgloss.NewStyle().MarginLeft(1).Render(c))
	}
	add("")
	if m.chosen >= 0 {
		edge := mix(green, cyan, m.pulse())
		btn := lipgloss.NewStyle().Width(w-2).Align(lipgloss.Center).Padding(1, 0).
			Foreground(ink).Background(mix(green, cyan, m.pulse()*0.5)).Bold(true).Render("➤  Choose it")
		_ = edge
		m.taps["choose"] = rect{1, y, w - 2, lipgloss.Height(btn)}
		add(lipgloss.NewStyle().MarginLeft(1).Render(btn))
	} else {
		add(lipgloss.NewStyle().Width(w).Align(lipgloss.Center).Foreground(dim).Render("pick one, then send it"))
	}
	return strings.Join(parts, "\n")
}

var names = []string{"Back", "Next", "Home", "Up", "Down", "Full", "Follow"}

// strip is the bar at the bottom: one surface, names in the middle of even segments, a picture over each name.
// strip is the row of buttons, drawn as a tab bar: a thin rule over it, no slab. What is lit has a thick piece of the
// rule in its colour over it, and its icon and name in that colour. Warm means something waits; cyan means on.
func (m *model) strip() (string, []tea.Image) {
	ws := []int{6, 6, 8, 6, 6, 8, 8}
	spare := m.w - 2 - 48
	for i := 0; spare >= 2; i, spare = (i+1)%7, spare-2 {
		ws[i] += 2
	}
	ws[6] += spare // one column may be left: Follow takes it
	waiting := 0
	for _, d := range m.done {
		if !d {
			waiting++
		}
	}
	y := m.h - 4
	var top, mid, name, bot []string
	var imgs []tea.Image
	x := 1
	for i, n := range names {
		w := ws[i]
		var lit color.Color
		fg, key := color.Color(text), n+"-plain"
		switch {
		case n == "Home" && waiting > 0:
			lit, key = peach, n+"-hot"
		case n == "Follow", n == "Home" && m.page == 0:
			lit, key = cyan, n+"-on"
		case n == "Next", n == "Up", n == "Down", n == "Back" && m.page == 0:
			fg, key = lipgloss.Color("#6c7086"), n+"-off"
		}
		rule := lipgloss.NewStyle().Foreground(faint).Render(strings.Repeat("─", w))
		if lit != nil {
			fg = lit
			rule = lipgloss.NewStyle().Foreground(faint).Render("─") + lipgloss.NewStyle().Foreground(lit).Render(strings.Repeat("━", w-2)) + lipgloss.NewStyle().Foreground(faint).Render("─")
		}
		top = append(top, rule)
		mid = append(mid, strings.Repeat(" ", w))
		bot = append(bot, strings.Repeat(" ", w))
		name = append(name, lipgloss.NewStyle().Width(w).Align(lipgloss.Center).Foreground(fg).Bold(lit != nil).Render(n))
		if img := m.icons[key]; img != nil {
			imgs = append(imgs, tea.Image{Image: img, Key: key, X: x + (w-2)/2, Y: y + 1, Width: 2, Height: 1})
		}
		m.taps[n] = rect{x, y, w, 4}
		x += w
	}
	line := func(p []string) string { return " " + strings.Join(p, "") }
	return strings.Join([]string{line(top), line(mid), line(name), line(bot)}, "\n"), imgs
}

func (m model) View() tea.View {
	if m.w == 0 {
		return tea.NewView("")
	}
	m.taps = map[string]rect{}
	var page string
	if m.page == 0 {
		page = m.homeView()
		lines := strings.Split(page, "\n")
		by := max(0, min(m.scroll, len(lines)-(m.h-5)))
		page = strings.Join(lines[by:], "\n")
		for name, r := range m.taps {
			r.y -= by
			m.taps[name] = r
		}
	} else {
		page = m.askView()
	}
	if off := int(math.Round(m.off)); off > 0 { // coming in from the right
		page = lipgloss.NewStyle().MarginLeft(min(off, m.w-1)).MaxWidth(m.w).Render(page)
	} else if off < 0 { // settling from the left
		page = lipgloss.NewStyle().MaxWidth(m.w).Render(lipgloss.NewStyle().MarginLeft(0).Render(page))
	}
	bar, imgs := m.strip()
	note := ""
	if m.toast != "" && m.frame-m.toastAt < 90 {
		t := float64(m.frame-m.toastAt) / 90
		note = lipgloss.NewStyle().Width(m.w).Align(lipgloss.Center).Foreground(mix(green, ink, t*t)).Render("✓ " + m.toast)
	}
	room := m.h - 5
	body := lipgloss.NewStyle().Width(m.w).Height(room).MaxHeight(room).Render(page)
	screen := lipgloss.JoinVertical(lipgloss.Left, body, note, bar)
	if m.armed() {
		screen, imgs = m.ask(screen), nil
	}
	v := tea.NewView(screen)
	v.AltScreen, v.MouseMode, v.Images = true, tea.MouseModeCellMotion, imgs
	// The taps were worked out while drawing, so the handler for this frame gets them here.
	taps := m.taps
	v.OnMouse = func(msg tea.MouseMsg) tea.Cmd {
		if c, ok := msg.(tea.MouseClickMsg); ok {
			for name, r := range taps {
				if r.has(c.X, c.Y) {
					return func() tea.Msg { return hit(name) }
				}
			}
		}
		return nil
	}
	return v
}

// ask lays the question over the screen: what is behind goes dark, and only the two answers can be tapped.
func (m *model) ask(screen string) string {
	back := lipgloss.NewStyle().Foreground(lipgloss.Color("#3b3d52"))
	rows := strings.Split(ansi.Strip(screen), "\n")
	bw := min(40, m.w-4)
	half := (bw - 7) / 2
	t := max(0, min(1, float64(m.frame-m.quitAt)/6)) // it grows into place
	stay := lipgloss.NewStyle().Width(half).Align(lipgloss.Center).Padding(1, 0).Foreground(text).Background(lipgloss.Color("#3a3c54")).Bold(true).Render("Stay")
	quit := lipgloss.NewStyle().Width(bw-6-half-1).Align(lipgloss.Center).Padding(1, 0).Foreground(ink).Background(red).Bold(true).Render("Quit")
	body := lipgloss.NewStyle().Foreground(text).Bold(true).Render("Quit Lens?") + "\n" +
		lipgloss.NewStyle().Foreground(dim).Render("Your sessions keep running.") + "\n\n" +
		lipgloss.JoinHorizontal(lipgloss.Top, stay, " ", quit)
	card := lipgloss.NewStyle().Width(bw).Padding(1, 2).Border(lipgloss.RoundedBorder()).BorderForeground(mix(faint, red, t)).Render(body)
	lines := strings.Split(card, "\n")
	x, y := (m.w-bw)/2, max(0, (m.h-len(lines))/2)
	for i := range rows {
		r := []rune(rows[i])
		for len(r) < m.w {
			r = append(r, ' ')
		}
		if k := i - y; k >= 0 && k < len(lines) {
			rows[i] = back.Render(string(r[:x])) + lines[k] + back.Render(string(r[min(len(r), x+bw):]))
		} else {
			rows[i] = back.Render(string(r))
		}
	}
	by := y + len(lines) - 5
	m.taps = map[string]rect{"stay": {x + 3, by, half, 3}, "quitnow": {x + 3 + half + 1, by, bw - 6 - half - 1, 3}}
	return strings.Join(rows, "\n")
}

type hit string

type app struct{ model }

func (a app) Init() tea.Cmd  { return a.model.Init() }
func (a app) View() tea.View { return a.model.View() }
func (a app) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if h, ok := msg.(hit); ok { // a tap on something drawn in the last frame
		a.model.taps = map[string]rect{string(h): {0, 0, 1, 1}}
		m, c := a.model.Update(tea.MouseClickMsg{X: 0, Y: 0})
		a.model = m.(model)
		return a, c
	}
	if _, ok := msg.(tea.MouseClickMsg); ok {
		return a, nil
	}
	m, c := a.model.Update(msg)
	a.model = m.(model)
	return a, c
}

// iconDir is where the pictures of the buttons are: beside the program, unless LENS_ICONS says otherwise.
func iconDir() string {
	if d := os.Getenv("LENS_ICONS"); d != "" {
		return d
	}
	return "icons"
}

func icons(dir string) map[string]image.Image {
	out := map[string]image.Image{}
	for _, n := range names {
		for state, hex := range map[string]string{"on": "89dceb", "off": "585b70", "plain": "cdd6f4", "hot": "fab387"} {
			f, err := os.Open(filepath.Join(dir, n+"-"+hex+".png"))
			if err != nil {
				continue
			}
			if img, err := png.Decode(f); err == nil {
				out[n+"-"+state] = img
			}
			f.Close()
		}
	}
	return out
}

func main() {
	m := model{chosen: -1, done: make([]bool, len(asks)), spring: harmonica.NewSpring(harmonica.FPS(30), 9, 0.8), icons: icons(iconDir()),
		input: textinput.New(), bar: progress.New(progress.WithColors(lipgloss.Darken(cyan, 0.35), lipgloss.Darken(lilac, 0.35)), progress.WithFillCharacters('▄', '▄'), progress.WithoutPercentage())}
	m.input.Placeholder = "write it here"
	m.bar.EmptyColor = lipgloss.Color("#34364c")
	if len(os.Args) > 2 && os.Args[1] == "dump" { // print one frame, for checking without a terminal
		fmt.Sscanf(os.Args[2], "%dx%d", &m.w, &m.h)
		if os.Getenv("PROTO_QUIT") != "" {
			m.quitAt, m.frame = 1, 30
		} else if len(os.Args) > 3 {
			m.page, m.chosen = 1, 1
		}
		fmt.Println(m.View().Content)
		return
	}
	if _, err := tea.NewProgram(app{m}).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
