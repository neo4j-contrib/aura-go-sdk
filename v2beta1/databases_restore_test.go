package v2beta1

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/neo4j-contrib/aura-go-sdk/internal/api"
)

// ============================================================================
// databaseService.Restore tests
// ============================================================================

const (
	dbRestoreOrg      = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	dbRestoreProject  = "11111111-2222-3333-4444-555555555555"
	dbRestoreInstance = "abcdef01"
	dbRestoreDatabase = "12345678"
	dbRestoreBackup   = "backup-5678"
	dbRestorePath     = "organizations/" + dbRestoreOrg + "/projects/" + dbRestoreProject + "/instances/" + dbRestoreInstance + "/databases/" + dbRestoreDatabase + "/restore"
)

func dbRestoreScope() []ScopeOption {
	return []ScopeOption{WithOrg(dbRestoreOrg), WithProject(dbRestoreProject), WithInstance(dbRestoreInstance), WithDatabase(dbRestoreDatabase)}
}

func dbRestoreRequest() *RestoreDatabaseRequest {
	return &RestoreDatabaseRequest{BackupID: dbRestoreBackup}
}

// The API answers 202 with no body; Restore must not try to decode it.
func TestDatabaseService_Restore_Success(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusAccepted}}

	if err := createTestDatabaseService(mock).Restore(context.Background(), dbRestoreRequest(), dbRestoreScope()...); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastMethod != http.MethodPost || mock.lastPath != dbRestorePath {
		t.Errorf("expected POST %q, got %s %q", dbRestorePath, mock.lastMethod, mock.lastPath)
	}
}

// The body carries exactly backup_id.
func TestDatabaseService_Restore_Body(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusAccepted}}

	if err := createTestDatabaseService(mock).Restore(context.Background(), dbRestoreRequest(), dbRestoreScope()...); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(mock.lastBody), &got); err != nil {
		t.Fatalf("request body is not JSON: %v (%q)", err, mock.lastBody)
	}
	if want := map[string]any{"backup_id": dbRestoreBackup}; !reflect.DeepEqual(got, want) {
		t.Errorf("body = %v, want %v", got, want)
	}
}

func TestDatabaseService_Restore_InvalidRequest(t *testing.T) {
	tests := []struct {
		name    string
		req     *RestoreDatabaseRequest
		wantErr string
	}{
		{"nil request", nil, "request must not be nil"},
		{"empty backup id", &RestoreDatabaseRequest{}, "BackupID must be set in RestoreDatabaseRequest"},
		{"backup id with slash", &RestoreDatabaseRequest{BackupID: "backup/5678"}, "database backup ID must be"},
		{"backup id dot segment", &RestoreDatabaseRequest{BackupID: ".."}, "database backup ID must be"},
		{"backup id too long", &RestoreDatabaseRequest{BackupID: strings.Repeat("b", 129)}, "database backup ID must be"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockAPIService{}
			err := createTestDatabaseService(mock).Restore(context.Background(), tt.req, dbRestoreScope()...)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
			}
			if mock.lastPath != "" {
				t.Errorf("expected no API call, got path %q", mock.lastPath)
			}
		})
	}
}

func TestDatabaseService_Restore_InvalidID(t *testing.T) {
	tests := []struct {
		name    string
		opts    []ScopeOption
		wantErr string
	}{
		{"missing org", []ScopeOption{WithProject(dbRestoreProject), WithInstance(dbRestoreInstance), WithDatabase(dbRestoreDatabase)}, "WithOrg"},
		{"missing instance", []ScopeOption{WithOrg(dbRestoreOrg), WithProject(dbRestoreProject), WithDatabase(dbRestoreDatabase)}, "WithInstance"},
		{"missing database", []ScopeOption{WithOrg(dbRestoreOrg), WithProject(dbRestoreProject), WithInstance(dbRestoreInstance)}, "database ID is required"},
		{"malformed database", []ScopeOption{WithOrg(dbRestoreOrg), WithProject(dbRestoreProject), WithInstance(dbRestoreInstance), WithDatabase("db0")}, "database ID must be"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockAPIService{}
			err := createTestDatabaseService(mock).Restore(context.Background(), dbRestoreRequest(), tt.opts...)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
			}
			if mock.lastPath != "" {
				t.Errorf("expected no API call, got path %q", mock.lastPath)
			}
		})
	}
}

func TestDatabaseService_Restore_NotFound(t *testing.T) {
	mock := &mockAPIService{err: &api.Error{StatusCode: http.StatusNotFound, Message: "Backup not found"}}

	err := createTestDatabaseService(mock).Restore(context.Background(), dbRestoreRequest(), dbRestoreScope()...)
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || !apiErr.IsNotFound() {
		t.Fatalf("expected a not-found *api.Error, got %T: %v", err, err)
	}
}

func TestDatabaseService_Restore_AuthenticationError(t *testing.T) {
	mock := &mockAPIService{err: &api.Error{StatusCode: http.StatusUnauthorized, Message: "Unauthorized"}}

	err := createTestDatabaseService(mock).Restore(context.Background(), dbRestoreRequest(), dbRestoreScope()...)
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || !apiErr.IsUnauthorized() {
		t.Fatalf("expected an unauthorized *api.Error, got %T: %v", err, err)
	}
}

// A database with an ongoing operation, or a backup that is not completed,
// answers 409; the error reaches the caller unchanged.
func TestDatabaseService_Restore_Conflict(t *testing.T) {
	mock := &mockAPIService{err: &api.Error{StatusCode: http.StatusConflict, Message: "Backup is not completed"}}

	err := createTestDatabaseService(mock).Restore(context.Background(), dbRestoreRequest(), dbRestoreScope()...)
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusConflict {
		t.Fatalf("expected a 409 *api.Error, got %T: %v", err, err)
	}
}

func TestDatabaseService_Restore_ContextTimeout(t *testing.T) {
	mock := &mockAPIServiceWithDelay{response: &api.Response{StatusCode: http.StatusAccepted}, delay: 2 * time.Second}

	err := createTestDatabaseServiceWithTimeout(mock, 100*time.Millisecond).Restore(context.Background(), dbRestoreRequest(), dbRestoreScope()...)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}
}

func TestDatabaseService_Restore_QuickCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	mock := &mockAPIServiceWithDelay{response: &api.Response{StatusCode: http.StatusAccepted}}

	err := createTestDatabaseServiceWithTimeout(mock, 30*time.Second).Restore(ctx, dbRestoreRequest(), dbRestoreScope()...)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

// Body first, with the instance inherited from the client default scope.
func TestDatabaseService_Restore_DefaultScopeBodyFirst(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusAccepted}}
	service := createTestDatabaseServiceWithDefaultScope(mock, requestScope{orgID: dbRestoreOrg, projectID: dbRestoreProject, instanceID: dbRestoreInstance})

	if err := service.Restore(context.Background(), dbRestoreRequest(), WithDatabase(dbRestoreDatabase)); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastPath != dbRestorePath {
		t.Errorf("expected default-scope path %q, got %q", dbRestorePath, mock.lastPath)
	}
	if !strings.Contains(mock.lastBody, dbRestoreBackup) {
		t.Errorf("expected the body to carry the backup id, got %q", mock.lastBody)
	}
}

func TestDatabaseService_Restore_PerCallOverride(t *testing.T) {
	const otherInstance = "87654321"
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusAccepted}}
	service := createTestDatabaseServiceWithDefaultScope(mock, requestScope{orgID: dbRestoreOrg, projectID: dbRestoreProject, instanceID: dbRestoreInstance})

	if err := service.Restore(context.Background(), dbRestoreRequest(), WithInstance(otherInstance), WithDatabase(dbRestoreDatabase)); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	want := "organizations/" + dbRestoreOrg + "/projects/" + dbRestoreProject + "/instances/" + otherInstance + "/databases/" + dbRestoreDatabase + "/restore"
	if mock.lastPath != want {
		t.Errorf("expected overridden path %q, got %q", want, mock.lastPath)
	}
}

func TestDatabaseService_Restore_LastOptionWins(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusAccepted}}

	err := createTestDatabaseService(mock).Restore(context.Background(), dbRestoreRequest(),
		WithOrg(dbRestoreOrg), WithProject(dbRestoreProject), WithInstance(dbRestoreInstance),
		WithDatabase("aaaaaaaa"), WithDatabase(dbRestoreDatabase),
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastPath != dbRestorePath {
		t.Errorf("expected last-option-wins path %q, got %q", dbRestorePath, mock.lastPath)
	}
}
