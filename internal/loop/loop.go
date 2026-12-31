// Package loop is the run itself: the one-off flows (--task, --issue, --address-review) and the plan
// loop, with the accounting around each unit of work. It ports the tail of tests/oracle/run-legacy.sh. A bash
// `exit N` becomes a returned code: every flow ends in Main's finish, which does what cleanup_exit does
// (the closing box, the history row, the notification).
package loop

import (
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"time"

	"github.com/yildirimarda/agentloop/internal/dockerx"
	"github.com/yildirimarda/agentloop/internal/execx"
	"github.com/yildirimarda/agentloop/internal/flow"
	"github.com/yildirimarda/agentloop/internal/ghx"
	"github.com/yildirimarda/agentloop/internal/gitx"
	"github.com/yildirimarda/agentloop/internal/history"
	"github.com/yildirimarda/agentloop/internal/prompts"
	"github.com/yildirimarda/agentloop/internal/secrets"
	"github.com/yildirimarda/agentloop/internal/session"
)

// Cfg are the settings the loop reads, already validated.
type Cfg struct {
	Mode                                string // plan, task, init, replan, issue, review, ...
	Engine, Model, SmallModel           string
	Base                                string
	Count                               int
	Wait, ContinueOnBlocked             bool
	CIRetries, TimeoutMin, MaxGrowth    int
	WatchMin                            int
	AutoReplan, Notify, Learn, Discover bool
	UseGraph, GraphContext              bool
	GraphBudget                         int
	MaxCost                             string
	EscalateModel                       string
	HostVerifyCmd                       string
	IssueNum, ReviewPR                  string
	TrustInput                          bool
	ResumeBranch                        string
	Resume                              bool
	Project                             string // basename of the project directory
	SkillsDir                           string
	PlanFile, HistoryFile, StopFile     string
	ArgText                             string
}

// Loop holds everything one run needs.
type Loop struct {
	C       Cfg
	Repo    *gitx.Repo
	D       *dockerx.Docker
	GH      *ghx.Client
	PR      *flow.PR
	G       *flow.Gates
	Sess    *session.Runner
	Retry   *session.Retrier
	Fall    *session.Fallback
	Esc     *session.Escalation
	Secrets *secrets.Store
	Host    execx.Runner
	Skills  prompts.Skills

	Out   io.Writer
	Clock session.Clock

	// item state (the open history row)
	itemOpen                                bool
	itemMode, itemText, itemPR, ItemOutcome string
	itemStart                               time.Time
	itemEsc                                 bool
	ErrTries                                int
	StopReason, DoneNote, TaskPos, TaskItem string
	Done                                    bool

	// routing of the current item
	routed       bool
	routeEngine  string
	routeModel   string
	itemRoleText string
	roleModel    string
	ItemVerify   string
	ItemApprove  string
	SkipItems    []string
	blocked      []string
	skillsAdded  int
	waitWhy      string // WAIT_WHY of the last wait for a merge
	Ambitious    bool
}

func (l *Loop) printf(format string, a ...any) { fmt.Fprintf(l.Out, format, a...) }
func (l *Loop) println(a ...any)               { fmt.Fprintln(l.Out, a...) }
func (l *Loop) info(s string)                  { l.printf("  %s\n", s) }
func (l *Loop) rule()                          { l.println(flow.Rule) }

// ItemBegin opens the history row of a unit of work (a plan item, a --task, an init/replan).
func (l *Loop) ItemBegin(mode, text string) {
	l.itemOpen, l.itemMode, l.itemText, l.itemPR, l.ItemOutcome = true, mode, text, "", "interrupted"
	l.Sess.TokenCapHit, l.Sess.LastWDMsg, l.itemEsc = false, "", false
	l.Sess.Item = session.ItemTotals{}
	l.itemStart = l.now()
	l.G.AwaitFixes = 0 // the "fixes" column must not inherit the previous item's count
	l.Retry.Tries = 0  // provider-error retries are budgeted per task, not per run
	l.Repo.LeftoverPR = false
	l.PR.Leftover = false
	l.StopReason = ""
}

// ItemEnd writes the row, once.
func (l *Loop) ItemEnd(outcome string) {
	if !l.itemOpen {
		return
	}
	l.itemOpen = false
	model := l.C.Model
	if model == "" {
		model = "default"
	}
	if l.itemEsc {
		model += " -> " + l.C.EscalateModel
	}
	history.Append(l.C.HistoryFile, history.Entry{Mode: l.itemMode, Engine: l.C.Engine, Model: model, Outcome: outcome, PR: l.itemPR,
		Fixes: l.G.AwaitFixes, Sessions: l.Sess.Item.Sessions, Tokens: l.Sess.Item.Tokens, Cost: fmt.Sprintf("%.4f", l.Sess.Item.Cost),
		Secs: int(l.now().Sub(l.itemStart).Seconds()), Graph: l.Sess.Item.Graph, Text: l.itemText}, l.now())
}

// budgetReached is true once something was spent and at least the budget.
func (l *Loop) budgetReached() bool {
	if l.C.MaxCost == "" {
		return false
	}
	var b float64
	fmt.Sscanf(l.C.MaxCost, "%f", &b)
	return l.Sess.RunCost > 0 && l.Sess.RunCost >= b
}

func round4(x float64) float64 { return math.Round(x*10000) / 10000 }

// taskBanner is task_banner: the result line of one plan item.
func (l *Loop) taskBanner(kind, text string) {
	mark := "✓"
	switch kind {
	case "fail":
		mark = "✖"
	case "stop":
		mark = "·"
	}
	l.println()
	l.printf("  %s %s — %s\n", mark, l.TaskPos, text)
	l.printf("    %s\n", l.TaskItem)
}

// Finish is cleanup_exit minus the process cleanup: the closing box of a run that stopped on an item,
// the history row, the notification. rc is the exit code of the run.
func (l *Loop) Finish(rc int) {
	if l.TaskPos != "" && rc != 0 {
		l.println()
		l.rule()
		if rc == 130 {
			l.printf("interrupted during %s\n", l.TaskPos)
		} else {
			l.printf("✖ stopped during %s\n", l.TaskPos)
		}
		l.printf("  item:   %s\n", l.TaskItem)
		if rc != 130 && l.StopReason != "" {
			l.printf("  reason: %s\n", l.StopReason)
		}
		if l.Sess.TokenCapHit {
			l.printf("  cap:    %s (split the item, or raise MAX_ITEM_TOKENS)\n", l.Sess.LastWDMsg)
		}
		if l.Repo.KeptBranch != "" && l.C.Mode == "plan" {
			l.printf("  resume: ./run.sh --resume %s        (this item, picking up where it stopped)\n", l.Repo.KeptBranch)
			l.printf("          ./run.sh --resume %s all    (and then the rest of the plan; or a number)\n", l.Repo.KeptBranch)
		}
		l.rule()
	}
	if l.Sess.TokenCapHit && rc != 0 {
		l.ItemOutcome = "token-cap"
	}
	l.ItemEnd(l.ItemOutcome)
	l.NotifyExit(rc)
}

// NotifyExit tells the user why a long-running mode ended (never for quick modes, never on Ctrl+C).
func (l *Loop) NotifyExit(rc int) {
	switch l.C.Mode {
	case "plan", "task", "init", "replan", "issue", "review":
	default:
		return
	}
	if rc == 130 || l.Sess.SessionsRun == 0 {
		return
	}
	if rc == 0 {
		note := l.DoneNote
		if note == "" {
			note = "finished"
		}
		l.Notify("agentloop: "+l.C.Project, note)
		return
	}
	reason := l.StopReason
	if reason == "" {
		reason = fmt.Sprintf("exit code %d", rc)
	}
	l.Notify("agentloop: "+l.C.Project+" stopped", reason+" — the terminal has details")
}

// urlConfig is the curl config that carries a webhook URL: the URL is a secret, and on the command line any
// local user could read it with ps.
func urlConfig(url string) io.Reader {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", "", "\r", "")
	return strings.NewReader(`url = "` + r.Replace(url) + `"` + "\n")
}

func jsonEscape(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", `\n`)
	return strings.ReplaceAll(s, "\t", " ")
}

// Notify sends a macOS banner (osascript) and/or a webhook from the keychain entry "agentloop-notify":
// Slack and Discord webhooks get their JSON shape, anything else (ntfy.sh, a generic receiver) a plain
// text POST. Best effort: a failing notification never affects the run.
func (l *Loop) Notify(title, msg string) {
	if !l.C.Notify {
		return
	}
	if _, err := lookPath("osascript"); err == nil {
		l.Host.Run(execx.Cmd{Name: "osascript", Args: []string{"-e", fmt.Sprintf(`display notification "%s" with title "%s"`, jsonEscape(msg), jsonEscape(title))}})
	}
	url := l.Secrets.Optional("agentloop-notify")
	if url == "" {
		return
	}
	if _, err := lookPath("curl"); err != nil {
		return
	}
	switch {
	case strings.Contains(url, "hooks.slack.com/"):
		l.Host.Run(execx.Cmd{Name: "curl", Args: []string{"-fsS", "-m", "10", "-H", "Content-Type: application/json", "-d", fmt.Sprintf(`{"text":"%s"}`, jsonEscape(title+" — "+msg)), "-K", "-"}, Stdin: urlConfig(url)})
	case strings.Contains(url, "discord.com/api/webhooks/") || strings.Contains(url, "discordapp.com/api/webhooks/"):
		l.Host.Run(execx.Cmd{Name: "curl", Args: []string{"-fsS", "-m", "10", "-H", "Content-Type: application/json", "-d", fmt.Sprintf(`{"content":"%s"}`, jsonEscape(title+" — "+msg)), "-K", "-"}, Stdin: urlConfig(url)})
	default:
		l.Host.Run(execx.Cmd{Name: "curl", Args: []string{"-fsS", "-m", "10", "-H", "Title: " + title, "-d", msg, "-K", "-"}, Stdin: urlConfig(url)})
	}
}

var lookPath = func(name string) (string, error) { return osLookPath(name) }

func osLookPath(name string) (string, error) {
	for _, d := range strings.Split(os.Getenv("PATH"), ":") {
		if d == "" {
			continue
		}
		p := d + "/" + name
		if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Mode()&0o111 != 0 {
			return p, nil
		}
	}
	return "", os.ErrNotExist
}

// syncPRState hands the current item to the PR helper (its text, approve line, leftover flag).
func (l *Loop) syncPRState() {
	l.PR.Item = l.itemText
	l.PR.Approve = l.ItemApprove
	l.PR.Leftover = l.Repo.LeftoverPR
	l.PR.Base = l.C.Base
}

// itemPromptOptions are the settings an item prompt reads.
func (l *Loop) itemPromptOptions() prompts.ItemOptions {
	return prompts.ItemOptions{Learn: l.C.Learn, Discover: l.C.Discover, Resume: l.Repo.ResumeActive, Base: l.C.Base, Skills: l.Skills}
}

// watchUnit is what one --watch minute is: a minute, or AGENTLOOP_SLEEP_UNIT seconds in the tests.
func (l *Loop) watchUnit() time.Duration {
	if v := os.Getenv("AGENTLOOP_SLEEP_UNIT"); v != "" {
		var n int
		fmt.Sscanf(v, "%d", &n)
		return time.Duration(n) * time.Second
	}
	return time.Minute
}

func listSkills(dir string) []string { return skillFiles(dir) }

// SetModel changes the model of the running session settings (the review uses its own).
func (l *Loop) SetModel(m string) { l.setModel(m) }

// SetWaitWhy records why the last wait for a merge ended (WAIT_WHY).
func (l *Loop) SetWaitWhy(w string) { l.waitWhy = w }

func (l *Loop) now() time.Time {
	if l.Clock.Now != nil {
		return l.Clock.Now()
	}
	return time.Now()
}
