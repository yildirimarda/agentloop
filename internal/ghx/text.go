package ghx

import (
	"fmt"
	"github.com/yildirimarda/agentloop/internal/strs"
	"regexp"
	"strings"
)

// TrustedAssociation says whether text from an author with this association may reach a prompt:
// an agent with push rights must not take instructions from strangers (prompt injection).
func TrustedAssociation(a string) bool { return a == "OWNER" || a == "MEMBER" || a == "COLLABORATOR" }

// TrustedJQ is the jq prefix selecting the comments and reviews a session may read: never bots'
// text, and maintainers' only unless --trust-input widens it to every human.
func TrustedJQ(trustInput bool) string {
	if trustInput {
		return `.[] | select(.user.type != "Bot")`
	}
	return `.[] | select(.user.type != "Bot") | select(.author_association == "OWNER" or .author_association == "MEMBER" or .author_association == "COLLABORATOR")`
}

// ReviewFeedback is everything reviewers said on a PR: review summaries, inline comments with
// file:line, and the conversation. Only the last 12000 bytes are kept: newest material wins.
func (c *Client) ReviewFeedback(pr string, trustInput bool) string {
	f := TrustedJQ(trustInput)
	var b strings.Builder
	for _, a := range [][]string{
		{"api", "repos/{owner}/{repo}/pulls/" + pr + "/reviews?per_page=100", "--paginate", "--jq",
			f + ` | select((.body // "") != "") | "review by @" + .user.login + " (" + .state + "):\n" + .body + "\n"`},
		{"api", "repos/{owner}/{repo}/pulls/" + pr + "/comments?per_page=100", "--paginate", "--jq",
			f + ` | "@" + .user.login + " on " + .path + ":" + ((.line // .original_line // 0) | tostring) + ":\n" + .body + "\n"`},
		{"api", "repos/{owner}/{repo}/issues/" + pr + "/comments?per_page=100", "--paginate", "--jq",
			f + ` | "@" + .user.login + ":\n" + .body + "\n"`},
	} {
		s, _ := c.gh(a...)
		b.WriteString(s)
	}
	out := b.String()
	if len(out) > 12000 {
		out = strs.TailBytes(out, 12000)
	}
	return out
}

// RemoteHead is remote_head: the commit a branch points to on GitHub right now ("" when unknown).
func (c *Client) RemoteHead(branch string) string {
	r := c.D.InContainer("git", "ls-remote", "origin", "refs/heads/"+branch)
	line, _, _ := strings.Cut(r.Stdout, "\n")
	f, _, _ := strings.Cut(line, "\t")
	return f
}

var digits = regexp.MustCompile(`^[0-9]+$`)

// CommentCount is pr_comment_count: conversation comments on a PR, to notice an agent that
// replied instead of changing code.
func (c *Client) CommentCount(pr string) int {
	// --paginate prints one length per page of 100: add them up
	total := 0
	for _, l := range lines(c.out("api", "repos/{owner}/{repo}/issues/"+pr+"/comments?per_page=100", "--paginate", "--jq", "length")) {
		if digits.MatchString(l) {
			var v int
			fmt.Sscanf(l, "%d", &v)
			total += v
		}
	}
	return total
}

// EnsureClosesIssue makes a PR for --issue N carry "Closes #N", so merging it closes the issue.
func (c *Client) EnsureClosesIssue(pr, issue string, info func(string)) {
	body := c.Body(pr)
	re := regexp.MustCompile(`(?i)(close[sd]?|fix(e[sd])?|resolve[sd]?) #` + regexp.QuoteMeta(issue) + `([^0-9]|$)`)
	if re.MatchString(body) {
		return
	}
	if c.SetBody(pr, strings.TrimRight(fmt.Sprintf("%s\n\nCloses #%s\n", body, issue), "\n")) {
		info(fmt.Sprintf("linked PR #%s to issue #%s (added \"Closes #%s\")", pr, issue, issue))
	} else {
		info(fmt.Sprintf("could not add \"Closes #%s\" to PR #%s — link it by hand", issue, pr))
	}
}
