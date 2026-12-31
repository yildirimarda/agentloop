// Package session runs one agent session and guards it: provider rate limits, retries after
// transient errors, the stall, token-cap and loop watchdogs. This file ports the "Rate limits"
// section of tests/oracle/run-legacy.sh.
package session

import (
	"bufio"
	"fmt"
	"github.com/yildirimarda/agentloop/internal/safefs"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/yildirimarda/agentloop/internal/engine"
	"github.com/yildirimarda/agentloop/internal/execx"
)

// Limits are the provider limits to stay under; 0 means unlimited.
type Limits struct{ RPM, RPD, TPM, TPD, ITPM, OTPM int }

// Any reports whether a limit is configured at all.
func (l Limits) Any() bool { return l.RPM+l.RPD+l.TPM+l.TPD+l.ITPM+l.OTPM > 0 }

// Clock is time as the limiter sees it, so tests never sleep for real.
type Clock struct {
	Now   func() time.Time
	Sleep func(time.Duration)
}

func (c Clock) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}
func (c Clock) sleep(d time.Duration) {
	if c.Sleep != nil {
		c.Sleep(d)
		return
	}
	time.Sleep(d)
}

// Limiter paces model requests. Every request is recorded in the ledger ("epoch input output" per
// line) and, whenever one more request of the same size would break a limit, the session container
// is PAUSED until enough of the window has passed. Nothing is lost: the agent stops mid-thought and
// goes on after the pause. The ledger survives between sessions and runs, so a daily budget holds
// across a whole day of runs.
type Limiter struct {
	Limits    Limits
	Ledger    string // logs/.rate-usage
	Clock     Clock
	Run       execx.Runner
	Container func() string // name of the running session container, "" when none
	LogFile   string        // touched while waiting, to keep the stall watchdog quiet
	Status    func(string)  // lines for stderr
	Cache     bool          // RATE_CACHE: count cached prompt tokens toward the input
	Why       string        // what the last wait was for
	lastID    string
}

// Record appends one request to the ledger.
func (l *Limiter) Record(in, out int) {
	f, err := safefs.OpenAppend(l.Ledger, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%d %d %d\n", l.Clock.now().Unix(), in, out)
}

type entry struct{ t, in, out int64 }

func (l *Limiter) entries() []entry {
	f, err := os.Open(l.Ledger)
	if err != nil {
		return nil
	}
	defer f.Close()
	var es []entry
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) < 1 {
			continue
		}
		var e entry
		e.t, _ = strconv.ParseInt(fs[0], 10, 64)
		if len(fs) > 1 {
			e.in, _ = strconv.ParseInt(fs[1], 10, 64)
		}
		if len(fs) > 2 {
			e.out, _ = strconv.ParseInt(fs[2], 10, 64)
		}
		es = append(es, e)
	}
	return es
}

// Prune drops ledger lines older than a day so the file stays small.
func (l *Limiter) Prune() {
	es := l.entries()
	if len(es) == 0 {
		return
	}
	cut := l.Clock.now().Unix() - 86400
	var b strings.Builder
	for _, e := range es {
		if e.t > cut {
			fmt.Fprintf(&b, "%d %d %d\n", e.t, e.in, e.out)
		}
	}
	_ = safefs.WriteFile(l.Ledger, []byte(b.String()), 0o644)
}

// WaitFor is rate_wait_for: seconds until one more request fits a limit, 0 = go now.
// metric is req, tok, in or out; est is the expected size of the next request in that metric.
func (l *Limiter) WaitFor(metric string, window, limit, est int64) int64 {
	now := l.Clock.now().Unix()
	var ts, vs []int64
	var sum int64
	for _, e := range l.entries() {
		if e.t > now-window {
			v := e.in + e.out
			switch metric {
			case "req":
				v = 1
			case "in":
				v = e.in
			case "out":
				v = e.out
			}
			ts, vs, sum = append(ts, e.t), append(vs, v), sum+v
		}
	}
	need := sum + est - limit
	if need <= 0 {
		return 0
	}
	var acc int64
	for i := range vs {
		acc += vs[i]
		if acc >= need {
			if w := ts[i] + window - now + 1; w > 0 {
				return w
			}
			return 1
		}
	}
	return 0 // one request alone exceeds the limit: waiting cannot help, go
}

// WaitSecs is rate_wait_secs: the longest wait over every configured limit and what it was for.
func (l *Limiter) WaitSecs(ein, eout int64) (secs int64, why string) {
	try := func(label, metric string, window, limit, est int64) {
		if x := l.WaitFor(metric, window, limit, est); x > secs {
			secs, why = x, fmt.Sprintf("%s (%d)", label, limit)
		}
	}
	lim := l.Limits
	if lim.RPM > 0 {
		try("RPM", "req", 60, int64(lim.RPM), 1)
	}
	if lim.RPD > 0 {
		try("RPD", "req", 86400, int64(lim.RPD), 1)
	}
	if lim.TPM > 0 {
		try("TPM", "tok", 60, int64(lim.TPM), ein+eout)
	}
	if lim.TPD > 0 {
		try("TPD", "tok", 86400, int64(lim.TPD), ein+eout)
	}
	if lim.ITPM > 0 {
		try("ITPM", "in", 60, int64(lim.ITPM), ein)
	}
	if lim.OTPM > 0 {
		try("OTPM", "out", 60, int64(lim.OTPM), eout)
	}
	return secs, why
}

// ClockIn is the HH:MM that is s seconds from now.
func (l *Limiter) ClockIn(s int64) string {
	return l.Clock.now().Add(time.Duration(s) * time.Second).Format("15:04")
}

func (l *Limiter) status(s string) {
	if l.Status != nil {
		l.Status(s)
	}
}

// Hold blocks until the limits allow one more request, pausing the session container (when there
// is one) so the agent does not keep working into a 429.
func (l *Limiter) Hold(ein, eout int64) {
	paused, shown := false, int64(0)
	name := ""
	for {
		w, why := l.WaitSecs(ein, eout)
		l.Why = why
		if w <= 0 {
			break
		}
		if !paused {
			name = ""
			if l.Container != nil {
				name = l.Container()
			}
			if name != "" {
				// no container to pause = the session already ended (this was its last request):
				// nothing is running into the limit, so do not wait here
				if !l.Run.Run(execx.Cmd{Name: "docker", Args: []string{"pause", name}}).OK() {
					return
				}
				paused = true
			}
		}
		l.status(fmt.Sprintf("  ⏸ rate limit %s: waiting %ds (until %s)", why, w, l.ClockIn(w)))
		for left := w; left > 0; {
			step := left
			if step > 20 {
				step = 20
			}
			l.Clock.sleep(time.Duration(step) * time.Second)
			left -= step
			if l.LogFile != "" {
				now := l.Clock.now()
				_ = os.Chtimes(l.LogFile, now, now)
			}
			shown += step
			if left > 0 && shown >= 600 {
				shown = 0
				l.status(fmt.Sprintf("  ⏸ still waiting for %s — %dm left", why, left/60))
			}
		}
	}
	if paused {
		l.Run.Run(execx.Cmd{Name: "docker", Args: []string{"unpause", name}})
	}
}

// RequestOf reads one transcript line the way rate_gate does and returns the tokens the model request
// just finished used (input, output) and its id ("-" when the engine has none).
func (l *Limiter) RequestOf(line string) (in, out int, id string, ok bool) {
	if !strings.Contains(line, "tokens") && !strings.Contains(line, "usage") {
		return 0, 0, "", false
	}
	e, parsed := engine.ParseLine(line)
	if !parsed {
		return 0, 0, "", false
	}
	cache := func(k int) int {
		if l.Cache {
			return k
		}
		return 0
	}
	n := func(v any) int { return int(engine.Num(v)) }
	switch engine.ToString(engine.Get(e, "type")) {
	case "step_finish":
		i, o, t := n(engine.Get(e, "part", "tokens", "input")), n(engine.Get(e, "part", "tokens", "output")), n(engine.Get(e, "part", "tokens", "total"))
		k := n(engine.Get(e, "part", "tokens", "cache", "read")) + n(engine.Get(e, "part", "tokens", "cache", "write"))
		if i+o+k == 0 {
			return t, 0, "-", true
		}
		return i + cache(k), o, "-", true
	case "turn.completed":
		i, k := n(engine.Get(e, "usage", "input_tokens")), n(engine.Get(e, "usage", "cached_input_tokens"))
		if !l.Cache {
			i = max(i-k, 0)
		}
		return i, n(engine.Get(e, "usage", "output_tokens")), "-", true
	case "assistant":
		if engine.Get(e, "message", "usage") == nil {
			return 0, 0, "", false
		}
		i := n(engine.Get(e, "message", "usage", "input_tokens"))
		k := n(engine.Get(e, "message", "usage", "cache_read_input_tokens")) + n(engine.Get(e, "message", "usage", "cache_creation_input_tokens"))
		id := "-"
		if v := engine.Or(engine.Get(e, "message", "id")); v != nil {
			id = engine.ToString(v)
		}
		return i + cache(k), n(engine.Get(e, "message", "usage", "output_tokens")), id, true
	}
	return 0, 0, "", false
}

// Gate is one step of the stage between the engine and the log: after each completed model request
// it records the tokens and holds if the next one would break a limit. One request per event:
// opencode step_finish, codex turn.completed, claude assistant messages (once per message id).
func (l *Limiter) Gate(line string) {
	in, out, id, ok := l.RequestOf(line)
	if !ok {
		return
	}
	if id != "-" && id == l.lastID {
		return
	}
	l.lastID = id
	l.Record(in, out)
	l.Hold(int64(in), int64(out))
}
