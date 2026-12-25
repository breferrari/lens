package github

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

const pastFields = "nodes{number state url headRefOid}"

// Past gives the merged and closed pull requests of the branches that are not in use any more, the newest of each first.
// It is one question for all of them. A repository that has nothing to do with GitHub has none.
func (c Client) Past(parent context.Context, r core.Repo) ([]core.Past, error) {
	branches := r.Finished()
	if len(branches) == 0 {
		return nil, nil
	}
	if len(r.Folders) == 0 {
		return nil, errors.New("its folder is not known")
	}
	ctx, stop := context.WithTimeout(parent, cmp.Or(c.Limit, patience))
	defer stop()
	args := []string{"api", "graphql", "-F", "owner={owner}", "-F", "name={repo}"} // gh knows both by the folder
	var takes, asks strings.Builder
	for i, b := range branches {
		args = append(args, "-f", fmt.Sprintf("b%d=%s", i, b))
		fmt.Fprintf(&takes, ",$b%d:String!", i)
		fmt.Fprintf(&asks, " b%[1]d:pullRequests(headRefName:$b%[1]d,states:[MERGED,CLOSED],first:5,orderBy:{field:CREATED_AT,direction:DESC}){%[2]s}", i, pastFields)
	}
	args = append(args, "-f", "query=query($owner:String!,$name:String!"+takes.String()+"){repository(owner:$owner,name:$name){"+asks.String()+"}}")
	var said struct {
		Data struct {
			Repository map[string]struct {
				Nodes []struct {
					thing
					Head string `json:"headRefOid"`
				}
			}
		}
	}
	err := c.ask(ctx, place{dir: r.Folders[0]}, &said, args...)
	switch {
	case err != nil && ctx.Err() != nil:
		return nil, cmp.Or(parent.Err(), errSlow)
	case errors.Is(err, errElsewhere):
		return nil, nil
	case errors.Is(err, fs.ErrNotExist):
		return nil, errors.New("GitHub does not show this repository to you")
	case err != nil:
		return nil, err
	}
	out := []core.Past{}
	for i, b := range branches {
		list, there := said.Data.Repository[fmt.Sprintf("b%d", i)]
		if !there {
			return nil, errUnread
		}
		for _, q := range list.Nodes {
			repo := q.repo()
			if repo == "" {
				return nil, errUnread
			}
			out = append(out, core.Past{Ref: ref(repo, q.Number), Number: q.Number, Merged: q.State == "MERGED", Branch: b, Head: q.Head})
		}
	}
	return out, nil
}
