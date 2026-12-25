package github

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

var fullName = regexp.MustCompile(`^[\w.-]+/[\w.-]+$`)

var errHidden = errors.New("GitHub does not show this repository to you")

// told is GitHub's answer about several numbers. It answers for each one by itself, and says in errors why one is null.
type told struct {
	Data struct{ Repository map[string]json.RawMessage }
	// Errors have a path, such as repository and n42.
	Errors []struct {
		Type, Message string
		Path          []any
	}
}

// Numbers asks one question for all these numbers of a repository, and sends nothing but them and its name. What GitHub
// did not answer for is not among them, and then there is an error too. A repository that has nothing to do with GitHub,
// or that a pane only names and nobody knows, has nothing to say.
func (c Client) Numbers(parent context.Context, r core.Repo, numbers []int) (core.Told, error) {
	owner, name, full := strings.Cut(r.Name, "/")
	var at place
	args := []string{"api", "graphql"}
	switch {
	case len(numbers) == 0:
		return core.Told{}, nil
	case r.Dir != "" && len(r.Folders) == 0:
		return core.Told{}, errors.New("its folder is not known")
	case r.Dir != "":
		at.dir = r.Folders[0]
	case full:
		args = append(args, "-f", "owner="+owner, "-f", "name="+name)
	default:
		if at.dir = c.project(r.Name); at.dir == "" {
			return core.Told{}, nil
		}
	}
	if at.dir != "" { // gh puts in what the folder belongs to
		args = append(args, "-F", "owner={owner}", "-F", "name={repo}")
	}
	var q strings.Builder
	q.WriteString("query=query($owner:String!,$name:String!){repository(owner:$owner,name:$name){nameWithOwner")
	for _, n := range numbers {
		fmt.Fprintf(&q, " n%d:issueOrPullRequest(number:%[1]d){...on PullRequest{title state} ...on Issue{title state}}", n)
	}
	q.WriteString("}}")

	ctx, stop := context.WithTimeout(parent, cmp.Or(c.Limit, patience))
	defer stop()
	said, err := c.run(ctx, at, append(args, "-f", q.String())...)
	switch {
	case err != nil && ctx.Err() != nil:
		return core.Told{}, cmp.Or(parent.Err(), errSlow)
	case errors.Is(err, errElsewhere):
		return core.Told{}, nil
	}
	var t told // gh fails if one number is not there, and the answer has the others
	if json.Unmarshal(said, &t) != nil || t.Data.Repository == nil && len(t.Errors) == 0 {
		return core.Told{}, cmp.Or(err, errUnread)
	}
	list, err := t.numbers(numbers)
	if errors.Is(err, fs.ErrNotExist) {
		if err = errHidden; r.Dir == "" { // it may be only two words with a stroke between them
			err = nil
		}
	}
	return list, err
}

func (t told) numbers(numbers []int) (out core.Told, err error) {
	missing := map[string]bool{}
	for _, e := range t.Errors {
		switch gone := e.Type == "NOT_FOUND"; {
		case gone && len(e.Path) == 2:
			missing[fmt.Sprint(e.Path[1])] = true
		case gone && len(e.Path) == 1:
			return out, fs.ErrNotExist
		default:
			err = cmp.Or(err, errors.New("GitHub did not answer: "+line(e.Message)))
		}
	}
	if t.Data.Repository == nil {
		return out, cmp.Or(err, errUnread)
	}
	if json.Unmarshal(t.Data.Repository["nameWithOwner"], &out.On) != nil || !fullName.MatchString(out.On) {
		return core.Told{}, errUnread
	}
	for _, n := range slices.Sorted(slices.Values(numbers)) {
		key := fmt.Sprintf("n%d", n)
		var x struct{ Title, State string }
		switch {
		case json.Unmarshal(t.Data.Repository[key], &x) == nil && x.State != "":
			out.Numbers = append(out.Numbers, core.Number{Ref: ref(out.On, n), Number: n, Title: line(x.Title), State: strings.ToLower(line(x.State))})
		case missing[key]:
			out.Numbers = append(out.Numbers, core.Number{Number: n, Missing: true})
		default:
			err = cmp.Or(err, fmt.Errorf("GitHub did not answer for #%d", n))
		}
	}
	return out, err
}
