// Package prompts builds the texts the loop hands to the agent. The wording lives in
// tmpl/*.tmpl, generated from the prompt functions of tests/oracle/run-legacy.sh by scripts/gen-prompts.sh
// (each function run with @@NAME@@ in place of its inputs); this file fills them in. A project
// file may later override a template; until the bash loop is retired run.sh stays the source.
package prompts

import (
	"embed"
	"strings"
)

//go:embed tmpl/*.tmpl
var files embed.FS

func tmpl(name string) string {
	b, err := files.ReadFile("tmpl/" + name + ".tmpl")
	if err != nil {
		panic("prompts: no template " + name)
	}
	return string(b)
}

// fill replaces every @@KEY@@ in one pass, so a value that happens to contain a marker is left alone.
func fill(t string, kv map[string]string) string {
	var args []string
	for k, v := range kv {
		args = append(args, "@@"+k+"@@", v)
	}
	return strings.NewReplacer(args...).Replace(t)
}

func indent4(s string) string {
	s = strings.TrimSuffix(s, "\n")
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = "    " + l
	}
	return strings.Join(lines, "\n")
}

// Skills says which skills are installed: prompts name a skill only when it exists (an --only
// install may lack them).
type Skills struct {
	Dir     string   // .agents/skills
	Present []string // names of the installed skills
}

func (s Skills) has(name string) bool {
	for _, p := range s.Present {
		if p == name {
			return true
		}
	}
	return false
}

// LoadLine is skill_load_line: "Load the skill X first ..." when X is installed, "" otherwise.
func (s Skills) LoadLine(name string) string {
	if !s.has(name) {
		return ""
	}
	return "Load the skill " + name + " first (" + s.Dir + "/" + name + "/SKILL.md) and follow it.\n"
}

// Names is skills_present: the subset of names that is installed, comma separated.
func (s Skills) Names(names ...string) string {
	var out []string
	for _, n := range names {
		if s.has(n) {
			out = append(out, n)
		}
	}
	return strings.Join(out, ", ")
}

// inline is a function that bash calls inside $(...): its trailing newlines are dropped.
func inline(s string) string { return strings.TrimRight(s, "\n") }

// Nudge is prompt_nudge: a session ended before it committed; ask the same engine once to finish.
func Nudge(item string) string {
	if item == "" {
		return tmpl("nudge_noitem")
	}
	return fill(tmpl("nudge"), map[string]string{"ITEM": item})
}

// CIFix is prompt_ci_fix.
func CIFix(sk Skills, item, pr, log string) string {
	return fill(tmpl("ci_fix"), map[string]string{"ITEM": item, "PR": pr, "LOG": log,
		"SKILL_LOAD:agentloop-ci-fix": inline(sk.LoadLine("agentloop-ci-fix"))})
}

// Conflict is prompt_conflict: a merge of the base branch is in progress and stopped on conflicts.
func Conflict(sk Skills, base, item, pr, files string) string {
	return fill(tmpl("conflict"), map[string]string{"SKILL_TOP": sk.LoadLine("agentloop-merge-conflicts"), "BASE_BRANCH": base, "ITEM": item, "PR": pr, "FILES": files})
}

// VerifyFix, ItemVerifyFix, HostVerifyFix and PRReview are the prompts of the local gates and the review.
func VerifyFix(base, item, pr, log string) string {
	return fill(tmpl("verify_fix"), map[string]string{"BASE_BRANCH": base, "ITEM": item, "PR": pr, "LOG": log})
}
func ItemVerifyFix(base, item, pr, log string) string {
	return fill(tmpl("item_verify_fix"), map[string]string{"BASE_BRANCH": base, "ITEM": item, "PR": pr, "LOG": log})
}
func HostVerifyFix(base, item, pr string) string {
	return fill(tmpl("host_verify_fix"), map[string]string{"BASE_BRANCH": base, "ITEM": item, "PR": pr})
}
func PRReview(base, item, pr string) string {
	return fill(tmpl("pr_review"), map[string]string{"BASE_BRANCH": base, "ITEM": item, "PR": pr})
}

// Lint is prompt_lint (--lint-plan).
func Lint() string { return tmpl("lint") }

// Init is prompt_init (--init): bootstrap a plan from a description.
func Init(sk Skills, argText string) string {
	return fill(tmpl("init"), map[string]string{"ARG_TEXT": argText, "SKILL_LOAD:agentloop-plan-items": inline(sk.LoadLine("agentloop-plan-items"))})
}

// Replan is prompt_replan; ambitious asks for a bigger next wave.
func Replan(sk Skills, ambitious bool) string {
	name := "replan"
	if ambitious {
		name = "replan_ambitious"
	}
	return fill(tmpl(name), map[string]string{"SKILL_LOAD:agentloop-plan-items": sk.LoadLine("agentloop-plan-items")})
}

// GraphSection is graph_section: the knowledge graph's answer for the task, "" when there is none.
func GraphSection(graph string) string {
	if graph == "" {
		return ""
	}
	return fill(tmpl("graph_section"), map[string]string{"GRAPH": graph})
}

// LearnClause, DiscoveryClause and BranchClause are the fragments every item prompt shares.
func LearnClause(learn bool, skillsDir string) string {
	if learn {
		return fill(tmpl("learn_on"), map[string]string{"SKILLS_DIR": skillsDir})
	}
	return fill(tmpl("learn_off"), map[string]string{"SKILLS_DIR": skillsDir})
}
func DiscoveryClause(discover bool) string {
	if discover {
		return tmpl("discovery_on")
	}
	return tmpl("discovery_off")
}
func BranchClause(resume bool, base string) string {
	if resume {
		return fill(tmpl("branch_resume"), map[string]string{"BASE_BRANCH": base})
	}
	return tmpl("branch_fresh")
}

// ItemOptions are the settings an item prompt reads.
type ItemOptions struct {
	Learn, Discover, Resume bool
	Base                    string
	Skills                  Skills
}

// Item is prompt_item: the prompt of one plan item. details are the item's indented lines under it
// (without routing lines), role the text of its role file, graph the knowledge graph's answer.
func Item(o ItemOptions, item, details, graph, role string) string {
	t := tmpl("item")
	block := func(start string) (string, string) { // the optional block that begins with start, up to its blank line
		i := strings.Index(t, start)
		if i < 0 { // a renamed block is left alone, not a panic
			return "", start
		}
		j := len(t)
		if k := strings.Index(t[i:], "\n\n"); k >= 0 {
			j = i + k + 2
		}
		return t[i:j], start
	}
	if details == "" {
		b, _ := block("Details and acceptance criteria")
		t = strings.Replace(t, b, "", 1)
	}
	if role == "" {
		b, _ := block("Your role for this item")
		t = strings.Replace(t, b, "", 1)
	}
	present := o.Skills.Names("agentloop-graph-navigation", "agentloop-testing", "agentloop-pull-request")
	if present == "" {
		if i := strings.Index(t, "\nSkills that usually matter here"); i >= 0 {
			t = t[:i]
		}
	}
	return fill(t, map[string]string{
		"ITEM": item, "DETAILS": strings.TrimPrefix(indent4(details), "    "), "ROLE": strings.TrimPrefix(indent4(role), "    "),
		"GRAPH_SECTION": GraphSection(graph),
		"BRANCH_CLAUSE": inline(BranchClause(o.Resume, o.Base)),
		"DISCOVERY":     inline(DiscoveryClause(o.Discover)),
		"LEARN":         inline(LearnClause(o.Learn, o.Skills.Dir)),
		"SKILLS_DIR":    o.Skills.Dir, "SKILLS_PRESENT": present,
	})
}

// Issue is prompt_issue (--issue N): the issue text, and the comments of those a session may read.
func Issue(num, title, author, body, comments string, trustInput bool) string {
	name := "issue"
	switch {
	case comments != "" && trustInput:
		name = "issue_comments"
	case comments != "":
		name = "issue_comments_maint"
	}
	return fill(tmpl(name), map[string]string{"ISSUE_NUM": num, "TITLE": title, "AUTHOR": author, "BODY": body, "COMMENTS": comments})
}

// Review is prompt_review (--address-review N).
func Review(pr, title, branch, feedback string, planPR bool) string {
	name := "review"
	if planPR {
		name = "review_plan"
	}
	return fill(tmpl(name), map[string]string{"REVIEW_PR": pr, "TITLE": title, "BRANCH": branch, "FEEDBACK": feedback})
}
