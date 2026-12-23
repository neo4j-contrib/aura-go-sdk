package utils

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
)

// Fuzz targets (ADR-0014). Their seed corpus runs with every go test; the
// weekly fuzz workflow explores beyond it.

// pathSafe reports whether s is safe to splice into a URL path as one
// segment: no separators, escapes, dot segments, query or fragment markers.
func pathSafe(s string) bool {
	return s != "" && !strings.ContainsAny(s, "/\\?#%.&=;: \t\r\n") && s != ".."
}

// FuzzValidate checks every ID constructor: an ID that passes validation is
// path-safe, has the documented shape, and makes each path helper produce the
// expected number of segments.
func FuzzValidate(f *testing.F) {
	for _, seed := range []string{
		"", "a1b2c3d4", "A1B2C3D4", "a1b2c3d", "a1b2c3d4e",
		"11111111-1111-1111-1111-111111111111", "11111111-1111-1111-1111-11111111111g",
		"../../x", "a1b2c3d4/..", "a1b2%2F4", "a1b2c3d4\n", "ａ1b2c3d4",
	} {
		f.Add(seed)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	ctx := context.Background()

	f.Fuzz(func(t *testing.T, id string) {
		short := map[string]RequiredID{
			"instance": InstanceID(id),
			"database": DatabaseID(id),
		}
		long := map[string]RequiredID{
			"organization": OrganizationID(id),
			"project":      ProjectID(id),
			"backup":       DatabaseBackupID(id),
		}
		for name, rid := range short {
			if Validate(ctx, logger, rid) == nil {
				if !pathSafe(id) || len(id) != 8 {
					t.Fatalf("%s ID %q accepted but is not an 8-character path-safe id", name, id)
				}
			}
		}
		for name, rid := range long {
			if Validate(ctx, logger, rid) == nil {
				if strings.Count(id, "-") != 4 || len(id) != 36 || !pathSafe(strings.ReplaceAll(id, "-", "")) {
					t.Fatalf("%s ID %q accepted but is not a path-safe UUID", name, id)
				}
			}
		}

		// The v1 validators and the v2beta1 constructors agree on each shape.
		if (ValidateInstanceID(id) == nil) != (Validate(ctx, logger, InstanceID(id)) == nil) {
			t.Fatalf("ValidateInstanceID and InstanceID disagree on %q", id)
		}
		if (ValidateTenantID(id) == nil) != (Validate(ctx, logger, OrganizationID(id)) == nil) {
			t.Fatalf("ValidateTenantID and OrganizationID disagree on %q", id)
		}

		// An accepted id never adds path segments.
		if Validate(ctx, logger, InstanceID(id)) == nil {
			const org = "11111111-1111-1111-1111-111111111111"
			if got := len(strings.Split(SingleInstancePath(org, org, id), "/")); got != 6 {
				t.Fatalf("SingleInstancePath with instance %q has %d segments, want 6", id, got)
			}
		}
	})
}
