// Package config reads and writes the loop's settings: the per-machine
// .agentloop.local file, KEY=VALUE pairs from --set and --save, and the list of
// known keys. It ports the "Settings" section of tests/oracle/run-legacy.sh.
//
// Precedence (unchanged): CLI > .agentloop.local > committed defaults.
package config

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Keys are the settings a user can give in .agentloop.local, --set or --save, in
// the order run.sh declares them (SETTING_KEYS of the frozen oracle). TestKeysMatchRunSh keeps the two
// lists equal until the bash code is gone.
var Keys = []string{
	"ENGINE", "MODEL", "SMALL_MODEL", "FALLBACK_MODELS", "CI_RETRIES", "TIMEOUT_MIN", "STALL_MIN", "MAX_GROWTH", "IMAGE",
	"PLATFORM", "DOCKER_MEMORY", "DOCKER_CPUS", "CACHE_VOLUMES", "PROFILE", "NEED_CMDS", "NEED_DISK_GB", "TART_IMAGE", "TART_CPUS", "TART_MEMORY",
	"AUTO_REPLAN", "CONTINUE_ON_BLOCKED", "KEEP_AWAKE", "HUMAN_PATHS", "MAX_PR_LINES", "MAX_ITEM_TOKENS", "ESCALATE_MODEL", "LOOP_REPEAT", "HEADROOM", "AMBITIOUS", "WAIT", "DISCOVER", "LEARN", "USE_GRAPH", "GRAPH_CONTEXT", "GRAPH_BUDGET", "GIT_GUARD", "BASE_BRANCH",
	"MAX_COST", "VERIFY_CMD", "HOST_VERIFY_CMD", "REVIEW_MODEL", "WATCH_MIN", "NOTIFY", "RPM", "RPD", "TPM", "TPD", "ITPM", "OTPM", "RATE_CACHE", "RETRY_ERR", "RETRY_WAIT",
}

// LocalFile is the per-machine settings file, relative to the project root.
const LocalFile = ".agentloop.local"

var keyShape = regexp.MustCompile(`^[A-Z_]+$`)

// IsKey reports whether k is a known setting.
func IsKey(k string) bool {
	for _, x := range Keys {
		if x == k {
			return true
		}
	}
	return false
}

// TrimValue removes a trailing CR and surrounding whitespace (what apply_setting does first).
func TrimValue(v string) string {
	v = strings.TrimSuffix(v, "\r")
	return strings.TrimSpace(v)
}

// Unquote removes one pair of matching surrounding quotes, double or single.
func Unquote(v string) string {
	if len(v) >= 2 {
		if (v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'') {
			return v[1 : len(v)-1]
		}
	}
	return v
}

// Local is the parsed content of .agentloop.local: validated settings in file
// order, later lines winning, plus a warning per unknown key.
type Local struct {
	Values   map[string]string
	Order    []string
	Warnings []string
}

// ParseLocal reads KEY=VALUE lines like run.sh does: the last line counts even
// without a trailing newline, a CR is dropped, lines whose key is not upper-case
// letters and underscores are skipped silently, one pair of quotes is removed, and
// an unknown key yields a warning instead of an error.
func ParseLocal(r io.Reader) (*Local, error) {
	l := &Local{Values: map[string]string{}}
	br := bufio.NewReader(r)
	for {
		line, err := br.ReadString('\n')
		if line != "" {
			line = strings.TrimSuffix(line, "\n")
			k, v, _ := strings.Cut(line, "=")
			k = strings.TrimSuffix(k, "\r")
			if keyShape.MatchString(k) {
				if IsKey(k) {
					if _, seen := l.Values[k]; !seen {
						l.Order = append(l.Order, k)
					}
					l.Values[k] = Unquote(TrimValue(v))
				} else {
					l.Warnings = append(l.Warnings, fmt.Sprintf("warning: ignoring unknown setting '%s' in %s", k, LocalFile))
				}
			}
		}
		if err == io.EOF {
			return l, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

// KV is one KEY=VALUE pair.
type KV struct{ Key, Value string }

// Save writes the pairs to dir/.agentloop.local: an existing line for the key is
// replaced (it is removed and the new one appended), other lines stay, and the
// result is announced like run.sh does.
func Save(dir string, kvs []KV, out io.Writer) error {
	path := filepath.Join(dir, LocalFile)
	for _, kv := range kvs {
		if !IsKey(kv.Key) {
			return fmt.Errorf("unknown setting '%s' (known: %s)", kv.Key, strings.Join(Keys, " "))
		}
		kv.Value = TrimValue(kv.Value)
		if strings.ContainsAny(kv.Value, "\r\n") {
			return fmt.Errorf("%s: a value cannot contain a line break", kv.Key)
		}
		// a value that the next run would refuse must not be written: it would break every later run
		probe := New(func(string) string { return "" })
		probe.Set(kv.Key, kv.Value)
		if err := probe.Validate(); err != nil {
			return fmt.Errorf("not saved: %v", err)
		}
		var kept []string
		if b, err := os.ReadFile(path); err == nil {
			text := strings.TrimSuffix(string(b), "\n")
			if string(b) != "" {
				for _, line := range strings.Split(text, "\n") {
					k, _, _ := strings.Cut(line, "=")
					if k != kv.Key {
						kept = append(kept, line)
					}
				}
			}
		} else if !os.IsNotExist(err) {
			return err
		}
		kept = append(kept, kv.Key+"="+kv.Value)
		// write beside the file and rename: a crash mid-write must not lose the user's settings
		tmp := path + ".tmp"
		if err := os.WriteFile(tmp, []byte(strings.Join(kept, "\n")+"\n"), 0o644); err != nil {
			return err
		}
		if err := os.Rename(tmp, path); err != nil {
			_ = os.Remove(tmp)
			return err
		}
		fmt.Fprintf(out, "saved %s=%s to %s\n", kv.Key, kv.Value, LocalFile)
	}
	return nil
}
