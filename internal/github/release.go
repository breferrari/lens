package github

import (
	"cmp"
	"context"
	"errors"
	"io/fs"
	"strings"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// Newest gives the newest release of a repository on github.com, or an empty one if it has none. GitHub leaves out drafts
// and those that are marked as not finished.
func (c Client) Newest(parent context.Context, repo string) (core.Release, error) {
	owner, name, _ := strings.Cut(repo, "/")
	ctx, stop := context.WithTimeout(parent, cmp.Or(c.Limit, patience))
	defer stop()
	var said struct {
		Data struct {
			Repository map[string]*struct {
				Tag    string                            `json:"tagName"`
				Commit struct{ CommittedDate time.Time } `json:"tagCommit"`
			}
		}
	}
	err := c.ask(ctx, place{}, &said, "api", "graphql", "--hostname", "github.com", "-f", "owner="+owner, "-f", "name="+name,
		"-f", "query=query($owner:String!,$name:String!){repository(owner:$owner,name:$name){latestRelease{tagName tagCommit{committedDate}}}}")
	switch {
	case err != nil && ctx.Err() != nil:
		return core.Release{}, cmp.Or(parent.Err(), errSlow)
	case errors.Is(err, fs.ErrNotExist):
		return core.Release{}, errHidden
	case err != nil:
		return core.Release{}, err
	}
	r, there := said.Data.Repository["latestRelease"]
	switch {
	case !there:
		return core.Release{}, errUnread
	case r == nil:
		return core.Release{}, nil
	case r.Tag == "" || r.Commit.CommittedDate.IsZero():
		return core.Release{}, errUnread
	}
	return core.Release{Version: line(r.Tag), Made: r.Commit.CommittedDate}, nil
}

const patienceForFiles = 5 * time.Minute // a build has several megabytes, and a phone's network can be slow

// Download puts the files of a release with these names into a folder. If the release has only some of them, it brings
// those and does not fail. It asks github.com, like Newest, and checks nothing.
func (c Client) Download(parent context.Context, repo, version, dir string, names []string) error {
	ctx, stop := context.WithTimeout(parent, cmp.Or(c.Limit, patienceForFiles))
	defer stop()
	args := []string{"release", "download", version, "--dir", dir}
	for _, n := range names {
		args = append(args, "--pattern", n)
	}
	if _, err := c.run(ctx, place{repo: "github.com/" + repo}, args...); err != nil {
		if ctx.Err() != nil {
			return cmp.Or(parent.Err(), errSlow)
		}
		return err
	}
	return nil
}
