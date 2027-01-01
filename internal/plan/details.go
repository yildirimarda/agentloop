package plan

import (
	"regexp"
	"strings"
	"sync"
)

var (
	routeLine = regexp.MustCompile(`(?i)^[[:space:]]*(-[[:space:]]+)?(engine|model|role|depends|approve)[[:space:]]*:`)
	keyPrefix = map[string]*regexp.Regexp{}
	keyMu     sync.Mutex
)

// DetailValue is detail_value: the value of the first "key: value" detail line
// (case-insensitive key, an optional leading "- ", surrounding blanks dropped from
// the left of the value and trailing blanks, tabs and CRs from its right).
func DetailValue(key string, details []string) string {
	keyMu.Lock()
	re, ok := keyPrefix[key]
	if !ok {
		re = regexp.MustCompile(`^[ \t]*(-[ \t]+)?` + regexp.QuoteMeta(strings.ToLower(key)) + `[ \t]*:[ \t]*`)
		keyPrefix[key] = re
	}
	keyMu.Unlock()
	for _, d := range details {
		if loc := re.FindStringIndex(strings.ToLower(d)); loc != nil {
			return strings.TrimRight(d[loc[1]:], " \t\r")
		}
	}
	return ""
}

// StripRouteLines is strip_route_lines: the details without the lines that steer the
// loop (engine, model, role, depends, approve), which the session must not see as criteria.
func StripRouteLines(details []string) []string {
	var out []string
	for _, d := range details {
		if !routeLine.MatchString(d) {
			out = append(out, d)
		}
	}
	return out
}
