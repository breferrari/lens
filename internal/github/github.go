// Package github reads issues and pull requests through the gh command. It changes nothing on GitHub.
package github

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
	atOnce   = 6          // how many gh run beside each other
	most     = 32_000_000 // bytes of one answer
)

// Client opens issues and pull requests by their number. gh knows who the user is.
type Client struct {
	Command string        // "" means gh, wherever the PATH has it
	Env     []string      // nil means the environment of Lens
	Limit   time.Duration // for opening one thing; 0 means 12 seconds
	Code    string        // the folder with the user's projects

	Markdown func(text string) []core.Paragraph
	// Distinct leaves one folder for each repository, so that none is asked twice. nil asks for every folder.
	Distinct func(ctx context.Context, folders []string) []string
}

// place is where a number is looked for: a repository on GitHub, or a folder whose repository is meant.
type place struct{ repo, dir string }

func (p place) String() string { return cmp.Or(p.repo, filepath.Base(p.dir)) }

var (
	named      = regexp.MustCompile(`^(?:([\w.-]+(?:/[\w.-]+)?)\s*)?#(\d{1,9})$`)
	repository = regexp.MustCompile(`^https://[^/]+/([\w.-]+/[\w.-]+)/(?:pull|issues)/\d+$`)
	errSlow    = errors.New("GitHub did not answer in time")
)

// Open implements core.Opener for core.RefIssue. A name that says the repository means that one only. If it does not,
// Ref.In comes first, and then all the folders. If there is more than one by that number, it gives a list.
func (c Client) Open(parent context.Context, r core.Ref, folders []string) (core.Document, error) {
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
		Additions, Deletions int
		Author               login
		Labels               []struct{ Name string }
		Checks               []check `json:"statusCheckRollup"`
		Comments             []struct {
			Author    login
			CreatedAt string
			Body      string
		}
	}
	// check is a run of a workflow, which has a name and a conclusion, or a status from outside, with a context and a
	// state.
	check struct{ Name, WorkflowName, Conclusion, StartedAt, Context, State string }
)

const fields = "number,title,state,body,url,labels,comments,author"

// view reads one thing. A number is a pull request or an issue, and only the first question knows about checks.
func (c Client) view(ctx context.Context, at place, number string) (core.Document, error) {
	var t thing
	kind := "pull request"
	err := c.ask(ctx, at, &t, "pr", "view", number, "--json", fields+",statusCheckRollup,additions,deletions,isDraft")
	if errors.Is(err, fs.ErrNotExist) {
		kind = "issue"
		err = c.ask(ctx, at, &t, "issue", "view", number, "--json", fields)
	}
	if err != nil {
		return core.Document{}, err
	}
	m := repository.FindStringSubmatch(t.URL)
	if m == nil {
		return core.Document{}, errUnread
	}
	return core.Document{
		Ref:   core.Ref{Kind: core.RefIssue, Name: fmt.Sprintf("%s#%d", m[1], t.Number), In: m[1]},
		Title: fmt.Sprintf("#%d %s", t.Number, line(t.Title)),
		Sub:   m[1] + " " + kind,
		Text:  c.text(t, kind == "pull request"),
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
	if said := inWords(t.Checks); strings.HasSuffix(said, "failing") {
		add(said, bold)
	} else if said != "" {
		add(said, core.Style{})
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
	bad  = regexp.MustCompile(`FAIL|ERROR|TIMED|ACTION_REQ`)
	done = regexp.MustCompile(`SUCCESS|FAIL|ERROR`)
)

// inWords says how the checks stand, or "" if there are none.
func inWords(list []check) string {
	latest := map[string]check{} // a run replaces the one before it
	for _, c := range list {
		k := c.WorkflowName + "/" + cmp.Or(c.Name, c.Context)
		if old, ok := latest[k]; !ok || c.StartedAt >= old.StartedAt {
			latest[k] = c
		}
	}
	failing, running := 0, 0
	for _, c := range latest {
		switch {
		case bad.MatchString(cmp.Or(c.Conclusion, c.State)):
			failing++
		case c.Conclusion == "" && !done.MatchString(c.State):
			running++
		}
	}
	count := func(n int, what string) string {
		if n == 1 {
			return "1 check " + what
		}
		return fmt.Sprintf("%d checks %s", n, what)
	}
	switch {
	case failing > 0:
		return count(failing, "failing")
	case running > 0:
		return count(running, "running")
	case len(latest) > 0:
		return "checks green"
	}
	return ""
}

var errUnread = errors.New("GitHub's answer could not be read")

// ask runs gh and reads its answer into a value. Whatever is not there is fs.ErrNotExist, and nothing else is.
func (c Client) ask(ctx context.Context, at place, into any, args ...string) error {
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
	x.WaitDelay = time.Second
	var out answer
	var errs bytes.Buffer
	x.Stdout, x.Stderr = &out, &errs
	err := x.Run()
	switch e, ended := errors.AsType[*exec.ExitError](err); {
	case ctx.Err() != nil:
		return ctx.Err()
	case out.full:
		return errors.New("GitHub's answer is too long")
	case errors.Is(err, exec.ErrNotFound):
		return errors.New("gh is not installed")
	case ended:
		return reason(e.ExitCode(), errs.String())
	case err != nil:
		return fmt.Errorf("run gh: %v", err) // not wrapped: a missing folder is not a missing issue
	}
	if json.Unmarshal(out.b.Bytes(), into) != nil { // what is wrong with it helps nobody who reads a screen
		return errUnread
	}
	return nil
}

// absent is how gh says that something is not there, or that a folder has nothing on GitHub. It has no codes for this.
var absent = regexp.MustCompile(`Could not resolve to an? |no git remotes found|none of the git remotes configured|not a git repository|has disabled issues`)

const signedOut = 4 // the exit code of gh when nobody is signed in

func reason(code int, said string) error {
	first, _, _ := strings.Cut(strings.TrimSpace(core.Readable(said)), "\n")
	switch {
	case absent.MatchString(said):
		return fs.ErrNotExist
	case code == signedOut:
		return errors.New("gh is not signed in to GitHub")
	case first == "":
		return errors.New("GitHub did not answer")
	}
	return errors.New("GitHub did not answer: " + first)
}

// answer keeps what gh writes, up to a limit.
type answer struct {
	b    bytes.Buffer
	full bool
}

func (a *answer) Write(p []byte) (int, error) {
	if a.full = a.b.Len()+len(p) > most; a.full {
		return 0, errors.New("that is enough")
	}
	return a.b.Write(p)
}
