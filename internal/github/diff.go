package github

import (
	"cmp"
	"context"
	"io/fs"
	"strconv"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

const drawn = 200_000 // bytes of a change that are shown

// diff shows what a pull request changes, in one file or in all of them.
func (c Client) diff(parent context.Context, r core.Ref) (core.Document, error) {
	m := named.FindStringSubmatch(r.In)
	if m == nil || !strings.Contains(m[1], "/") {
		return core.Document{}, fs.ErrNotExist
	}
	ctx, stop := context.WithTimeout(parent, cmp.Or(c.Limit, patience))
	defer stop()
	said, err := c.run(ctx, place{repo: m[1]}, "pr", "diff", m[2], "--color=never")
	if ctx.Err() != nil && err != nil {
		return core.Document{}, cmp.Or(parent.Err(), errSlow)
	}
	if err != nil {
		return core.Document{}, err
	}
	d := core.Document{Ref: r, Title: cmp.Or(r.Name, "All changes of #"+m[2]), Sub: r.In}
	text := string(said)
	if r.Name != "" {
		if text = only(text, r.Name); text == "" {
			return core.Document{}, fs.ErrNotExist
		}
	}
	if len(text) > drawn {
		text = text[:strings.LastIndexByte(text[:drawn], '\n')+1]
		d.Sub = "only the beginning · " + d.Sub
	}
	text = core.Readable(text)
	if c.Lines != nil {
		d.Text, d.Note = c.Lines(ctx, "changes.diff", text)
		return d, ctx.Err()
	}
	for l := range strings.SplitSeq(strings.TrimSuffix(text, "\n"), "\n") {
		d.Text = append(d.Text, core.Paragraph{Spans: []core.Span{{Text: l}}, Cut: true})
	}
	return d, nil
}

// only is the part of a change that is about one file, or "".
func only(text, path string) string {
	const begins = "diff --git "
	for rest := text; ; {
		i := strings.Index(rest[min(1, len(rest)):], "\n"+begins)
		part := rest
		if i >= 0 {
			part = rest[:i+2]
		}
		if about(strings.TrimPrefix(part, begins), path) {
			return part
		}
		if i < 0 {
			return ""
		}
		rest = rest[i+2:]
	}
}

// about says whether a part is about a file. git puts a name in quotes if it has unusual letters.
func about(part, path string) bool {
	head, rest, _ := strings.Cut(part, "\n")
	if head == "a/"+path+" b/"+path {
		return true
	}
	plain := func(s string) string {
		if t, err := strconv.Unquote(s); err == nil {
			return t
		}
		return strings.TrimSuffix(s, "\t") // git ends a name with a space in it so
	}
	if q := len(head) / 2; strings.HasPrefix(head, `"`) && plain(head[q+1:]) == "b/"+path {
		return true
	}
	for l := range strings.Lines(rest) {
		if strings.HasPrefix(l, "@@") {
			break
		}
		if to, is := strings.CutPrefix(strings.TrimSuffix(l, "\n"), "rename to "); is && plain(to) == path {
			return true
		}
	}
	return false
}
