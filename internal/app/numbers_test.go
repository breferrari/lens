package app_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/github"
	"github.com/breferrari/lens/internal/world"
)

// desk is where GitHub is asked about numbers. It writes down each question, and hands it to the invented gh.
type desk struct {
	mu     sync.Mutex
	asked  []string
	failed error
}

func (d *desk) take(a *app.App, w *world.World) {
	working(a, w)
	hub := a.Openers[core.RefIssue].(github.Client)
	a.Numbers = func(ctx context.Context, q core.Lookup) (core.Told, error) {
		d.mu.Lock()
		if len(q.Numbers) > 0 {
			d.asked = append(d.asked, fmt.Sprint(q.Repo.Name, q.Numbers))
		}
		err := d.failed
		d.mu.Unlock()
		if err != nil {
			return core.Told{}, err
		}
		return hub.Numbers(ctx, q)
	}
}

// questions is what was asked since the last time.
func (d *desk) questions() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	slices.Sort(d.asked)
	out := strings.Join(d.asked, " ")
	d.asked = nil
	return out
}

func TestNumbersOfOtherPanesAreAskedAbout(t *testing.T) {
	t.Parallel()
	var d desk
	texts := [3]string{"", "See #36, #99, #39 and #87. Also ada/cat#12.", "Closed #34 and #35, shop-api #36"}
	beside(t, d.take, texts, func(p *pane, _ *world.World, c *counting) {
		p.wait(5 * time.Second)
		if got, want := d.questions(), "ada/cat[12] shop-api[34 35 36] storefront[36 39 99]"; got != want {
			t.Errorf("at first it asked\n%s, want\n%s", got, want)
		}
		p.shows("#36", "feat: count a parcel once", "merged", "#34", "A parcel is counted twice", "closed", "#39", "The cart is empty after signing in", "open", "earlier       ada/cat#12")
		p.hides("#99")

		// What is merged is not asked about again, and the others with the pull requests.
		p.wait(10 * time.Minute)
		shop, front, cat := 0, 0, 0
		for q := range strings.SplitAfterSeq(d.questions(), "]") {
			switch strings.TrimSpace(q) {
			case "shop-api[34 35]":
				shop++
			case "storefront[39 99]":
				front++
			case "ada/cat[12]":
				cat++
			case "":
			default:
				t.Errorf("it asked %s", q)
			}
		}
		if shop < 9 || shop > 11 || front != shop || cat != shop {
			t.Errorf("in ten minutes it asked %d, %d and %d times", shop, front, cat)
		}

		// A new one does not wait for that, and only it is asked about.
		c.mu.Lock()
		c.Texts["0"] = core.Text{Text: "#35"}
		c.mu.Unlock()
		p.wait(61 * time.Second)
		if got := d.questions(); !strings.Contains(got, "docs-site[35]") {
			t.Errorf("a new number: %s", got)
		}

		p.tap(openA)
		p.wait(time.Second)
		d.questions()
		p.wait(10 * time.Minute)
		if got := d.questions(); got != "" {
			t.Errorf("while a session was open it asked %s", got)
		}
	})
}

func TestNothingNamedIsNothingAsked(t *testing.T) {
	t.Parallel()
	var d desk
	beside(t, d.take, [3]string{"", "#42 is about src/search.ts", "#42"}, func(p *pane, _ *world.World, _ *counting) {
		p.wait(5 * time.Minute)
		for q := range strings.FieldsSeq(d.questions()) { // the one of shop-api is in the list of pull requests
			if q != "storefront[42]" {
				t.Errorf("it asked %s", q)
			}
		}
	})
}

// Invariant 8: a failure is said, and what was known stays.
func TestInvariant8WhatWasKnownAboutANumberStays(t *testing.T) {
	t.Parallel()
	var d desk
	beside(t, d.take, [3]string{"", "", "Closed #34"}, func(p *pane, _ *world.World, _ *counting) {
		p.shows("A parcel is counted twice", "closed")
		d.mu.Lock()
		d.failed = errors.New("GitHub did not answer: no network")
		d.mu.Unlock()
		p.wait(2 * time.Minute)
		p.shows("GitHub did not answer about shop-api", "no network", "A parcel is counted twice", "closed")
		d.mu.Lock()
		d.failed = nil
		d.mu.Unlock()
		p.wait(61 * time.Second)
		p.shows("A parcel is counted twice")
		p.hides("did not answer")
	})
}

func TestAPageOpenedEarlierSaysHowItsNumberStands(t *testing.T) {
	t.Parallel()
	var d desk
	beside(t, d.take, [3]string{"", "", "Closed #35"}, func(p *pane, _ *world.World, _ *counting) {
		p.tap(openThis(core.Ref{Kind: core.RefIssue, Name: "acme/shop-api#35", In: "acme/shop-api"}))
		p.wait(time.Second)
		p.shows("weigh a parcel twice")
		p.tap(home)
		p.wait(time.Second)
		_, earlier, _ := strings.Cut(p.now().String(), "OPENED EARLIER")
		if !strings.Contains(earlier, "#35") || !strings.Contains(earlier, "closed") {
			t.Errorf("got %s", earlier)
		}
	})
}

// A pull request can be newer than the list of the open ones. Its card comes at once then, and it is a chip.
func TestANewPullRequestGetsItsCardAtOnce(t *testing.T) {
	t.Parallel()
	var d desk
	var lists atomic.Int32
	take := func(a *app.App, w *world.World) {
		d.take(a, w)
		all := a.Pulls
		a.Pulls = func(ctx context.Context, r core.Repo) ([]core.Pull, error) {
			list, err := all(ctx, r)
			if r.Name == "shop-api" && lists.Add(1) == 1 { // GitHub's first answer is from before
				list = slices.DeleteFunc(list, func(q core.Pull) bool { return q.Number == 42 })
			}
			return list, err
		}
	}
	beside(t, take, [3]string{"", "", "Opened #42"}, func(p *pane, _ *world.World, _ *counting) {
		p.wait(10 * time.Second)
		p.shows("PULL REQUESTS", "fix: keep the cart after signing in", "has a card", "✓ #42")
		if n := lists.Load(); n != 2 {
			t.Errorf("it asked for the list %d times, want 2", n)
		}
	})
}
