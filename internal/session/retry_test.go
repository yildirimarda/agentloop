package session

import "testing"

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
