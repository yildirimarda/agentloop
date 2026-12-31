// Package cli parses the command line of run.sh (the "Argument parsing"
// section) into Options and applies the setting flags to config.Settings.
package cli

import (
	_ "embed"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/yildirimarda/agentloop/internal/config"
)

// Usage is the --help text, identical to the heredoc in tests/oracle/run-legacy.sh
// (TestUsageMatchesRunSh keeps them equal until the bash code is gone).
//
//go:embed usage.txt
var Usage string

// Options is everything the command line says that is not a setting.
type Options struct {
	Mode             string // plan (default), init, replan, lint, task, issue, review, next, skills, stats, watchissues, coverage, report, stop, doctor, build, reindex, ghsetup, selftest
	Count            string // -n; "all" becomes 9999 in Finish
	ArgText          string // --task text, -f file, or a bare word
	IssueNum         string
	ReviewPR         string
	TrustInput       bool
	Resume           bool
	ResumeBranch     string
	WatchIssuesLabel string
	WatchIssuesPass  []string // the other arguments, handed to each --issue run
	CoverageSpec     string
	CoverageAgainst  string
	CoverageTests    []string
	ReportHTML       bool
	GHAction         string // setup, list, add, remove
	GHChecks         string
	SelftestName     string
	SelftestXcode    bool
	SelftestEmulator bool
	SaveKVs          []config.KV
	Help             bool // -h/--help: print Usage and stop
}

type valueFlag struct{ key, need string }

var valueFlags = map[string]valueFlag{
	"-e": {"ENGINE", "--engine needs opencode, claude or codex"}, "--engine": {"ENGINE", "--engine needs opencode, claude or codex"},
	"--max-growth": {"MAX_GROWTH", "--max-growth needs a number"}, "--profile": {"PROFILE", "--profile needs a name"},
	"--timeout": {"TIMEOUT_MIN", "--timeout needs minutes"}, "--stall-timeout": {"STALL_MIN", "--stall-timeout needs minutes"},
	"--ci-retries": {"CI_RETRIES", "--ci-retries needs a number"}, "--escalate-model": {"ESCALATE_MODEL", "--escalate-model needs a model id"},
	"--max-cost": {"MAX_COST", "--max-cost needs an amount in USD"}, "--verify": {"VERIFY_CMD", "--verify needs a shell command"},
	"--review": {"REVIEW_MODEL", "--review needs a model id"}, "--watch": {"WATCH_MIN", "--watch needs minutes between polls"},
	"-m": {"MODEL", "-m needs a model id"}, "--model": {"MODEL", "-m needs a model id"}, "--small-model": {"SMALL_MODEL", "--small-model needs a model id"},
	"--base-branch": {"BASE_BRANCH", "--base-branch needs a branch name"}, "--graph-budget": {"GRAPH_BUDGET", "--graph-budget needs a token count"},
	"--rpm": {"RPM", "--rpm needs a number"}, "--rpd": {"RPD", "--rpd needs a number"}, "--tpm": {"TPM", "--tpm needs a number"},
	"--tpd": {"TPD", "--tpd needs a number"}, "--itpm": {"ITPM", "--itpm needs a number"}, "--otpm": {"OTPM", "--otpm needs a number"},
	"--retry-errors": {"RETRY_ERR", "--retry-errors needs a number"}, "--retry-wait": {"RETRY_WAIT", "--retry-wait needs seconds"},
	"--fallback-models": {"FALLBACK_MODELS", "--fallback-models needs a comma-separated list"}, "--image": {"IMAGE", "--image needs a name"},
}

// boolFlags maps a flag to its setting and the value it gives.
var boolFlags = map[string]struct {
	key string
	on  bool
}{
	"--discover": {"DISCOVER", true}, "--no-discover": {"DISCOVER", false}, "--learn": {"LEARN", true}, "--no-learn": {"LEARN", false},
	"--wait": {"WAIT", true}, "--no-wait": {"WAIT", false}, "--keep-awake": {"KEEP_AWAKE", true}, "--no-keep-awake": {"KEEP_AWAKE", false},
	"--continue-on-blocked": {"CONTINUE_ON_BLOCKED", true}, "--no-continue-on-blocked": {"CONTINUE_ON_BLOCKED", false},
	"--auto-replan": {"AUTO_REPLAN", true}, "--no-auto-replan": {"AUTO_REPLAN", false}, "--notify": {"NOTIFY", true}, "--no-notify": {"NOTIFY", false},
	"--ambitious": {"AMBITIOUS", true}, "--no-ambitious": {"AMBITIOUS", false}, "--headroom": {"HEADROOM", true}, "--no-headroom": {"HEADROOM", false},
	"--git-guard": {"GIT_GUARD", true}, "--no-git-guard": {"GIT_GUARD", false}, "--rate-cache": {"RATE_CACHE", true}, "--no-rate-cache": {"RATE_CACHE", false},
	"--graph": {"USE_GRAPH", true}, "--no-graph": {"USE_GRAPH", false}, "--graph-context": {"GRAPH_CONTEXT", true}, "--no-graph-context": {"GRAPH_CONTEXT", false},
}

var modeFlags = map[string]string{
	"--init": "init", "--replan": "replan", "--lint-plan": "lint", "--next": "next", "--skills": "skills", "--stats": "stats",
	"--stop": "stop", "--doctor": "doctor", "--build": "build", "--reindex": "reindex", "--github-setup": "ghsetup",
}

var countRe = regexp.MustCompile(`^([0-9]+|all)$`)

// Parse reads args like the case statement of run.sh does, applying setting flags
// to s as it goes (so a later flag wins). readFile reads -f files; nil uses the disk.
// An error carries the text bash prints after "error: ".
func Parse(args []string, s *config.Settings, readFile func(string) ([]byte, error)) (*Options, error) {
	if readFile == nil {
		readFile = os.ReadFile
	}
	o := &Options{Mode: "plan", Count: "1", GHAction: "setup"}
	// --watch-issues starts one "--issue N" run per issue with the caller's other options
	for i := 0; i < len(args); i++ {
		if args[i] == "--watch-issues" {
			i++
			continue
		}
		o.WatchIssuesPass = append(o.WatchIssuesPass, args[i])
	}
	i := 0
	arg := func(msg string) (string, error) { // ${2:?msg}: a missing or empty value is an error
		if i+1 >= len(args) || args[i+1] == "" {
			return "", fmt.Errorf("%s", msg)
		}
		return args[i+1], nil
	}
	ghAction := func(a, names string) error {
		if o.GHAction != "setup" && o.GHAction != a {
			return fmt.Errorf("--list-checks, --add-check and --remove-check cannot be combined")
		}
		o.GHAction = a
		if names != "" {
			if o.GHChecks != "" {
				o.GHChecks += ","
			}
			o.GHChecks += names
		}
		return nil
	}
	for i < len(args) {
		a := args[i]
		step := 1
		var err error
		var v string
		if vf, ok := valueFlags[a]; ok {
			if v, err = arg(vf.need); err == nil {
				s.Set(vf.key, v)
				step = 2
			}
		} else if bf, ok := boolFlags[a]; ok {
			if bf.on {
				s.Set(bf.key, "1")
			} else {
				s.Set(bf.key, "0")
			}
		} else if mode, ok := modeFlags[a]; ok {
			o.Mode = mode
		} else {
			switch a {
			case "-n", "--tasks":
				if v, err = arg("-n needs a value"); err == nil {
					o.Count, step = v, 2
				}
			case "--task":
				if v, err = arg("--task needs text"); err == nil {
					o.Mode, o.ArgText, step = "task", v, 2
				}
			case "--issue":
				if v, err = arg("--issue needs an issue number"); err == nil {
					o.Mode, o.IssueNum, step = "issue", v, 2
				}
			case "--address-review":
				if v, err = arg("--address-review needs a PR number"); err == nil {
					o.Mode, o.ReviewPR, step = "review", v, 2
				}
			case "--trust-input":
				o.TrustInput = true
			case "--resume":
				o.Resume = true
				// --resume [BRANCH] [N|all]: a branch name, then how many items to do in total
				if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") && !countRe.MatchString(args[i+1]) {
					o.ResumeBranch = args[i+1]
					step++
				}
				if i+step < len(args) && countRe.MatchString(args[i+step]) {
					o.Count = args[i+step]
					step++
				}
			case "--watch-issues":
				if v, err = arg("--watch-issues needs a label"); err == nil {
					o.Mode, o.WatchIssuesLabel, step = "watchissues", v, 2
				}
			case "--coverage":
				if v, err = arg("--coverage needs a spec file, e.g. SPEC.md"); err == nil {
					o.Mode, o.CoverageSpec, step = "coverage", v, 2
				}
			case "--against":
				if v, err = arg("--against needs the PLAN.md of the other repository"); err == nil {
					o.CoverageAgainst, step = v, 2
				}
			case "--tests":
				if v, err = arg("--tests needs a directory"); err == nil {
					o.CoverageTests, step = append(o.CoverageTests, v), 2
				}
			case "--report":
				o.Mode = "report"
				if i+1 < len(args) && args[i+1] == "html" {
					o.ReportHTML = true
					step = 2
				}
			case "--list-checks":
				o.Mode = "ghsetup"
				err = ghAction("list", "")
			case "--add-check":
				o.Mode = "ghsetup"
				if v, err = arg("--add-check needs a check name (comma-separated for several)"); err == nil {
					err, step = ghAction("add", v), 2
				}
			case "--remove-check":
				o.Mode = "ghsetup"
				if v, err = arg("--remove-check needs a check name (comma-separated for several)"); err == nil {
					err, step = ghAction("remove", v), 2
				}
			case "-f", "--file":
				if v, err = arg("-f needs a path"); err == nil {
					b, rerr := readFile(v)
					if rerr != nil {
						return nil, fmt.Errorf("file not found: %s", v)
					}
					o.ArgText, step = strings.TrimRight(string(b), "\n"), 2
				}
			case "--set":
				if v, err = arg("--set needs KEY=VALUE"); err == nil {
					k, val, ok := strings.Cut(v, "=")
					if !ok {
						return nil, fmt.Errorf("--set needs KEY=VALUE (got '%s')", v)
					}
					if _, err = s.Apply(k, val, ""); err == nil {
						step = 2
					}
				}
			case "--save":
				if v, err = arg("--save needs KEY=VALUE"); err == nil {
					k, val, ok := strings.Cut(v, "=")
					if !ok {
						return nil, fmt.Errorf("--save needs KEY=VALUE (got '%s')", v)
					}
					o.SaveKVs = append(o.SaveKVs, config.KV{Key: k, Value: val})
					step = 2
				}
			case "--selftest":
				if v, err = arg("--selftest needs a profile name (or 'all')"); err == nil {
					o.Mode, o.SelftestName, step = "selftest", v, 2
				}
			case "--xcode":
				o.SelftestXcode = true
			case "--emulator":
				o.SelftestEmulator = true
			case "-h", "--help":
				o.Help = true
				return o, nil
			default:
				if strings.HasPrefix(a, "-") {
					return nil, fmt.Errorf("unknown option: %s  (try --help)", a)
				}
				o.ArgText = a
			}
		}
		if err != nil {
			return nil, err
		}
		i += step
	}
	return o, nil
}

// Finish does what run.sh does between parsing and its first real work: "all"
// becomes 9999 and --resume is refused together with another mode.
func (o *Options) Finish() error {
	if o.Count == "all" {
		o.Count = "9999"
	}
	if o.Resume && o.Mode != "plan" {
		return fmt.Errorf("--resume continues a plan item; it cannot be combined with --%s", o.Mode)
	}
	return nil
}

var wholeNumber = regexp.MustCompile(`^(0|[1-9][0-9]{0,14})$`)

// Validate checks -n first (it is the first entry of the number list in run.sh),
// then every setting.
func (o *Options) Validate(s *config.Settings) error {
	if !wholeNumber.MatchString(o.Count) {
		return fmt.Errorf("COUNT must be a whole number (got '%s')", o.Count)
	}
	return s.Validate()
}
