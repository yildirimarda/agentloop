package session

import "strings"

// Fallback is the list of models tried in turn when a session yields nothing at all (no commits,
// no PR): that is usually the model, not the item — it cannot call tools, its free endpoint
// vanished or is rate-limited. The switch is sticky for the rest of the run: a model that just
// failed this way rarely recovers mid-run.
type Fallback struct{ left string }

// NewFallback reads FALLBACK_MODELS (comma separated; spaces are dropped).
func NewFallback(list string) *Fallback {
	return &Fallback{left: strings.ReplaceAll(list, " ", "")}
}

// Next returns the next model and the message to print, or false when none is left. failed is the
// model that produced nothing ("" = the engine's default).
func (f *Fallback) Next(failed string) (model, message string, ok bool) {
	if f.left == "" {
		return "", "", false
	}
	if failed == "" {
		failed = "the default model"
	}
	model, rest, _ := strings.Cut(f.left, ",")
	f.left = rest
	return model, "  " + failed + " produced nothing (no commits, no PR) — switching to " + model + " for the rest of this run", true
}

// Escalation is ESCALATE_MODEL: the first attempt of an item runs on the cheap or free model; a fix
// session (CI, verify, conflicts) is the second attempt and uses the stronger one on the same
// engine. An item that chose its own engine or model (a routing line or a role) keeps it.
type Escalation struct {
	Model string // ESCALATE_MODEL
	saved string
	on    bool
}

// On switches to the escalation model when it applies and returns the model to use now and the notice.
func (e *Escalation) On(current string, routed bool) (model, notice string, changed bool) {
	if e.Model == "" || routed || current == e.Model {
		return current, "", false
	}
	e.saved, e.on = current, true
	return e.Model, "escalating this fix session to " + e.Model, true
}

// Off puts the item's own model back.
func (e *Escalation) Off(current string) string {
	if !e.on {
		return current
	}
	e.on = false
	return e.saved
}
