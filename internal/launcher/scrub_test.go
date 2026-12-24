package launcher

import "testing"

func TestScrub(t *testing.T) {
	hot := func(v string) []item { return []item{{Value: v, Hot: true}} }
	for _, c := range []struct {
		text string
		vars []item
		want string
	}{
		{"LIMIT=10: at least 100", hot("10"), "LIMIT=•••: at least •••"},
		{"bad url https://user:fake-pass@db", hot("fake-pass"), "bad url https://user:•••@db"},
		{"aaa a", hot("a"), "••• •••"},
		{"port 80", []item{{Value: "80"}}, "port 80"}, // short and not live: too common to be a leak
		{"nothing here", hot("(.*"), "nothing here"},
		{"é10é x", hot("10"), "••• x"},
	} {
		if got := scrub(c.text, c.vars); got != c.want {
			t.Errorf("%q: got %q, want %q", c.text, got, c.want)
		}
	}
}
