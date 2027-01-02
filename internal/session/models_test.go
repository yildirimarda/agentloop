package session

import (
	"strings"
	"testing"
)

func TestFallbackEdgeCases(t *testing.T) {
	for _, list := range []string{"", "   ", " "} {
		if _, _, ok := NewFallback(list).Next("x"); ok {
			t.Errorf("%q: an empty list has nothing to switch to", list)
		}
	}
	// a failed model is named in the message; the default is described when it is unnamed
	_, msg, _ := NewFallback("a/x").Next("m/1")
	if !strings.Contains(msg, "m/1 produced nothing") || !strings.Contains(msg, "switching to a/x") {
		t.Fatal(msg)
	}
	// a single entry is used once; the switch does not repeat
	f := NewFallback("only/one")
	if m, _, ok := f.Next(""); !ok || m != "only/one" {
		t.Fatal(m, ok)
	}
	if _, _, ok := f.Next("only/one"); ok {
		t.Fatal("single entry must not repeat")
	}
	// spaces inside the list are dropped, order is kept
	g := NewFallback(" a , b ,c ")
	var got []string
	for {
		m, _, ok := g.Next("")
		if !ok {
			break
		}
		got = append(got, m)
	}
	if strings.Join(got, ",") != "a,b,c" {
		t.Fatal(got)
	}
}

func TestEscalationEdgeCases(t *testing.T) {
	// no escalation model: nothing changes and Off is a no-op
	e := &Escalation{}
	if m, note, ch := e.On("cheap", false); m != "cheap" || note != "" || ch {
		t.Fatal(m, note, ch)
	}
	if e.Off("cheap") != "cheap" {
		t.Fatal("Off without On keeps the current model")
	}
	// a routed item keeps its model and Off does not invent one
	e = &Escalation{Model: "big"}
	e.On("mine", true)
	if e.Off("mine") != "mine" {
		t.Fatal("routed item must keep its model")
	}
	// an empty current model (the engine default) is saved and restored as empty
	if m, _, ch := e.On("", false); m != "big" || !ch {
		t.Fatal(m, ch)
	}
	if got := e.Off("big"); got != "" {
		t.Fatalf("restored %q, want the empty default", got)
	}
	// On twice then Off restores the first saved model only once
	e.On("cheap", false)
	e.Off("big")
	if e.Off("big") != "big" {
		t.Fatal("second Off must be a no-op")
	}
}
