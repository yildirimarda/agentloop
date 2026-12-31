package strs

import (
	"testing"
	"unicode/utf8"
)

func TestCutAndTailKeepValidUTF8(t *testing.T) {
	s := "aüb" // ü is two bytes
	for n := 0; n <= len(s); n++ {
		if c := CutBytes(s, n); !utf8.ValidString(c) || len(c) > n {
			t.Errorf("CutBytes(%d) = %q", n, c)
		}
		if c := TailBytes(s, n); !utf8.ValidString(c) || len(c) > n {
			t.Errorf("TailBytes(%d) = %q", n, c)
		}
	}
	if CutBytes("abc", 10) != "abc" || TailBytes("abc", 2) != "bc" {
		t.Fatal("plain ascii")
	}
}

func TestNegativeLengthsDoNotPanic(t *testing.T) {
	if CutBytes("abc", -1) != "" || TailBytes("abc", -1) != "" {
		t.Fatal("a negative length must give an empty string")
	}
}
