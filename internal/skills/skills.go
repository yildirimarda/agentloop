// Package skills lists and validates the portable Agent Skills in
// .agents/skills/NAME/SKILL.md (--skills). It ports skill_field, skill_problems,
// skills_list and the "Skills listing" section of tests/oracle/run-legacy.sh.
package skills

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// Dir is where skills live, relative to the project root.
const Dir = ".agents/skills"

var (
	fenceRe = regexp.MustCompile(`^---[[:space:]]*$`)
	dirRe   = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

// Field returns one single-line value of a SKILL.md frontmatter ("" when the field
// or the frontmatter is missing); one pair of surrounding quotes is removed.
func Field(path, key string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	first := true
	for sc.Scan() {
		line := sc.Text()
		if first {
			first = false
			line = strings.TrimPrefix(line, "\ufeff")
			if !fenceRe.MatchString(line) {
				return ""
			}
			continue
		}
		if fenceRe.MatchString(line) {
			return ""
		}
		if strings.HasPrefix(line, key+":") {
			v := strings.TrimSpace(line[len(key)+1:])
			if len(v) >= 2 && ((v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'')) {
				v = v[1 : len(v)-1]
			}
			return v
		}
	}
	return ""
}

// Problems lists what is wrong with one skill file (empty = valid): the same rules
// every engine applies (name = directory, lowercase-hyphen, a description of 1 to 1024 characters).
func Problems(path string) []string {
	dir := filepath.Base(filepath.Dir(path))
	name, desc := Field(path, "name"), Field(path, "description")
	if strings.Trim(desc, ">|-+") == "" && desc != "" { // a YAML block scalar: the engines read a multi-line value
		desc = ""
	}
	var p []string
	if name == "" {
		p = append(p, "no 'name' in the frontmatter")
	}
	if name != "" && name != dir {
		p = append(p, fmt.Sprintf("name '%s' does not match its directory '%s'", name, dir))
	}
	if !dirRe.MatchString(dir) {
		p = append(p, "directory name must be lowercase letters, digits and single hyphens")
	}
	if desc == "" {
		p = append(p, "no single-line 'description' in the frontmatter")
	}
	if utf8.RuneCountInString(desc) > 1024 {
		p = append(p, "description is longer than 1024 characters")
	}
	return p
}

// List returns the installed skill files, sorted.
func List(dir string) []string {
	files, _ := filepath.Glob(filepath.Join(dir, "*", "SKILL.md"))
	sort.Strings(files)
	return files
}

func padBytes(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return s + strings.Repeat(" ", n-len(s))
}

// Listing is --skills: it prints the managed and the project skills and returns the exit code.
func Listing(w io.Writer, dir string) int {
	files := List(dir)
	if len(files) == 0 {
		fmt.Fprintf(w, "no skills in %s/ — install agentloop's with: install.sh . --update\n", dir)
		return 0
	}
	bad := 0
	for _, kind := range []string{"managed", "project"} {
		if kind == "managed" {
			fmt.Fprintln(w, "agentloop skills (managed — replaced on every update):")
		} else {
			fmt.Fprintln(w)
			fmt.Fprintln(w, "project skills (yours, or recorded by earlier sessions):")
		}
		n := 0
		for _, f := range files {
			d := filepath.Base(filepath.Dir(f))
			isManaged := strings.HasPrefix(d, "agentloop-")
			if isManaged != (kind == "managed") {
				continue
			}
			n++
			desc := Field(f, "description")
			if r := []rune(desc); len(r) > 88 {
				desc = string(r[:85]) + "..."
			}
			if desc == "" {
				desc = "<no description>"
			}
			fmt.Fprintf(w, "  %s %s\n", padBytes(d, 28), desc)
			if probs := Problems(f); len(probs) > 0 {
				bad++
				for _, p := range probs {
					fmt.Fprintf(w, "      ⚠ %s\n", p)
				}
			}
		}
		if n == 0 {
			fmt.Fprintln(w, "  (none)")
		}
	}
	if bad > 0 {
		fmt.Fprintln(w)
		fmt.Fprintf(w, "%d skill(s) have problems — engines may skip them. Format: skill agentloop-skill-authoring.\n", bad)
		return 1
	}
	return 0
}
