package world

import "testing"

func TestTwoSessionsThatWorkDoNotSayTheSame(t *testing.T) {
	t.Parallel()
	w, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	for _, name := range []string{"shop-api", "storefront", "docs-site"} {
		l, err := w.look(name, Busy)
		if err != nil {
			t.Fatal(err)
		}
		if other := seen[l.Record.Msg]; other != "" || l.Record.Msg == "" {
			t.Errorf("%s says %q, as %s does", name, l.Record.Msg, other)
		}
		seen[l.Record.Msg] = name
	}
}
