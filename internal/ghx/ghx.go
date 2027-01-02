// Package ghx talks to GitHub through the agent container (gh reads GH_TOKEN there; the host
// needs no GitHub login). It ports the gh_c calls of tests/oracle/run-legacy.sh as typed methods, keeping
// the exact gh arguments so the call logs of the bash and Go loops stay comparable.
package ghx

import (
	"fmt"
	"strings"

	"github.com/yildirimarda/agentloop/internal/dockerx"
)

// Client runs gh in the container.
type Client struct{ D *dockerx.Docker }

func (c *Client) gh(args ...string) (string, bool) {
	r := c.D.GH(args...)
	return r.Stdout, r.OK()
}

// out returns stdout with trailing newlines removed, "" on failure ($(...) with || true).
func (c *Client) out(args ...string) string {
	s, _ := c.gh(args...)
	return strings.TrimRight(s, "\n")
}

// CurrentPR is current_pr: the number of the PR of the checked-out branch.
func (c *Client) CurrentPR() (string, bool) {
	s, ok := c.gh("pr", "view", "--json", "number", "-q", ".number")
	return strings.TrimRight(s, "\n"), ok
}

// Labels is pr_labels.
func (c *Client) Labels(pr string) []string {
	return lines(c.out("pr", "view", pr, "--json", "labels", "-q", ".labels[].name"))
}

// LabelsOK is Labels that also says whether gh answered: a failed call must not read as "no labels".
func (c *Client) LabelsOK(pr string) ([]string, bool) {
	s, ok := c.gh("pr", "view", pr, "--json", "labels", "-q", ".labels[].name")
	return lines(strings.TrimRight(s, "\n")), ok
}

// FilesOK and FilePathsOK read the changed files of a PR with the success of the call. They use the pulls
// API, paginated: `gh pr view --json files` stops at the API's first page and names only the new path of
// a rename, so a big PR or a file moved out of a HUMAN_PATHS directory could pass unseen. FilePathsOK lists a renamed
// file under both its new and its old path; FilesOK sizes it under the new path only.
func (c *Client) FilesOK(pr string) ([]File, bool) {
	s, ok := c.gh("api", "repos/{owner}/{repo}/pulls/"+pr+"/files?per_page=100", "--paginate", "--jq", filesAPIQuery)
	fs := parseFiles(s)
	return fs, ok && len(fs) < maxPullFiles
}

// maxPullFiles is where the pulls API stops listing (3000 files): a PR that big is not seen whole, so the
// checks that need every file fail closed and hold it.
const maxPullFiles = 3000

const filesAPIQuery = `.[] | "\(.additions)\t\(.deletions)\t\(.filename)"`

func (c *Client) FilePathsOK(pr string) ([]string, bool) {
	s, ok := c.gh("api", "repos/{owner}/{repo}/pulls/"+pr+"/files?per_page=100", "--paginate", "--jq", ".[] | .filename, (.previous_filename // empty)")
	ps := lines(strings.TrimRight(s, "\n"))
	return ps, ok && len(ps) < maxPullFiles
}

// HeadRef, URL, Title, Body, State and HeadSHA read one field of a PR.
func (c *Client) HeadRef(pr string) string {
	return c.out("pr", "view", pr, "--json", "headRefName", "-q", ".headRefName")
}
func (c *Client) URL(pr string) string { return c.out("pr", "view", pr, "--json", "url", "-q", ".url") }
func (c *Client) Title(pr string) string {
	return c.out("pr", "view", pr, "--json", "title", "-q", ".title")
}
func (c *Client) Body(pr string) string {
	return c.out("pr", "view", pr, "--json", "body", "-q", ".body")
}
func (c *Client) State(pr string) string {
	return c.out("pr", "view", pr, "--json", "state", "-q", ".state")
}
func (c *Client) HeadSHA(pr string) string {
	return c.out("pr", "view", pr, "--json", "headRefOid", "-q", ".headRefOid")
}

// CommitHeadlines lists the first line of every commit of the PR.
func (c *Client) CommitHeadlines(pr string) []string {
	return lines(c.out("pr", "view", pr, "--json", "commits", "-q", ".commits[].messageHeadline"))
}

// File is one changed file of a PR with GitHub's own counts.
type File struct {
	Added, Deleted int
	Path           string
}

// Files lists the changed files with additions and deletions (what size_hold sums).
func (c *Client) Files(pr string) []File {
	return parseFiles(c.out("pr", "view", pr, "--json", "files", "-q", filesQuery))
}

const filesQuery = `.files[] | "\(.additions)\t\(.deletions)\t\(.path)"`

func parseFiles(out string) []File {
	var fs []File
	for _, l := range lines(out) {
		p := strings.SplitN(l, "\t", 3)
		if len(p) != 3 {
			continue
		}
		var a, d int
		if _, err := fmt.Sscanf(p[0]+" "+p[1], "%d %d", &a, &d); err != nil {
			continue
		}
		fs = append(fs, File{a, d, p[2]})
	}
	return fs
}

// FilePaths lists only the paths of the changed files (what the risk policy matches).
func (c *Client) FilePaths(pr string) []string {
	return lines(c.out("pr", "view", pr, "--json", "files", "-q", ".files[].path"))
}

// AddLabel and RemoveLabel edit the labels of a PR; they report whether gh succeeded.
func (c *Client) AddLabel(pr, label string) bool {
	_, ok := c.gh("pr", "edit", pr, "--add-label", label)
	return ok
}

// DisableAutoMerge cancels a pending auto-merge: GitHub's auto-merge is sticky, so taking the label off a PR
// that already asked for it does not stop the merge. Best effort (a PR without it just answers an error).
func (c *Client) DisableAutoMerge(pr string) { c.gh("pr", "merge", pr, "--disable-auto") }

func (c *Client) RemoveLabel(pr, label string) bool {
	_, ok := c.gh("pr", "edit", pr, "--remove-label", label)
	return ok
}

// Comment, SetTitle and SetBody write to a PR.
func (c *Client) Comment(pr, body string) bool {
	_, ok := c.gh("pr", "comment", pr, "--body", body)
	return ok
}
func (c *Client) SetTitle(pr, title string) bool {
	_, ok := c.gh("pr", "edit", pr, "--title", title)
	return ok
}
func (c *Client) SetBody(pr, body string) bool {
	_, ok := c.gh("pr", "edit", pr, "--body", body)
	return ok
}

// IssueComment comments on an issue.
func (c *Client) IssueComment(issue, body string) bool {
	_, ok := c.gh("issue", "comment", issue, "--body", body)
	return ok
}

// Create opens a PR; extra are more gh flags (for example --label blocked, --body ...).
func (c *Client) Create(base, head, title string, extra ...string) bool {
	args := append([]string{"pr", "create", "--base", base, "--head", head, "--title", title}, extra...)
	_, ok := c.gh(args...)
	return ok
}

// PRState is what wait_for_merge reads each round: state, mergeStateStatus, mergeable and the head commit.
type PRState struct{ State, MergeState, Mergeable, Head string }

// View is one `gh pr view --json state,mergeStateStatus,mergeable,headRefOid` read. The fields are
// split on whitespace like `read -r` does; an empty answer leaves State empty.
func (c *Client) View(pr string) PRState {
	f := strings.Fields(c.out("pr", "view", pr, "--json", "state,mergeStateStatus,mergeable,headRefOid", "-q", `[.state, .mergeStateStatus, .mergeable, .headRefOid] | join(" ")`))
	var s PRState
	set := []*string{&s.State, &s.MergeState, &s.Mergeable, &s.Head}
	for i := 0; i < len(f) && i < 4; i++ {
		*set[i] = f[i]
	}
	return s
}

// Run is one workflow run of a head commit.
type Run struct{ ID, Name, Status, Conclusion string }

// Runs lists the workflow runs of a head commit, without the automerge workflow.
func (c *Client) Runs(head string) []Run {
	var rs []Run
	for _, l := range lines(c.out("api", "repos/{owner}/{repo}/actions/runs?head_sha="+head+"&per_page=30", "--jq",
		`.workflow_runs[] | select(.name != "automerge") | [.id, .name, .status, (.conclusion // "")] | @tsv`)) {
		p := strings.Split(l, "\t")
		for len(p) < 4 {
			p = append(p, "")
		}
		if p[0] != "" {
			rs = append(rs, Run{p[0], p[1], p[2], p[3]})
		}
	}
	return rs
}

// Rerun asks GitHub to run a workflow run again.
func (c *Client) Rerun(id string) bool {
	_, ok := c.gh("run", "rerun", id)
	return ok
}

func lines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}
