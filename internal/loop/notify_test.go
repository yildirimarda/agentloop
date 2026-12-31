package loop

import (
	"io"
	"testing"
)

func TestURLConfigKeepsTheURLOffTheCommandLine(t *testing.T) {
	b, _ := io.ReadAll(urlConfig("https://hooks.example.com/a\"b\\c\nd"))
	if string(b) != "url = \"https://hooks.example.com/a\\\"b\\\\cd\"\n" {
		t.Fatalf("%q", b)
	}
}
