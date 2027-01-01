package engine

import (
	"strings"
	"testing"
)

func TestDeeplyNestedLinesAreRejected(t *testing.T) {
	deep := `{"a":` + strings.Repeat("[", 300) + strings.Repeat("]", 300) + `}`
	if _, ok := ParseLine(deep); ok {
		t.Fatal("a line nested 300 deep must not be parsed")
	}
	if _, ok := ParseLine(`{"a":[1,[2]]}`); !ok {
		t.Fatal("an ordinary line must parse")
	}
}

func TestSliceFromAndTo(t *testing.T) {
	for _, c := range []struct {
		s        string
		from, to int
		want     string
	}{{"héllo", 0, 3, "hél"}, {"héllo", 1, 3, "él"}, {"héllo", 2, 99, "llo"}, {"abc", 5, 9, ""}} {
		if got := Slice(c.s, c.from, c.to); got != c.want {
			t.Errorf("Slice(%q,%d,%d)=%q want %q", c.s, c.from, c.to, got, c.want)
		}
	}
}
