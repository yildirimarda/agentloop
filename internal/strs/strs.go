// Package strs holds the small text helpers that keep cut text valid UTF-8.
package strs

import "unicode/utf8"

// CutBytes returns at most n bytes of s, backing off to a character boundary so a multi-byte character is
// never split.
func CutBytes(s string, n int) string {
	if n < 0 {
		n = 0
	}
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// TailBytes returns at most the last n bytes of s, starting at a character boundary.
func TailBytes(s string, n int) string {
	if n < 0 {
		n = 0
	}
	if len(s) <= n {
		return s
	}
	i := len(s) - n
	for i < len(s) && !utf8.RuneStart(s[i]) {
		i++
	}
	return s[i:]
}
