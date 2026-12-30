package utils

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
)

// Tests for the RequiredID constructors and Validate in validate_id.go.

// testValidateLogger returns a no-op slog.Logger for use in validation tests.
func testValidateLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// TestUUIDShapeIDs_Validate covers empty, malformed, and valid cases for every
// constructor of uuidShape, which share one case table.
func TestUUIDShapeIDs_Validate(t *testing.T) {
	ctx := context.Background()
	logger := testValidateLogger()

	constructors := map[string]func(string) RequiredID{
		"OrganizationID": OrganizationID,
		"ProjectID":      ProjectID,
		"UserID":         UserID,
		"InviteID":       InviteID,
	}
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"empty", "", true},
		{"malformed_no_dashes", "12345678123412341234123456789012", true},
		{"malformed_too_short", "12345678-1234-1234-1234-12345678901", true},
		{"malformed_wrong_chars", "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx", true},
		{"valid", "12345678-1234-1234-1234-123456789012", false},
		{"valid_uppercase", "ABCDEF12-ABCD-ABCD-ABCD-ABCDEF123456", false},
	}

	for ctorName, ctor := range constructors {
		for _, tt := range tests {
			t.Run(ctorName+"/"+tt.name, func(t *testing.T) {
				err := Validate(ctx, logger, ctor(tt.value))
				if tt.wantErr && err == nil {
					t.Errorf("expected error for %s(%q), got nil", ctorName, tt.value)
				}
				if !tt.wantErr && err != nil {
					t.Errorf("expected no error for %s(%q), got %v", ctorName, tt.value, err)
				}
			})
		}
	}
}

// TestOpaqueShapeIDs_Validate covers empty, unsafe and valid cases for every
// scope constructor of opaqueShape, which share one case table. The v2beta1 API
// types these IDs only as strings; its examples are "backup-5678" (backup) and
// "12345678" (IP filter).
func TestOpaqueShapeIDs_Validate(t *testing.T) {
	ctx := context.Background()
	logger := testValidateLogger()

	constructors := map[string]func(string) RequiredID{
		"DatabaseBackupID": DatabaseBackupID,
		"IPFilterID":       IPFilterID,
	}

	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"empty", "", true},
		{"slash", "backup/5678", true},
		{"dot_segment", "..", true},
		{"dot", "backup.5678", true},
		{"percent_escape", "backup%2F5678", true},
		{"query", "backup?x", true},
		{"space", "backup 5678", true},
		{"too_long", strings.Repeat("b", 129), true},
		{"valid_backup_spec_example", "backup-5678", false},
		{"valid_ip_filter_spec_example", "12345678", false},
		{"valid_uuid", "12345678-1234-1234-1234-123456789012", false},
		{"valid_underscore", "backup_5678", false},
		{"valid_max_length", strings.Repeat("b", 128), false},
	}

	for ctorName, ctor := range constructors {
		for _, tt := range tests {
			t.Run(ctorName+"/"+tt.name, func(t *testing.T) {
				err := Validate(ctx, logger, ctor(tt.value))
				if tt.wantErr && err == nil {
					t.Errorf("expected error for %s(%q), got nil", ctorName, tt.value)
				}
				if !tt.wantErr && err != nil {
					t.Errorf("expected no error for %s(%q), got %v", ctorName, tt.value, err)
				}
			})
		}
	}
}

// TestScopeIDs_ErrorMessages pins both messages of every scope ID: the missing
// one names the option that supplies the ID, and the invalid one states its
// shape's rule.
func TestScopeIDs_ErrorMessages(t *testing.T) {
	ctx := context.Background()
	logger := testValidateLogger()

	const (
		uuidRule  = "an hex string formatted as xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
		shortRule = "an 8-character hex string formatted as xxxxxxxx"
	)
	tests := []struct {
		name        string
		ctor        func(string) RequiredID
		invalid     string
		wantMissing string
		wantInvalid string
	}{
		{"OrganizationID", OrganizationID, "not-a-uuid",
			"organization ID is required: provide it via the WithOrg call option or WithDefaultOrg client option",
			"organization ID must be " + uuidRule},
		{"ProjectID", ProjectID, "not-a-uuid",
			"project ID is required: provide it via the WithProject call option or WithDefaultProject client option",
			"project ID must be " + uuidRule},
		{"InstanceID", InstanceID, "inst0",
			"instance ID is required: provide it via the WithInstance call option or WithDefaultInstance client option",
			"instance ID must be " + shortRule},
		{"DatabaseID", DatabaseID, "db0",
			"database ID is required: provide it via the WithDatabase call option",
			"database ID must be " + shortRule},
		{"DatabaseBackupID", DatabaseBackupID, "backup/5678",
			"database backup ID is required: provide it via the WithBackup call option",
			"database backup ID must be 1 to 128 letters, digits, '-' or '_'"},
		{"UserID", UserID, "not-a-uuid",
			"user ID is required: provide it via the WithUser call option",
			"user ID must be " + uuidRule},
		{"InviteID", InviteID, "not-a-uuid",
			"invite ID is required: provide it via the WithInvite call option",
			"invite ID must be " + uuidRule},
		{"IPFilterID", IPFilterID, "a/b",
			"IP filter ID is required: provide it via the WithIPFilter call option",
			"IP filter ID must be 1 to 128 letters, digits, '-' or '_'"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := Validate(ctx, logger, tt.ctor("")); err == nil || err.Error() != tt.wantMissing {
				t.Errorf("missing message = %v, want %q", err, tt.wantMissing)
			}
			if err := Validate(ctx, logger, tt.ctor(tt.invalid)); err == nil || err.Error() != tt.wantInvalid {
				t.Errorf("invalid message = %v, want %q", err, tt.wantInvalid)
			}
		})
	}
}

// TestDatabaseBackupIDInRequest_ErrorMessages checks that a backup ID carried
// in a request body names the request field when missing and shares
// DatabaseBackupID's format rule otherwise.
func TestDatabaseBackupIDInRequest_ErrorMessages(t *testing.T) {
	ctx := context.Background()
	logger := testValidateLogger()

	err := Validate(ctx, logger, DatabaseBackupIDInRequest(""))
	if err == nil || err.Error() != "BackupID must be set in RestoreDatabaseRequest" {
		t.Errorf("missing message = %v, want %q", err, "BackupID must be set in RestoreDatabaseRequest")
	}

	for _, id := range []string{"backup/5678", "..", strings.Repeat("b", 129)} {
		inBody := Validate(ctx, logger, DatabaseBackupIDInRequest(id))
		inScope := Validate(ctx, logger, DatabaseBackupID(id))
		if inBody == nil || inScope == nil || inBody.Error() != inScope.Error() {
			t.Errorf("%q: in-request error %v, scope error %v; want the same rejection", id, inBody, inScope)
		}
	}
	if err := Validate(ctx, logger, DatabaseBackupIDInRequest("backup-5678")); err != nil {
		t.Errorf("spec example rejected: %v", err)
	}
}
