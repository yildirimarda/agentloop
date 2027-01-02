package gitx

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// The agent container can write .git/config, .git/config.worktree and more, and the host runs git on that
// directory afterwards. Almost any key can make git run a command (filters, drivers, ssh/pager/credential/
// gpg programs, aliases, includes, remote.*.uploadpack, core.fsmonitor, extensions that pull in a worktree
// config, ...), so the guard works the other way round: the settings are put back to what they were before
// the run, except the few keys a session legitimately changes.
var allowedChange = regexp.MustCompile(`(?i)^(branch\.[^.]+\.(merge|rebase)|user\.(name|email))$`)
var branchRemote = regexp.MustCompile(`(?i)^branch\.[^.]+\.remote$`)

func (r *Repo) allConfig() map[string][]string {
	out := map[string][]string{}
	res := r.Git("config", "--local", "--list", "-z")
	if !res.OK() {
		return out
	}
	for _, e := range strings.Split(res.Stdout, "\x00") {
		k, v, _ := strings.Cut(e, "\n")
		if k != "" {
			out[k] = append(out[k], v)
		}
	}
	return out
}

func (r *Repo) worktreeConfigPath() string { return filepath.Join(r.Dir, ".git", "config.worktree") }

// ConfigBaseline remembers the git settings the repository had before any session ran.
func (r *Repo) ConfigBaseline() {
	r.baseline = r.allConfig()
	_, err := os.Stat(r.worktreeConfigPath())
	r.hadWorktreeConfig = err == nil
}

// remoteNames lists the remotes of the baseline: a session may point a branch at one of them, no other.
func (r *Repo) remoteNames() map[string]bool {
	names := map[string]bool{}
	for k := range r.baseline {
		if rest, ok := strings.CutPrefix(strings.ToLower(k), "remote."); ok {
			if i := strings.LastIndex(rest, "."); i > 0 {
				names[rest[:i]] = true
			}
		}
	}
	return names
}

// Guard undoes what a session (or any container step) may have planted for the host: git settings and
// uncommitted edits to the files the host runs.
func (r *Repo) Guard() {
	r.RestoreConfig()
	r.ClearHiddenFlags()
	r.DropReplaceRefs()
	r.RestoreTrustedFiles()
}

// RestoreConfig puts the settings back to the baseline: keys a session added are removed, keys it changed
// get their old values back, and a .git/config.worktree it created is deleted. info is told what was undone.
func (r *Repo) RestoreConfig() {
	if r.baseline == nil {
		return
	}
	if !r.hadWorktreeConfig {
		if err := os.Remove(r.worktreeConfigPath()); err == nil {
			r.info("a session created .git/config.worktree — removed")
		}
	}
	now := r.allConfig()
	keys := map[string]bool{}
	for k := range now {
		keys[k] = true
	}
	for k := range r.baseline {
		keys[k] = true
	}
	var names []string
	for k := range keys {
		names = append(names, k)
	}
	sort.Strings(names)
	remotes := r.remoteNames()
	for _, k := range names {
		if strings.Join(now[k], "\x00") == strings.Join(r.baseline[k], "\x00") {
			continue
		}
		if allowedChange.MatchString(k) {
			continue
		}
		if branchRemote.MatchString(k) && len(now[k]) == 1 && remotes[strings.ToLower(now[k][0])] {
			continue
		}
		r.Git("config", "--local", "--unset-all", k)
		for _, v := range r.baseline[k] {
			if v == "" {
				v = "true"
			}
			r.Git("config", "--local", "--add", "--", k, v)
		}
		r.info("a session changed the git setting '" + k + "' in .git/config — put back as it was")
	}
}

// RestoreTrustedFiles throws away uncommitted edits to the files the host runs or trusts (see
// TrustedPaths): edits that are committed travel in the PR and are held for review, uncommitted ones would
// otherwise stay in the working tree the user runs next.
func (r *Repo) RestoreTrustedFiles() {
	args := append([]string{"diff", "--name-only", "HEAD", "--"}, TrustedPaths...)
	changed := strings.Fields(r.gitOut(args...))
	if len(changed) == 0 {
		return
	}
	r.Git(append([]string{"checkout", "-q", "HEAD", "--"}, changed...)...)
	r.info("a session left uncommitted edits in " + strings.Join(changed, " ") + " — files the host runs; put back as committed")
}

// TrustedPaths are the files of a project that the loop or the host executes or reads for its own decisions.
// A session can rewrite them, and a merged change would then run on the host with its tokens. The patterns are
// git pathspecs and loop globs at once: a * matches across directories.
var TrustedPaths = []string{"setup-github.sh", "run.sh", "Dockerfile.agent", "opencode.json", ".claude/*", ".mcp.json",
	".agentloop*", "profiles/*", ".github/*", "scripts/tart-verify.sh", "scripts/gradle-quiet.sh", "scripts/swift-quiet.sh"}

// ClearHiddenFlags clears skip-worktree and assume-unchanged on every tracked file: a session can set them
// so that edits to a file the host runs never show in git diff or git status.
func (r *Repo) ClearHiddenFlags() {
	var hidden []string
	for _, e := range strings.Split(r.Git("ls-files", "-v", "-z").Stdout, "\x00") {
		if len(e) < 3 {
			continue
		}
		if c := e[0]; c == 'S' || (c >= 'a' && c <= 'z') {
			hidden = append(hidden, e[2:])
		}
	}
	if len(hidden) == 0 {
		return
	}
	for i := 0; i < len(hidden); i += 200 {
		j := min(i+200, len(hidden))
		// one flag per call: git honours only the last of the two options when they are combined
		for _, flag := range []string{"--no-skip-worktree", "--no-assume-unchanged"} {
			r.Git(append([]string{"update-index", flag, "--"}, hidden[i:j]...)...)
		}
	}
	r.info("a session marked tracked files skip-worktree or assume-unchanged — flags cleared: " + strings.Join(hidden, " "))
}

// DropReplaceRefs deletes refs/replace/*: a replace ref makes git show other content for an object, which
// hides a changed file from git diff.
func (r *Repo) DropReplaceRefs() {
	refs := strings.Fields(r.gitOut("for-each-ref", "--format=%(refname)", "refs/replace"))
	for _, ref := range refs {
		r.Git("update-ref", "-d", ref)
	}
	if len(refs) > 0 {
		r.info("a session created replace refs — removed")
	}
}
