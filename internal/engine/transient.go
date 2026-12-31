package engine

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	nonTransientRe = regexp.MustCompile(`(?i)invalid api key|unauthori[sz]ed|insufficient|credit|quota exceeded|context length|payment|forbidden|content policy`)
	transientRe    = regexp.MustCompile(`(?i)rate.?limit|too many requests|overloaded|timed? ?out|temporar|unavailable|cannot connect|unable to connect|connection (reset|refused|closed|error)|econnreset|socket hang|try again|server error|bad gateway|gateway time|\b(429|500|502|503|504|529)\b`)
	transientCodes = map[int]bool{408: true, 409: true, 425: true, 429: true, 500: true, 502: true, 503: true, 504: true, 520: true, 521: true, 522: true, 523: true, 524: true, 529: true}
	whitespaceRuns = regexp.MustCompile(`[\n\r\t]+`)
)

// TransientError is session_transient_error: it succeeds only when the session's LAST event is a
// transient provider error (nothing ran after it), or an opencode step that ended with reason
// "length": the model spent its whole output limit (typically on reasoning) and the session
// silently ended. Auth, billing, context-length and other 4xx errors are not transient.
// code is "length", the HTTP status, or "error"; retryAfter is in seconds (0 = none given).
func TransientError(log string) (code, msg string, retryAfter float64, ok bool) {
	ev := Events(log)
	if len(ev) == 0 {
		return "", "", 0, false
	}
	last := ev[len(ev)-1]
	if ToString(Get(last, "type")) == "step_finish" && Get(last, "part", "reason") == "length" {
		return "length", "the model ran out of output tokens (mostly reasoning) before finishing a step", 0, true
	}
	idx := -1
	for i, e := range ev {
		t := ToString(Get(e, "type"))
		if t == "error" || t == "turn.failed" || (t == "result" && Get(e, "is_error") == true) {
			idx = i
		}
	}
	if idx < 0 {
		return "", "", 0, false
	}
	for _, e := range ev[idx+1:] {
		switch ToString(Get(e, "type")) {
		case "step_finish", "tool_use", "assistant", "turn.completed", "item.completed":
			return "", "", 0, false
		}
	}
	x := ev[idx]
	d := asObj(Or(Get(x, "error", "data"), Get(x, "error"), x))
	status := Or(Get(d, "statusCode"), Get(d, "status"), Get(x, "api_error_status"))
	m := ToString(Or(Get(d, "message"), Get(x, "result"), Get(x, "message"), ToString(Get(x, "error")), ""))
	m = whitespaceRuns.ReplaceAllString(m, " ")
	if v, err := strconv.ParseFloat(strings.TrimSpace(ToString(Or(Get(d, "responseHeaders", "retry-after"), ""))), 64); err == nil {
		retryAfter = v
	}
	var transient bool
	switch {
	case status != nil:
		n, err := strconv.Atoi(ToString(status))
		transient = err == nil && transientCodes[n]
	case nonTransientRe.MatchString(m):
		transient = false
	default:
		transient = Get(d, "isRetryable") == true || transientRe.MatchString(m)
	}
	if !transient {
		return "", "", 0, false
	}
	code = "error"
	if status != nil {
		code = ToString(status)
	}
	return code, Slice(m, 0, 140), retryAfter, true
}
