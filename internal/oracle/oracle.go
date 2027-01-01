// Package oracle is for tests that compare the Go code with the frozen bash loop (tests/oracle/run-legacy.sh)
// and its tools. When the oracle, bash or jq is missing the test is skipped, unless REQUIRE_ORACLE=1
// (scripts/go.sh sets it inside its container, which has all of them): then a missing piece fails the test
// instead of letting it pass without checking anything.
package oracle

import (
	"os"
	"testing"
)

// Skip skips the test (or fails it when REQUIRE_ORACLE=1).
func Skip(t testing.TB, reason string) {
	t.Helper()
	if os.Getenv("REQUIRE_ORACLE") == "1" {
		t.Fatalf("REQUIRE_ORACLE=1 but: %s", reason)
	}
	t.Skip(reason)
}
