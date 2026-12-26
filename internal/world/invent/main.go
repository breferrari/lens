// Invent runs a command inside a new invented world, and removes the world when the command ends.
//
//	go run ./internal/world/invent prototype/lens
//	go run ./internal/world/invent -storefront draft prototype/lens
//	go build -o /tmp/lens . && go run ./internal/world/invent -signs /tmp/lens
//	go build -o /tmp/lens . && go run ./internal/world/invent -bars /tmp/lens
//	go build -o /tmp/lens . && go run ./internal/world/invent -newer /tmp/lens
package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/breferrari/lens/internal/world"
)

func main() {
	world.StandIn()
	os.Exit(run())
}

// terminal is what the real terminal says about itself. Without it a program takes it for one with 256 colours.
func terminal() (env []string) {
	for _, name := range []string{"COLORTERM", "TERM_PROGRAM", "TERM_PROGRAM_VERSION"} {
		if v, ok := os.LookupEnv(name); ok {
			env = append(env, name+"="+v)
		}
	}
	return env
}

func run() int {
	kinds := map[string]*string{}
	for _, name := range []string{"shop-api", "storefront", "docs-site"} {
		kinds[name] = flag.String(name, "", fmt.Sprintf("what this session is doing: %q", world.Kinds))
	}
	signs := flag.Bool("signs", false, "show every sign that moves: a fourth session, and checks that run after one has failed")
	bars := flag.Bool("bars", false, "let checks end in each minute, and a task meet its criteria, to see every bar move")
	newer := flag.Bool("newer", false, "show a newer release of Lens. Its signature is wrong, so Lens refuses to install it")
	flag.Parse()
	fail := func(err error) int { fmt.Fprintln(os.Stderr, "invent:", err); return 1 }
	if flag.NArg() == 0 {
		return fail(errors.New("say which command to run in the world"))
	}
	dir, err := os.MkdirTemp("", "lens-world-")
	if err != nil {
		return fail(err)
	}
	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			fmt.Fprintln(os.Stderr, "invent: could not remove the world:", err)
		}
	}()
	world.Now = time.Now().UTC() // so that Lens says "2 min ago", as it does outside
	w, err := world.New(dir)
	if err != nil {
		return fail(err)
	}
	defer w.Close()
	if *signs {
		if err := w.Signs(); err != nil {
			return fail(err)
		}
	}
	if *newer {
		// Lens trusts only the keys that are built into it, here too. So the invented release shows how one is refused.
		wrong := []byte(base64.StdEncoding.EncodeToString(make([]byte, ed25519.SignatureSize)))
		files := map[string][]byte{"lens-darwin-arm64": nil, "lens-darwin-x86_64": nil, "SHA256SUMS": nil, "SHA256SUMS.sig": wrong}
		if err := w.Release("v99.0.0", world.Now, files); err != nil {
			return fail(err)
		}
	}
	if *bars {
		if err := errors.Join(w.Bars(), w.Slow()); err != nil {
			return fail(err)
		}
		stop, stopped := make(chan struct{}), make(chan struct{})
		go func() { // a criterion is met every 15 seconds, and after the last one it begins again
			defer close(stopped)
			for n := 0; w.Tick(n%4) == nil; n++ {
				select {
				case <-stop:
					return
				case <-time.After(15 * time.Second):
				}
			}
		}()
		defer func() { close(stop); <-stopped }() // before the world is removed, or a last tick could make it again
	}
	for name, kind := range kinds {
		if *kind != "" {
			if err := w.Show(name, world.Kind(*kind)); err != nil {
				return fail(err)
			}
		}
	}
	signal.Ignore(os.Interrupt, syscall.SIGTERM) // the command decides; the world outlives it
	c := exec.Command(flag.Arg(0), flag.Args()[1:]...)
	c.Env, c.Stdin, c.Stdout, c.Stderr = append(w.Env(), terminal()...), os.Stdin, os.Stdout, os.Stderr
	if err := c.Start(); err != nil {
		return fail(err)
	}
	if err := w.LensIs(c.Process.Pid); err != nil {
		fmt.Fprintln(os.Stderr, "invent: Lens will not know its own pane:", err)
	}
	err = c.Wait()
	for _, k := range w.Typed() {
		fmt.Printf("typed into %s: %s\n", k.Session, k.Text)
	}
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return fail(err)
	}
	return c.ProcessState.ExitCode()
}
