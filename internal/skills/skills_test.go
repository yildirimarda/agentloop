package skills

import (
	"bytes"
	"github.com/yildirimarda/agentloop/internal/oracle"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, rel)
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFieldAndProblems(t *testing.T) {
	root := t.TempDir()
	write(t, root, "a-skill/SKILL.md", "---\nname: a-skill\ndescription: 'It does things'\n---\nbody\ndescription: not this\n")
	write(t, root, "b/SKILL.md", "no frontmatter\nname: b\n")
	write(t, root, "c-skill/SKILL.md", "---\nname: other\n---\n")
	if got := Field(filepath.Join(root, "a-skill/SKILL.md"), "description"); got != "It does things" {
		t.Fatalf("description %q", got)
	}
	if got := Field(filepath.Join(root, "b/SKILL.md"), "name"); got != "" {
		t.Fatalf("a file without frontmatter has no fields, got %q", got)
	}
	probs := strings.Join(Problems(filepath.Join(root, "c-skill/SKILL.md")), "|")
	if probs != "name 'other' does not match its directory 'c-skill'|no single-line 'description' in the frontmatter" {
		t.Fatalf("problems: %q", probs)
	}
}

// --skills must print what run.sh prints, exit code included.
func TestListingAgainstBash(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		oracle.Skip(t, "no bash")
	}
	src, err := os.ReadFile("../../tests/oracle/run-legacy.sh")
	if err != nil {
		oracle.Skip(t, "tests/oracle/run-legacy.sh not found")
	}
	fixtures := map[string]map[string]string{
		"none": {},
		"good": {
			".agents/skills/agentloop-one/SKILL.md": "---\nname: agentloop-one\ndescription: First managed skill\n---\n",
			".agents/skills/my-skill/SKILL.md":      "---\nname: my-skill\ndescription: \"Quoted description\"\n---\n",
		},
		"problems": {
			".agents/skills/agentloop-bad/SKILL.md": "---\nname: wrong\n---\n",
			".agents/skills/Bad_Dir/SKILL.md":       "---\nname: Bad_Dir\ndescription: " + strings.Repeat("long ", 30) + "\n---\n",
			".agents/skills/plain/SKILL.md":         "just text\n",
			".agents/skills/huge/SKILL.md":          "---\nname: huge\ndescription: " + strings.Repeat("x", 1100) + "\n---\n",
		},
		"onlyproject": {".agents/skills/mine/SKILL.md": "---\nname: mine\ndescription: only mine\n---\n"},
	}
	for name, files := range fixtures {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "run.sh"), src, 0o755)
		exec.Command("git", "-C", dir, "init", "-q").Run()
		for rel, c := range files {
			write(t, dir, rel, c)
		}
		cmd := exec.Command("bash", "./run.sh", "--skills")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "AGENTLOOP_IMPL=")
		want, _ := cmd.CombinedOutput()
		wantRC := cmd.ProcessState.ExitCode()
		var got bytes.Buffer
		old, _ := os.Getwd()
		os.Chdir(dir)
		rc := Listing(&got, Dir)
		os.Chdir(old)
		if len(want) == 0 {
			t.Fatalf("%s: run.sh printed nothing", name)
		}
		if got.String() != string(want) || rc != wantRC {
			t.Errorf("%s: rc go %d bash %d\n--- go\n%s\n--- bash\n%s", name, rc, wantRC, got.String(), want)
		}
	}
}
