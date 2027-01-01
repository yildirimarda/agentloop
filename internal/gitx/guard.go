// Package gitx holds what the host does with git: the push guard mounted into every
// container, and (as the port grows) branches, stashes and the run lock.
package gitx

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/yildirimarda/agentloop/internal/safefs"
)

// guardBody is the guard script after its two generated header lines. It is the
// heredoc of write_git_guard in tests/oracle/run-legacy.sh (TestGuardMatchesRunSh keeps them equal).
// The guard stays shell: it runs inside containers, ahead of the real git on PATH.
//
//go:embed guard.sh
var guardBody string

// GuardPath is where the generated guard lives, relative to the project root.
const GuardPath = "logs/.git-guard"

// shellQuote is printf %q for the characters a branch name can have: safe names stay as they are,
// the empty string becomes ”, anything else is backslash-escaped.
func shellQuote(s string) string {
	if s == "" {
		return "''"
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("._/-+:,@%=", c) >= 0) {
			b.WriteByte('\\')
		}
		b.WriteByte(c)
	}
	return b.String()
}

// WriteGuard regenerates logs/.git-guard for the given default branch and returns the
// volume mount that puts it ahead of git in the container.
func WriteGuard(repoDir, baseBranch string) (mount string, err error) {
	f := filepath.Join(repoDir, GuardPath)
	if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
		return "", err
	}
	content := fmt.Sprintf("#!/usr/bin/env bash\nGUARD_BASE=%s\n", shellQuote(baseBranch)) + guardBody
	if err := safefs.WriteFile(f, []byte(content), 0o755); err != nil {
		return "", err
	}
	if err := os.Chmod(f, 0o755); err != nil {
		return "", err
	}
	return f + ":/usr/local/sbin/git:ro", nil
}
