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

// idConstructors lists every RequiredID constructor in validate_id.go. A new
// id type adds a row here (ADR-0014).
var idConstructors = []func(string) RequiredID{
	OrganizationID, ProjectID, InstanceID, DatabaseID, DatabaseBackupID, UserID, InviteID,
}

// v1Counterparts pairs each v1 validator with the v2beta1 constructor that
// accepts the same shape.
var v1Counterparts = []struct {
	name string
	v1   func(string) error
	v2   func(string) RequiredID
}{
	{"ValidateInstanceID/InstanceID", ValidateInstanceID, InstanceID},
	{"ValidateDatabaseID/DatabaseID", ValidateDatabaseID, DatabaseID},
	{"ValidateTenantID/OrganizationID", ValidateTenantID, OrganizationID},
	{"ValidateSnapshotID/DatabaseBackupID", ValidateSnapshotID, DatabaseBackupID},
}

// leafPath is a single-resource path helper with the fuzzed id as its leaf.
type leafPath struct {
	name     string
	id       func(string) RequiredID
	path     func(id string) string
	segments int
}

const fuzzUUID, fuzzShortID = "11111111-1111-1111-1111-111111111111", "a1b2c3d4"

// leafPaths covers every single-resource path helper. A new path helper adds
// a row here (ADR-0014).
var leafPaths = []leafPath{
	{"SingleOrgPath", OrganizationID, SingleOrgPath, 2},
	{"SingleInvitePath", InviteID, func(id string) string { return SingleInvitePath(fuzzUUID, id) }, 4},
	{"SingleOrgUserPath", UserID, func(id string) string { return SingleOrgUserPath(fuzzUUID, id) }, 4},
	{"SingleProjectPath", ProjectID, func(id string) string { return SingleProjectPath(fuzzUUID, id) }, 4},
	{"SingleProjectUserPath", UserID, func(id string) string { return SingleProjectUserPath(fuzzUUID, fuzzUUID, id) }, 6},
	{"SingleInstancePath", InstanceID, func(id string) string { return SingleInstancePath(fuzzUUID, fuzzUUID, id) }, 6},
	{"SingleDatabasePath", DatabaseID, func(id string) string {
		return SingleDatabasePath(fuzzUUID, fuzzUUID, fuzzShortID, id)
	}, 8},
	{"SingleBackupPath", DatabaseBackupID, func(id string) string {
		return SingleBackupPath(fuzzUUID, fuzzUUID, fuzzShortID, fuzzShortID, id)
	}, 10},
}

// wellShaped reports whether id has the shape its format documents.
func wellShaped(f IDFormat, id string) bool {
	switch f {
	case ShortID:
		return len(id) == 8 && pathSafe(id)
	case UUID:
		return len(id) == 36 && strings.Count(id, "-") == 4 && pathSafe(strings.ReplaceAll(id, "-", ""))
	default:
		return false
	}
}

// FuzzValidate checks, for every input: an id any constructor accepts is
// path-safe and has its format's shape; each v1 validator agrees with its
// v2beta1 counterpart; and every single-resource path helper given an
// accepted leaf id yields the expected number of segments.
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
	accepts := func(rid RequiredID) bool { return Validate(ctx, logger, rid) == nil }

	f.Fuzz(func(t *testing.T, id string) {
		for _, ctor := range idConstructors {
			if rid := ctor(id); accepts(rid) && !wellShaped(rid.Format, id) {
				t.Fatalf("%s %q accepted but does not have its documented shape", rid.Name, id)
			}
		}
		for _, c := range v1Counterparts {
			if (c.v1(id) == nil) != accepts(c.v2(id)) {
				t.Fatalf("%s disagree on %q", c.name, id)
			}
		}
		for _, p := range leafPaths {
			if !accepts(p.id(id)) {
				continue
			}
			if got := len(strings.Split(p.path(id), "/")); got != p.segments {
				t.Fatalf("%s with leaf %q has %d segments, want %d", p.name, id, got, p.segments)
			}
		}
	})
}
