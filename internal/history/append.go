package history

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/yildirimarda/agentloop/internal/safefs"
)

// HeaderLine is the first line of a new history file.
const HeaderLine = "ts\tmode\tengine\tmodel\toutcome\tpr\tfixes\tsessions\ttokens\tcost\tsecs\tgraph\titem\n"

// Entry is one unit of work, as item_end records it.
type Entry struct {
	Mode, Engine, Model, Outcome string
	PR                           string // "" is written as "-"
	Fixes, Sessions, Tokens      int
	Cost                         string // already formatted, e.g. "0.0020"
	Secs, Graph                  int
	Text                         string
}

// Append adds a row like item_end: header first when the file is missing or empty,
// the item text with tabs and newlines turned into spaces and cut to 140 characters.
// A failing write is ignored, as in bash (`|| true`): the loop must not stop on it.
func Append(path string, e Entry, now time.Time) {
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	// open once in append mode and write the header only when the file is still empty: a truncating
	// write could wipe a row a second run appended in between
	if f, err := safefs.OpenAppend(path, 0o644); err == nil {
		if st, err := f.Stat(); err == nil && st.Size() == 0 {
			_, _ = f.WriteString(HeaderLine)
		}
		_ = f.Close()
	}
	oneLine := func(s string) string {
		return strings.Map(func(r rune) rune {
			if r == '\t' || r == '\n' || r == '\r' {
				return ' '
			}
			return r
		}, s)
	}
	text := oneLine(e.Text)
	e.Mode, e.Engine, e.Model, e.Outcome = oneLine(e.Mode), oneLine(e.Engine), oneLine(e.Model), oneLine(e.Outcome)
	if r := []rune(text); len(r) > 140 {
		text = string(r[:140])
	}
	pr := e.PR
	if pr == "" {
		pr = "-"
	}
	f, err := safefs.OpenAppend(path, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s\t%s\t%s\t%s\t%s\t%s\t%d\t%d\t%d\t%s\t%d\t%d\t%s\n", now.UTC().Format("2006-01-02T15:04:05Z"),
		e.Mode, e.Engine, e.Model, e.Outcome, pr, e.Fixes, e.Sessions, e.Tokens, e.Cost, e.Secs, e.Graph, text)
}
