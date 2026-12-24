package backlog

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"
)

// header is the YAML at the top of a file. Lens reads the part of YAML that Backlog.md and people write there: texts in
// all their forms, lists of texts, and fields below a field. Anything else in a field that is used is an error, never a
// guess. A field that is not used may hold anything.
type header struct {
	values map[string]value
	failed error // the first one that could not be read
}

// value is a field as it was written: what stands beside its name, and the rows below that.
type value struct {
	first string
	below []string
	row   int
}

var key = regexp.MustCompile(`^([A-Za-z_][\w-]*):(?:\s+(.*))?$`)

func fields(rows []string, first int) (*header, error) {
	h, last := &header{values: map[string]value{}}, ""
	for i, l := range rows {
		m := key.FindStringSubmatch(l)
		switch {
		case m != nil:
			last = m[1]
			h.values[last] = value{strings.TrimSpace(m[2]), nil, first + i}
		case last != "" && (l == "" || l[0] == ' ' || l[0] == '#' || l == "-" || strings.HasPrefix(l, "- ") || l[0] == ']'):
			v := h.values[last]
			v.below = append(v.below, l)
			h.values[last] = v
		case strings.TrimSpace(l) == "", l[0] == '#', l == "---" && i == 0:
		default:
			return nil, fmt.Errorf("line %d cannot be read", first+i)
		}
	}
	return h, nil
}

func (h *header) fail(name string, err error) {
	if h.failed == nil && err != nil {
		h.failed = fmt.Errorf("%s in line %d: %w", name, h.values[name].row, err)
	}
}

// raw is a text as it is meant, not cleaned.
func (h *header) raw(name string) string {
	v, there := h.values[name]
	if !there {
		return ""
	}
	s, err := scalar(v.first, v.below)
	h.fail(name, err)
	return s
}

func (h *header) text(name string) string { return line(h.raw(name)) }

func (h *header) time(name string) time.Time {
	s := h.raw(name)
	for _, form := range []string{time.RFC3339Nano, "2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02"} {
		if t, err := time.Parse(form, s); err == nil {
			return t.UTC()
		}
	}
	return time.Time{} // it only orders and is shown, so without one Lens says nothing about it
}

// under gives the fields below a field, or nil.
func (h *header) under(name string) *header {
	v, there := h.values[name]
	if !there || v.first != "" {
		return nil
	}
	h2, err := fields(level(v.below), v.row+1)
	if err != nil {
		h.fail(name, err)
		return nil
	}
	return h2
}

func (h *header) list(name string) (out []string) {
	v, there := h.values[name]
	if !there {
		return nil
	}
	add := func(s string, err error) {
		h.fail(name, err)
		if s = line(s); s != "" {
			out = append(out, s)
		}
	}
	if strings.HasPrefix(v.first, "[") {
		all, err := flow(v.first + " " + strings.Join(v.below, " "))
		h.fail(name, err)
		for _, s := range all {
			add(s, nil)
		}
		return out
	}
	below := level(v.below)
	if v.first != "" || len(below) == 0 || below[0] != "-" && !strings.HasPrefix(below[0], "- ") {
		add(scalar(v.first, v.below))
		return out
	}
	for i := 0; i < len(below); {
		first := strings.TrimSpace(strings.TrimPrefix(below[i], "-"))
		j := i + 1
		for j < len(below) && (below[j] == "" || below[j][0] == ' ') {
			j++
		}
		if below[i] == "-" || strings.HasPrefix(below[i], "- ") {
			add(scalar(first, below[i+1:j]))
		} else if below[i][0] != '#' {
			h.fail(name, errors.New("it is no list"))
		}
		i = j
	}
	return out
}

// level moves rows to the left edge, as far as the first one that says something.
func level(rows []string) (out []string) {
	in := -1
	for _, l := range rows {
		n := len(l) - len(strings.TrimLeft(l, " "))
		if n == len(l) {
			if in >= 0 {
				out = append(out, "")
			}
			continue
		}
		if in < 0 {
			in = n
		}
		out = append(out, l[min(in, n):])
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return out
}

var (
	block   = regexp.MustCompile(`^([>|])[-+]?(?:\s+#.*)?$`)
	comment = regexp.MustCompile(`(?:^|\s)#.*$`)

	errQuote = errors.New("a quote has no end")
	errForm  = errors.New("it is written in a way that Lens does not read")
)

// scalar gives one text, from what stands beside the name of its field and the rows below.
func scalar(first string, below []string) (string, error) {
	if m := block.FindStringSubmatch(first); m != nil {
		if m[1] == "|" {
			return strings.Join(level(below), "\n"), nil
		}
		return fold(level(below), false), nil
	}
	if first == "" || first[0] == '#' {
		if below = level(below); len(below) == 0 {
			return "", nil
		}
		first, below = below[0], below[1:]
	}
	if first[0] == '"' || first[0] == '\'' {
		rows := []string{first}
		for _, l := range below {
			rows = append(rows, strings.TrimSpace(l))
		}
		s, rest, err := quoted(fold(rows, first[0] == '"'))
		if err == nil && comment.ReplaceAllString(rest, "") != "" {
			err = errForm
		}
		return s, err
	}
	rows := []string{strings.TrimSpace(comment.ReplaceAllString(first, ""))}
	for _, l := range below {
		if l = strings.TrimSpace(l); l == "" || l[0] != '#' {
			rows = append(rows, strings.TrimSpace(comment.ReplaceAllString(l, "")))
		}
	}
	s := strings.TrimSpace(fold(rows, false))
	switch {
	case s == "~", s == "null":
		return "", nil
	case strings.ContainsAny(s[:min(1, len(s))], "[]{}&*!|>%@`"), strings.HasPrefix(s, "- "), strings.Contains(s, ": "), strings.HasSuffix(s, ":"):
		return "", errForm
	}
	return s, nil
}

// fold joins rows as YAML does: an end of a line is a space, and an empty row is an end of a line. With joins, as in
// double quotes, a backslash at the end leaves out the space.
func fold(rows []string, joins bool) string {
	var b []byte
	empty, odd := 0, false // whether the last row ends in a backslash that is not one of a pair
	for _, l := range rows {
		if l == "" {
			empty++
			continue
		}
		switch {
		case len(b) == 0:
		case empty > 0:
			b = append(b, strings.Repeat("\n", empty)...)
		case joins && odd:
			b = b[:len(b)-1]
		default:
			b = append(b, ' ')
		}
		b, empty, odd = append(b, l...), 0, (len(l)-len(strings.TrimRight(l, `\`)))%2 == 1
	}
	return string(b)
}

// flow reads a list in brackets.
func flow(s string) (out []string, err error) {
	s = strings.TrimSpace(s[1:])
	for s != "" {
		var one string
		switch s[0] {
		case ']':
			if rest := strings.TrimSpace(s[1:]); rest != "" && rest[0] != '#' {
				return nil, errForm
			}
			return out, nil
		case '"', '\'':
			if one, s, err = quoted(s); err != nil {
				return nil, err
			}
		default:
			end := strings.IndexAny(s, ",]")
			if end < 0 {
				return nil, errors.New("a list has no end")
			}
			if one, err = scalar(strings.TrimSpace(s[:end]), nil); err != nil {
				return nil, err
			}
			s = s[end:]
		}
		out = append(out, one)
		if s = strings.TrimSpace(s); strings.HasPrefix(s, ",") {
			s = strings.TrimSpace(s[1:])
		} else if !strings.HasPrefix(s, "]") {
			return nil, errForm
		}
	}
	return nil, errors.New("a list has no end")
}

var escapes = map[byte]string{
	'0': "\x00", 'a': "\a", 'b': "\b", 't': "\t", 'n': "\n", 'v': "\v", 'f': "\f", 'r': "\r", 'e': "\x1b",
	' ': " ", '"': `"`, '/': "/", '\\': `\`, 'N': "\u0085", '_': "\u00a0", 'L': "\u2028", 'P': "\u2029",
}

// quoted reads a text in quotes and gives what comes after it.
func quoted(s string) (text, rest string, err error) {
	var b strings.Builder
	q := s[0]
	for i := 1; i < len(s); i++ {
		switch c := s[i]; {
		case c == q && q == '\'' && i+1 < len(s) && s[i+1] == q:
			b.WriteByte(q)
			i++
		case c == q:
			return b.String(), s[i+1:], nil
		case c == '\\' && q == '"':
			if i++; i == len(s) {
				return "", "", errQuote
			}
			if e, ok := escapes[s[i]]; ok {
				b.WriteString(e)
				continue
			}
			n := map[byte]int{'x': 2, 'u': 4, 'U': 8}[s[i]]
			r, ok := hex(s[i+1:], n)
			if !ok {
				return "", "", errForm
			}
			i += n
			if utf16.IsSurrogate(r) && strings.HasPrefix(s[i+1:], `\u`) { // two of them are one letter
				if low, ok := hex(s[i+3:], 4); ok {
					r = utf16.DecodeRune(r, low)
					i += 6
				}
			}
			b.WriteRune(r)
		default:
			b.WriteByte(c)
		}
	}
	return "", "", errQuote
}

func hex(s string, n int) (rune, bool) {
	if n == 0 || len(s) < n {
		return 0, false
	}
	v, err := strconv.ParseUint(s[:n], 16, 32)
	return rune(v), err == nil && v <= utf8.MaxRune
}
