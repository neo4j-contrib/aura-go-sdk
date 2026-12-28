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
// projectService.Restore tests
// ============================================================================

const (
	restoreProjectOrg  = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	restoreProjectID   = "11111111-2222-3333-4444-555555555555"
	restoreProjectPath = "organizations/" + restoreProjectOrg + "/projects/" + restoreProjectID + "/restore"
	restoreProjectBody = `{"data":{"id":"` + restoreProjectID + `","name":"Production"}}`
)

func TestProjectService_Restore_Success(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: []byte(restoreProjectBody)}}

	result, err := createTestProjectService(mock).Restore(context.Background(), WithOrg(restoreProjectOrg), WithProject(restoreProjectID))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastMethod != http.MethodPost || mock.lastPath != restoreProjectPath {
		t.Errorf("expected POST %q, got %s %q", restoreProjectPath, mock.lastMethod, mock.lastPath)
	}
	if mock.lastBody != "" {
		t.Errorf("expected no request body, got %q", mock.lastBody)
	}
	if result.Data.ID != restoreProjectID || result.Data.Name != "Production" {
		t.Errorf("unexpected project: %+v", result.Data)
	}
}

func TestProjectService_Restore_InvalidID(t *testing.T) {
	tests := []struct {
		name    string
		opts    []ScopeOption
		wantErr string
	}{
		{"missing org", []ScopeOption{WithProject(restoreProjectID)}, "WithOrg"},
		{"missing project", []ScopeOption{WithOrg(restoreProjectOrg)}, "WithProject"},
		{"malformed org", []ScopeOption{WithOrg("not-a-uuid"), WithProject(restoreProjectID)}, "organization ID must be"},
		{"malformed project", []ScopeOption{WithOrg(restoreProjectOrg), WithProject("not-a-uuid")}, "project ID must be"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockAPIService{}
			_, err := createTestProjectService(mock).Restore(context.Background(), tt.opts...)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
			}
			if mock.lastPath != "" {
				t.Errorf("expected no API call, got path %q", mock.lastPath)
			}
		})
	}
}

func TestProjectService_Restore_NotFound(t *testing.T) {
	mock := &mockAPIService{err: &api.Error{StatusCode: http.StatusNotFound, Message: "Project not found"}}

	result, err := createTestProjectService(mock).Restore(context.Background(), WithOrg(restoreProjectOrg), WithProject(restoreProjectID))
	if result != nil {
		t.Error("expected nil result on error")
	}
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || !apiErr.IsNotFound() {
		t.Fatalf("expected a not-found *api.Error, got %T: %v", err, err)
	}
}

func TestProjectService_Restore_AuthenticationError(t *testing.T) {
	mock := &mockAPIService{err: &api.Error{StatusCode: http.StatusUnauthorized, Message: "Unauthorized"}}

	_, err := createTestProjectService(mock).Restore(context.Background(), WithOrg(restoreProjectOrg), WithProject(restoreProjectID))
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || !apiErr.IsUnauthorized() {
		t.Fatalf("expected an unauthorized *api.Error, got %T: %v", err, err)
	}
}

// A project that is not pending deletion answers 409; the error reaches the
// caller unchanged.
func TestProjectService_Restore_NotPendingDeletion(t *testing.T) {
	mock := &mockAPIService{err: &api.Error{StatusCode: http.StatusConflict, Message: "Project is not pending deletion"}}

	_, err := createTestProjectService(mock).Restore(context.Background(), WithOrg(restoreProjectOrg), WithProject(restoreProjectID))
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusConflict {
		t.Fatalf("expected a 409 *api.Error, got %T: %v", err, err)
	}
}

func TestProjectService_Restore_MalformedResponse(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: []byte(`not json`)}}

	result, err := createTestProjectService(mock).Restore(context.Background(), WithOrg(restoreProjectOrg), WithProject(restoreProjectID))
	if err == nil || result != nil {
		t.Fatalf("expected an unmarshal error and nil result, got %v, %+v", err, result)
	}
}

func TestProjectService_Restore_ContextTimeout(t *testing.T) {
	mock := &mockAPIServiceWithDelay{response: &api.Response{StatusCode: http.StatusOK, Body: []byte(restoreProjectBody)}, delay: 2 * time.Second}

	_, err := createTestProjectServiceWithTimeout(mock, 100*time.Millisecond).Restore(context.Background(), WithOrg(restoreProjectOrg), WithProject(restoreProjectID))
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}
}

func TestProjectService_Restore_QuickCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	mock := &mockAPIServiceWithDelay{response: &api.Response{StatusCode: http.StatusOK, Body: []byte(restoreProjectBody)}}

	_, err := createTestProjectServiceWithTimeout(mock, 30*time.Second).Restore(ctx, WithOrg(restoreProjectOrg), WithProject(restoreProjectID))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestProjectService_Restore_DefaultScope(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: []byte(restoreProjectBody)}}
	service := createTestProjectServiceWithDefaultScope(mock, requestScope{orgID: restoreProjectOrg, projectID: restoreProjectID})

	if _, err := service.Restore(context.Background()); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastPath != restoreProjectPath {
		t.Errorf("expected default-scope path %q, got %q", restoreProjectPath, mock.lastPath)
	}
}

func TestProjectService_Restore_PerCallOverride(t *testing.T) {
	const otherProject = "22222222-3333-4444-5555-666666666666"
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: []byte(restoreProjectBody)}}
	service := createTestProjectServiceWithDefaultScope(mock, requestScope{orgID: restoreProjectOrg, projectID: restoreProjectID})

	if _, err := service.Restore(context.Background(), WithProject(otherProject)); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	want := "organizations/" + restoreProjectOrg + "/projects/" + otherProject + "/restore"
	if mock.lastPath != want {
		t.Errorf("expected overridden path %q, got %q", want, mock.lastPath)
	}
}

func TestProjectService_Restore_LastOptionWins(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: []byte(restoreProjectBody)}}

	_, err := createTestProjectService(mock).Restore(context.Background(), WithOrg(restoreProjectOrg), WithProject("22222222-3333-4444-5555-666666666666"), WithProject(restoreProjectID))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastPath != restoreProjectPath {
		t.Errorf("expected last-option-wins path %q, got %q", restoreProjectPath, mock.lastPath)
	}
}
