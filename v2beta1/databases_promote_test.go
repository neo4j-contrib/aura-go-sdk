package v2beta1

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/neo4j-contrib/aura-go-sdk/internal/api"
)

// ============================================================================
// databaseService.Promote tests
// ============================================================================

const (
	promoteOrg      = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	promoteProject  = "11111111-2222-3333-4444-555555555555"
	promoteInstance = "abcdef01"
	promoteDatabase = "12345678"
	promotePath     = "organizations/" + promoteOrg + "/projects/" + promoteProject + "/instances/" + promoteInstance + "/databases/" + promoteDatabase + "/promote"
	promoteBody     = `{"data":{"id":"` + promoteDatabase + `","name":"replica"}}`
)

func promoteScope() []ScopeOption {
	return []ScopeOption{WithOrg(promoteOrg), WithProject(promoteProject), WithInstance(promoteInstance), WithDatabase(promoteDatabase)}
}

func TestDatabaseService_Promote_Success(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusAccepted, Body: []byte(promoteBody)}}

	result, err := createTestDatabaseService(mock).Promote(context.Background(), promoteScope()...)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastMethod != http.MethodPost || mock.lastPath != promotePath {
		t.Errorf("expected POST %q, got %s %q", promotePath, mock.lastMethod, mock.lastPath)
	}
	if mock.lastBody != "" {
		t.Errorf("expected no request body, got %q", mock.lastBody)
	}
	if result.Data.ID != promoteDatabase {
		t.Errorf("expected database %q, got %q", promoteDatabase, result.Data.ID)
	}
}

func TestDatabaseService_Promote_InvalidID(t *testing.T) {
	tests := []struct {
		name    string
		opts    []ScopeOption
		wantErr string
	}{
		{"missing org", []ScopeOption{WithProject(promoteProject), WithInstance(promoteInstance), WithDatabase(promoteDatabase)}, "WithOrg"},
		{"missing project", []ScopeOption{WithOrg(promoteOrg), WithInstance(promoteInstance), WithDatabase(promoteDatabase)}, "WithProject"},
		{"missing instance", []ScopeOption{WithOrg(promoteOrg), WithProject(promoteProject), WithDatabase(promoteDatabase)}, "WithInstance"},
		{"missing database", []ScopeOption{WithOrg(promoteOrg), WithProject(promoteProject), WithInstance(promoteInstance)}, "database ID is required"},
		{"malformed database", []ScopeOption{WithOrg(promoteOrg), WithProject(promoteProject), WithInstance(promoteInstance), WithDatabase("db0")}, "database ID must be"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockAPIService{}
			_, err := createTestDatabaseService(mock).Promote(context.Background(), tt.opts...)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
			}
			if mock.lastPath != "" {
				t.Errorf("expected no API call, got path %q", mock.lastPath)
			}
		})
	}
}

func TestDatabaseService_Promote_NotFound(t *testing.T) {
	mock := &mockAPIService{err: &api.Error{StatusCode: http.StatusNotFound, Message: "Database not found"}}

	result, err := createTestDatabaseService(mock).Promote(context.Background(), promoteScope()...)
	if result != nil {
		t.Error("expected nil result on error")
	}
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || !apiErr.IsNotFound() {
		t.Fatalf("expected a not-found *api.Error, got %T: %v", err, err)
	}
}

func TestDatabaseService_Promote_AuthenticationError(t *testing.T) {
	mock := &mockAPIService{err: &api.Error{StatusCode: http.StatusUnauthorized, Message: "Unauthorized"}}

	_, err := createTestDatabaseService(mock).Promote(context.Background(), promoteScope()...)
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || !apiErr.IsUnauthorized() {
		t.Fatalf("expected an unauthorized *api.Error, got %T: %v", err, err)
	}
}

// A database that is not a replica answers 409; the error reaches the caller
// unchanged.
func TestDatabaseService_Promote_NotReplica(t *testing.T) {
	mock := &mockAPIService{err: &api.Error{StatusCode: http.StatusConflict, Message: "Database is not a replica"}}

	_, err := createTestDatabaseService(mock).Promote(context.Background(), promoteScope()...)
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusConflict {
		t.Fatalf("expected a 409 *api.Error, got %T: %v", err, err)
	}
}

func TestDatabaseService_Promote_MalformedResponse(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusAccepted, Body: []byte(`not json`)}}

	result, err := createTestDatabaseService(mock).Promote(context.Background(), promoteScope()...)
	if err == nil || result != nil {
		t.Fatalf("expected an unmarshal error and nil result, got %v, %+v", err, result)
	}
}

func TestDatabaseService_Promote_ContextTimeout(t *testing.T) {
	mock := &mockAPIServiceWithDelay{response: &api.Response{StatusCode: http.StatusAccepted, Body: []byte(promoteBody)}, delay: 2 * time.Second}

	_, err := createTestDatabaseServiceWithTimeout(mock, 100*time.Millisecond).Promote(context.Background(), promoteScope()...)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}
}

func TestDatabaseService_Promote_QuickCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	mock := &mockAPIServiceWithDelay{response: &api.Response{StatusCode: http.StatusAccepted, Body: []byte(promoteBody)}}

	_, err := createTestDatabaseServiceWithTimeout(mock, 30*time.Second).Promote(ctx, promoteScope()...)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDatabaseService_Promote_DefaultScope(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusAccepted, Body: []byte(promoteBody)}}
	service := createTestDatabaseServiceWithDefaultScope(mock, requestScope{orgID: promoteOrg, projectID: promoteProject, instanceID: promoteInstance})

	if _, err := service.Promote(context.Background(), WithDatabase(promoteDatabase)); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastPath != promotePath {
		t.Errorf("expected default-scope path %q, got %q", promotePath, mock.lastPath)
	}
}

func TestDatabaseService_Promote_PerCallOverride(t *testing.T) {
	const otherInstance = "87654321"
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusAccepted, Body: []byte(promoteBody)}}
	service := createTestDatabaseServiceWithDefaultScope(mock, requestScope{orgID: promoteOrg, projectID: promoteProject, instanceID: promoteInstance})

	if _, err := service.Promote(context.Background(), WithInstance(otherInstance), WithDatabase(promoteDatabase)); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	want := "organizations/" + promoteOrg + "/projects/" + promoteProject + "/instances/" + otherInstance + "/databases/" + promoteDatabase + "/promote"
	if mock.lastPath != want {
		t.Errorf("expected overridden path %q, got %q", want, mock.lastPath)
	}
}

func TestDatabaseService_Promote_LastOptionWins(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusAccepted, Body: []byte(promoteBody)}}

	_, err := createTestDatabaseService(mock).Promote(context.Background(),
		WithOrg(promoteOrg), WithProject(promoteProject), WithInstance(promoteInstance),
		WithDatabase("aaaaaaaa"), WithDatabase(promoteDatabase),
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastPath != promotePath {
		t.Errorf("expected last-option-wins path %q, got %q", promotePath, mock.lastPath)
	}
}
