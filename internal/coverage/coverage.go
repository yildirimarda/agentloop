// Package coverage implements --coverage: which feature, API and design-token ids
// of a product spec (F-01, API-01, T-name) appear in no plan item and no test file.
// Read-only and deterministic. It ports the "Coverage" section of tests/oracle/run-legacy.sh.
package coverage

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// The ids are matched with a preceding character that is not part of an id,
// as the shell's grep does; the leading character is dropped again.
var idRe = regexp.MustCompilePOSIX(`(^|[^A-Za-z0-9-])((F|API)-[0-9]+|T-[a-z][A-Za-z0-9_-]*)`)

func idsOf(data []byte) []string {
	var out []string
	for _, line := range bytes.Split(data, []byte("\n")) {
		for _, m := range idRe.FindAll(line, -1) {
			s := string(m)
			if i := strings.IndexAny(s, "FAT"); i > 0 { // drop the whole (possibly multi-byte) separator
				s = s[i:]
			}
			out = append(out, s)
		}
	}
	return out
}

func uniq(ids []string) []string {
	sort.Strings(ids)
	var out []string
	for i, s := range ids {
		if i == 0 || s != ids[i-1] {
			out = append(out, s)
		}
	}
	return out
}

func idsInFile(path string) []string {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return uniq(idsOf(b))
}

// idsInDir is grep -rIEoh: every text file below dir, binary files skipped.
func idsInDir(dir string) []string {
	var all []string
	if real, err := filepath.EvalSymlinks(dir); err == nil { // grep -r follows a symlink given on the command line
		dir = real
	}
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		b, rerr := os.ReadFile(p)
		if rerr != nil || bytes.IndexByte(b, 0) >= 0 {
			return nil
		}
		all = append(all, idsOf(b)...)
		return nil
	})
	return uniq(all)
}

// and returns a ∩ b, minus returns a ∖ b (both inputs sorted and unique).
func and(a, b []string) []string   { return filter(a, b, true) }
func minus(a, b []string) []string { return filter(a, b, false) }

func filter(a, b []string, keep bool) []string {
	in := map[string]bool{}
	for _, s := range b {
		in[s] = true
	}
	var out []string
	for _, s := range a {
		if in[s] == keep {
			out = append(out, s)
		}
	}
	return out
}

func list(w io.Writer, ids []string) {
	if len(ids) == 0 {
		fmt.Fprintln(w, "  (none)")
		return
	}
	for _, s := range ids {
		fmt.Fprintf(w, "  %s\n", s)
	}
}

// Options are the --coverage arguments.
type Options struct {
	Spec, Plan, Against string
	Tests               []string // empty: the usual test directories
}

// defaultTestDirs are tried in order; two names for one directory (tests and Tests on a
// case-insensitive disk) count once.
var defaultTestDirs = []string{"tests", "test", "Tests", "app/src/test", "app/src/androidTest"}

// Run prints the coverage report and returns the exit code (0 unless a file is missing).
func Run(out, errw io.Writer, o Options) int {
	if _, err := os.Stat(o.Spec); err != nil {
		fmt.Fprintf(errw, "error: spec file not found: %s\n", o.Spec)
		return 1
	}
	spec := idsInFile(o.Spec)
	if len(spec) == 0 {
		fmt.Fprintf(out, "no spec ids (F-01, API-01, T-name) found in %s\n", o.Spec)
		return 0
	}
	planned := and(spec, idsInFile(o.Plan))
	var tdirs []string
	if len(o.Tests) > 0 {
		tdirs = o.Tests
	} else {
		var seen []os.FileInfo
	next:
		for _, d := range defaultTestDirs {
			st, err := os.Stat(d)
			if err != nil || !st.IsDir() {
				continue
			}
			for _, s := range seen {
				if os.SameFile(s, st) {
					continue next
				}
			}
			seen = append(seen, st)
			tdirs = append(tdirs, d)
		}
	}
	var tested []string
	for _, d := range tdirs {
		if st, err := os.Stat(d); err != nil || !st.IsDir() {
			fmt.Fprintf(errw, "warning: test directory not found: %s\n", d)
			continue
		}
		tested = append(tested, idsInDir(d)...)
	}
	tested = and(spec, uniq(tested))
	n := len(spec)
	fmt.Fprintf(out, "coverage of %s: %d spec id(s); plan file: %s; test dirs: %s\n", o.Spec, n, o.Plan, strings.Join(tdirs, " "))
	fmt.Fprintln(out)
	np, nt := minus(spec, planned), minus(spec, tested)
	fmt.Fprintf(out, "in no plan item (%d of %d):\n", len(np), n)
	list(out, np)
	fmt.Fprintf(out, "in no test file (%d of %d):\n", len(nt), n)
	list(out, nt)
	if o.Against != "" {
		if _, err := os.Stat(o.Against); err != nil {
			fmt.Fprintf(errw, "error: --against file not found: %s\n", o.Against)
			return 1
		}
		other := and(spec, idsInFile(o.Against))
		fmt.Fprintln(out)
		fmt.Fprintf(out, "planned here but not in %s:\n", o.Against)
		list(out, minus(planned, other))
		fmt.Fprintf(out, "planned in %s but not here:\n", o.Against)
		list(out, minus(other, planned))
	}
	return 0
}
