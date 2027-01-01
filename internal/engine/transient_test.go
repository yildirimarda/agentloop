package engine

import (
	"net/http"
	"testing"
	"time"
)

func TestRetryAfterSecondsAnyCaseAndHTTPDate(t *testing.T) {
	o := &Obj{Keys: []string{"Retry-After"}, M: map[string]any{"Retry-After": "12"}}
	if v, ok := retryAfterSeconds(o); !ok || v != 12 {
		t.Fatalf("%v %v", v, ok)
	}
	when := time.Now().Add(90 * time.Second).UTC().Format(http.TimeFormat)
	o2 := &Obj{Keys: []string{"retry-after"}, M: map[string]any{"retry-after": when}}
	if v, ok := retryAfterSeconds(o2); !ok || v < 80 || v > 91 {
		t.Fatalf("%v %v", v, ok)
	}
	if _, ok := retryAfterSeconds(&Obj{M: map[string]any{"x": "1"}}); ok {
		t.Fatal("no header, no value")
	}
}
