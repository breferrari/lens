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

var wholeID = regexp.MustCompile(`^[0-9a-f]{40,64}$`)

// Numbers asks one question for all these numbers and commits of a repository, and sends nothing but them and its name. What GitHub
// did not answer for is not among them, and then there is an error too. A repository that has nothing to do with GitHub,
// or that a pane only names and nobody knows, has nothing to say.
func (c Client) Numbers(parent context.Context, about core.Lookup) (core.Told, error) {
	r, numbers := about.Repo, about.Numbers
	commits := slices.DeleteFunc(slices.Clone(about.Commits), func(h string) bool { return !wholeID.MatchString(h) })
	owner, name, full := strings.Cut(r.Name, "/")
	var at place
	args := []string{"api", "graphql"}
	switch {
	case len(numbers)+len(commits) == 0:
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
		fmt.Fprintf(&q, " n%d:issueOrPullRequest(number:%[1]d){__typename ...on PullRequest{title state} ...on Issue{title state}}", n)
	}
	for i, h := range commits { // those of an open pull request, and those of a merged one with the commit that merged it
		fmt.Fprintf(&q, " c%d:object(oid:\"%s\"){...on Commit{associatedPullRequests(first:5){nodes{number title state headRefOid baseRepository{nameWithOwner}}}}}", i, h)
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
	list, err := t.numbers(numbers, commits)
	if errors.Is(err, fs.ErrNotExist) {
		if err = errHidden; r.Dir == "" { // it may be only two words with a stroke between them
			err = nil
		}
	}
	return list, err
}

func (t told) numbers(numbers []int, commits []string) (out core.Told, err error) {
	missing, refused := map[string]bool{}, map[string]bool{}
	for _, e := range t.Errors {
		switch gone := e.Type == "NOT_FOUND"; {
		case gone && len(e.Path) == 2:
			missing[fmt.Sprint(e.Path[1])] = true
		case gone && len(e.Path) == 1:
			return out, fs.ErrNotExist
		default:
			if len(e.Path) > 1 { // perhaps only something in it, and then the rest looks like an answer
				refused[fmt.Sprint(e.Path[1])] = true
			}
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
		var x struct {
			Title, State string
			Type         string `json:"__typename"`
		}
		switch {
		case json.Unmarshal(t.Data.Repository[key], &x) == nil && x.State != "":
			out.Numbers = append(out.Numbers, core.Number{Ref: ref(out.On, n), Number: n, Title: line(x.Title), State: strings.ToLower(line(x.State)), Pull: x.Type == "PullRequest"})
		case missing[key]:
			out.Numbers = append(out.Numbers, core.Number{Number: n, Missing: true})
		default:
			err = cmp.Or(err, fmt.Errorf("GitHub did not answer for #%d", n))
		}
	}
	for i, h := range commits {
		key := fmt.Sprintf("c%d", i)
		said, there := t.Data.Repository[key]
		var x *owned
		if !there || refused[key] || json.Unmarshal(said, &x) != nil || x == nil && err != nil && !missing[key] {
			err = cmp.Or(err, errors.New("GitHub did not answer for a commit"))
			continue
		}
		if out.Of == nil {
			out.Of = map[string]core.Number{}
		}
		out.Of[h] = x.pull(out.On, h) // GitHub does not know a commit that is only here, and then there is none
	}
	return out, err
}

// owned is the pull requests that a commit belongs to.
type owned struct {
	Pulls struct {
		Nodes []struct {
			Number int
			Title  string
			State  string
			Head   string                         `json:"headRefOid"`
			Base   struct{ NameWithOwner string } `json:"baseRepository"`
		}
	} `json:"associatedPullRequests"`
}

// pull is the one of them that is meant, or none: the one that was merged, or else the one of which the commit is the head,
// or else the first. Another repository can have one with the same commit.
func (x *owned) pull(on, hash string) (out core.Number) {
	if x == nil {
		return out
	}
	best := 0
	for _, q := range x.Pulls.Nodes {
		rank := 1
		switch {
		case !strings.EqualFold(q.Base.NameWithOwner, on):
			continue
		case q.State == "MERGED":
			rank = 3
		case q.Head == hash:
			rank = 2
		}
		if rank > best {
			best = rank
			out = core.Number{Ref: ref(on, q.Number), Number: q.Number, Title: line(q.Title), State: strings.ToLower(line(q.State)), Pull: true}
		}
	}
	return out
}
