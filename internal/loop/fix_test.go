package loop

import "testing"

func TestCRLFPlanLinesKeepNoTrailingCR(t *testing.T) {
	if got := openText("- [ ] do it\r"); got != "do it" {
		t.Errorf("openText = %q", got)
	}
	if got := doneText("- [x] do it\r"); got != "do it" {
		t.Errorf("doneText = %q", got)
	}
}

func TestBudgetOfZeroIsUnlimited(t *testing.T) {
	l, _, _ := auditLoop(t, false)
	l.C.MaxCost = "0"
	l.Sess.RunCost = 1.5
	if l.budgetReached() {
		t.Error("MAX_COST=0 must mean no limit")
	}
	l.C.MaxCost = "1"
	if !l.budgetReached() {
		t.Error("a positive budget must still end the run")
	}
}

func TestRouteApplyIgnoresAProseModelLine(t *testing.T) {
	l, _, _ := auditLoop(t, false)
	if err := l.RouteApply([]string{"  Model: Invoice has id, total"}); err != nil {
		t.Fatal(err)
	}
	if l.routed {
		t.Error("a prose 'Model:' line must not route the item")
	}
}
