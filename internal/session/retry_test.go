package session

import (
	"strings"
	"testing"
	"time"
)

func TestWaitSecondsSurvivesHugeValues(t *testing.T) {
	if got := WaitSeconds(19, 100000000000000, 0, ""); got != 900 {
		t.Errorf("got %d", got)
	}
	if got := WaitSeconds(1, 60, 1.5, ""); got != 60 {
		t.Errorf("got %d", got)
	}
	if got := WaitSeconds(1, 5, 90.2, ""); got != 91 {
		t.Errorf("got %d", got)
	}
}

const cutOffLog = `{"type":"step_finish","part":{"reason":"length"}}`

func newRetrier(log string, tries int) (*Retrier, *[]string, *int) {
	var prompts []string
	var slept int
	r := &Retrier{RetryErr: tries, RetryWait: 1, Base: "main", LastLog: func() string { return log },
		Sleep: func(time.Duration) { slept++ }}
	r.Once = func(p string) int { prompts = append(prompts, p); return 1 }
	return r, &prompts, &slept
}

// A session cut off by a provider error is run again, with the "you were cut off" note, until the
// budget of the task is used up; the code of the last session comes back.
func TestRetrierRetriesACutOffSessionWithinItsBudget(t *testing.T) {
	r, prompts, slept := newRetrier(cutOffLog, 2)
	if rc := r.Run("do the item"); rc != 1 || len(*prompts) != 3 || r.Tries != 2 || *slept == 0 {
		t.Fatalf("rc %d sessions %d tries %d slept %d", rc, len(*prompts), r.Tries, *slept)
	}
	if (*prompts)[0] != "do the item" || !strings.HasSuffix((*prompts)[1], "\ndo the item") || (*prompts)[1] == (*prompts)[0] {
		t.Fatalf("the retry must carry the note and the original prompt: %q", (*prompts)[1])
	}
}

func TestRetrierLeavesOtherSessionsAlone(t *testing.T) {
	r, prompts, _ := newRetrier(`{"type":"step_finish","part":{"reason":"stop"}}`, 3)
	if r.Run("x"); len(*prompts) != 1 {
		t.Fatalf("a session that ended normally must not be retried: %d", len(*prompts))
	}
	r, prompts, _ = newRetrier(cutOffLog, 0)
	if r.Run("x"); len(*prompts) != 1 {
		t.Fatalf("RETRY_ERR=0 turns retries off: %d", len(*prompts))
	}
}
