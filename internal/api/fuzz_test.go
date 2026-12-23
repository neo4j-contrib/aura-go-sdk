package api

import (
	"strconv"
	"strings"
	"testing"
)

// FuzzParseError checks that any error body the API (or a proxy in front of
// it) returns becomes a usable *Error: never nil, status preserved, and its
// methods consistent with its details (ADR-0014).
func FuzzParseError(f *testing.F) {
	for _, seed := range []struct {
		body   string
		status int
	}{
		{"", 404},
		{`{"message":"not found"}`, 404},
		{`{"errors":[{"message":"a"},{"message":"b"}]}`, 400},
		{`{"details":[{"message":"x","field":"name"}]}`, 422},
		{`{"message":null,"errors":null}`, 500},
		{`<html>bad gateway</html>`, 502},
		{`{"errors":[{}]}`, 0},
		{`[1,2,3]`, 999},
	} {
		f.Add([]byte(seed.body), seed.status)
	}

	f.Fuzz(func(t *testing.T, body []byte, status int) {
		e := parseError(body, status)
		if e == nil {
			t.Fatal("parseError returned nil")
		}
		if e.StatusCode != status {
			t.Fatalf("StatusCode = %d, want %d", e.StatusCode, status)
		}
		msg := e.Error()
		if !strings.Contains(msg, "status "+strconv.Itoa(status)+")") {
			t.Fatalf("Error() = %q does not name status %d", msg, status)
		}
		if got, want := len(e.AllErrors()), 1+len(e.Details); got != want {
			t.Fatalf("AllErrors() has %d entries, want %d", got, want)
		}
		if e.HasMultipleErrors() != (len(e.Details) > 1) {
			t.Fatalf("HasMultipleErrors() = %v with %d details", e.HasMultipleErrors(), len(e.Details))
		}
	})
}
