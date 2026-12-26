// Package github reads issues and pull requests, and downloads releases, through the gh command. It changes nothing on GitHub.
package github

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/breferrari/lens/internal/core"
)

const (
	patience = 12 * time.Second
	atOnce   = 6                      // how many gh run beside each other
	most     = 32_000_000             // bytes of one answer
	look     = 100 * time.Millisecond // how often Lens looks whether an answer has become too long
)

// Client opens issues and pull requests by their number, and lists the open pull requests of a repository. gh knows who the user is.
type Client struct {
	Command string        // "" means gh, wherever the PATH has it
	Env     []string      // nil means the environment of Lens
	Limit   time.Duration // for one question; 0 means 12 seconds, and 5 minutes for a download
	Code    string        // the folder with the user's projects

	Markdown func(text string) []core.Paragraph
	// Distinct leaves one folder for each repository, so that none is asked twice. nil asks for every folder.
	Distinct func(ctx context.Context, folders []string) []string
	// Lines gives a change its colours. nil leaves it plain.
	Lines func(ctx context.Context, name, text string) ([]core.Paragraph, string)
}

// place is where a number is looked for: a repository on GitHub, or a folder whose repository is meant.
type place struct{ repo, dir string }

func (p place) String() string { return cmp.Or(p.repo, filepath.Base(p.dir)) }

var (
	named      = regexp.MustCompile(`^(?:([\w.-]+(?:/[\w.-]+)?)\s*)?#(\d{1,9})$`)
	repository = regexp.MustCompile(`^https://[^/]+/([\w.-]+/[\w.-]+)/(?:pull|issues)/\d+$`)
	errSlow    = errors.New("GitHub did not answer in time")
)

// Open implements core.Opener for core.RefIssue and core.RefDiff. A name that says the repository means that one only. If it does not,
// Ref.In comes first, and then all the folders. If there is more than one by that number, it gives a list.
func (c Client) Open(parent context.Context, r core.Ref, folders []string) (core.Document, error) {
	if r.Kind == core.RefDiff {
		return c.diff(parent, r)
	}
	m := named.FindStringSubmatch(r.Name)
	if m == nil {
		return core.Document{}, fs.ErrNotExist
	}
	ctx, stop := context.WithTimeout(parent, cmp.Or(c.Limit, patience))
	defer stop()
	d, err := c.open(ctx, r, m[1], m[2], folders)
	if ctx.Err() != nil && err != nil {
		return core.Document{}, cmp.Or(parent.Err(), errSlow)
	}
	return d, err
}

func (c Client) open(ctx context.Context, r core.Ref, name, number string, folders []string) (core.Document, error) {
	project := c.project(name)
	switch {
	case strings.Contains(name, "/"):
		d, err := c.view(ctx, place{repo: name}, number)
		if errors.Is(err, fs.ErrNotExist) && project != "" {
			return c.view(ctx, place{dir: project}, number)
		}
		return d, err
	case project != "":
		return c.view(ctx, place{dir: project}, number)
	}

	if filepath.IsAbs(r.In) { // the pane that named it: another project has other things with this number
		if d, err := c.view(ctx, place{dir: r.In}, number); !errors.Is(err, errElsewhere) {
			return d, err
		}
		r.In = ""
	}
	repos := strings.Fields(r.In)
	var places []place
	switch len(repos) {
	case 0:
	case 1:
		if d, err := c.view(ctx, place{repo: repos[0]}, number); !errors.Is(err, fs.ErrNotExist) {
			return d, err
		}
	default: // a choice that was made up before
		for _, repo := range repos {
			places = append(places, place{repo: repo})
		}
		found, _, err := c.search(ctx, places, number)
		if err != nil { // the one that is missing now would look as if it were gone
			return core.Document{}, err
		}
		if len(found) == 0 {
			return core.Document{}, fs.ErrNotExist
		}
		return choice(r, found), nil
	}

	if c.Distinct != nil {
		folders = c.Distinct(ctx, folders)
	}
	for _, dir := range folders {
		if filepath.IsAbs(dir) {
			places = append(places, place{dir: dir})
		}
	}
	found, note, err := c.search(ctx, places, number)
	switch len(found) {
	case 0:
		return core.Document{}, cmp.Or(err, fs.ErrNotExist)
	case 1:
		found[0].Note = note
		return found[0], nil
	}
	for _, d := range found {
		repos = append(repos, d.Ref.In)
	}
	r.In = strings.Join(repos, " ")
	d := choice(r, found)
	d.Note = note
	return d, nil
}

// project is the folder of one of the user's projects, or "" if none has that name.
func (c Client) project(name string) string {
	if name == "" || c.Code == "" || !real(name) {
		return ""
	}
	dir := filepath.Join(c.Code, name)
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		return ""
	}
	return dir
}

// real says whether every part of a name can be one. The dots would lead to another folder.
func real(name string) bool {
	return !slices.ContainsFunc(strings.Split(name, "/"), func(s string) bool { return s == "." || s == ".." })
}

// Project says whether one of the user's projects has that name.
func (c Client) Project(name string) bool { return c.project(name) != "" }

func choice(r core.Ref, found []core.Document) core.Document {
	d := core.Document{Ref: r, Title: r.Name, Sub: "exists in several repos open here"}
	for _, f := range found {
		d.Items = append(d.Items, core.Item{Title: f.Title, Sub: f.Sub, Open: core.Ref{Kind: core.RefIssue, Name: f.Ref.Name}})
	}
	return d
}

// search asks in many places at once. It gives each thing once, in the order of the places. If some did not answer, note
// names one of them and err is its reason.
func (c Client) search(ctx context.Context, places []place, number string) (found []core.Document, note string, err error) {
	docs, errs := make([]core.Document, len(places)), make([]error, len(places))
	var all sync.WaitGroup
	turn := make(chan struct{}, atOnce)
	for i, p := range places {
		all.Go(func() {
			turn <- struct{}{}
			defer func() { <-turn }()
			docs[i], errs[i] = c.view(ctx, p, number)
		})
	}
	all.Wait()
	for i, d := range docs {
		switch {
		case errs[i] == nil:
			if !slices.ContainsFunc(found, func(f core.Document) bool { return f.Ref == d.Ref }) {
				found = append(found, d)
			}
		case !errors.Is(errs[i], fs.ErrNotExist) && err == nil:
			err = errs[i]
			note = core.Readable(places[i].String()) + " was left out: " + err.Error()
		}
	}
	return found, note, err
}

type (
	login struct{ Login string }
	// thing is an issue or a pull request, in the words of gh.
	thing struct {
		Number               int
		Title, State, Body   string
		URL                  string
		IsDraft              bool
		Head                 string `json:"headRefName"`
		Base                 string `json:"baseRefName"`
		Fork                 bool   `json:"isCrossRepository"`
		Merge                string `json:"mergeStateStatus"`
		Additions, Deletions int
		ChangedFiles         int
		CreatedAt            string
		Files                []struct {
			Path                 string
			Additions, Deletions int
		}
		Author   login
		Labels   []struct{ Name string }
		Checks   []check `json:"statusCheckRollup"`
		Comments []struct {
			Author    login
			CreatedAt string
			Body      string
		}
	}
	// check is a run of a workflow, which has a name and a conclusion, or a status from outside, with a context and a
	// state.
	check struct{ Name, WorkflowName, Status, Conclusion, StartedAt, CompletedAt, Context, State string }
)

const fields = "number,title,state,body,url,labels,comments,author"

// view reads one thing. A number is a pull request or an issue, and only the first question knows about checks.
func (c Client) view(ctx context.Context, at place, number string) (core.Document, error) {
	var t thing
	kind := "pull request"
	err := c.ask(ctx, at, &t, "pr", "view", number, "--json", fields+",statusCheckRollup,mergeStateStatus,additions,deletions,isDraft,files,changedFiles,createdAt,headRefName,baseRefName,isCrossRepository")
	if errors.Is(err, fs.ErrNotExist) {
		kind = "issue"
		err = c.ask(ctx, at, &t, "issue", "view", number, "--json", fields)
	}
	if err != nil {
		return core.Document{}, err
	}
	repo := t.repo()
	if repo == "" {
		return core.Document{}, errUnread
	}
	var pull *core.Pull
	var paper *core.Paper
	if kind == "pull request" {
		paper = t.paper(repo)
	}
	if kind == "pull request" && t.State == "OPEN" {
		pull = new(core.Pull)
		*pull = t.pull(repo)
	}
	text := c.text(t, kind == "pull request")
	if paper != nil {
		paper.Text = text[1:] // the page has the facts of the first line in other places
	}
	return core.Document{
		Ref:   ref(repo, t.Number),
		Title: fmt.Sprintf("#%d %s", t.Number, line(t.Title)),
		Sub:   repo + " " + kind,
		Pull:  pull,
		Paper: paper,
		Text:  text,
	}, nil
}

// text puts a thing together. Every part is read for itself, so that none can hide or change another.
func (c Client) text(t thing, pull bool) []core.Paragraph {
	bold := core.Style{Bold: true}
	state := line(t.State)
	if t.IsDraft {
		state = "DRAFT"
	}
	facts := []core.Span{{Text: state, Style: bold}, {Text: " · by " + who(t.Author)}}
	add := func(text string, st core.Style) {
		facts = append(facts, core.Span{Text: " · "}, core.Span{Text: text, Style: st})
	}
	if pull {
		add(fmt.Sprintf("+%d -%d", t.Additions, t.Deletions), core.Style{})
	}
	switch n := count(t.Checks); {
	case n.failing+n.cancelled > 0:
		add(n.String(), bold)
	case n.running > 0:
		add(n.String(), core.Style{})
	case n.all > 0:
		add("checks green", core.Style{})
	}
	for _, l := range t.Labels {
		add(line(l.Name), core.Style{})
	}
	out := []core.Paragraph{{Spans: facts}}
	out = append(out, c.Markdown("\n"+t.Body)...)
	for _, m := range t.Comments {
		head := who(m.Author)
		if at, err := time.Parse(time.RFC3339, m.CreatedAt); err == nil {
			head += " · " + at.Format(time.DateOnly)
		}
		out = append(out, c.Markdown("\n# "+head+"\n"+m.Body)...)
	}
	return out
}

// line makes one line of a text from outside.
func line(s string) string { return strings.ReplaceAll(core.Readable(s), "\n", " ") }

func who(l login) string { return cmp.Or(line(l.Login), "?") }

var (
	bad   = regexp.MustCompile(`FAIL|ERROR|TIMED|ACTION_REQ`)
	done  = regexp.MustCompile(`SUCCESS|FAIL|ERROR`)
	waits = regexp.MustCompile(`^(QUEUED|WAITING|PENDING|REQUESTED)$`)
)

// tally counts the checks that are not green.
type tally struct {
	failing, cancelled, running, all int
	first                            string    // the name of one that failed, or else was cancelled
	since                            time.Time // when the oldest that still runs began
}

// newest leaves out each check that ran again later.
func newest(list []check) (out []check) {
	latest := map[string]check{}
	var order []string
	for _, c := range list {
		k := c.WorkflowName + "/" + cmp.Or(c.Name, c.Context)
		old, ok := latest[k]
		if !ok {
			order = append(order, k)
		}
		if !ok || c.StartedAt >= old.StartedAt {
			latest[k] = c
		}
	}
	for _, k := range order {
		out = append(out, latest[k])
	}
	return out
}

func (c check) name() string { return line(cmp.Or(c.Name, c.Context)) }

func runs(list []check) (out []core.Run) {
	for _, c := range newest(list) {
		out = append(out, core.Run{Name: c.name(), Flow: line(c.WorkflowName), How: c.going(), Began: clock(c.StartedAt), Ended: clock(c.CompletedAt)})
	}
	return out
}

func (c check) going() core.Going {
	switch {
	case bad.MatchString(cmp.Or(c.Conclusion, c.State)):
		return core.Broken
	case c.Conclusion == "CANCELLED", c.Conclusion == "STALE": // GitHub itself gave up on a stale one
		return core.GivenUp
	case c.Conclusion == "SKIPPED":
		return core.Skipped
	case c.Conclusion == "" && (waits.MatchString(c.Status) || c.State == "EXPECTED"):
		return core.Waits
	case c.Conclusion == "" && !done.MatchString(c.State): // also a status from outside that is PENDING, which does not say more
		return core.Runs
	}
	return core.Passed
}

// clock reads a time of GitHub. What has not happened yet has the year 1, which is zero, or nothing.
func clock(s string) time.Time {
	at, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}
	}
	return at
}

func count(list []check) (n tally) {
	list = newest(list)
	n.all = len(list)
	cancelled := ""
	for _, c := range list {
		name := c.name()
		switch c.going() {
		case core.Broken:
			n.failing++
			n.first = cmp.Or(n.first, name)
		case core.GivenUp:
			n.cancelled++
			cancelled = cmp.Or(cancelled, name)
		case core.Runs, core.Waits:
			n.running++
			if at := clock(c.StartedAt); !at.IsZero() && (n.since.IsZero() || at.Before(n.since)) {
				n.since = at
			}
		}
	}
	n.first = cmp.Or(n.first, cancelled)
	return n
}

// String names what is not green, or nothing.
func (n tally) String() string {
	var out []string
	for _, x := range []struct {
		n    int
		what string
	}{{n.failing, "failing"}, {n.cancelled, "cancelled"}, {n.running, "running"}} {
		switch {
		case x.n == 0:
		case len(out) > 0:
			out = append(out, fmt.Sprintf("%d %s", x.n, x.what))
		case x.n == 1:
			out = append(out, "1 check "+x.what)
		default:
			out = append(out, fmt.Sprintf("%d checks %s", x.n, x.what))
		}
	}
	return strings.Join(out, ", ")
}

// stands says what can be done with an open pull request, and the same in words.
func (t thing) stands() (core.Stage, string) {
	n := count(t.Checks)
	switch {
	case t.IsDraft && t.Merge == "DIRTY":
		return core.Draft, "draft, has conflicts"
	case t.IsDraft:
		return core.Draft, "draft"
	case t.Merge == "DIRTY":
		return core.Conflicts, "has conflicts"
	case t.Merge == "CLEAN", t.Merge == "HAS_HOOKS": // the second one only on a server of one's own
		if said := n.String(); said != "" {
			return core.Ready, "can be merged, " + said
		}
		return core.Ready, "can be merged"
	case n.failing+n.cancelled > 0:
		return core.Failing, n.String()
	case n.running > 0:
		return core.Running, n.String()
	case t.Merge == "UNKNOWN":
		return core.Unsettled, "GitHub is still checking it"
	case t.Merge == "BEHIND":
		return core.Behind, "behind its base branch"
	case t.Merge == "UNSTABLE":
		return core.Failing, "a check did not pass"
	}
	return core.Blocked, "blocked by the repository rules"
}

// Pulls lists the open pull requests of a repository. One that has nothing to do with GitHub has none.
func (c Client) Pulls(parent context.Context, r core.Repo) ([]core.Pull, error) {
	if len(r.Folders) == 0 {
		return nil, errors.New("its folder is not known")
	}
	ctx, stop := context.WithTimeout(parent, cmp.Or(c.Limit, patience))
	defer stop()
	var list []thing
	err := c.ask(ctx, place{dir: r.Folders[0]}, &list, "pr", "list", "--limit", "30", "--json", "number,title,url,isDraft,mergeStateStatus,statusCheckRollup,headRefName,baseRefName,isCrossRepository")
	switch {
	case err != nil && ctx.Err() != nil:
		return nil, cmp.Or(parent.Err(), errSlow)
	case errors.Is(err, errElsewhere):
		return nil, nil
	case errors.Is(err, fs.ErrNotExist): // gone, or somebody else is signed in: that is not the same as none
		return nil, errHidden
	case err != nil:
		return nil, err
	}
	out := []core.Pull{}
	for _, t := range list {
		repo := t.repo()
		if repo == "" {
			return nil, errUnread
		}
		out = append(out, t.pull(repo))
	}
	return out, nil
}

func (t thing) pull(repo string) core.Pull {
	q := core.Pull{Ref: ref(repo, t.Number), Number: t.Number, Title: line(t.Title)}
	q.Stage, q.State = t.stands()
	n := count(t.Checks)
	q.Checks, q.Done = n.all, n.all-n.running
	q.Failing, q.Cancelled, q.Failed, q.Since = n.failing, n.cancelled, n.first, n.since
	q.Conflicts, q.Runs = t.Merge == "DIRTY", runs(t.Checks)
	if !t.Fork || t.Head != t.Base { // the main branch of a fork is not the one here
		q.Branch = core.Readable(t.Head)
	}
	return q
}

// paper is what its page shows beside the text.
func (t thing) paper(repo string) *core.Paper {
	p := &core.Paper{
		State: line(t.State), Repo: repo, Number: t.Number, Title: line(t.Title), Author: who(t.Author), Made: clock(t.CreatedAt),
		Branch: line(t.Head), Base: line(t.Base), URL: t.URL, Behind: t.Merge == "BEHIND",
		AllFiles: max(t.ChangedFiles, len(t.Files)), Added: t.Additions, Removed: t.Deletions,
	}
	if t.IsDraft && t.State == "OPEN" {
		p.State = "DRAFT"
	}
	for _, l := range t.Labels {
		p.Labels = append(p.Labels, line(l.Name))
	}
	p.Checks = runs(t.Checks)
	for _, f := range t.Files {
		p.Files = append(p.Files, core.File{Path: line(f.Path), Added: f.Additions, Removed: f.Deletions})
	}
	return p
}

// repo is the repository in the address of a thing, or "".
func (t thing) repo() string {
	if m := repository.FindStringSubmatch(t.URL); m != nil {
		return m[1]
	}
	return ""
}

func ref(repo string, number int) core.Ref {
	return core.Ref{Kind: core.RefIssue, Name: fmt.Sprintf("%s#%d", repo, number), In: repo}
}

var errUnread = errors.New("GitHub's answer could not be read")

// ask runs gh and reads its answer into a value. Whatever is not there is fs.ErrNotExist, and nothing else is.
func (c Client) ask(ctx context.Context, at place, into any, args ...string) error {
	said, err := c.run(ctx, at, args...)
	if err != nil {
		return err
	}
	if json.Unmarshal(said, into) != nil { // what is wrong with it helps nobody who reads a screen
		return errUnread
	}
	return nil
}

func (c Client) run(ctx context.Context, at place, args ...string) ([]byte, error) {
	if at.repo != "" {
		args = append(args, "--repo="+at.repo) // in one piece, so that a name cannot become an option
	}
	x := exec.CommandContext(ctx, cmp.Or(c.Command, "gh"), args...)
	x.Dir = at.dir
	env := c.Env
	if env == nil {
		env = os.Environ()
	}
	// The folder decides which repository is meant, not a setting. Its words are compared, so they have to be English and
	// without colours. It must not ask the user.
	x.Env = slices.Concat(env, []string{"GH_REPO=", "LC_ALL=C", "GH_FORCE_TTY=", "CLICOLOR_FORCE=", "NO_COLOR=1", "GH_PROMPT_DISABLED=1", "GH_NO_UPDATE_NOTIFIER=1"}) // never append: several run at once
	out, errs, err := whole(x)
	switch e, ended := errors.AsType[*exec.ExitError](err); {
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case len(out) > most:
		return nil, errors.New("GitHub's answer is too long")
	case errors.Is(err, exec.ErrNotFound):
		return nil, errors.New("gh is not installed")
	case ended:
		return out, reason(e.ExitCode(), string(errs)) // one answer to several questions can have some of them
	case err != nil:
		return nil, fmt.Errorf("run gh: %v", err) // not wrapped: a missing folder is not a missing issue
	}
	return out, nil
}

// whole runs a program and gives all that it wrote, and its errors. The program writes into files and not to Lens: so
// nothing has to be read while it runs, and when it has ended, what it wrote is whole. Read through a pipe, an answer was
// cut when Lens did not get its turn in time on a busy machine, and a child that kept the output open held Lens up.
// The files have no name any more when the program starts, so nothing of an answer stays, however Lens ends. A program
// that writes without end is stopped when it has written too much.
func whole(x *exec.Cmd) (out, errs []byte, err error) {
	var files [2]*os.File
	for i := range files {
		f, err := os.CreateTemp("", "lens-") // for this user only
		if err != nil {
			return nil, nil, err
		}
		defer func() { _ = f.Close() }() // it was only read
		if err := os.Remove(f.Name()); err != nil {
			return nil, nil, err
		}
		files[i] = f
	}
	x.Stdout, x.Stderr = files[0], files[1]
	if err := x.Start(); err != nil {
		return nil, nil, err
	}
	ended := make(chan struct{})
	go func() {
		for {
			select {
			case <-ended:
				return
			case <-time.After(look):
				for _, f := range files {
					if at, err := f.Stat(); err == nil && at.Size() > most {
						_ = x.Process.Kill() // it may have ended just now
						return
					}
				}
			}
		}
	}()
	err = x.Wait()
	close(ended)
	read := func(f *os.File) []byte {
		b, failed := io.ReadAll(io.NewSectionReader(f, 0, most+1))
		err = cmp.Or(err, failed)
		return b
	}
	return read(files[0]), read(files[1]), err
}

// absent is how gh says that something is not there, or that a folder has nothing on GitHub. It has no codes for this.
var (
	absent    = regexp.MustCompile(`Could not resolve to an? |has disabled issues`)
	elsewhere = regexp.MustCompile(`no git remotes found|none of the git remotes configured|not a git repository`)
)

// errElsewhere is a kind of fs.ErrNotExist: the folder has nothing to do with GitHub.
var errElsewhere = fmt.Errorf("not on GitHub: %w", fs.ErrNotExist)

const signedOut = 4 // the exit code of gh when nobody is signed in

func reason(code int, said string) error {
	first, _, _ := strings.Cut(strings.TrimSpace(core.Readable(said)), "\n")
	switch {
	case elsewhere.MatchString(said):
		return errElsewhere
	case absent.MatchString(said):
		return fs.ErrNotExist
	case code == signedOut:
		return errors.New("gh is not signed in to GitHub")
	case first == "":
		return errors.New("GitHub did not answer")
	}
	return errors.New("GitHub did not answer: " + first)
}
