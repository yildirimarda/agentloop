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
