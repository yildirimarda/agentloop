package doctor

import (
	"encoding/json"
	"testing"
)

func TestStripJSONC(t *testing.T) {
	in := "\xef\xbb\xbf{\n // a comment\n \"a\": \"x // not a comment, /* nor this */\",\n \"b\": [1, 2,], /* c */\n}\n"
	out := stripJSONC([]byte(in))
	var v map[string]any
	if err := json.Unmarshal(out, &v); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if v["a"] != "x // not a comment, /* nor this */" {
		t.Errorf("string changed: %v", v["a"])
	}
}

func TestIgnoresPath(t *testing.T) {
	for _, l := range []string{"logs/", "/logs/", "logs", "logs/*", "**/logs/"} {
		if !ignoresPath(l, "logs/") {
			t.Errorf("%q should ignore logs/", l)
		}
	}
	if ignoresPath("logsx/", "logs/") {
		t.Error("logsx/ is not logs/")
	}
}

func TestGitOlderThan(t *testing.T) {
	for v, want := range map[string]bool{"2.30.9": true, "2.31.0": false, "2.39.5": false, "1.9.1": true, "3.0.0": false, "weird": false} {
		if got := gitOlderThan(v, 2, 31); got != want {
			t.Errorf("%s: got %v want %v", v, got, want)
		}
	}
}
