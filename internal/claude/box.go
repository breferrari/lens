package claude

import (
	"regexp"
	"slices"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

const (
	sign    = "❯" // before what is typed. In shell mode it is another one, and a message there would run as a command
	atStart = 3   // the column of the cursor when nothing is typed: behind the sign and a space
)

// Box reads the message box of a session at rest, by the rules in docs/typing-at-rest.md. It is empty only if all of
// them hold. A draft may be only spaces, which cannot be seen: then the cursor tells.
func (Agent) Box(s core.Session, seen core.Seen) core.Box {
	if r, ok := seen.Record(); !ok || r.State != core.AtRest || s.State != core.AtRest || s.PID <= 0 || r.PID != s.PID {
		return core.Box{}
	}
	from, to := -1, -1
	for i, l := range slices.Backward(seen.Lines) {
		text := strings.TrimRight(l.Text, " ")
		line := strings.HasPrefix(text, "─── ↑ ") || rule(text, '─')
		if to < 0 && line {
			to = i
		} else if to >= 0 && (line || titled.MatchString(text)) {
			from = i
			break
		}
	}
	if from < 0 || to-from < 2 {
		return core.Box{}
	}
	if strings.Contains(seen.Lines[from].Text, "↑") { // so long that its beginning is hidden
		return core.Box{State: core.BoxDraft}
	}
	row := seen.Lines[from+1]
	switch rest, ok := strings.CutPrefix(row.Text, sign); {
	case !ok || core.Clean(row.Text) != row.Text || strings.ContainsFunc(rest, invisible):
		return core.Box{}
	case !rule(strings.TrimRight(seen.Lines[to].Text, " "), '─'):
		return core.Box{}
	case to-from > 2 || squash(loud(row.Raw)) != sign || seen.Cursor != core.Cell{Row: from + 2, Col: atStart}:
		return core.Box{State: core.BoxDraft}
	}
	return core.Box{State: core.BoxEmpty, Part: core.Part{From: from, To: to + 1}, Sign: sign}
}

// titled is the line above the box of a session that has a name: the name stands near its end.
var titled = regexp.MustCompile(`^─{3,} .*\S ─+$`)

var code = regexp.MustCompile(`\x1b\[([0-9;:]*)([A-Za-z])`)

// loud is what stands in a line without its faint text, which is a suggestion and not typed by anybody.
func loud(raw string) string {
	var b strings.Builder
	faint, at := false, 0
	for _, m := range code.FindAllStringSubmatchIndex(raw, -1) {
		if !faint {
			b.WriteString(raw[at:m[0]])
		}
		if at = m[1]; raw[m[4]:m[5]] == "m" {
			faint = looks(raw[m[2]:m[3]], faint)
		}
	}
	if !faint {
		b.WriteString(raw[at:])
	}
	return b.String()
}

// looks says whether text is faint after a code for how it looks. A colour has a 2 in it that means something else.
func looks(codes string, faint bool) bool {
	list := strings.Split(codes, ";")
	for i := 0; i < len(list); i++ {
		switch list[i] {
		case "", "0", "22":
			faint = false
		case "2":
			faint = true
		case "38", "48", "58":
			if i+1 < len(list) && list[i+1] == "2" {
				i += 4
			} else {
				i += 2
			}
		}
	}
	return faint
}
