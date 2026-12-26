package reader

import (
	"cmp"
	"context"
	"errors"
	"io/fs"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/whole"
)

const patience = 5 * time.Second // with bat, before the text is shown without colours

// Code gives the lines of a text that is Readable already, with colours and line numbers if bat can make them. If not, it
// says why. The name tells bat what kind of text it is.
func (f Files) Code(ctx context.Context, name, text string) (lines []core.Paragraph, note string) {
	out, why := f.colour(ctx, name, text)
	if why != "" {
		out, note = text, "no colours: "+why
	}
	for l := range strings.SplitSeq(out, "\n") {
		lines = append(lines, core.Paragraph{Spans: styled(l), Cut: true})
	}
	return lines, note
}

func (f Files) colour(ctx context.Context, name, text string) (out, why string) {
	ctx, stop := context.WithTimeout(ctx, cmp.Or(f.wait, patience))
	defer stop()
	c := exec.CommandContext(ctx, cmp.Or(f.Bat, "bat"), "--color=always", "--style=numbers", "--wrap=never", "--paging=never", "--file-name="+name, "-")
	c.Stdin = strings.NewReader(text)
	b, _, err := whole.Output(c, 0, 0)
	if why := failure(ctx, "bat", err); why != "" {
		return "", why
	}
	if count(string(b)) != count(text) { // the user's settings for bat may leave lines out
		return "", "bat failed"
	}
	return string(b), ""
}

// failure says in words why a helper gave nothing.
func failure(ctx context.Context, program string, err error) string {
	switch {
	case ctx.Err() != nil:
		return program + " took too long"
	case errors.Is(err, exec.ErrNotFound), errors.Is(err, fs.ErrNotExist):
		return program + " is not installed"
	case err != nil:
		return program + " failed"
	}
	return ""
}

func count(text string) int { return strings.Count(strings.TrimSuffix(text, "\n"), "\n") }

var looks = regexp.MustCompile(`\x1b\[([0-9;]*)m`)

// styled reads the looks out of one line. No code is left in it, whatever it was.
func styled(line string) (out []core.Span) {
	var now core.Style
	add := func(text string) {
		if text = core.Readable(text); text == "" {
			return
		}
		if n := len(out); n > 0 && out[n-1].Style == now {
			out[n-1].Text += text
			return
		}
		out = append(out, core.Span{Text: text, Style: now})
	}
	at := 0
	for _, m := range looks.FindAllStringSubmatchIndex(line, -1) {
		add(line[at:m[0]])
		restyle(&now, line[m[2]:m[3]])
		at = m[1]
	}
	add(line[at:])
	return out
}

func restyle(s *core.Style, args string) {
	var codes []int
	for a := range strings.SplitSeq(args, ";") {
		n, err := strconv.Atoi(cmp.Or(a, "0"))
		if err != nil {
			return // a number too large means nothing
		}
		codes = append(codes, n)
	}
	for len(codes) > 0 {
		c := codes[0]
		codes = codes[1:]
		switch {
		case c == 0:
			*s = core.Style{}
		case c == 1:
			s.Bold = true
		case c == 2:
			s.Dim = true
		case c == 3:
			s.Italic = true
		case c == 4:
			s.Underline = true
		case c == 22:
			s.Bold, s.Dim = false, false
		case c == 23:
			s.Italic = false
		case c == 24:
			s.Underline = false
		case c == 38, c == 48:
			var ok bool
			at := &s.FG
			if c == 48 {
				at = &s.BG
			}
			if codes, ok = colour(at, codes); !ok {
				return
			}
		case c == 39:
			s.FG = core.Color{}
		case c == 49:
			s.BG = core.Color{}
		case c >= 30 && c <= 37:
			s.FG = palette(c - 30)
		case c >= 40 && c <= 47:
			s.BG = palette(c - 40)
		case c >= 90 && c <= 97:
			s.FG = palette(c - 90 + 8)
		case c >= 100 && c <= 107:
			s.BG = palette(c - 100 + 8)
		}
	}
}

func palette(n int) core.Color { return core.Color{Kind: core.Palette, R: uint8(n)} }

// colour reads what follows 38 or 48, and gives what is left.
func colour(to *core.Color, codes []int) (rest []int, ok bool) {
	n := 0
	switch {
	case len(codes) >= 2 && codes[0] == 5:
		n = 2
	case len(codes) >= 4 && codes[0] == 2:
		n = 4
	default:
		return nil, false
	}
	for _, c := range codes[1:n] {
		if c > 255 {
			return nil, false
		}
	}
	if n == 2 {
		*to = palette(codes[1])
	} else {
		*to = core.Color{Kind: core.Exact, R: uint8(codes[1]), G: uint8(codes[2]), B: uint8(codes[3])}
	}
	return codes[n:], true
}
