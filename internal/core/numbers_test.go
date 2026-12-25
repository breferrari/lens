package core

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

// asks is what GitHub would be asked, in a few words.
func asks(p Picture) string {
	var out []string
	for _, q := range p.Lookups() {
		out = append(out, fmt.Sprint(q.Repo.Name, q.Repo.Dir, q.Numbers))
	}
	return strings.Join(out, "; ")
}

func naming(names ...string) (out []Mention) {
	for _, n := range names {
		m := Mention{Text: n, Ref: Ref{Kind: RefIssue, Name: n}}
		if in, number, ok := strings.Cut(n, "#"); ok && strings.HasPrefix(in, "/") { // "/shop#42" is "#42" in a pane there
			m = Mention{Text: "#" + number, Ref: Ref{Kind: RefIssue, Name: "#" + number, In: in}, Folder: in}
		}
		out = append(out, m)
	}
	return out
}

func TestEveryRepositoryIsAskedOnceForAllItsNumbers(t *testing.T) {
	t.Parallel()
	p := shops()
	if got := asks(p); got != "" {
		t.Errorf("nothing is named, and it asks %s", got)
	}
	p.Mentions.Value = append(naming("/shop#50", "/docs#50", "/shop.b#41", "shop #50", "acme/shop#7", "/shop#42", "/x#50", "ada/cat#9", "Ada/Cat#8", "tools #3"), Mention{Ref: Ref{Kind: RefNote, Name: "#51"}})
	want := "shop/shop/.git[7 41 50]; docs/docs/.git[50]; ada/cat[8 9]; tools[3]"
	if got := asks(p); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	for _, q := range p.Lookups() { // the first of each is merged, and stays so
		p.Tell(q, Told{Numbers: []Number{{Number: q.Numbers[0], State: "merged"}}}, nil, time.Unix(1, 0))
	}
	if got, want := asks(p), "shop/shop/.git[41 50]; ada/cat[9]"; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestWhatGitHubSaysAboutANumber(t *testing.T) {
	t.Parallel()
	p := shops()
	p.Mentions.Value = naming("/docs#50", "/docs#51", "/docs#52", "ada/cat#9")
	at := time.Unix(1, 0)
	about := func() string {
		var out []string
		for _, n := range p.Named() {
			says := n.Text
			if n.Says != nil {
				says += " " + n.Says.State
			}
			out = append(out, says)
		}
		return strings.Join(out, ", ")
	}
	tell := func(i int, told Told, err error) { p.Tell(p.Lookups()[i], told, err, at) }
	tell(0, Told{On: "acme/docs", Numbers: []Number{{Number: 50, State: "open"}, {Number: 51, Missing: true}}}, nil)
	tell(1, Told{On: "ada/cat", Numbers: []Number{{Number: 9, State: "merged"}}}, nil)
	if got := about(); got != "#50 open, #52, ada/cat#9 merged" {
		t.Errorf("got %s", got)
	}
	if n := p.About(Ref{Kind: RefIssue, Name: "acme/docs#50", In: "acme/docs"}); n.Says == nil || n.Says.State != "open" {
		t.Errorf("its page is not told how it stands: %+v", n)
	}

	// A failure keeps what was known, and takes what came with it.
	failed := errors.New("made up")
	tell(0, Told{Numbers: []Number{{Number: 52, State: "closed"}}}, failed)
	if got := about(); got != "#50 open, #52 closed, ada/cat#9 merged" {
		t.Errorf("after a failure: %s", got)
	}
	docs := &p.Repos[1]
	if docs.Name != "docs" || !errors.Is(docs.Numbers.Err, failed) || !docs.Numbers.At.Equal(at) {
		t.Errorf("the failure is not told: %+v", docs.Numbers)
	}

	// What nobody names any more is not asked about, and would get old. What is merged stays so.
	p.Mentions.Value = naming("/docs#52")
	p.Forget()
	if len(p.Repos[1].Numbers.Value) != 1 || len(p.Others) != 1 {
		t.Errorf("got %+v and %+v", p.Repos[1].Numbers.Value, p.Others)
	}
	p.Mentions.Value = nil
	if p.Forget(); p.Repos[1].Numbers.Err != nil {
		t.Error("nothing is asked, and it still says that it failed")
	}
}
