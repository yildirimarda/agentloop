// Package plan reads PLAN.md: the checkbox items, their indented detail lines,
// "depends:" holds and the plan lint. It ports plan_count, plan_pick, plan_next,
// plan_details, plan_details_for and plan_lint of tests/oracle/run-legacy.sh, including the
// awk program's exact reading rules.
package plan

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

// File is the plan's path, relative to the project root.
const File = "PLAN.md"

var (
	openRe    = regexp.MustCompile(`^[[:space:]]*- \[ \]`)
	doneRe    = regexp.MustCompile(`^[[:space:]]*- \[[xX]\]`)
	openText  = regexp.MustCompile(`^[[:space:]]*- \[ \][[:space:]]*`)
	boxRe     = regexp.MustCompile(`^[[:space:]]*- \[[ xX]\]`)
	blankRe   = regexp.MustCompile(`^[[:space:]]*$`)
	indentRe  = regexp.MustCompile(`^(  |\t)`)
	dependsRe = regexp.MustCompile(`^(-[[:space:]]+)?depends:[[:space:]]*`)
)

// Plan is the lines of a PLAN.md.
type Plan struct{ Lines []string }

// Load reads a plan file; a missing file is an error the caller words.
func Load(path string) (*Plan, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(string(b)), nil
}

// Parse splits text into lines the way awk reads records: on newlines, no final empty record.
func Parse(text string) *Plan {
	if text == "" {
		return &Plan{}
	}
	text = strings.TrimSuffix(text, "\n")
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSuffix(l, "\r") // a CRLF file must not put \r into item texts
	}
	return &Plan{Lines: lines}
}

// Remaining counts the lines that are open checkboxes; DoneCount the ticked ones.
func (p *Plan) Remaining() int { return p.count(openRe) }
func (p *Plan) DoneCount() int { return p.count(doneRe) }

func (p *Plan) count(re *regexp.Regexp) int {
	n := 0
	for _, l := range p.Lines {
		if re.MatchString(l) {
			n++
		}
	}
	return n
}

type open struct {
	text    string
	details []string
	held    bool
}

// openItems lists the open items with their details and whether a depends: line holds them.
func (p *Plan) openItems() []open {
	var items []open
	var lines []int
	for k, l := range p.Lines {
		if openRe.MatchString(l) {
			items = append(items, open{text: openText.ReplaceAllString(l, "")})
			lines = append(lines, k)
		}
	}
	for o := range items {
		for j := lines[o] + 1; j < len(p.Lines); j++ {
			l := p.Lines[j]
			if blankRe.MatchString(l) || !indentRe.MatchString(l) || boxRe.MatchString(l) {
				break
			}
			d := indentRe.ReplaceAllString(l, "")
			items[o].details = append(items[o].details, d)
			if dependsRe.MatchString(d) {
				v := strings.TrimSpace(dependsRe.ReplaceAllString(d, ""))
				if v != "" {
					for q := range items {
						if q != o && strings.Contains(items[q].text, v) {
							items[o].held = true
						}
					}
				}
			}
		}
	}
	return items
}

// Pick is plan_pick: mode "text" returns the next open item to work on (the first
// not held back and not in skip), "details" its detail lines, "waiting" the items
// held back by depends:. The result has one entry per output line.
func (p *Plan) Pick(mode string, skip []string) []string {
	skipped := map[string]bool{}
	for _, s := range skip {
		if s != "" {
			skipped[s] = true
		}
	}
	var waiting []string
	for _, it := range p.openItems() {
		if skipped[it.text] {
			continue
		}
		if it.held {
			if mode == "waiting" {
				waiting = append(waiting, it.text)
			}
			continue
		}
		switch mode {
		case "waiting":
			continue
		case "text":
			return []string{it.text}
		default:
			return it.details
		}
	}
	return waiting
}

// Next is plan_next: the text of the next item, or false when nothing is left.
func (p *Plan) Next(skip []string) (string, bool) {
	t := p.Pick("text", skip)
	if len(t) == 0 || t[0] == "" {
		return "", false
	}
	return t[0], true
}

// DetailsFor is plan_details_for: the details of the named open item, read from this
// copy of the plan (--resume reads the default branch's copy, where it is still open).
func (p *Plan) DetailsFor(want string) []string {
	found := false
	var out []string
	for _, l := range p.Lines {
		if !found {
			if openRe.MatchString(l) && openText.ReplaceAllString(l, "") == want {
				found = true
			}
			continue
		}
		if blankRe.MatchString(l) || !indentRe.MatchString(l) || boxRe.MatchString(l) {
			break
		}
		out = append(out, indentRe.ReplaceAllString(l, ""))
	}
	return out
}

var lintGroups = []struct {
	re  *regexp.Regexp
	msg string
}{
	{regexp.MustCompile(`^[[:space:]]*([*+]|[0-9]+[.)])[[:space:]]+\[[ xX]?\]`), `checkbox under "*", "+" or a number — the loop only reads "- [ ]"`},
	{regexp.MustCompile(`^[[:space:]]*-\[[ xX]?\]`), `no space between "-" and "[" — invisible to the loop`},
	{regexp.MustCompile(`^[[:space:]]*- \[\]`), `"[]" needs a space inside: "[ ]"`},
	{regexp.MustCompile(`^[[:space:]]*- \[[ xX]\][^[:space:]]`), `no space after "]"`},
}

// Lint is plan_lint: lines that look like items but are invisible to the loop, then
// open items that appear twice (sorted). One finding per entry.
func (p *Plan) Lint() []string {
	var out []string
	for _, g := range lintGroups {
		for i, l := range p.Lines {
			if g.re.MatchString(l) {
				out = append(out, fmt.Sprintf("line %d: %s", i+1, g.msg))
			}
		}
	}
	seen := map[string]int{}
	for _, l := range p.Lines {
		if openRe.MatchString(l) {
			seen[openText.ReplaceAllString(l, "")]++
		}
	}
	var dups []string
	for t, n := range seen {
		if n > 1 {
			dups = append(dups, t)
		}
	}
	sort.Strings(dups)
	for _, t := range dups {
		out = append(out, "duplicate open item: "+t)
	}
	return out
}
