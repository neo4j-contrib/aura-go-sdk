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
// instanceService.CreateRestorePoint tests
// ============================================================================

const (
	crpOrg      = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	crpProject  = "11111111-2222-3333-4444-555555555555"
	crpInstance = "abcdef01"
	crpPath     = "organizations/" + crpOrg + "/projects/" + crpProject + "/instances/" + crpInstance + "/backups"
)

// The API answers 202 with no body; CreateRestorePoint must not try to decode it.
func TestInstanceService_CreateRestorePoint_Success(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusAccepted}}

	err := createTestInstanceService(mock).CreateRestorePoint(context.Background(), WithOrg(crpOrg), WithProject(crpProject), WithInstance(crpInstance))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastMethod != http.MethodPost || mock.lastPath != crpPath {
		t.Errorf("expected POST %q, got %s %q", crpPath, mock.lastMethod, mock.lastPath)
	}
	if mock.lastBody != "" {
		t.Errorf("expected no request body, got %q", mock.lastBody)
	}
}

func TestInstanceService_CreateRestorePoint_InvalidID(t *testing.T) {
	tests := []struct {
		name    string
		opts    []ScopeOption
		wantErr string
	}{
		{"missing org", []ScopeOption{WithProject(crpProject), WithInstance(crpInstance)}, "WithOrg"},
		{"missing project", []ScopeOption{WithOrg(crpOrg), WithInstance(crpInstance)}, "WithProject"},
		{"missing instance", []ScopeOption{WithOrg(crpOrg), WithProject(crpProject)}, "WithInstance"},
		{"malformed instance", []ScopeOption{WithOrg(crpOrg), WithProject(crpProject), WithInstance("xyz")}, "instance ID"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockAPIService{}
			err := createTestInstanceService(mock).CreateRestorePoint(context.Background(), tt.opts...)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
			}
			if mock.lastPath != "" {
				t.Errorf("expected no API call, got path %q", mock.lastPath)
			}
		})
	}
}

func TestInstanceService_CreateRestorePoint_NotFound(t *testing.T) {
	mock := &mockAPIService{err: &api.Error{StatusCode: http.StatusNotFound, Message: "Instance not found"}}

	err := createTestInstanceService(mock).CreateRestorePoint(context.Background(), WithOrg(crpOrg), WithProject(crpProject), WithInstance(crpInstance))
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || !apiErr.IsNotFound() {
		t.Fatalf("expected a not-found *api.Error, got %T: %v", err, err)
	}
}

func TestInstanceService_CreateRestorePoint_AuthenticationError(t *testing.T) {
	mock := &mockAPIService{err: &api.Error{StatusCode: http.StatusUnauthorized, Message: "Unauthorized"}}

	err := createTestInstanceService(mock).CreateRestorePoint(context.Background(), WithOrg(crpOrg), WithProject(crpProject), WithInstance(crpInstance))
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || !apiErr.IsUnauthorized() {
		t.Fatalf("expected an unauthorized *api.Error, got %T: %v", err, err)
	}
}

// A single-database or stopped instance answers 400; the error reaches the
// caller unchanged.
func TestInstanceService_CreateRestorePoint_BadRequest(t *testing.T) {
	mock := &mockAPIService{err: &api.Error{StatusCode: http.StatusBadRequest, Message: "Instance is a single-database instance"}}

	err := createTestInstanceService(mock).CreateRestorePoint(context.Background(), WithOrg(crpOrg), WithProject(crpProject), WithInstance(crpInstance))
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || !apiErr.IsBadRequest() {
		t.Fatalf("expected a bad-request *api.Error, got %T: %v", err, err)
	}
}

func TestInstanceService_CreateRestorePoint_ContextTimeout(t *testing.T) {
	mock := &mockAPIServiceWithDelay{response: &api.Response{StatusCode: http.StatusAccepted}, delay: 2 * time.Second}

	err := createTestInstanceServiceWithTimeout(mock, 100*time.Millisecond).CreateRestorePoint(context.Background(), WithOrg(crpOrg), WithProject(crpProject), WithInstance(crpInstance))
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}
}

func TestInstanceService_CreateRestorePoint_QuickCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	mock := &mockAPIServiceWithDelay{response: &api.Response{StatusCode: http.StatusAccepted}}

	err := createTestInstanceServiceWithTimeout(mock, 30*time.Second).CreateRestorePoint(ctx, WithOrg(crpOrg), WithProject(crpProject), WithInstance(crpInstance))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestInstanceService_CreateRestorePoint_DefaultScope(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusAccepted}}
	service := createTestInstanceServiceWithDefaultScope(mock, requestScope{orgID: crpOrg, projectID: crpProject, instanceID: crpInstance})

	if err := service.CreateRestorePoint(context.Background()); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastPath != crpPath {
		t.Errorf("expected default-scope path %q, got %q", crpPath, mock.lastPath)
	}
}

func TestInstanceService_CreateRestorePoint_PerCallOverride(t *testing.T) {
	const otherInstance = "12345678"
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusAccepted}}
	service := createTestInstanceServiceWithDefaultScope(mock, requestScope{orgID: crpOrg, projectID: crpProject, instanceID: crpInstance})

	if err := service.CreateRestorePoint(context.Background(), WithInstance(otherInstance)); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	want := "organizations/" + crpOrg + "/projects/" + crpProject + "/instances/" + otherInstance + "/backups"
	if mock.lastPath != want {
		t.Errorf("expected overridden path %q, got %q", want, mock.lastPath)
	}
}

func TestInstanceService_CreateRestorePoint_LastOptionWins(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusAccepted}}

	err := createTestInstanceService(mock).CreateRestorePoint(context.Background(), WithOrg(crpOrg), WithProject(crpProject), WithInstance("12345678"), WithInstance(crpInstance))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastPath != crpPath {
		t.Errorf("expected last-option-wins path %q, got %q", crpPath, mock.lastPath)
	}
}
