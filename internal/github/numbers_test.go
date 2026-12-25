package github

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

func said(t core.Told, err error) string {
	out := []string{t.On}
	for _, n := range t.Numbers {
		switch {
		case n.Missing:
			out = append(out, fmt.Sprintf("%d is not there", n.Number))
		default:
			out = append(out, fmt.Sprintf("%s %q %s", n.Ref.Name, n.Title, n.State))
		}
	}
	if err != nil {
		out = append(out, "but "+err.Error())
	}
	return strings.Join(out, "; ")
}

func TestOneQuestionForAllNumbersOfARepository(t *testing.T) {
	t.Parallel()
	s := made(t)
	shop := core.Repo{Dir: "/a/.git", Name: "shop-api", Folders: s.in("shop-api")}
	all := `acme/shop-api; acme/shop-api#36 "feat: count a parcel once" merged; acme/shop-api#39 "The cart is empty after signing in" open; acme/shop-api#42 "fix: keep the cart after signing in" open; 99 is not there`
	for name, r := range map[string]core.Repo{"of a folder": shop, "that is only named": {Name: "acme/shop-api"}, "of a project": {Name: "shop-api"}} {
		if got := said(s.Numbers(t.Context(), r, []int{36, 39, 42, 99})); got != all {
			t.Errorf("a repository %s:\ngot  %s\nwant %s", name, got, all)
		}
		asked := s.asked()
		if len(asked) != 1 {
			t.Fatalf("it asked %d times: %q", len(asked), asked)
		}
		// Nothing but the repository and the numbers is in the question.
		_, question, _ := strings.Cut(asked[0], ": ")
		for _, known := range []string{"api graphql", "query=", "owner=acme", "name=shop-api", "owner={owner}", "name={repo}"} {
			question = strings.Replace(question, known, "", 1)
		}
		if strings.Contains(question, "shop") || strings.Contains(question, "/") || !strings.Contains(question, "number:99") {
			t.Errorf("it sent %s", question)
		}
	}
	for name, c := range map[string]struct {
		repo core.Repo
		want string
	}{
		"nobody knows it":     {core.Repo{Name: "acme/nothing"}, ""},
		"not a repository":    {core.Repo{Name: "nothing"}, ""},
		"not on GitHub":       {core.Repo{Dir: "/b", Folders: []string{t.TempDir()}}, ""},
		"its folder is gone":  {core.Repo{Dir: "/b"}, "; but its folder is not known"},
		"none is asked about": {shop, ""},
	} {
		numbers := []int{42}
		if name == "none is asked about" {
			numbers = nil
		}
		if got := said(s.Numbers(t.Context(), c.repo, numbers)); got != c.want {
			t.Errorf("%s: got %s, want %s", name, got, c.want)
		}
	}
}

// Invariant 8: only what GitHub says is not there is not there.
func TestInvariant8AnAnswerWithHolesKeepsTheRest(t *testing.T) {
	t.Parallel()
	s := made(t)
	const (
		pull    = `"n42":{"__typename":"PullRequest","number":42,"title":"one\u001b[31m\ntwo","state":"MERGED"}`
		missing = `{"type":"NOT_FOUND","path":["repository","n99"],"message":"Could not resolve to an issue or pull request with the number of 99."}`
		refused = `{"type":"FORBIDDEN","path":["repository","n7"],"message":"not\nfor you"}`
	)
	repo := func(things string) string { return `{"repository":{"nameWithOwner":"acme/shop",` + things + `}}` }
	for name, c := range map[string]struct{ out, errs, want string }{
		"one is missing":    {`{"data":` + repo(pull+`,"n99":null`) + `,"errors":[` + missing + `]}`, "gh: Could not resolve to an issue", `acme/shop; acme/shop#42 "one two" merged; 99 is not there`},
		"one is refused":    {`{"data":` + repo(pull+`,"n7":null`) + `,"errors":[` + refused + `]}`, "gh: no", `acme/shop; acme/shop#42 "one two" merged; but GitHub did not answer: not for you`},
		"one has no reason": {`{"data":` + repo(pull+`,"n7":null`) + `}`, "", `acme/shop; acme/shop#42 "one two" merged; but GitHub did not answer for #7`},
		"nothing at all":    {`{"data":null,"errors":[{"type":"RATE_LIMITED","message":"too much"}]}`, "gh: too much", `; but GitHub did not answer: too much`},
		"no repository":     {`{"data":{"repository":null},"errors":[{"type":"NOT_FOUND","path":["repository"],"message":"no"}]}`, "gh: no", `; but GitHub does not show this repository to you`},
		"a strange name":    {`{"data":{"repository":{"nameWithOwner":"a b"}}}`, "", `; but GitHub's answer could not be read`},
		"no JSON":           {`<html>`, "", `; but GitHub's answer could not be read`},
		"no network":        {``, "error connecting to api.github.com", `; but GitHub did not answer: error connecting to api.github.com`},
	} {
		code := "0"
		if c.errs != "" {
			code = "1"
		}
		s.Command = s.script("cat <<'END'\n" + c.out + "\nEND\necho '" + c.errs + "' >&2; exit " + code)
		numbers := []int{42}
		for n, sign := range map[int]string{7: `"n7"`, 99: `"n99"`} {
			if strings.Contains(c.out, sign) {
				numbers = append(numbers, n)
			}
		}
		if got := said(s.Numbers(t.Context(), core.Repo{Dir: "/a", Folders: []string{t.TempDir()}}, numbers)); got != c.want {
			t.Errorf("%s:\ngot  %s\nwant %s", name, got, c.want)
		}
	}
	s.Command, s.Limit = s.script("sleep 5"), 50*time.Millisecond
	if _, err := s.Numbers(t.Context(), core.Repo{Name: "acme/shop"}, []int{1}); !errors.Is(err, errSlow) {
		t.Errorf("one that is silent: %v", err)
	}
}
