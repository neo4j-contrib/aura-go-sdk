package v2beta1

import (
	"bytes"
	"encoding/json"
	"testing"
)

// Helpers shared by the v2beta1 service tests: JSON assertions and test-value
// constructors.

// assertSameJSON compares got and want by their JSON encoding.
func assertSameJSON(t *testing.T, what string, got, want any) {
	t.Helper()
	g, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal decoded %s: %v", what, err)
	}
	w, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal expected %s: %v", what, err)
	}
	if !bytes.Equal(g, w) {
		t.Errorf("decoded %s = %s, want %s", what, g, w)
	}
}

// assertBody compares the request body the mock received with want, as JSON.
func assertBody(t *testing.T, lastBody string, want map[string]any) {
	t.Helper()
	var got map[string]any
	if err := json.Unmarshal([]byte(lastBody), &got); err != nil {
		t.Fatalf("request body is not JSON: %v (%q)", err, lastBody)
	}
	assertSameJSON(t, "request body", got, want)
}

func strPtr(s string) *string { return &s }
