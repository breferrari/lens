package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/breferrari/lens/internal/world"
)

// script says how to reach one screen.
type script struct {
	before step // changes the world before Lens starts
	then   []step
}

type step func(context.Context, *stage) error

const pageDown = "\x1b[6~"

// tap taps some words, and waits until the screen shows others.
func tap(words string, shows ...string) step {
	return func(ctx context.Context, s *stage) error {
		if err := s.tap(ctx, words); err != nil {
			return err
		}
		return s.shows(ctx, shows...)
	}
}

func key(k string, shows ...string) step {
	return func(ctx context.Context, s *stage) error {
		if err := s.keys(k); err != nil {
			return err
		}
		return s.shows(ctx, shows...)
	}
}

func shows(words ...string) step { return key("", words...) }

// lens runs a command of the prototype, and waits until the screen shows some words.
func lens(words string, args ...string) step {
	return func(ctx context.Context, s *stage) error {
		if err := s.lens(ctx, args...); err != nil {
			return err
		}
		return s.shows(ctx, words)
	}
}

func set(name string, kind world.Kind) step {
	return func(_ context.Context, s *stage) error { return s.Show(name, kind) }
}

func all(steps ...step) step {
	return func(ctx context.Context, s *stage) error {
		for _, f := range steps {
			if err := f(ctx, s); err != nil {
				return err
			}
		}
		return nil
	}
}

func (s script) and(more ...step) script {
	s.then = append(append([]step(nil), s.then...), more...)
	return s
}

// opened opens the storefront session while it does one thing.
func opened(kind world.Kind, words string) script {
	return script{set("storefront", kind), []step{tap("storefront:", words, "~/dev/storefront ·")}}
}

// read opens a file from the shelf.
func read(name string, words ...string) script {
	return script{shelf, []step{lens("~/shelf/"+name, "show", "shelf/"+name), shows(words...)}}
}

var (
	question = opened(world.Question, "What should the empty cart show?")
	links    = read("Links.md", "Also #39")
	plan     = read("Plan for the cart.md", "readCart")
	askText  = script{set("storefront", world.Finished), []step{lens("Tap one", "ask", "Which sign should we use?", "Open", "Welcome, come in", "A long answer that says a lot more than would fit on one line of a narrow pane")}}
	askPics  = script{album, []step{lens("Tap one", "ask", "Which picture fits best?", "pictures/01 Morning.png", "pictures/03 Evening.png", "pictures/05 Sea.png")}}
)

// scripts has one entry for every screen in reference.Screens.
var scripts = map[string]script{
	"home":          {},
	"home-low":      {},
	"home-short":    {},
	"home-scrolled": {then: []step{tap("▼")}},
	"home-end": {all(album, shelf), []step{
		lens("~/shelf", "show", "shelf"), key("h", "WAITING ON YOU"), lens("~/shelf/cart.ts", "show", "shelf/cart.ts"), key("h", "WAITING ON YOU"),
		key(pageDown), key(pageDown), key(pageDown), key(pageDown, "opened earlier", "9 pictures"),
	}},
	"home-nobody":        {all(set("shop-api", world.Finished), set("storefront", world.Finished)), []step{shows("✓ Nothing.")}},
	"home-github-failed": {before: githubFails},
	"home-follow-off":    {then: []step{tap("Follow", "Follow is off")}},
	"home-not-found":     {copied, []step{shows("nothing found for that selection, 18 chara")}},
	"home-heard":         {copied, []step{key("h", "last heard: selection, 18 characters")}},
	"home-answered":      question.and(key("2", "Choose it"), tap("Choose it", "chosen: Their last order")),

	"session-question":     question,
	"session-short":        question,
	"session-permission":   opened(world.Permission, "npm run migrate"),
	"session-multi-select": opened(world.MultiSelect, "This one takes several"),
	"session-free-text":    opened(world.FreeText, "What should the sign say?"),
	"session-draft":        opened(world.Draft, "The cart page is done."),
	"session-finished":     opened(world.Finished, "The cart page is done."),
	"session-busy":         opened(world.Busy, "The search page"),
	"session-asked":        {all(set("storefront", world.Finished), asks), []step{tap("storefront:", "Should I open a pull request?", "Yes")}},
	"session-unreadable":   {all(set("storefront", world.Busy), waits), []step{tap("storefront:", "I cannot read the question")}},
	"session-no-pane":      {all(set("storefront", world.Finished), leavesRex), []step{tap("storefront:", "not in a Rex pane")}},
	"question-chosen":      question.and(key("2", "● Their last order", "Choose it")),
	"question-changed":     question.and(key("2", "Choose it"), set("storefront", world.FreeText), tap("Choose it", "that question has changed", "What should the sign say?")),

	"pull-request":            {then: []step{tap("#42", "answers go to shop-api", "What's left?", "Merge it")}},
	"pull-request-chosen":     {then: []step{tap("#42", "Merge it"), tap("Merge it", "● Merge it", "Send it")}},
	"pull-request-blocked":    {then: []step{tap("#87", "What's left?")}},
	"pull-request-no-session": {shopCloses, []step{tap("#42", "no session open")}},
	"issue":                   {issues, []step{tap("#42", "Closes #39"), tap("#39", "acme/shop-api issue", "grace")}},
	"several-repositories":    {all(shelf, issues), links.and(tap("#39", "exists in several repos")).then},
	"worktrees":               {then: []step{tap("4 worktrees", "storefront worktrees", "Browse the files")}},
	"changes":                 {changesSearch, []step{tap("4 worktrees", "empty-cart"), tap("empty-cart", "cart3.ts", "Finds products")}},
	"changes-untracked":       {then: []step{tap("3 worktrees", "orders-table"), tap("orders-table", "src/", "Nothing uncommitted")}},
	"changes-none":            {then: []step{tap("3 worktrees", "keep-cart"), tap("keep-cart", "## keep-cart", "Nothing uncommitted")}},
	"commit":                  {names, []step{tapCommit}},

	"folder":            {shelf, []step{lens("Links.md", "show", "shelf")}},
	"markdown":          plan,
	"markdown-scrolled": plan.and(tap("▼")),
	"code":              read("cart.ts", "import"),
	"code-line":         links.and(tap("cart.ts:30", "▌")),
	"code-plain":        {all(shelf, noBat), read("cart.ts", "import").then},
	"too-big":           read("large.txt", "Too big to draw here"),
	"binary":            read("data.bin", "A binary file."),
	"picture":           {album, []step{lens("01 Morning", "show", "pictures/01 Morning.png")}},
	"gallery":           {album, []step{tap("9 pictures", "Morning", "Evening")}},
	"notes-found":       {all(shelf, notes), links.and(tap("[[how", "in your notes", "Guest carts")).then},

	"show-titled":         {shelf, []step{lens("The code of the cart", "show", "shelf/cart.ts", "--title", "The code of the cart")}},
	"ask-text":            askText,
	"ask-text-chosen":     askText.and(tap("Welcome", "● Welcome", "Send it")),
	"ask-text-sent":       askText.and(tap("Welcome", "Send it"), tap("Send it", "Follow", " sent ")),
	"ask-pictures":        askPics,
	"ask-pictures-chosen": askPics.and(key("2", "● 03 Evening", "Send it")),
}

// ----- worlds that differ from the usual one -----

// githubFails for one project only. If it fails for all, the prototype leaves the heading out and says nothing.
func githubFails(_ context.Context, s *stage) error {
	s.ready = []string{"#42", "3 worktrees", "4 worktrees", "1 worktree ·", "GitHub did not answer", "src/search.ts"}
	return s.instead("gh", `case $PWD in */storefront) exit 1; esac; exec "$real" "$@"`)
}

func asks(_ context.Context, s *stage) error {
	return s.says("storefront", "The cart page is done. This is what changed:\n\n"+strings.Repeat("- One more part of the page loads only when somebody looks at it\n", 40)+"\nShould I open a pull request?")
}

func waits(_ context.Context, s *stage) error {
	return s.set("storefront", map[string]any{"status": "waiting", "waitingFor": "input needed"})
}

// leavesRex gives the session a process that does not say in which pane it runs.
func leavesRex(ctx context.Context, s *stage) error {
	c := exec.CommandContext(ctx, "cat")
	c.Env = []string{}
	if _, err := c.StdinPipe(); err != nil { // it lives until this closes
		return err
	}
	if err := c.Start(); err != nil {
		return err
	}
	s.after = append(s.after, func() {
		_, _ = c.Process.Kill(), c.Wait() // it has nothing to report
	})
	return s.set("storefront", map[string]any{"pid": c.Process.Pid})
}

func shopCloses(_ context.Context, s *stage) error {
	f, _, err := s.session("shop-api")
	if err != nil {
		return err
	}
	return os.Remove(f)
}

func changesSearch(_ context.Context, s *stage) error {
	return s.put("dev/storefront.empty-cart/src/search.ts", "// Finds products by name.\nexport const search = 2\n")
}

func noBat(_ context.Context, s *stage) error { return s.instead("bat", "exit 127") }

// names puts a commit on the screen of docs-site.
func names(ctx context.Context, s *stage) error {
	c := exec.CommandContext(ctx, "git", "rev-parse", "--short=8", "HEAD")
	c.Dir, c.Env = filepath.Join(s.Home, "dev/docs-site"), s.env
	o, err := c.Output()
	if err != nil {
		return err
	}
	s.commit = strings.TrimSpace(string(o))
	s.ready[len(s.ready)-1] = s.commit // it stands where src/search.ts stood
	return s.pane("docs-site", "Committed "+s.commit)
}

func tapCommit(ctx context.Context, s *stage) error {
	return tap(s.commit, "commit in docs-site", "Ada, ")(ctx, s)
}
