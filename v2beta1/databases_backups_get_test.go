package v2beta1

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/neo4j-contrib/aura-go-sdk/internal/api"
)

// ============================================================================
// databaseBackupService.Get tests
// ============================================================================

func TestDatabaseGetBackup_Success(t *testing.T) {
	const (
		orgID      = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
		projectID  = "11111111-2222-3333-4444-555555555555"
		instanceID = "abcdef01"
		databaseID = "12345678"
		backupID   = "dddddddd-eeee-ffff-0000-111111111111"
	)

	expected := GetBackupResponse{
		Data: DatabaseBackup{
			ID:         backupID,
			Timestamp:  "2026-06-29T12:00:00Z",
			Status:     BackupStatusCompleted,
			Exportable: true,
		},
	}

	body, _ := json.Marshal(expected)
	mock := &mockAPIService{
		response: &api.Response{StatusCode: 200, Body: body},
	}

	service := createTestDatabaseBackupService(mock)
	result, err := service.Get(context.Background(), WithOrg(orgID), WithProject(projectID), WithInstance(instanceID), WithDatabase(databaseID), WithBackup(backupID))

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastMethod != "GET" {
		t.Errorf("expected GET method, got %s", mock.lastMethod)
	}
	expectedPath := "organizations/" + orgID + "/projects/" + projectID + "/instances/" + instanceID + "/databases/" + databaseID + "/backups/" + backupID
	if mock.lastPath != expectedPath {
		t.Errorf("expected path '%s', got '%s'", expectedPath, mock.lastPath)
	}
	if result.Data.ID != backupID {
		t.Errorf("expected backup ID %q, got %q", backupID, result.Data.ID)
	}
	if result.Data.Status != BackupStatusCompleted {
		t.Errorf("expected status %q, got %q", BackupStatusCompleted, result.Data.Status)
	}
	if !result.Data.Exportable {
		t.Error("expected backup to be exportable")
	}
}

// validGetBackupScope returns a fresh, fully valid scope for Get. A test
// appends one bad option after it, which wins because later options override
// earlier ones.
func validGetBackupScope() []ScopeOption {
	return []ScopeOption{
		WithOrg("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
		WithProject("11111111-2222-3333-4444-555555555555"),
		WithInstance("abcdef01"),
		WithDatabase("12345678"),
		WithBackup("backup-5678"),
	}
}

// TestDatabaseGetBackup_InvalidShortID covers the instance and database IDs,
// which share the short-ID format and so one case table. Each case appends the
// bad value for one field to validGetBackupScope.
func TestDatabaseGetBackup_InvalidShortID(t *testing.T) {
	const shortRule = "must be an 8-character hex string formatted as xxxxxxxx"

	fields := []struct {
		field       string
		with        func(string) ScopeOption
		wantMissing string
		wantInvalid string
	}{
		{"instance", WithInstance,
			"instance ID is required: provide it via the WithInstance call option or WithDefaultInstance client option",
			"instance ID " + shortRule},
		{"database", WithDatabase,
			"database ID is required: provide it via the WithDatabase call option",
			"database ID " + shortRule},
	}
	values := []struct {
		name  string
		value string
	}{
		{"empty", ""},
		{"non-hex", "not-hex!"},
		{"too-short", "1234"},
		{"too-long", "abcdef012"},
	}

	for _, f := range fields {
		for _, v := range values {
			t.Run(f.field+"/"+v.name, func(t *testing.T) {
				mock := &mockAPIService{}
				service := createTestDatabaseBackupService(mock)

				opts := append(validGetBackupScope(), f.with(v.value))
				result, err := service.Get(context.Background(), opts...)

				want := f.wantInvalid
				if v.value == "" {
					want = f.wantMissing
				}
				if err == nil || err.Error() != want {
					t.Fatalf("error = %v, want %q", err, want)
				}
				if result != nil {
					t.Error("expected nil result on error")
				}
				if mock.lastPath != "" {
					t.Errorf("expected no API call, but got path '%s'", mock.lastPath)
				}
			})
		}
	}
}

func TestDatabaseGetBackup_InvalidBackupID(t *testing.T) {
	tests := []struct {
		name     string
		backupID string
		wantErr  string
	}{
		{"empty", "", "database backup ID is required: provide it via the WithBackup call option"},
		{"slash", "backup/5678", "database backup ID must be"},
		{"dot-segment", "..", "database backup ID must be"},
		{"percent-escape", "backup%2F5678", "database backup ID must be"},
		{"too-long", strings.Repeat("b", 129), "database backup ID must be"},
	}

	const (
		orgID      = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
		projectID  = "11111111-2222-3333-4444-555555555555"
		instanceID = "abcdef01"
		databaseID = "12345678"
	)

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockAPIService{}
			service := createTestDatabaseBackupService(mock)

			result, err := service.Get(context.Background(), WithOrg(orgID), WithProject(projectID), WithInstance(instanceID), WithDatabase(databaseID), WithBackup(tc.backupID))

			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v, want it to contain %q", err, tc.wantErr)
			}
			if result != nil {
				t.Error("expected nil result on error")
			}
			if mock.lastPath != "" {
				t.Errorf("expected no API call, but got path '%s'", mock.lastPath)
			}
		})
	}
}

// The spec types backup_id as a plain string; its own example, "backup-5678",
// must reach the API rather than be rejected as a non-UUID.
func TestDatabaseGetBackup_SpecExampleBackupID(t *testing.T) {
	const (
		orgID      = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
		projectID  = "11111111-2222-3333-4444-555555555555"
		instanceID = "abcdef01"
		databaseID = "12345678"
		backupID   = "backup-5678"
	)
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: []byte(`{"data":{"id":"backup-5678","status":"Completed"}}`)}}

	_, err := createTestDatabaseBackupService(mock).Get(context.Background(), WithOrg(orgID), WithProject(projectID), WithInstance(instanceID), WithDatabase(databaseID), WithBackup(backupID))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	want := "organizations/" + orgID + "/projects/" + projectID + "/instances/" + instanceID + "/databases/" + databaseID + "/backups/" + backupID
	if mock.lastMethod != http.MethodGet || mock.lastPath != want {
		t.Errorf("expected GET %q, got %s %q", want, mock.lastMethod, mock.lastPath)
	}
}

// TestDatabaseGetBackup_MissingSpineID covers an empty organization or project
// ID: each yields its exact missing message and no API call.
func TestDatabaseGetBackup_MissingSpineID(t *testing.T) {
	tests := []struct {
		field string
		with  func(string) ScopeOption
		want  string
	}{
		{"organization", WithOrg,
			"organization ID is required: provide it via the WithOrg call option or WithDefaultOrg client option"},
		{"project", WithProject,
			"project ID is required: provide it via the WithProject call option or WithDefaultProject client option"},
	}

	for _, tt := range tests {
		t.Run(tt.field, func(t *testing.T) {
			mock := &mockAPIService{}
			service := createTestDatabaseBackupService(mock)

			result, err := service.Get(context.Background(), append(validGetBackupScope(), tt.with(""))...)

			if err == nil || err.Error() != tt.want {
				t.Fatalf("error = %v, want %q", err, tt.want)
			}
			if result != nil {
				t.Error("expected nil result on error")
			}
			if mock.lastPath != "" {
				t.Errorf("expected no API call, but got path '%s'", mock.lastPath)
			}
		})
	}
}

func TestDatabaseGetBackup_NotFound(t *testing.T) {
	const (
		orgID      = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
		projectID  = "11111111-2222-3333-4444-555555555555"
		instanceID = "abcdef01"
		databaseID = "12345678"
		backupID   = "dddddddd-eeee-ffff-0000-111111111111"
	)

	mock := &mockAPIService{
		err: &api.Error{StatusCode: 404, Message: "Not found"},
	}

	service := createTestDatabaseBackupService(mock)
	result, err := service.Get(context.Background(), WithOrg(orgID), WithProject(projectID), WithInstance(instanceID), WithDatabase(databaseID), WithBackup(backupID))

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if result != nil {
		t.Error("expected nil result on error")
	}

	apiErr, ok := err.(*api.Error)
	if !ok {
		t.Fatalf("expected *api.Error, got %T: %v", err, err)
	}
	if !apiErr.IsNotFound() {
		t.Error("expected IsNotFound() to be true")
	}
}

func TestDatabaseGetBackup_AuthenticationError(t *testing.T) {
	const (
		orgID      = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
		projectID  = "11111111-2222-3333-4444-555555555555"
		instanceID = "abcdef01"
		databaseID = "12345678"
		backupID   = "dddddddd-eeee-ffff-0000-111111111111"
	)

	mock := &mockAPIService{
		err: &api.Error{StatusCode: 401, Message: "Invalid credentials"},
	}

	service := createTestDatabaseBackupService(mock)
	_, err := service.Get(context.Background(), WithOrg(orgID), WithProject(projectID), WithInstance(instanceID), WithDatabase(databaseID), WithBackup(backupID))

	if err == nil {
		t.Fatal("expected authentication error, got nil")
	}

	apiErr, ok := err.(*api.Error)
	if !ok {
		t.Fatalf("expected *api.Error, got %T: %v", err, err)
	}
	if !apiErr.IsUnauthorized() {
		t.Error("expected IsUnauthorized() to be true")
	}
}

func TestDatabaseGetBackup_ContextTimeout(t *testing.T) {
	const (
		orgID      = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
		projectID  = "11111111-2222-3333-4444-555555555555"
		instanceID = "abcdef01"
		databaseID = "12345678"
		backupID   = "dddddddd-eeee-ffff-0000-111111111111"
	)

	body, _ := json.Marshal(GetBackupResponse{})
	mock := &mockAPIServiceWithDelay{
		response: &api.Response{StatusCode: 200, Body: body},
		delay:    2 * time.Second,
	}

	service := createTestDatabaseBackupServiceWithTimeout(mock, 10*time.Millisecond)

	start := time.Now()
	_, err := service.Get(context.Background(), WithOrg(orgID), WithProject(projectID), WithInstance(instanceID), WithDatabase(databaseID), WithBackup(backupID))
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected timeout error")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected context.DeadlineExceeded, got: %v", err)
	}
	if elapsed > 500*time.Millisecond {
		t.Errorf("timeout took too long: %v (expected ~10ms)", elapsed)
	}
}

func TestDatabaseGetBackup_QuickCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()
	time.Sleep(10 * time.Millisecond)

	const (
		orgID      = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
		projectID  = "11111111-2222-3333-4444-555555555555"
		instanceID = "abcdef01"
		databaseID = "12345678"
		backupID   = "dddddddd-eeee-ffff-0000-111111111111"
	)

	body, _ := json.Marshal(GetBackupResponse{})
	mock := &mockAPIServiceWithDelay{
		response: &api.Response{StatusCode: 200, Body: body},
		delay:    0,
	}

	service := createTestDatabaseBackupServiceWithTimeout(mock, 30*time.Second)
	_, err := service.Get(ctx, WithOrg(orgID), WithProject(projectID), WithInstance(instanceID), WithDatabase(databaseID), WithBackup(backupID))

	if err == nil {
		t.Fatal("expected deadline exceeded error")
	}
	if !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
		t.Errorf("expected context error, got: %v", err)
	}
}

func TestDatabaseBackups_Get_PerCallOverride(t *testing.T) {
	const (
		org        = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
		proj       = "11111111-2222-3333-4444-555555555555"
		instanceID = "abcdef01"
		databaseID = "12345678"
		otherOrg   = "cccccccc-dddd-eeee-ffff-000011112222"
		backupID   = "bbbbbbbb-cccc-dddd-eeee-ffffffffffff"
	)

	mock := &mockAPIService{response: &api.Response{StatusCode: 200, Body: []byte(`{"data":{"id":"bbbbbbbb-cccc-dddd-eeee-ffffffffffff"}}`)}}
	service := createTestDatabaseBackupServiceWithDefaultScope(mock, requestScope{
		orgID: org, projectID: proj, instanceID: instanceID, databaseID: databaseID,
	})

	// Spine is inherited; only the leaf backup and the org are supplied per call.
	_, err := service.Get(context.Background(), WithOrg(otherOrg), WithBackup(backupID))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	want := "organizations/" + otherOrg + "/projects/" + proj + "/instances/" + instanceID + "/databases/" + databaseID + "/backups/" + backupID
	if mock.lastPath != want {
		t.Errorf("expected overridden path %q, got %q", want, mock.lastPath)
	}
}
