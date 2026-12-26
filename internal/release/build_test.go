package release

import (
	"testing"
	"time"
)

// What is told to update, and what is not: above all a Lens that was built from the source after the release.
func TestWhichReleaseIsNewerThanThisLens(t *testing.T) {
	t.Parallel()
	const (
		noon    = "20260103120000-0123456789ab"
		release = "2026-01-03T12:00:00Z"
		before  = "2026-01-02T12:00:00Z"
		after   = "2026-01-04T12:00:00Z"
	)
	for _, c := range []struct {
		built, version, made string
		newer                bool
	}{
		{"v0.1.0", "v0.2.0", after, true},
		{"v0.9.0", "v0.10.0", after, true}, // by number, not by letter
		{"v0.10.0", "v0.9.0", after, false},
		{"v0.1.0", "v0.1.0", release, false},
		{"v1.9.9", "v2.0.0", after, true},
		{"v0.2.0", "v0.1.9", after, false}, // an older line can get a release later
		{"v0.1.0+dirty", "v0.1.0", after, false},
		{"v0.1.0+dirty", "v0.1.1", after, true},

		// From the source, after v0.1.0.
		{"v0.1.1-0." + noon, "v0.1.0", before, false},
		{"v0.1.1-0." + noon, "v0.1.0", after, false},
		{"v0.1.1-0." + noon, "v0.1.1", after, true},
		{"v0.1.1-0." + noon + "+dirty", "v0.1.0", after, false},
		{"v0.1.1-0." + noon + "+dirty", "v0.1.1", after, true},
		{"v0.1.1-0." + noon + "+dirty", "v0.2.0", after, true},
		{"v0.1.1-0." + noon, "v0.2.0", before, false},
		{"v0.2.0-rc.1.0." + noon, "v0.2.0", after, true},

		// From a clone without tags, where Go knows only the commit.
		{"v0.0.0-" + noon, "v0.1.0", before, false},
		{"v0.0.0-" + noon, "v0.1.0", release, false}, // the same commit
		{"v0.0.0-" + noon, "v0.1.0", after, true},
	} {
		b, ok := ReadBuild(c.built)
		made, err := time.Parse(time.RFC3339, c.made)
		if !ok || err != nil {
			t.Fatalf("%s cannot be read: %v", c.built, err)
		}
		if got, err := b.OlderThan(c.version, made); err != nil || got != c.newer {
			t.Errorf("%s, and %s of %s: newer is %v, %v", c.built, c.version, c.made, got, err)
		}
	}
	b, _ := ReadBuild("v0.1.0")
	for _, name := range []string{"", "nightly", "v0.2", "v0.2.0-rc.1", "v99999999999999999999.0.0"} {
		if newer, err := b.OlderThan(name, time.Now()); err == nil || newer {
			t.Errorf("%q: newer is %v, and no error", name, newer)
		}
	}
}

func TestABuildSaysWhatItIs(t *testing.T) {
	t.Parallel()
	for built, want := range map[string]string{
		"v0.1.0": "v0.1.0", "v0.1.0+dirty": "built from the source", "v0.1.1-0.20260103120000-0123456789ab": "built from the source",
	} {
		if b, ok := ReadBuild(built); !ok || b.String() != want {
			t.Errorf("%s: got %q, %v", built, b, ok)
		}
	}
	for _, built := range []string{"", "(devel)", "unknown", "v1", "v0.1.1-0.20269903120000-0123456789ab"} {
		if b, ok := ReadBuild(built); ok {
			t.Errorf("%q was read as %+v", built, b)
		}
	}
}
