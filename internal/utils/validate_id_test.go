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

// TestUserID_Validate covers empty, malformed, and valid cases for UserID.
func TestUserID_Validate(t *testing.T) {
	ctx := context.Background()
	logger := testValidateLogger()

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

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(ctx, logger, UserID(tt.value))
			if tt.wantErr && err == nil {
				t.Errorf("expected error for UserID(%q), got nil", tt.value)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("expected no error for UserID(%q), got %v", tt.value, err)
			}
		})
	}
}

// TestUserID_ErrorMessages checks that empty and invalid values produce distinct messages.
func TestUserID_ErrorMessages(t *testing.T) {
	ctx := context.Background()
	logger := testValidateLogger()

	err := Validate(ctx, logger, UserID(""))
	if err == nil {
		t.Fatal("expected error for empty user ID")
	}
	if err.Error() != "user ID is required: provide it via the WithUser call option" {
		t.Errorf("unexpected missing message: %q", err.Error())
	}

	err = Validate(ctx, logger, UserID("not-a-uuid"))
	if err == nil {
		t.Fatal("expected error for malformed user ID")
	}
	if err.Error() != "user ID must be an hex string formatted as xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" {
		t.Errorf("unexpected invalid message: %q", err.Error())
	}
}

// TestInviteID_Validate covers empty, malformed, and valid cases for InviteID.
func TestInviteID_Validate(t *testing.T) {
	ctx := context.Background()
	logger := testValidateLogger()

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

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(ctx, logger, InviteID(tt.value))
			if tt.wantErr && err == nil {
				t.Errorf("expected error for InviteID(%q), got nil", tt.value)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("expected no error for InviteID(%q), got %v", tt.value, err)
			}
		})
	}
}

// TestInviteID_ErrorMessages checks that empty and invalid values produce distinct messages.
func TestInviteID_ErrorMessages(t *testing.T) {
	ctx := context.Background()
	logger := testValidateLogger()

	err := Validate(ctx, logger, InviteID(""))
	if err == nil {
		t.Fatal("expected error for empty invite ID")
	}
	if err.Error() != "invite ID is required: provide it via the WithInvite call option" {
		t.Errorf("unexpected missing message: %q", err.Error())
	}

	err = Validate(ctx, logger, InviteID("not-a-uuid"))
	if err == nil {
		t.Fatal("expected error for malformed invite ID")
	}
	if err.Error() != "invite ID must be an hex string formatted as xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" {
		t.Errorf("unexpected invalid message: %q", err.Error())
	}
}

// TestDatabaseBackupID_Validate covers empty, unsafe and valid cases for
// DatabaseBackupID. The v2beta1 API types a backup ID only as a string; its
// example is "backup-5678".
func TestDatabaseBackupID_Validate(t *testing.T) {
	ctx := context.Background()
	logger := testValidateLogger()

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
		{"valid_spec_example", "backup-5678", false},
		{"valid_uuid", "12345678-1234-1234-1234-123456789012", false},
		{"valid_underscore", "backup_5678", false},
		{"valid_max_length", strings.Repeat("b", 128), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(ctx, logger, DatabaseBackupID(tt.value))
			if tt.wantErr && err == nil {
				t.Errorf("expected error for DatabaseBackupID(%q), got nil", tt.value)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("expected no error for DatabaseBackupID(%q), got %v", tt.value, err)
			}
		})
	}
}

// TestDatabaseBackupID_ErrorMessages checks that empty and invalid values
// produce distinct messages, the missing one naming the WithBackup option.
func TestDatabaseBackupID_ErrorMessages(t *testing.T) {
	ctx := context.Background()
	logger := testValidateLogger()

	err := Validate(ctx, logger, DatabaseBackupID(""))
	if err == nil {
		t.Fatal("expected error for empty backup ID")
	}
	if err.Error() != "database backup ID is required: provide it via the WithBackup call option" {
		t.Errorf("unexpected missing message: %q", err.Error())
	}

	err = Validate(ctx, logger, DatabaseBackupID("backup/5678"))
	if err == nil {
		t.Fatal("expected error for unsafe backup ID")
	}
	if err.Error() != "database backup ID must be 1 to 128 letters, digits, '-' or '_'" {
		t.Errorf("unexpected invalid message: %q", err.Error())
	}
}

// TestDatabaseID_ErrorMessages checks that empty and invalid values produce
// distinct messages, the missing one naming the WithDatabase option.
func TestDatabaseID_ErrorMessages(t *testing.T) {
	ctx := context.Background()
	logger := testValidateLogger()

	err := Validate(ctx, logger, DatabaseID(""))
	if err == nil {
		t.Fatal("expected error for empty database ID")
	}
	if err.Error() != "database ID is required: provide it via the WithDatabase call option" {
		t.Errorf("unexpected missing message: %q", err.Error())
	}

	err = Validate(ctx, logger, DatabaseID("db0"))
	if err == nil {
		t.Fatal("expected error for malformed database ID")
	}
	if err.Error() == "database ID is required: provide it via the WithDatabase call option" {
		t.Errorf("malformed database ID got the missing message: %q", err.Error())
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
