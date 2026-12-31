package gitx

import (
	"regexp"
	"sort"
	"strings"
)

// riskyKey matches the local git settings that make git run a command: filters, external diff and text
// conversion, merge drivers, ssh/pager/editor/credential/gpg programs, includes and aliases. The agent
// container can write .git/config, so the host must not trust these after a session.
var riskyKey = regexp.MustCompile(`(?i)^(filter\..+|diff\.external|diff\..+\.(textconv|command)|merge\..+\.driver|mergetool\..+|difftool\..+|` +
	`core\.(sshcommand|pager|editor|fsmonitor|hookspath|askpass|gitproxy)|credential\..+|gpg\..*program|sequence\.editor|` +
	`include\..+|includeif\..+|alias\..+|pager\..+|uploadpack\..+|receive\..+|protocol\..+|url\..+)$`)

func (r *Repo) riskyConfig() map[string][]string {
	out := map[string][]string{}
	res := r.Git("config", "--local", "--list", "-z")
	if !res.OK() {
		return out
	}
	for _, e := range strings.Split(res.Stdout, "\x00") {
		k, v, _ := strings.Cut(e, "\n")
		if k != "" && riskyKey.MatchString(k) {
			out[k] = append(out[k], v)
		}
	}
	return out
}

// ConfigBaseline remembers the risky settings the repository had before any session ran.
func (r *Repo) ConfigBaseline() { r.baseline = r.riskyConfig() }

// RestoreConfig puts the risky settings back to the baseline: keys a session added are removed, keys it
// changed get their old values back. info is told what was undone.
func (r *Repo) RestoreConfig() {
	if r.baseline == nil {
		return
	}
	now := r.riskyConfig()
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
	for _, k := range names {
		if strings.Join(now[k], "\x00") == strings.Join(r.baseline[k], "\x00") {
			continue
		}
		r.Git("config", "--local", "--unset-all", k)
		for _, v := range r.baseline[k] {
			r.Git("config", "--local", "--add", k, v)
		}
		r.info("a session changed the git setting '" + k + "' in .git/config — put back as it was")
	}
}
