package flow

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/yildirimarda/agentloop/internal/skills"
)

var openLineRe = regexp.MustCompile(`^[[:space:]]*- \[ \]`)
var openPrefix = regexp.MustCompile(`^[[:space:]]*- \[ \][[:space:]]*`)

func openItems(path string) []string {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var out []string
	for _, l := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
		if openLineRe.MatchString(l) {
			out = append(out, l)
		}
	}
	return out
}

// PlanAdditions is show_plan_additions: the open items that appeared in PLAN.md since the snapshot
// (a diff of the "- [ ]" lines, new lines only), as the lines to print. before is the snapshot file.
func PlanAdditions(before, plan string) []string {
	if _, err := os.Stat(before); err != nil {
		return nil
	}
	if _, err := os.Stat(plan); err != nil {
		return nil
	}
	old := map[string]int{}
	for _, l := range openItems(before) {
		old[l]++
	}
	var added []string
	for _, l := range openItems(plan) {
		if old[l] > 0 {
			old[l]--
			continue
		}
		added = append(added, "    + "+openPrefix.ReplaceAllString(l, ""))
	}
	if len(added) == 0 {
		return nil
	}
	return append([]string{"  the agent added to the plan:"}, added...)
}

// NewSkills is show_new_skills: the skills that reached the default branch with a merge, one line
// each, so a human sees (and can prune) what sessions record. before is the list of skill files
// taken before the session, one path per line. It returns the lines to print and how many skills it found.
func NewSkills(before, dir string) (lines []string, added int) {
	b, err := os.ReadFile(before)
	if err != nil {
		return nil, 0
	}
	had := map[string]bool{}
	for _, l := range strings.Split(string(b), "\n") {
		if l != "" {
			had[l] = true
		}
	}
	for _, f := range skills.List(dir) {
		if had[f] {
			continue
		}
		added++
		d := skills.Field(f, "description")
		if r := []rune(d); len(r) > 90 {
			d = string(r[:90])
		}
		name := f[strings.LastIndex(f[:strings.LastIndex(f, "/")], "/")+1 : strings.LastIndex(f, "/")]
		lines = append(lines, fmt.Sprintf("    + %s — %s", name, d))
	}
	if added == 0 {
		return nil, 0
	}
	return append([]string{"  the agent recorded a skill for later sessions:"}, lines...), added
}
