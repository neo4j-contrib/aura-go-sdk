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
// instanceService.Restore tests
// ============================================================================

const (
	restoreOrg      = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	restoreProject  = "11111111-2222-3333-4444-555555555555"
	restoreInstance = "abcdef01"
	restorePath     = "organizations/" + restoreOrg + "/projects/" + restoreProject + "/instances/" + restoreInstance + "/restore"
	restoreAccepted = `{"data":{"instance_id":"abcdef01","restore_id":"r-1"}}`
)

func validRestoreRequest() *RestoreInstanceRequest {
	return &RestoreInstanceRequest{LatestBefore: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)}
}

func TestInstanceService_Restore_Success(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: 202, Body: []byte(restoreAccepted)}}

	result, err := createTestInstanceService(mock).Restore(context.Background(), validRestoreRequest(), WithOrg(restoreOrg), WithProject(restoreProject), WithInstance(restoreInstance))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastMethod != "POST" {
		t.Errorf("expected POST method, got %s", mock.lastMethod)
	}
	if mock.lastPath != restorePath {
		t.Errorf("expected path %q, got %q", restorePath, mock.lastPath)
	}
	if result.Data.InstanceID != restoreInstance || result.Data.RestoreID != "r-1" {
		t.Errorf("unexpected response data: %+v", result.Data)
	}
}

// The body carries exactly the one field the API accepts (it rejects
// additional properties), and a non-UTC offset survives as RFC 3339.
func TestInstanceService_Restore_Body(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: 202, Body: []byte(restoreAccepted)}}
	req := &RestoreInstanceRequest{LatestBefore: time.Date(2024, 1, 1, 9, 30, 0, 0, time.FixedZone("CEST", 2*60*60))}

	if _, err := createTestInstanceService(mock).Restore(context.Background(), req, WithOrg(restoreOrg), WithProject(restoreProject), WithInstance(restoreInstance)); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	var sent map[string]string
	if err := json.Unmarshal([]byte(mock.lastBody), &sent); err != nil {
		t.Fatalf("failed to unmarshal mock.lastBody %q: %v", mock.lastBody, err)
	}
	want := map[string]string{"latest_before": "2024-01-01T09:30:00+02:00"}
	if len(sent) != len(want) || sent["latest_before"] != want["latest_before"] {
		t.Errorf("body = %v, want %v", sent, want)
	}
}

func TestInstanceService_Restore_NilRequest(t *testing.T) {
	mock := &mockAPIService{}
	result, err := createTestInstanceService(mock).Restore(context.Background(), nil, WithOrg(restoreOrg), WithProject(restoreProject), WithInstance(restoreInstance))
	if err == nil {
		t.Fatal("expected error for nil request, got nil")
	}
	if result != nil {
		t.Error("expected nil result for nil request")
	}
	if mock.lastPath != "" {
		t.Errorf("expected no API call, got path %q", mock.lastPath)
	}
}

// latest_before is required by the API; a zero time would be sent as year 1.
func TestInstanceService_Restore_ZeroLatestBefore(t *testing.T) {
	mock := &mockAPIService{}
	_, err := createTestInstanceService(mock).Restore(context.Background(), &RestoreInstanceRequest{}, WithOrg(restoreOrg), WithProject(restoreProject), WithInstance(restoreInstance))
	if err == nil || !strings.Contains(err.Error(), "LatestBefore") {
		t.Fatalf("expected an error naming LatestBefore, got %v", err)
	}
	if mock.lastPath != "" {
		t.Errorf("expected no API call, got path %q", mock.lastPath)
	}
}

func TestInstanceService_Restore_InvalidID(t *testing.T) {
	cases := []struct {
		name       string
		instanceID string
	}{
		{name: "empty", instanceID: ""},
		{name: "not-hex", instanceID: "zzzzzzzz"},
		{name: "too-short", instanceID: "abc123"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockAPIService{}
			result, err := createTestInstanceService(mock).Restore(context.Background(), validRestoreRequest(), WithOrg(restoreOrg), WithProject(restoreProject), WithInstance(tc.instanceID))
			if err == nil {
				t.Fatalf("expected error for instanceID %q, got nil", tc.instanceID)
			}
			if result != nil {
				t.Error("expected nil result for invalid instance ID")
			}
			if mock.lastPath != "" {
				t.Errorf("expected no API call, got path %q", mock.lastPath)
			}
		})
	}
}

func TestInstanceService_Restore_MissingOrgID(t *testing.T) {
	mock := &mockAPIService{}
	_, err := createTestInstanceService(mock).Restore(context.Background(), validRestoreRequest(), WithProject(restoreProject), WithInstance(restoreInstance))
	if err == nil || !strings.Contains(err.Error(), "WithOrg") {
		t.Fatalf("expected a missing-org error naming WithOrg, got %v", err)
	}
	if mock.lastPath != "" {
		t.Errorf("expected no API call, got path %q", mock.lastPath)
	}
}

func TestInstanceService_Restore_MissingProjectID(t *testing.T) {
	mock := &mockAPIService{}
	_, err := createTestInstanceService(mock).Restore(context.Background(), validRestoreRequest(), WithOrg(restoreOrg), WithInstance(restoreInstance))
	if err == nil || !strings.Contains(err.Error(), "WithProject") {
		t.Fatalf("expected a missing-project error naming WithProject, got %v", err)
	}
	if mock.lastPath != "" {
		t.Errorf("expected no API call, got path %q", mock.lastPath)
	}
}

func TestInstanceService_Restore_NotFound(t *testing.T) {
	mock := &mockAPIService{err: &api.Error{StatusCode: http.StatusNotFound, Message: "Instance not found"}}
	result, err := createTestInstanceService(mock).Restore(context.Background(), validRestoreRequest(), WithOrg(restoreOrg), WithProject(restoreProject), WithInstance(restoreInstance))
	if result != nil {
		t.Error("expected nil result on error")
	}
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || !apiErr.IsNotFound() {
		t.Fatalf("expected a not-found *api.Error, got %T: %v", err, err)
	}
}

func TestInstanceService_Restore_AuthenticationError(t *testing.T) {
	mock := &mockAPIService{err: &api.Error{StatusCode: http.StatusUnauthorized, Message: "Unauthorized"}}
	_, err := createTestInstanceService(mock).Restore(context.Background(), validRestoreRequest(), WithOrg(restoreOrg), WithProject(restoreProject), WithInstance(restoreInstance))
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || !apiErr.IsUnauthorized() {
		t.Fatalf("expected an unauthorized *api.Error, got %T: %v", err, err)
	}
}

// A restore the API rejects (it lists 400 among the responses) must reach the
// caller with its status unchanged.
func TestInstanceService_Restore_BadRequest(t *testing.T) {
	mock := &mockAPIService{err: &api.Error{StatusCode: http.StatusBadRequest, Message: "Bad request"}}
	_, err := createTestInstanceService(mock).Restore(context.Background(), validRestoreRequest(), WithOrg(restoreOrg), WithProject(restoreProject), WithInstance(restoreInstance))
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || !apiErr.IsBadRequest() {
		t.Fatalf("expected a bad-request *api.Error, got %T: %v", err, err)
	}
}

func TestInstanceService_Restore_MalformedResponse(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: 202, Body: []byte(`{"data":`)}}
	result, err := createTestInstanceService(mock).Restore(context.Background(), validRestoreRequest(), WithOrg(restoreOrg), WithProject(restoreProject), WithInstance(restoreInstance))
	if err == nil {
		t.Fatal("expected an unmarshal error, got nil")
	}
	if result != nil {
		t.Error("expected nil result on unmarshal error")
	}
}

func TestInstanceService_Restore_ContextTimeout(t *testing.T) {
	mock := &mockAPIServiceWithDelay{response: &api.Response{StatusCode: 202, Body: []byte(`{}`)}, delay: 2 * time.Second}

	start := time.Now()
	_, err := createTestInstanceServiceWithTimeout(mock, 100*time.Millisecond).Restore(context.Background(), validRestoreRequest(), WithOrg(restoreOrg), WithProject(restoreProject), WithInstance(restoreInstance))
	elapsed := time.Since(start)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got: %v", err)
	}
	if elapsed > 500*time.Millisecond {
		t.Errorf("timeout took too long: %v (expected ~100ms)", elapsed)
	}
}

func TestInstanceService_Restore_QuickCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	mock := &mockAPIServiceWithDelay{response: &api.Response{StatusCode: 202, Body: []byte(`{}`)}}
	_, err := createTestInstanceServiceWithTimeout(mock, 30*time.Second).Restore(ctx, validRestoreRequest(), WithOrg(restoreOrg), WithProject(restoreProject), WithInstance(restoreInstance))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got: %v", err)
	}
}

// Body first, scope inherited entirely from the client default.
func TestInstanceService_Restore_DefaultScopeBodyFirst(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: 202, Body: []byte(restoreAccepted)}}
	service := createTestInstanceServiceWithDefaultScope(mock, requestScope{orgID: restoreOrg, projectID: restoreProject, instanceID: restoreInstance})

	if _, err := service.Restore(context.Background(), validRestoreRequest()); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastMethod != "POST" {
		t.Errorf("expected POST method, got %s", mock.lastMethod)
	}
	if mock.lastPath != restorePath {
		t.Errorf("expected default-scope path %q, got %q", restorePath, mock.lastPath)
	}
	if !strings.Contains(mock.lastBody, "latest_before") {
		t.Errorf("expected request body to be sent, got %q", mock.lastBody)
	}
}

func TestInstanceService_Restore_PerCallOverride(t *testing.T) {
	const otherInstance = "12345678"
	mock := &mockAPIService{response: &api.Response{StatusCode: 202, Body: []byte(restoreAccepted)}}
	service := createTestInstanceServiceWithDefaultScope(mock, requestScope{orgID: restoreOrg, projectID: restoreProject, instanceID: restoreInstance})

	if _, err := service.Restore(context.Background(), validRestoreRequest(), WithInstance(otherInstance)); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	want := "organizations/" + restoreOrg + "/projects/" + restoreProject + "/instances/" + otherInstance + "/restore"
	if mock.lastPath != want {
		t.Errorf("expected overridden path %q, got %q", want, mock.lastPath)
	}
}

func TestInstanceService_Restore_LastOptionWins(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: 202, Body: []byte(restoreAccepted)}}

	_, err := createTestInstanceService(mock).Restore(context.Background(), validRestoreRequest(), WithOrg(restoreOrg), WithProject(restoreProject), WithInstance("12345678"), WithInstance(restoreInstance))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastPath != restorePath {
		t.Errorf("expected last-option-wins path %q, got %q", restorePath, mock.lastPath)
	}
}
