package doctor

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlanChecks(t *testing.T) {
	cases := []struct {
		name, plan string
		write      bool
		fail, warn int
		want       []string
	}{
		{"missing", "", false, 1, 0, []string{"no PLAN.md"}},
		{"healthy", "# P\n- [x] a\n- [ ] b\n\n## Discovered\n", true, 0, 0, []string{"PLAN.md: 1 done, 1 remaining"}},
		{"no items", "# P\n\n## Discovered\n", true, 1, 0, []string{"no '- [ ]' items"}},
		{"no discovered section", "- [ ] a\n", true, 0, 1, []string{"no '## Discovered' section"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			if c.write {
				if err := os.WriteFile(filepath.Join(dir, "PLAN.md"), []byte(c.plan), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			var out bytes.Buffer
			d := &Doctor{Out: &out, Dir: dir}
			d.planChecks()
			if d.fail != c.fail || d.warn != c.warn {
				t.Fatalf("fail=%d warn=%d, want %d/%d\n%s", d.fail, d.warn, c.fail, c.warn, out.String())
			}
			for _, w := range c.want {
				if !strings.Contains(out.String(), w) {
					t.Errorf("output lacks %q:\n%s", w, out.String())
				}
			}
		})
	}
}
