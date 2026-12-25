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
	NoRef   RefKind = "" // names nothing
	RefFile RefKind = "file"

	// RefIssue is an issue or a pull request, by its number: "#42", "acme/shop-api#42", or "shop-api #42" with the
	// name of a project on this machine. In is a repository on GitHub, or several to choose from, or the folder of one.
	RefIssue RefKind = "issue"
	// RefDiff is what a pull request changes: in the file with that name, or in all of them without one. In is the pull
	// request as RefIssue names it, with its repository.
	RefDiff RefKind = "diff"
	// RefCommit is a commit, by the start of its hash. In is a folder.
	RefCommit RefKind = "commit"

	// RefNote is a note by its name, with folders before it if several have that name.
	RefNote RefKind = "note"
	// RefSearch is every note that has the words of Name. It is what is left for a text that is nothing to open.
	RefSearch RefKind = "search"

	// RefTrees is the worktrees of a repository, by its Repo.Dir, and RefChanges what is new in one, by its folder.
	RefTrees   RefKind = "worktrees"
	RefChanges RefKind = "changes"

	// RefBoard is the tasks of a project, by its Board.Dir, and RefTask one of them, by its Task.Key. In is the board.
	RefBoard RefKind = "board"
	RefTask  RefKind = "task"

	// RefPictures is the folder of pictures that Home has a button for, if it has no Name. With one it is a gallery or a
	// picture out of one, which goes by a shorter title.
	RefPictures RefKind = "pictures"
)

func (r Ref) String() string {
	if r.Kind == RefPictures && r.Name == "" {
		return "the folder of pictures"
	}
	if r.Kind == RefTrees {
		return "the worktrees"
	}
	if r.Kind == RefDiff && r.Name == "" {
		return "the changes"
	}
	if r.Kind == RefBoard {
		return "the board"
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

// FindRefs finds what a text names. An address or a number that Lens cannot open is found too, to search the notes for
// it: a tap on it must not open something else that stands near.
func FindRefs(text string) (out []Found) {
	for _, m := range refs.FindAllStringSubmatchIndex(text, -1) {
		f := Found{Kind: RefSearch, Name: text[m[0]:m[1]], From: m[0], To: m[1]}
		group := func(i int) string {
			if m[2*i] < 0 {
				return ""
			}
			return text[m[2*i]:m[2*i+1]]
		}
		issue, file, commit := group(1), group(2), group(4)
		switch {
		case issue != "":
			if f.To < len(text) && word(text[f.To]) {
				f.Ref = Ref{} // a colour
			} else if number.MatchString(issue) {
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
		case strings.HasPrefix(f.Name, "[["):
			f.Ref = inBrackets(strings.Trim(f.Name, "[]"))
		default:
			if l := link.FindStringSubmatch(text[f.From:f.To]); l != nil {
				f.Ref = Ref{Kind: RefIssue, Name: l[1] + "#" + l[2]}
			}
		}
		out = append(out, f)
	}
	return out
}

// inBrackets is what [[...]] means: the name of a note, perhaps with a heading in it and with other words to show.
func inBrackets(s string) Ref {
	s, _, _ = strings.Cut(s, "|")
	if s = strings.TrimSpace(s); strings.HasPrefix(s, "#") && number.FindString(s) == s {
		return Ref{Kind: RefIssue, Name: s}
	}
	s, _, _ = strings.Cut(s, "#")
	if s = strings.TrimSpace(s); s == "" {
		return Ref{} // a heading of the same text
	}
	return Ref{Kind: RefNote, Name: s}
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
