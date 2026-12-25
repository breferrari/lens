package world

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

type check struct {
	Name         string `json:"name"`
	WorkflowName string `json:"workflowName"`
	Status       string `json:"status,omitempty"`
	Conclusion   string `json:"conclusion"`
	StartedAt    string `json:"startedAt"`
	CompletedAt  string `json:"completedAt"`
}
type login struct {
	Login string `json:"login"`
}
type pull struct {
	Number    int       `json:"number"`
	Title     string    `json:"title"`
	Merge     string    `json:"mergeStateStatus"`
	Head      string    `json:"headRefName"`
	Checks    []check   `json:"statusCheckRollup"`
	Additions int       `json:"additions"`
	Deletions int       `json:"deletions"`
	Body      string    `json:"body"`
	Draft     bool      `json:"isDraft"`
	State     string    `json:"state"`
	URL       string    `json:"url"`
	Labels    []label   `json:"labels"`
	Comments  []comment `json:"comments"`
	Author    login     `json:"author"`
	Base      string    `json:"baseRefName"`
	CreatedAt string    `json:"createdAt"`
	Files     []file    `json:"files"`
	Changed   int       `json:"changedFiles"`
}
type file struct {
	Path      string `json:"path"`
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
}
type label struct {
	Name string `json:"name"`
}
type comment struct {
	Author login  `json:"author"`
	At     string `json:"createdAt"`
	Body   string `json:"body"`
}
type issue struct {
	Number   int       `json:"number"`
	Title    string    `json:"title"`
	State    string    `json:"state"`
	Body     string    `json:"body"`
	URL      string    `json:"url"`
	Labels   []label   `json:"labels"`
	Comments []comment `json:"comments"`
	Author   login     `json:"author"`
}

func ck(name, conclusion string) check {
	ago := time.Hour
	if conclusion == "" {
		ago = 4 * time.Minute
	}
	c := check{Name: name, WorkflowName: "ci", Conclusion: conclusion, StartedAt: Now.Add(-ago).UTC().Format(time.RFC3339)}
	if conclusion != "" { // each takes another time, by its name
		c.CompletedAt = Now.Add(-ago + time.Duration(len(name))*30*time.Second).UTC().Format(time.RFC3339)
	}
	return c
}

var pulls = map[string][]pull{
	"shop-api": {
		{Number: 42, Title: "fix: keep the cart after signing in", Merge: "CLEAN", Head: "keep-cart", Checks: []check{ck("test", "SUCCESS"), ck("lint", "SUCCESS")}, Additions: 128, Deletions: 31,
			Body: "## Summary\n\nSigning in used to empty the cart. The guest cart is now merged into the account's cart, and the newer quantity wins.\n\nCloses #39\n\n## Checked\n\n- Guest cart with three items, then sign in: all three are there\n- The same item in both carts: counted once\n- Sign out and back in: nothing is doubled"},
	},
	"storefront": {
		{Number: 87, Title: "feat: show delivery dates at checkout", Merge: "BLOCKED", Head: "delivery-dates", Checks: []check{ck("test", ""), ck("e2e", ""), ck("lint", "SUCCESS")}, Additions: 210, Deletions: 12},
		{Number: 81, Title: "chore: update the icon set", Merge: "BLOCKED", Head: "icons", Checks: []check{ck("test", "FAILURE"), ck("lint", "SUCCESS")}, Additions: 9, Deletions: 9},
	},
}

// changed is the files of each pull request. Their lines add up to what it says itself.
var changed = map[int][]file{
	42: {{"src/cart.ts", 84, 27}, {"src/cart_test.ts", 44, 4}},
	87: {{"checkout/dates.ts", 96, 4}, {"checkout/dates_test.ts", 71, 0}, {"carrier/client.ts", 22, 6}, {"checkout/page.ts", 14, 2}, {"docs/checkout.md", 7, 0}},
	81: {{"icons/set.svg", 9, 9}},
}

// past is the branches whose pull request is not open any more. Its last commit is where the branch is now.
var past = map[string]map[string]pull{
	"storefront": {"old-banner": {Number: 79, State: "MERGED"}, "gift-notes": {Number: 74, State: "CLOSED"}},
}

// theIssue is in every project, so that a number can be in several.
var theIssue = issue{
	Number: 39, Title: "The cart is empty after signing in", State: "OPEN",
	Body:   "I put three things in the cart. Then I signed in, and the cart was empty.\n\n1. Add something\n2. Sign in\n3. Look at the cart",
	Labels: []label{{"bug"}, {"cart"}}, Author: login{"grace"},
	Comments: []comment{{login{"ada"}, Now.Add(-49 * time.Hour).UTC().Format(time.RFC3339), "I can see it too. It happens only with a guest cart."}},
}

// finished is what a pull request says once its checks passed, if it said nothing before.
const finished = "## Summary\n\nPeople ask us when their parcel comes. The checkout now shows the day for each way to send it, before they pay.\n\n## Checked\n\n- A day off is not counted\n- Without an answer from the carrier it says so, and shows no day\n- A cart with two parcels shows two days"

// passed is a file that says that all checks of a pull request passed.
func passed(home string, number int) string {
	return filepath.Join(home, fmt.Sprintf(".checks-passed-%d", number))
}

// Pass lets every check of an open pull request pass, so that it can be merged.
func (w *World) Pass(number int) error {
	for _, list := range pulls {
		if slices.ContainsFunc(list, func(q pull) bool { return q.Number == number }) {
			return put(passed(w.Home, number), "")
		}
	}
	return fmt.Errorf("no pull request #%d", number)
}

// ended is what every project has beside its open pull requests: number, kind, title and state.
var ended = []struct {
	n                  int
	kind, title, state string
}{
	{36, "PullRequest", "feat: count a parcel once", "MERGED"},
	{35, "PullRequest", "feat: weigh a parcel twice", "CLOSED"},
	{34, "Issue", "A parcel is counted twice", "CLOSED"},
	{theIssue.Number, "Issue", theIssue.Title, theIssue.State},
}

var (
	alias  = regexp.MustCompile(` (n(\d+)):issueOrPullRequest\(number:(\d+)\)`)
	object = regexp.MustCompile(` (c\d+):object\(oid:"([0-9a-f]+)"\)`)
)

// ofCommit is the open pull request of a commit: the one whose branch has it, if main does not.
func ofCommit(hash, repo string, list []pull) any {
	said, err := exec.Command("git", "for-each-ref", "--contains", hash, "--format=%(refname:short)", "refs/heads").Output()
	branches := strings.Fields(string(said))
	if err != nil {
		return nil
	}
	nodes := []any{}
	for _, q := range list {
		if slices.Contains(branches, q.Head) && !slices.Contains(branches, "main") {
			nodes = append(nodes, map[string]any{"number": q.Number, "title": q.Title, "state": q.State, "baseRepository": map[string]string{"nameWithOwner": repo}})
		}
	}
	return map[string]any{"associatedPullRequests": map[string]any{"nodes": nodes}}
}

// numbers answers a question about several numbers of a repository in the form of the real one: null and an error for each
// that is not there, and then gh fails.
func numbers(args []string, repo string, list []pull) int {
	question := ""
	for _, a := range args {
		if q, ok := strings.CutPrefix(a, "query="); ok {
			question = q
		}
	}
	type failure struct {
		Type    string   `json:"type"`
		Path    []string `json:"path"`
		Message string   `json:"message"`
	}
	things, failed := map[string]any{"nameWithOwner": repo}, []failure{}
	for _, m := range alias.FindAllStringSubmatch(question, -1) {
		things[m[1]] = nil
		for _, q := range list {
			if strconv.Itoa(q.Number) == m[3] {
				things[m[1]] = map[string]string{"__typename": "PullRequest", "title": q.Title, "state": q.State}
			}
		}
		for _, e := range ended {
			if strconv.Itoa(e.n) == m[3] {
				things[m[1]] = map[string]string{"__typename": e.kind, "title": e.title, "state": e.state}
			}
		}
		if things[m[1]] == nil {
			failed = append(failed, failure{"NOT_FOUND", []string{"repository", m[1]}, "Could not resolve to an issue or pull request with the number of " + m[3] + "."})
		}
	}
	for _, m := range object.FindAllStringSubmatch(question, -1) {
		things[m[1]] = ofCommit(m[2], repo, list)
	}
	answer := map[string]any{"data": map[string]any{"repository": things}}
	if len(failed) > 0 {
		answer["errors"] = failed
	}
	if err := json.NewEncoder(os.Stdout).Encode(answer); err != nil {
		fmt.Fprintln(os.Stderr, "write the answer: "+err.Error())
		return 1
	}
	for _, f := range failed {
		fmt.Fprintln(os.Stderr, "gh: "+f.Message)
	}
	return min(len(failed), 1)
}

// download copies the files of a release that fit one of the patterns. Like the real one, it fails only if none does.
func download(version string, args []string) int {
	fail := func(text string) int { fmt.Fprintln(os.Stderr, text); return 1 }
	dir, patterns := ".", []string{}
	for i := 0; i+1 < len(args); i++ {
		switch args[i] {
		case "--dir":
			dir = args[i+1]
		case "--pattern":
			patterns = append(patterns, args[i+1])
		}
	}
	from := filepath.Join(os.Getenv(stateVar), releases, version)
	list, err := os.ReadDir(from)
	if err != nil {
		return fail("release not found")
	}
	n := 0
	for _, e := range list {
		if !slices.ContainsFunc(patterns, func(p string) bool { ok, _ := filepath.Match(p, e.Name()); return ok }) {
			continue
		}
		b, err := os.ReadFile(filepath.Join(from, e.Name()))
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, e.Name()), b, 0o600)
		}
		if err != nil {
			return fail(err.Error())
		}
		n++
	}
	if n == 0 {
		return fail("no assets match the file pattern")
	}
	return 0
}

// gh answers "release download VERSION" for Lens, "pr list", "pr view NUMBER", "pr diff NUMBER", "issue view NUMBER", and "api graphql" with a question about numbers, the old pull requests of some branches or the newest release of Lens, for the project it runs in or that --repo names, and
// refuses the rest. It fails with the words of the real one.
func gh(args []string) int {
	fail := func(text string) int { fmt.Fprintln(os.Stderr, text); return 1 }
	if _, err := os.Stat(filepath.Join(os.Getenv(stateVar), slow)); err == nil {
		time.Sleep(3 * time.Second)
	}
	say := func(v any) int {
		if err := json.NewEncoder(os.Stdout).Encode(v); err != nil {
			return fail("write the answer: " + err.Error())
		}
		return 0
	}
	repo, api := "", len(args) >= 2 && args[0] == "api" && args[1] == "graphql"
	if api {
		var of [2]string
		for _, a := range args {
			for i, name := range []string{"owner=", "name="} {
				if v, ok := strings.CutPrefix(a, name); ok {
					of[i] = v
				}
			}
		}
		if of != [2]string{"{owner}", "{repo}"} { // these stand for the project it runs in
			repo = of[0] + "/" + of[1]
		}
	}
	for i, a := range args {
		if v, ok := strings.CutPrefix(a, "--repo="); ok {
			repo = strings.TrimPrefix(v, "github.com/")
		} else if a == "-R" && i+1 < len(args) {
			repo = args[i+1]
		}
	}
	if repo == "" {
		o, err := exec.Command("git", "rev-parse", "--path-format=absolute", "--git-common-dir").Output()
		if err != nil {
			return fail("failed to run git: fatal: not a git repository (or any of the parent directories): .git")
		}
		repo = "acme/" + filepath.Base(filepath.Dir(strings.TrimSpace(string(o))))
	}
	if len(args) >= 3 && args[0] == "release" && args[1] == "download" && repo == "breferrari/lens" {
		return download(args[2], args[3:])
	}
	owner, name, _ := strings.Cut(repo, "/")
	if api && repo == "breferrari/lens" && slices.ContainsFunc(args, func(a string) bool { return strings.Contains(a, "latestRelease") }) {
		var latest any // null as long as there is none
		if b, err := os.ReadFile(filepath.Join(os.Getenv(stateVar), newest)); err == nil {
			version, made, _ := strings.Cut(string(b), " ")
			latest = map[string]any{"tagName": version, "tagCommit": map[string]string{"committedDate": made}}
		}
		return say(map[string]any{"data": map[string]any{"repository": map[string]any{"latestRelease": latest}}})
	}
	if owner != "acme" || !slices.Contains(names, name) {
		if api {
			const none = `{"data":{"repository":null},"errors":[{"type":"NOT_FOUND","path":["repository"],"message":"Could not resolve to a Repository."}]}`
			fmt.Println(none)
			return fail("gh: Could not resolve to a Repository with the name '" + repo + "'.")
		}
		return fail("GraphQL: Could not resolve to a Repository with the name '" + repo + "'. (repository)")
	}
	if api && slices.ContainsFunc(args, func(a string) bool { return strings.Contains(a, "headRefName:") }) {
		type node struct {
			Number int    `json:"number"`
			State  string `json:"state"`
			URL    string `json:"url"`
			Head   string `json:"headRefOid"`
		}
		found := map[string]map[string][]node{}
		for _, a := range args[2:] {
			key, branch, ok := strings.Cut(a, "=")
			if !ok || !strings.HasPrefix(key, "b") {
				continue
			}
			found[key] = map[string][]node{"nodes": {}}
			q, there := past[name][branch]
			if !there {
				continue
			}
			o, err := exec.Command("git", "rev-parse", "refs/heads/"+branch).Output()
			if err != nil {
				return fail("the stand-in has no branch " + branch)
			}
			found[key]["nodes"] = []node{{q.Number, q.State, fmt.Sprintf("https://github.com/%s/pull/%d", repo, q.Number), strings.TrimSpace(string(o))}}
		}
		return say(map[string]any{"data": map[string]any{"repository": found}})
	}
	open, list := pulls[name], []pull{}
	if m, on := minute(); on {
		open = going(name, open, m)
	}
	for _, q := range open {
		if _, err := os.Stat(filepath.Join(os.Getenv(stateVar), signs)); err == nil && q.Number == 81 {
			q.Checks = append(slices.Clone(q.Checks), ck("e2e", ""))
		}
		q.State, q.URL, q.Author = "OPEN", fmt.Sprintf("https://github.com/%s/pull/%d", repo, q.Number), login{"ada"}
		q.Labels, q.Comments = []label{}, []comment{}
		if _, err := os.Stat(passed(os.Getenv("HOME"), q.Number)); err == nil {
			q.Merge, q.Checks, q.Body = "CLEAN", slices.Clone(q.Checks), cmp.Or(q.Body, finished)
			for i := range q.Checks {
				q.Checks[i] = ck(q.Checks[i].Name, "SUCCESS")
			}
		}
		q.Base, q.CreatedAt = "main", Now.Add(-2*time.Hour).UTC().Format(time.RFC3339)
		q.Files, q.Changed = changed[q.Number], len(changed[q.Number])
		list = append(list, q)
	}
	if api {
		return numbers(args, repo, list)
	}
	if len(args) >= 2 && args[0] == "pr" && args[1] == "list" {
		return say(list)
	}
	if len(args) >= 3 && args[0] == "pr" && args[1] == "diff" {
		n, err := strconv.Atoi(args[2])
		if err != nil {
			return fail("invalid argument: " + args[2])
		}
		for _, f := range changed[n] {
			fmt.Printf("diff --git a/%[1]s b/%[1]s\n--- a/%[1]s\n+++ b/%[1]s\n@@ -1,2 +1,2 @@\n // %[1]s\n-// before\n+// after\n", f.Path)
		}
		return 0
	}
	if len(args) < 3 || args[0] != "pr" && args[0] != "issue" || args[1] != "view" {
		return fail("the stand-in does not know: gh " + strings.Join(args, " "))
	}
	for _, q := range list {
		if strconv.Itoa(q.Number) == args[2] {
			return say(q)
		}
	}
	for _, e := range ended {
		if strconv.Itoa(e.n) == args[2] && e.kind == "PullRequest" {
			return say(pull{Number: e.n, Title: e.title, State: e.state, URL: fmt.Sprintf("https://github.com/%s/pull/%d", repo, e.n), Head: "parcel", Base: "main", Author: login{"ada"}})
		}
	}
	if args[0] == "pr" {
		return fail("GraphQL: Could not resolve to a PullRequest with the number of " + args[2] + ". (repository.pullRequest)")
	}
	if args[2] == strconv.Itoa(theIssue.Number) {
		i := theIssue
		i.URL = fmt.Sprintf("https://github.com/%s/issues/%d", repo, i.Number)
		return say(i)
	}
	for _, e := range ended {
		if strconv.Itoa(e.n) == args[2] {
			return say(issue{Number: e.n, Title: e.title, State: e.state, URL: fmt.Sprintf("https://github.com/%s/issues/%d", repo, e.n), Author: login{"grace"}})
		}
	}
	return fail("GraphQL: Could not resolve to an issue or pull request with the number of " + args[2] + ". (repository.issue)")
}
