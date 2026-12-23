package core

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Ref names something that can be opened. It is data that == can compare, so it can sit in what a tap does.
type Ref struct {
	Kind RefKind
	Name string // as it was written, or in full; not cleaned, so make it Readable before showing it
	Line int    // from 1; 0 is none
	In   string // where to look first, in the words of who opens this kind; "" if nothing says so
}

// RefKind says what a Ref names, and so who can open it.
type RefKind string

const (
	NoRef   RefKind = "" // names something that Lens cannot open
	RefFile RefKind = "file"

	// RefIssue is an issue or a pull request, by its number: "#42", "acme/shop-api#42", or "shop-api #42" with the
	// name of a project on this machine. In is a repository on GitHub, or several to choose from.
	RefIssue RefKind = "issue"
	// RefCommit is a commit, by the start of its hash. In is a folder.
	RefCommit RefKind = "commit"

	// RefPictures is the folder of pictures that Home has a button for, if it has no Name. With one it is a gallery or a
	// picture out of one, which goes by a shorter title.
	RefPictures RefKind = "pictures"
)

func (r Ref) String() string {
	if r.Kind == RefPictures && r.Name == "" {
		return "the folder of pictures"
	}
	if r.Line > 0 {
		return fmt.Sprintf("%s:%d", r.Name, r.Line)
	}
	return r.Name
}

// Found is a Ref and the bytes of the text it stands in.
type Found struct {
	Ref
	From, To int
}

// The prototype's rule: a note, an address, a number of an issue, a file. The last one, a commit, is new.
var (
	refs   = regexp.MustCompile(`\[\[[^\]]+\]\]|https?://[^\s)]+|((?:[\w.-]+/[\w.-]+)?#\d+)|([\w.~/-]+\.\w+)(?::(\d+))?|\b([0-9a-f]{7,40})\b`)
	number = regexp.MustCompile(`#\d{1,6}$`)
	link   = regexp.MustCompile(`^https?://(?:www\.)?github\.com/([\w.-]+/[\w.-]+)/(?:issues|pull)/(\d{1,9})\b`)
)

// FindRefs finds what a text names. What Lens cannot open yet is found too, with NoRef: a tap on it must not open
// something else that stands near.
func FindRefs(text string) (out []Found) {
	for _, m := range refs.FindAllStringSubmatchIndex(text, -1) {
		f := Found{From: m[0], To: m[1]}
		group := func(i int) string {
			if m[2*i] < 0 {
				return ""
			}
			return text[m[2*i]:m[2*i+1]]
		}
		issue, file, commit := group(1), group(2), group(4)
		switch {
		case issue != "":
			if number.MatchString(issue) && (f.To == len(text) || !word(text[f.To])) { // or it is a colour
				f.Ref = Ref{Kind: RefIssue, Name: issue}
			}
		case file != "":
			f.Ref = Ref{Kind: RefFile, Name: file}
			if n, err := strconv.Atoi(group(3)); err == nil { // a number too large is no line
				f.Line = n
			}
		case commit != "":
			if !mixed(commit) || f.From > 0 && partOf(text[f.From-1]) || f.To < len(text) && partOf(text[f.To]) {
				continue
			}
			f.Ref = Ref{Kind: RefCommit, Name: commit}
		default:
			if l := link.FindStringSubmatch(text[f.From:f.To]); l != nil {
				f.Ref = Ref{Kind: RefIssue, Name: l[1] + "#" + l[2]}
			}
		}
		out = append(out, f)
	}
	return out
}

func word(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// mixed says whether there are digits and letters. Without both it is more likely a date, a size or a word.
func mixed(hash string) bool {
	return strings.ContainsAny(hash, "0123456789") && strings.ContainsAny(hash, "abcdef")
}

// partOf says whether a letter beside a hash makes it a piece of something longer, such as a path or an id.
func partOf(b byte) bool { return b == '-' || b == '/' }
