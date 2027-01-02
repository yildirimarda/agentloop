// Package flow holds what the loop does around a pull request: titles and labels, the risk and
// size holds, the verify gates, the review, and the one-off flows. This file ports the PR part of
// tests/oracle/run-legacy.sh (pr_title_and_body, ensure_automerge_label, risk_hold, size_hold,
// stop_for_flagged_pr, open_pr_from_bash).
package flow

import (
	"fmt"
	"github.com/yildirimarda/agentloop/internal/gitx"
	"github.com/yildirimarda/agentloop/internal/plan"
	"github.com/yildirimarda/agentloop/internal/strs"
	"regexp"
	"strings"

	"github.com/yildirimarda/agentloop/internal/dockerx"
	"github.com/yildirimarda/agentloop/internal/execx"
	"github.com/yildirimarda/agentloop/internal/ghx"
)

// TitleRE is what a pull request title must look like: a squash merge makes it the commit on the
// default branch, and release-please reads Conventional Commits from those.
var TitleRE = regexp.MustCompile(`^(feat|fix|chore|docs|test|refactor|perf|ci|build)(\(.+\))?!?: .+`)

// PR works on the pull request of the current item.
type PR struct {
	genPatterns []*regexp.Regexp // linguist-generated patterns of the base branch (old-git fallback), read once
	// Blocked reports a failed item or host verify gate: such a PR is held even when labelling it failed.
	Blocked func() bool
	GH      *ghx.Client
	D       *dockerx.Docker
	Run     execx.Runner
	Dir     string
	Info    func(string)
	Out     func(string)

	Item                string // the plan item text ("" for a task without one)
	Approve             string // the item's approve: line ("human" holds its PR)
	HumanPaths          string // HUMAN_PATHS: space separated globs
	MaxLines            int    // MAX_PR_LINES, 0 = off
	Base                string
	Leftover            bool // the work is a follow-up to an already merged PR
	Flag, HoldWhy       string
	KeepBranchAndReturn func(why, pr string)
}

func (p *PR) info(s string) {
	if p.Info != nil {
		p.Info(s)
	}
}
func (p *PR) out(s string) {
	if p.Out != nil {
		p.Out(s)
	}
}

func oneLine(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\t' || r == '\n' {
			return ' '
		}
		return r
	}, s)
}

// TitleAndBody gives a PR a Conventional Commit title and a body when it has none. A PR a human
// will merge later still gets a good title: the squash merge would use the branch name.
// Keep a title that already matches; else the newest matching commit subject; else "chore: <item>".
func (p *PR) TitleAndBody(pr string) {
	title := p.GH.Title(pr)
	if title == "" {
		return
	}
	heads := p.GH.CommitHeadlines(pr)
	if !TitleRE.MatchString(title) {
		newTitle := ""
		for _, l := range heads {
			if l == "" || strings.HasPrefix(l, "chore: tick plan item") {
				continue
			}
			if TitleRE.MatchString(l) {
				newTitle = l // the last match is the newest commit
			}
		}
		if newTitle == "" {
			short := oneLine(p.Item)
			if len(short) > 60 {
				short = strs.CutBytes(short, 60)
			}
			if short == "" {
				short = "agent work"
			}
			newTitle = "chore: " + short
		}
		if p.GH.SetTitle(pr, newTitle) {
			p.info(fmt.Sprintf("PR #%s title set to: %s", pr, newTitle))
		} else {
			p.info(fmt.Sprintf("could not retitle PR #%s (title: %s)", pr, title))
		}
	}
	if strings.TrimSpace(p.GH.Body(pr)) == "" {
		var list []string
		for _, h := range heads {
			if h != "" {
				list = append(list, "- "+h)
			}
		}
		item := p.Item
		if item == "" {
			item = "agent work"
		}
		if p.GH.SetBody(pr, "Plan item: "+item+"\n\nCommits:\n"+strings.Join(list, "\n")) {
			p.info(fmt.Sprintf("PR #%s had no description — added the item and its commits", pr))
		}
	}
}

// globToRegexp turns a shell case pattern into a regular expression: * matches any characters,
// slashes included, ? one character, [..] a class ([!..] negated), \ escapes.
func globToRegexp(g string) *regexp.Regexp {
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(g); i++ {
		c := g[i]
		switch c {
		case '*':
			b.WriteString("(?s:.*)")
		case '?':
			b.WriteString("(?s:.)")
		case '[':
			j := i + 1
			if j < len(g) && (g[j] == '!' || g[j] == '^') {
				j++
			}
			if j < len(g) && g[j] == ']' {
				j++
			}
			for j < len(g) && g[j] != ']' {
				j++
			}
			if j >= len(g) {
				b.WriteString(`\[`)
				continue
			}
			class := g[i+1 : j]
			if strings.HasPrefix(class, "!") {
				class = "^" + class[1:]
			}
			b.WriteString("[" + strings.ReplaceAll(class, `\`, `\\`) + "]")
			i = j
		case '\\':
			if i+1 < len(g) {
				i++
				b.WriteString(regexp.QuoteMeta(string(g[i])))
			} else {
				b.WriteString(`\\`)
			}
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	b.WriteString("$")
	re, err := regexp.Compile(b.String())
	if err != nil {
		return regexp.MustCompile(`^\x00$`)
	}
	return re
}

// lockfileNames are the lockfiles that do not count towards MAX_PR_LINES. A name ending in ".lock" is not enough:
// any file can be called that, and a big change hidden in one would pass the size cap.
var lockfileNames = map[string]bool{"package-lock.json": true, "pnpm-lock.yaml": true, "go.sum": true, "Package.resolved": true,
	"yarn.lock": true, "uv.lock": true, "poetry.lock": true, "Pipfile.lock": true, "Cargo.lock": true, "Gemfile.lock": true,
	"composer.lock": true, "flake.lock": true, "pubspec.lock": true, "Podfile.lock": true, "mix.lock": true, "bun.lock": true,
	"gradle.lockfile": true, "packages.lock.json": true}

// refreshBase fetches origin/<Base> again (in the container, like every other fetch) and forgets what was read
// from the old ref: the tracking ref lives under .git, where a session can rewrite it to point at its own head.
// false = the fetch failed, so nothing read from origin/<Base> can be trusted.
func (p *PR) refreshBase() bool {
	p.genPatterns = nil
	if p.D == nil {
		return true
	}
	return p.D.InContainer("git", "fetch", "-q", "origin", p.Base).OK()
}

// SizeHold holds a PR whose added plus deleted lines (GitHub's per-file counts) exceed MaxLines.
// Lockfiles and files marked linguist-generated in .gitattributes are not counted.
func (p *PR) SizeHold(pr string) bool {
	if p.MaxLines <= 0 {
		return false
	}
	total := 0
	if !p.refreshBase() {
		p.HoldWhy = "origin/" + p.Base + " could not be refreshed, so the size of the PR is unknown"
		return true
	}
	files, ok := p.GH.FilesOK(pr)
	if !ok { // fail closed: a PR whose size is unknown is not merged on its own
		p.HoldWhy = "GitHub did not return the files of the PR, so its size is unknown"
		return true
	}
	for _, f := range files {
		base := f.Path[strings.LastIndex(f.Path, "/")+1:]
		if lockfileNames[base] {
			continue
		}
		// attributes come from the base branch's root .gitattributes, read with git show: git check-attr would also
		// read .git/info/attributes, which a session can write to exempt every file
		if p.baseGenerated(f.Path) {
			continue
		}
		total += f.Added + f.Deleted
	}
	if total <= p.MaxLines {
		return false
	}
	p.HoldWhy = fmt.Sprintf("it changes %d lines, over MAX_PR_LINES=%d — please split it", total, p.MaxLines)
	return true
}

// RiskHold holds a PR for a human when its item says "approve: human", when it is too big, or when it
// changes a file matching one of the HUMAN_PATHS globs. HoldWhy says which.
func (p *PR) RiskHold(pr string) bool {
	p.HoldWhy = ""
	if p.Approve == "human" {
		p.HoldWhy = "the plan item says approve: human"
		return true
	}
	if p.SizeHold(pr) {
		return true
	}
	// The loop (and the host) read and run these after a merge, so a change to them always waits for a human,
	// whatever HUMAN_PATHS says. Add the automated label yourself to let such a PR merge.
	type rule struct {
		re      *regexp.Regexp
		trusted bool
	}
	var rules []rule
	for _, g := range gitx.TrustedPaths {
		rules = append(rules, rule{regexp.MustCompile("(?i)" + globToRegexp(g).String()), true}) // a case-insensitive checkout reaches the same file
	}
	for _, g := range strings.Fields(p.HumanPaths) {
		rules = append(rules, rule{regexp.MustCompile("(?i)" + globToRegexp(g).String()), false}) // the same file on a case-insensitive checkout
	}
	hit, hitTrusted := "", false
	paths, ok := p.GH.FilePathsOK(pr)
	if !ok {
		p.HoldWhy = "GitHub did not return the files of the PR, so its paths could not be checked"
		return true
	}
	for _, f := range paths {
		if f == "" {
			continue
		}
		for _, r := range rules {
			if r.re.MatchString(f) {
				hit += " " + f
				hitTrusted = hitTrusted || r.trusted
				break
			}
		}
	}
	if hit == "" {
		return p.planEditHold()
	}
	if len(hit) > 160 {
		hit = strs.CutBytes(hit, 160)
	}
	if hitTrusted {
		p.HoldWhy = "it changes" + hit + " (files the host trusts and runs: always reviewed by a human; HUMAN_PATHS adds more)"
	} else {
		p.HoldWhy = "it changes" + hit + " (HUMAN_PATHS)"
	}
	return true
}

// FlagPhrase says in words why the PR will not merge on its own.
func (p *PR) FlagPhrase() string {
	if p.Flag == "human" {
		return "held for a human (" + p.HoldWhy + ")"
	}
	return "labelled '" + p.Flag + "'"
}

// EnsureAutomergeLabel makes sure GitHub will merge the PR once CI is green: the label "automated"
// is what automerge acts on, and it skips "blocked" and "plan". It returns false (and sets Flag) when
// the agent asked for a human, or the risk policy holds the PR: nothing will merge such a PR, so
// waiting for it would only burn the merge timeout.
func (p *PR) EnsureAutomergeLabel(pr string) bool {
	labels, ok := p.GH.LabelsOK(pr)
	if !ok { // fail closed: without the labels a blocked or plan PR could be merged by mistake
		p.Flag, p.HoldWhy = "human", "GitHub did not return the labels of the PR"
		return false
	}
	has := func(l string) bool {
		for _, x := range labels {
			if x == l {
				return true
			}
		}
		return false
	}
	p.Flag = ""
	if has("blocked") || (p.Blocked != nil && p.Blocked()) {
		p.Flag = "blocked"
		p.GH.DisableAutoMerge(pr) // a PR the agent opened with auto-merge already armed must not merge
		p.TitleAndBody(pr)
		return false
	}
	if has("plan") {
		p.Flag = "plan"
		p.GH.DisableAutoMerge(pr) // a plan PR is merged by a human: a session may have armed auto-merge
		return false
	}
	if p.RiskHold(pr) {
		p.Flag = "human"
		p.TitleAndBody(pr)
		// the label is what makes GitHub merge, so a held PR must not carry it
		if has("automated") {
			// this label is what makes GitHub merge: retry, and say so loudly when it sticks
			removed := false
			for i := 0; i < 3 && !removed; i++ {
				removed = p.GH.RemoveLabel(pr, "automated")
			}
			if !removed {
				p.info("could not remove the 'automated' label from PR #" + pr + " — remove it by hand or GitHub will merge a held PR")
				p.GH.AddLabel(pr, "blocked") // automerge skips blocked PRs
			}
		}
		p.GH.DisableAutoMerge(pr)
		p.GH.Comment(pr, "agentloop did not label this PR 'automated', so it will not auto-merge: "+p.HoldWhy+". Review it, then add the 'automated' label to let it merge.")
		return false
	}
	if !has("automated") {
		if p.GH.AddLabel(pr, "automated") {
			p.info(fmt.Sprintf("labelled PR #%s 'automated' (it is only set once the checks and the risk policy passed)", pr))
		} else {
			p.info(fmt.Sprintf("could not label PR #%s 'automated' — automerge will ignore it", pr))
		}
	}
	p.TitleAndBody(pr)
	return true
}

// StopForFlagged is the shared stop for a PR the agent handed to a human.
func (p *PR) StopForFlagged(pr string) {
	url := p.GH.URL(pr)
	p.out("")
	switch p.Flag {
	case "blocked":
		p.out(fmt.Sprintf("STOPPING: the agent labelled PR #%s 'blocked' — it got stuck and needs you.", pr))
	case "human":
		p.out(fmt.Sprintf("STOPPING: PR #%s is %s — it was not labelled 'automated' and will not merge on its own.", pr, p.FlagPhrase()))
	default:
		p.out(fmt.Sprintf("STOPPING: the agent labelled PR #%s '%s' — it asked for a human review.", pr, p.Flag))
	}
	if url == "" {
		url = "open it on GitHub"
	}
	p.out("Read its description: " + url)
	if p.KeepBranchAndReturn != nil {
		p.KeepBranchAndReturn("PR needs a human", pr)
	}
}

// OpenFromBash pushes the work and opens the PR the session forgot. It is labelled blocked so a human
// looks before it merges — unless the work is a follow-up to a PR that already merged. It reports
// whether a PR exists afterwards.
func (p *PR) OpenFromBash(item, branch string) bool {
	if branch == "" || branch == p.Base || branch == "HEAD" {
		return false
	}
	if !p.D.InContainer("git", "push", "-q", "-u", "origin", "HEAD").OK() {
		return false
	}
	title := "feat: " + item
	if len(item) > 70 {
		title = "feat: " + strs.CutBytes(item, 70)
	}
	if p.Leftover {
		// follow-up to a PR that already merged: ordinary work, no reason to stop a human
		if !p.GH.Create(p.Base, branch, title+" (follow-up)", "--body", "Opened by run.sh: commits made after this item's first pull request had already merged.") {
			return false
		}
		_, ok := p.GH.CurrentPR()
		return ok
	}
	if !p.GH.Create(p.Base, branch, title, "--label", "blocked", "--body", "Opened by run.sh: the session committed this work but did not open a pull request. Labelled blocked so a human looks before it merges.") {
		if !p.GH.Create(p.Base, branch, title, "--body", "Opened by run.sh: the session committed this work but did not open a pull request.") {
			return false
		}
		if n, ok := p.GH.CurrentPR(); ok {
			p.GH.AddLabel(n, "blocked")
		} else {
			p.GH.AddLabel("", "blocked")
		}
	}
	_, ok := p.GH.CurrentPR()
	return ok
}

// baseGenerated reports whether the root .gitattributes of the base branch marks path linguist-generated.
// It understands the common forms only (one pattern, then attributes, no macros); anything else counts the file.
func (p *PR) baseGenerated(path string) bool {
	if p.genPatterns == nil {
		p.genPatterns = []*regexp.Regexp{}
		r := p.Run.Run(execx.Cmd{Name: "git", Args: []string{"show", "origin/" + p.Base + ":.gitattributes"}, Dir: p.Dir, Env: execx.TrustedGitEnv(p.Dir)})
		if r.OK() {
			for _, l := range strings.Split(r.Stdout, "\n") {
				f := strings.Fields(l)
				if len(f) < 2 || strings.HasPrefix(f[0], "#") {
					continue
				}
				for _, a := range f[1:] {
					if a == "linguist-generated" || a == "linguist-generated=true" {
						g := f[0]
						if !strings.Contains(g, "/") {
							g = "**/" + g
						}
						p.genPatterns = append(p.genPatterns, globToRegexp(strings.TrimPrefix(g, "**/")))
					}
				}
			}
		}
	}
	for _, re := range p.genPatterns {
		if re.MatchString(path) {
			return true
		}
	}
	return false
}

// Disarm takes the automated label and any pending auto-merge off a PR the moment it is opened. The agent
// may have opened it with the label, and GitHub would merge it as soon as CI is green, before the host has
// looked at it. EnsureAutomergeLabel puts the label back once the checks and the risk policy passed.
func (p *PR) Disarm(pr string) {
	labels, ok := p.GH.LabelsOK(pr)
	if !ok {
		p.GH.DisableAutoMerge(pr)
		return
	}
	for _, l := range labels {
		if l == "automated" {
			removed := false
			for i := 0; i < 3 && !removed; i++ {
				removed = p.GH.RemoveLabel(pr, "automated")
			}
			if !removed {
				// fail closed, as EnsureAutomergeLabel does: automerge skips a blocked PR
				p.info("could not remove the 'automated' label from PR #" + pr + " — labelled 'blocked' so GitHub will not merge it")
				p.GH.AddLabel(pr, "blocked")
			}
			break
		}
	}
	p.GH.DisableAutoMerge(pr)
}

var (
	planOpenRE = regexp.MustCompile(`^(\s*[-*+]\s+)\[ \]\s*(.*)$`)
	planDoneRE = regexp.MustCompile(`^(\s*[-*+]\s+)\[[xX]\]\s*(.*)$`)
)

// planEditHold holds an item PR that removes or rewrites plan lines other than its own tick. PLAN.md is not a
// trusted path, but it carries the policy of later items (approve: human, verify:, depends:, engine:): a PR that
// deletes such a line would weaken the policy for the PRs after it. Pure additions and the one-line tick
// "- [ ] X" -> "- [x] X" are fine. A diff that cannot be read holds.
func (p *PR) planEditHold() bool {
	file := plan.File
	r := p.Run.Run(execx.Cmd{Name: "git", Args: []string{"diff", "-U0", "--no-color", "--no-ext-diff", "origin/" + p.Base + "...HEAD", "--", file}, Dir: p.Dir, Env: execx.TrustedGitEnv(p.Dir)})
	if !r.OK() {
		p.HoldWhy = "its changes to " + file + " could not be read"
		return true
	}
	var removed, added []string
	inHunk := false // file headers ("---", "+++") come before the first @@; a removed line may itself start with "--"
	for _, l := range strings.Split(r.Stdout, "\n") {
		l = strings.TrimSuffix(l, "\r")
		switch {
		case strings.HasPrefix(l, "@@"):
			inHunk = true
		case !inHunk:
		case strings.HasPrefix(l, "-"):
			removed = append(removed, l[1:])
		case strings.HasPrefix(l, "+"):
			added = append(added, l[1:])
		}
	}
	used := make([]bool, len(added))
	for _, rm := range removed {
		m := planOpenRE.FindStringSubmatch(strings.TrimSuffix(rm, "\r"))
		ok := false
		if m != nil {
			for i, ad := range added {
				if used[i] {
					continue
				}
				if d := planDoneRE.FindStringSubmatch(strings.TrimSuffix(ad, "\r")); d != nil && d[1] == m[1] && d[2] == m[2] {
					used[i], ok = true, true
					break
				}
			}
		}
		if !ok {
			p.HoldWhy = "it changes " + file + " lines other than its own tick"
			return true
		}
	}
	return false
}
