package envfile

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	text := "\ufeff# comment\r\n" +
		"LOG_LEVEL=debug\r\n" +
		"export CACHE_TTL = 3600 # seconds\n" +
		"URL=https://x.invalid/#anchor\n" +
		"EMPTY=\n" +
		"SINGLE='a \\n $b # c' # note\n" +
		"DOUBLE=\"line\\nnext \\\"q\\\" \\$x\"\n" +
		"MULTI=\"first\nsecond\"\n" +
		"NOT A LINE\n" +
		"1BAD=x\n" +
		"OPEN=\"never closed\n" +
		"REF=${HOME}/x\n" +
		"LITERAL='${HOME}'\n"
	want := []Entry{
		{Line: 2, Name: "LOG_LEVEL", Value: "debug"},
		{Line: 3, Name: "CACHE_TTL", Value: "3600"},
		{Line: 4, Name: "URL", Value: "https://x.invalid/#anchor"},
		{Line: 5, Name: "EMPTY"},
		{Line: 6, Name: "SINGLE", Value: `a \n $b # c`},
		{Line: 7, Name: "DOUBLE", Value: "line\nnext \"q\" $x"},
		{Line: 8, Name: "MULTI", Value: "first\nsecond"},
		{Line: 10, Problem: Unreadable},
		{Line: 11, Problem: Unreadable},
		{Line: 12, Name: "OPEN", Problem: Unreadable},
		{Line: 13, Name: "REF", Value: "${HOME}/x", Reference: true},
		{Line: 14, Name: "LITERAL", Value: "${HOME}"},
	}
	got := Parse(text)
	if !reflect.DeepEqual(got, want) {
		for i := range max(len(got), len(want)) {
			if i >= len(got) || i >= len(want) || got[i] != want[i] {
				t.Errorf("entry %d\n got %+v\nwant %+v", i, got[min(i, len(got)-1)], want[min(i, len(want)-1)])
			}
		}
	}
}

func TestLastDuplicateWins(t *testing.T) {
	got := Parse("A=1\nB=2\nA=3")
	if got[0].Problem != Duplicate || got[0].Value != "" || got[2].Value != "3" {
		t.Fatalf("%+v", got)
	}
}

func TestRoundTrip(t *testing.T) {
	pairs := []Pair{{"A", "simple"}, {"B", "with space # and hash"}, {"C", "it's $5 \"ok\"\nnew\\line"}, {"D", ""}, {"E", "$HOME"}, {"F", `back\slash 'q'`}}
	got := Parse(Format(pairs))
	if len(got) != len(pairs) {
		t.Fatalf("%+v", got)
	}
	for i, p := range pairs {
		if got[i].Name != p.Name || got[i].Value != p.Value || got[i].Problem != "" {
			t.Errorf("%+v became %+v", p, got[i])
		}
	}
}

func FuzzRoundTrip(f *testing.F) {
	f.Add("a'b\"c\\n$d\n#")
	f.Fuzz(func(t *testing.T, v string) {
		for _, r := range v {
			if r == 0 || r == '\r' {
				t.Skip()
			}
		}
		got := Parse(Format([]Pair{{"A", v}}))
		if len(got) != 1 || got[0].Value != v {
			t.Fatalf("%q became %+v", v, got)
		}
	})
}
