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
		{"cannot reach postgres://app:fake-pass-1@db.test/x", []item{{Value: "db.test"}, {Value: "postgres://app:fake-pass-1@db.test/x"}}, "cannot reach •••"},
		{"password fake-pass-1 rejected", []item{{Value: "postgres://app:fake-pass-1@db.test/x"}}, "password ••• rejected"},
		{`bad "fake\"quote"`, []item{{Value: `fake"quote`}}, `bad "•••"`},
		{"in fake%2Fslash", []item{{Value: "fake/slash"}}, "in •••"},
		{"line second-line", []item{{Value: "first-line\nsecond-line"}}, "line •••"},
		{"é10é x", hot("10"), "••• x"},
	} {
		if got := scrub(c.text, c.vars); got != c.want {
			t.Errorf("%q: got %q, want %q", c.text, got, c.want)
		}
	}
}
