// Package history reads logs/history.tsv (one row per unit of work) and prints the
// --stats table and the --report summary. It ports the "Stats" and "Report"
// sections of tests/oracle/run-legacy.sh, awk arithmetic and byte-based column padding
// included: parity first, tidier alignment after the cutover.
//
// Columns (1-based, as awk numbers them): 1 ts, 2 mode, 3 engine, 4 model,
// 5 outcome, 6 pr, 7 fixes, 8 sessions, 9 tokens, 10 cost, 11 secs, 12 graph, 13 item.
package history

import (
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/yildirimarda/agentloop/internal/safefs"
	"github.com/yildirimarda/agentloop/internal/strs"
)

// File is the history file, relative to the project root.
const File = "logs/history.tsv"

// Row is one history line split on tabs.
type Row []string

// F returns field i (1-based), "" when the row is shorter.
func (r Row) F(i int) string {
	if i < 1 || i > len(r) {
		return ""
	}
	return r[i-1]
}

var numPrefix = regexp.MustCompile(`^[ \t]*[-+]?([0-9]+\.?[0-9]*|\.[0-9]+)([eE][-+]?[0-9]+)?`)
var wholeNum = regexp.MustCompile(`^[ \t]*[-+]?([0-9]+\.?[0-9]*|\.[0-9]+)([eE][-+]?[0-9]+)?[ \t]*$`)

// Num is awk's string to number: the leading decimal number, else 0.
func Num(s string) float64 {
	m := numPrefix.FindString(s)
	if m == "" {
		return 0
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(m), 64)
	if err != nil {
		return 0
	}
	return v
}

// IsZero is awk's `$n == 0` for a field: true only when the field looks like a number equal to 0.
func IsZero(s string) bool { return wholeNum.MatchString(s) && Num(s) == 0 }

// Load reads the file into a header-less list of rows; ok is false when it is missing or empty.
func Load(path string) (rows []Row, lines int, ok bool) {
	b, err := os.ReadFile(path)
	if err != nil || len(b) == 0 {
		return nil, 0, false
	}
	text := strings.TrimSuffix(string(b), "\n")
	all := strings.Split(text, "\n")
	lines = strings.Count(string(b), "\n")
	for _, l := range all[1:] {
		rows = append(rows, Row(strings.Split(l, "\t")))
	}
	return rows, lines, true
}

// pad is printf's %-Ns, which counts bytes (awk does, and so does this port).
func pad(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return s + strings.Repeat(" ", n-len(s))
}

func lpad(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return strings.Repeat(" ", n-len(s)) + s
}

func substr(s string, n int) string {
	return strs.CutBytes(s, n)
}

const noHistory = "no history yet — logs/history.tsv fills in as the loop works (one row per item)"

type acc struct {
	n, m, f, e, h int
	t, c, s       float64
}

// Stats is --stats.
func Stats(w io.Writer, path string) {
	rows, _, ok := Load(path)
	if !ok {
		fmt.Fprintln(w, noHistory)
		return
	}
	fmt.Fprintln(w, "per engine · model (plan items, tasks, issues and reviews):")
	fmt.Fprintf(w, "  %s %5s %6s %6s %5s %5s %9s %8s %6s\n", pad("engine · model", 44), "items", "merged", "1st-CI", "empty", "human", "avg tok", "cost $", "avg m")
	by := map[string]*acc{}
	for _, r := range rows {
		if r.F(2) == "init" || r.F(2) == "replan" {
			continue
		}
		k := r.F(3) + " · " + r.F(4)
		a := by[k]
		if a == nil {
			a = &acc{}
			by[k] = a
		}
		a.n++
		if r.F(5) == "merged" {
			a.m++
			if IsZero(r.F(7)) {
				a.f++
			}
		}
		switch r.F(5) {
		case "no-pr", "no-pr-commits":
			a.e++
		case "blocked", "ci-failed", "not-merged":
			a.h++
		}
		a.t += Num(r.F(9))
		a.c += Num(r.F(10))
		a.s += Num(r.F(11))
	}
	var lines []string
	for k, a := range by {
		lines = append(lines, fmt.Sprintf("  %s %5d %6d %6d %5d %5d %9d %8.3f %6.1f", pad(substr(k, 44), 44), a.n, a.m, a.f, a.e, a.h, int(a.t/float64(a.n)), a.c, a.s/float64(a.n)/60))
	}
	sort.Strings(lines)
	for _, l := range lines {
		fmt.Fprintln(w, l)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  merged = landed on the default branch · 1st-CI = merged without a CI-fix session")
	fmt.Fprintln(w, "  empty = session produced nothing · human = blocked, CI still red, or never merged")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "last 5:")
	last := rows
	if len(last) > 5 {
		last = last[len(last)-5:]
	}
	for _, r := range last {
		pr := ""
		if r.F(6) != "-" {
			pr = "#" + r.F(6)
		}
		fmt.Fprintf(w, "  %s  %s %s %s %s\n", substr(r.F(1), 16), pad(r.F(2), 7), pad(r.F(5), 13), pad(pr, 6), substr(r.F(13), 60))
	}
}

// awkStr is how awk prints a number with %s: integers plainly, others with %.6g.
func awkStr(x float64) string {
	if x == math.Trunc(x) && math.Abs(x) < 1e16 {
		return strconv.FormatInt(int64(x), 10)
	}
	return fmt.Sprintf("%.6g", x)
}

func human(o string) bool { return o == "blocked" || o == "ci-failed" || o == "not-merged" }

func escHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	return strings.ReplaceAll(s, ">", "&gt;")
}

// Report is --report [html]. html writes logs/report.html next to the history file's directory (the working directory).
func Report(w io.Writer, path string, html bool) error {
	rows, lines, ok := Load(path)
	if !ok || lines-1 < 1 {
		fmt.Fprintln(w, noHistory)
		return nil
	}
	fmt.Fprintf(w, "report — %s\n", path)
	var first, last string
	var n, m, h, e, x int
	var t, c, s, f float64
	for _, r := range rows {
		n++
		if first == "" || r.F(1) < first {
			first = r.F(1)
		}
		if r.F(1) > last {
			last = r.F(1)
		}
		t += Num(r.F(9))
		c += Num(r.F(10))
		s += Num(r.F(11))
		f += Num(r.F(7))
		switch o := r.F(5); {
		case o == "merged":
			m++
		case human(o):
			h++
		case o == "no-pr" || o == "no-pr-commits":
			e++
		default:
			x++
		}
	}
	fmt.Fprintf(w, "  %d rows, %s to %s\n", n, substr(first, 10), substr(last, 10))
	fmt.Fprintf(w, "  result : %d merged · %d need a human · %d empty · %d other (per attempt)\n", m, h, e, x)
	fmt.Fprintf(w, "  effort : %d tokens · cost $%.3f · %dh%02dm · %d fix sessions\n", int(t), c, int(s/3600), int(math.Mod(s, 3600)/60), int(f))
	fmt.Fprintln(w)
	fmt.Fprintln(w, "last 20 (newest first):")
	tail := rows
	if len(tail) > 20 {
		tail = tail[len(tail)-20:]
	}
	for i := len(tail) - 1; i >= 0; i-- {
		r := tail[i]
		pr := ""
		if r.F(6) != "-" {
			pr = "#" + r.F(6)
		}
		fmt.Fprintf(w, "  %s  %s %s %s %4.0fm  $%-7.3f fixes %d  %s\n", substr(r.F(1), 16), pad(r.F(5), 13), pad(pr, 6), pad(substr(r.F(3)+" · "+r.F(4), 28), 28), Num(r.F(11))/60, Num(r.F(10)), int(Num(r.F(7))), substr(r.F(13), 50))
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "most expensive:")
	type exp struct {
		cost, tok float64
		line      string
		r         Row
	}
	var ex []exp
	for _, r := range rows {
		if Num(r.F(10)) > 0 || Num(r.F(9)) > 0 {
			cs, ts := Num(r.F(10)), Num(r.F(9))
			ex = append(ex, exp{cs, ts, awkStr(cs) + "\t" + awkStr(ts) + "\t" + strings.Join(r, "\t"), r})
		}
	}
	sort.SliceStable(ex, func(i, j int) bool {
		if ex[i].cost != ex[j].cost {
			return ex[i].cost > ex[j].cost
		}
		if ex[i].tok != ex[j].tok {
			return ex[i].tok > ex[j].tok
		}
		return ex[i].line < ex[j].line
	})
	for i := 0; i < len(ex) && i < 5; i++ {
		fmt.Fprintf(w, "  $%s %s tok  %s %s\n", pad(fmt.Sprintf("%.3f", ex[i].cost), 8), lpad(strconv.Itoa(int(ex[i].tok)), 9), pad(ex[i].r.F(5), 13), substr(ex[i].r.F(13), 60))
	}
	if len(ex) == 0 {
		fmt.Fprintln(w, "  (no cost or token figures recorded)")
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "most retried (CI or verify fix sessions):")
	type ret struct {
		fixes float64
		line  string
		r     Row
	}
	var rt []ret
	for _, r := range rows {
		if Num(r.F(7)) > 0 {
			rt = append(rt, ret{Num(r.F(7)), strconv.Itoa(int(Num(r.F(7)))) + "\t" + strings.Join(r, "\t"), r})
		}
	}
	sort.SliceStable(rt, func(i, j int) bool {
		if rt[i].fixes != rt[j].fixes {
			return rt[i].fixes > rt[j].fixes
		}
		return rt[i].line < rt[j].line
	})
	for i := 0; i < len(rt) && i < 5; i++ {
		fmt.Fprintf(w, "  %d fixes  %s %s\n", int(rt[i].fixes), pad(rt[i].r.F(5), 13), substr(rt[i].r.F(13), 60))
	}
	if len(rt) == 0 {
		fmt.Fprintln(w, "  (none)")
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "waiting for a human (latest state of each item):")
	lastOf := map[string]int{}
	for i, r := range rows {
		lastOf[r.F(13)] = i
	}
	found := false
	for i := len(rows) - 1; i >= 0; i-- {
		r := rows[i]
		if lastOf[r.F(13)] != i {
			continue
		}
		what := ""
		switch r.F(5) {
		case "blocked":
			what = "labelled blocked: read the PR, fix or answer it"
		case "ci-failed":
			what = "CI still red: fix on the PR branch or ./run.sh --resume"
		case "not-merged":
			what = "not merged within --timeout: check the PR"
		case "token-cap":
			what = "stopped at MAX_ITEM_TOKENS: split the item or raise the cap, then ./run.sh --resume"
		}
		if what != "" {
			found = true
			pr := ""
			if r.F(6) != "-" {
				pr = "#" + r.F(6)
			}
			fmt.Fprintf(w, "  %s %s\n         -> %s\n", pad(pr, 6), substr(r.F(13), 70), what)
		}
	}
	if !found {
		fmt.Fprintln(w, "  (nothing)")
	}
	if html {
		if err := os.MkdirAll("logs", 0o755); err != nil {
			return err
		}
		var b strings.Builder
		b.WriteString("<!doctype html><meta charset=\"utf-8\"><title>agentloop report</title>\n")
		b.WriteString("<style>body{font:14px system-ui;margin:2rem}table{border-collapse:collapse}td,th{border:1px solid #ccc;padding:.25rem .6rem;text-align:left}th{background:#f3f3f3}.merged{color:#1a7f37}.human{color:#b42318}</style>\n")
		fmt.Fprintf(&b, "<h1>agentloop report</h1><p>%d rows from <code>%s</code></p>\n", lines-1, path)
		b.WriteString("<table><tr><th>time (UTC)</th><th>mode</th><th>result</th><th>PR</th><th>engine · model</th><th>fixes</th><th>minutes</th><th>tokens</th><th>cost $</th><th>item</th></tr>\n")
		for i := len(rows) - 1; i >= 0; i-- {
			r := rows[i]
			cls := ""
			if r.F(5) == "merged" {
				cls = "merged"
			} else if human(r.F(5)) {
				cls = "human"
			}
			pr := ""
			if r.F(6) != "-" {
				pr = "#" + escHTML(r.F(6))
			}
			fmt.Fprintf(&b, "<tr><td>%s</td><td>%s</td><td class=\"%s\">%s</td><td>%s</td><td>%s</td><td>%s</td><td>%.1f</td><td>%s</td><td>%.3f</td><td>%s</td></tr>\n",
				escHTML(substr(r.F(1), 16)), escHTML(r.F(2)), cls, escHTML(r.F(5)), pr, escHTML(r.F(3)+" · "+r.F(4)), escHTML(r.F(7)), Num(r.F(11))/60, escHTML(r.F(9)), Num(r.F(10)), escHTML(r.F(13)))
		}
		b.WriteString("</table>\n")
		if err := safefs.WriteFile("logs/report.html", []byte(b.String()), 0o644); err != nil {
			return err
		}
		fmt.Fprintln(w)
		fmt.Fprintln(w, "wrote logs/report.html")
	}
	return nil
}
