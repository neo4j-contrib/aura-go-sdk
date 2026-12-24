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
// instanceService.Pause tests
// ============================================================================

const (
	pauseOrg      = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	pauseProject  = "11111111-2222-3333-4444-555555555555"
	pauseInstance = "abcdef01"
	pausePath     = "organizations/" + pauseOrg + "/projects/" + pauseProject + "/instances/" + pauseInstance + "/pause"
)

func TestInstanceService_Pause_Success(t *testing.T) {
	expected := GetInstanceResponse{Data: InstanceDetails{ID: pauseInstance, Name: "orders", Status: InstanceStatusPausing}}
	body, _ := json.Marshal(expected)
	mock := &mockAPIService{response: &api.Response{StatusCode: 202, Body: body}}

	result, err := createTestInstanceService(mock).Pause(context.Background(), WithOrg(pauseOrg), WithProject(pauseProject), WithInstance(pauseInstance))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastMethod != "POST" {
		t.Errorf("expected POST method, got %s", mock.lastMethod)
	}
	if mock.lastPath != pausePath {
		t.Errorf("expected path %q, got %q", pausePath, mock.lastPath)
	}
	if mock.lastBody != "" {
		t.Errorf("expected no request body, got %q", mock.lastBody)
	}
	if result.Data.ID != pauseInstance || result.Data.Status != InstanceStatusPausing {
		t.Errorf("unexpected response data: %+v", result.Data)
	}
}

func TestInstanceService_Pause_InvalidID(t *testing.T) {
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
			result, err := createTestInstanceService(mock).Pause(context.Background(), WithOrg(pauseOrg), WithProject(pauseProject), WithInstance(tc.instanceID))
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

func TestInstanceService_Pause_MissingOrgID(t *testing.T) {
	mock := &mockAPIService{}
	_, err := createTestInstanceService(mock).Pause(context.Background(), WithProject(pauseProject), WithInstance(pauseInstance))
	if err == nil || !strings.Contains(err.Error(), "WithOrg") {
		t.Fatalf("expected a missing-org error naming WithOrg, got %v", err)
	}
	if mock.lastPath != "" {
		t.Errorf("expected no API call, got path %q", mock.lastPath)
	}
}

func TestInstanceService_Pause_MissingProjectID(t *testing.T) {
	mock := &mockAPIService{}
	_, err := createTestInstanceService(mock).Pause(context.Background(), WithOrg(pauseOrg), WithInstance(pauseInstance))
	if err == nil || !strings.Contains(err.Error(), "WithProject") {
		t.Fatalf("expected a missing-project error naming WithProject, got %v", err)
	}
	if mock.lastPath != "" {
		t.Errorf("expected no API call, got path %q", mock.lastPath)
	}
}

func TestInstanceService_Pause_NotFound(t *testing.T) {
	mock := &mockAPIService{err: &api.Error{StatusCode: 404, Message: "Instance not found"}}
	result, err := createTestInstanceService(mock).Pause(context.Background(), WithOrg(pauseOrg), WithProject(pauseProject), WithInstance(pauseInstance))
	if result != nil {
		t.Error("expected nil result on error")
	}
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || !apiErr.IsNotFound() {
		t.Fatalf("expected a not-found *api.Error, got %T: %v", err, err)
	}
}

func TestInstanceService_Pause_AuthenticationError(t *testing.T) {
	mock := &mockAPIService{err: &api.Error{StatusCode: 401, Message: "Unauthorized"}}
	_, err := createTestInstanceService(mock).Pause(context.Background(), WithOrg(pauseOrg), WithProject(pauseProject), WithInstance(pauseInstance))
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || !apiErr.IsUnauthorized() {
		t.Fatalf("expected an unauthorized *api.Error, got %T: %v", err, err)
	}
}

// The API answers 409 when the instance cannot be paused in its current state;
// the status must reach the caller unchanged.
func TestInstanceService_Pause_Conflict(t *testing.T) {
	mock := &mockAPIService{err: &api.Error{StatusCode: 409, Message: "Instance is not running"}}
	_, err := createTestInstanceService(mock).Pause(context.Background(), WithOrg(pauseOrg), WithProject(pauseProject), WithInstance(pauseInstance))
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusConflict {
		t.Fatalf("expected a 409 *api.Error, got %T: %v", err, err)
	}
}

func TestInstanceService_Pause_MalformedResponse(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: 202, Body: []byte(`{"data":`)}}
	result, err := createTestInstanceService(mock).Pause(context.Background(), WithOrg(pauseOrg), WithProject(pauseProject), WithInstance(pauseInstance))
	if err == nil {
		t.Fatal("expected an unmarshal error, got nil")
	}
	if result != nil {
		t.Error("expected nil result on unmarshal error")
	}
}

func TestInstanceService_Pause_ContextTimeout(t *testing.T) {
	mock := &mockAPIServiceWithDelay{response: &api.Response{StatusCode: 202, Body: []byte(`{}`)}, delay: 2 * time.Second}

	start := time.Now()
	_, err := createTestInstanceServiceWithTimeout(mock, 100*time.Millisecond).Pause(context.Background(), WithOrg(pauseOrg), WithProject(pauseProject), WithInstance(pauseInstance))
	elapsed := time.Since(start)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got: %v", err)
	}
	if elapsed > 500*time.Millisecond {
		t.Errorf("timeout took too long: %v (expected ~100ms)", elapsed)
	}
}

func TestInstanceService_Pause_QuickCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	mock := &mockAPIServiceWithDelay{response: &api.Response{StatusCode: 202, Body: []byte(`{}`)}}
	_, err := createTestInstanceServiceWithTimeout(mock, 30*time.Second).Pause(ctx, WithOrg(pauseOrg), WithProject(pauseProject), WithInstance(pauseInstance))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got: %v", err)
	}
}

func TestInstanceService_Pause_DefaultScope(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: 202, Body: []byte(`{"data":{}}`)}}
	service := createTestInstanceServiceWithDefaultScope(mock, requestScope{orgID: pauseOrg, projectID: pauseProject, instanceID: pauseInstance})

	if _, err := service.Pause(context.Background()); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastPath != pausePath {
		t.Errorf("expected default-scope path %q, got %q", pausePath, mock.lastPath)
	}
}

func TestInstanceService_Pause_PerCallOverride(t *testing.T) {
	const otherInstance = "12345678"
	mock := &mockAPIService{response: &api.Response{StatusCode: 202, Body: []byte(`{"data":{}}`)}}
	service := createTestInstanceServiceWithDefaultScope(mock, requestScope{orgID: pauseOrg, projectID: pauseProject, instanceID: pauseInstance})

	if _, err := service.Pause(context.Background(), WithInstance(otherInstance)); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	want := "organizations/" + pauseOrg + "/projects/" + pauseProject + "/instances/" + otherInstance + "/pause"
	if mock.lastPath != want {
		t.Errorf("expected overridden path %q, got %q", want, mock.lastPath)
	}
}

func TestInstanceService_Pause_LastOptionWins(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: 202, Body: []byte(`{"data":{}}`)}}

	_, err := createTestInstanceService(mock).Pause(context.Background(), WithOrg(pauseOrg), WithProject(pauseProject), WithInstance("12345678"), WithInstance(pauseInstance))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastPath != pausePath {
		t.Errorf("expected last-option-wins path %q, got %q", pausePath, mock.lastPath)
	}
}

// ============================================================================
// instanceService.Resume tests
// ----------------------------------------------------------------------------
// Resume shares instanceAction with Pause; these pin
// its own path and the shared validation and error handling from its side.
// ============================================================================

func TestInstanceService_Resume_Success(t *testing.T) {
	body, _ := json.Marshal(GetInstanceResponse{Data: InstanceDetails{ID: pauseInstance, Status: InstanceStatusResuming}})
	mock := &mockAPIService{response: &api.Response{StatusCode: 202, Body: body}}

	result, err := createTestInstanceService(mock).Resume(context.Background(), WithOrg(pauseOrg), WithProject(pauseProject), WithInstance(pauseInstance))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	want := "organizations/" + pauseOrg + "/projects/" + pauseProject + "/instances/" + pauseInstance + "/resume"
	if mock.lastMethod != "POST" || mock.lastPath != want {
		t.Errorf("expected POST %q, got %s %q", want, mock.lastMethod, mock.lastPath)
	}
	if result.Data.Status != InstanceStatusResuming {
		t.Errorf("expected status %q, got %q", InstanceStatusResuming, result.Data.Status)
	}
}

func TestInstanceService_Resume_MissingInstanceID(t *testing.T) {
	mock := &mockAPIService{}
	_, err := createTestInstanceService(mock).Resume(context.Background(), WithOrg(pauseOrg), WithProject(pauseProject))
	if err == nil || !strings.Contains(err.Error(), "WithInstance") {
		t.Fatalf("expected a missing-instance error naming WithInstance, got %v", err)
	}
	if mock.lastPath != "" {
		t.Errorf("expected no API call, got path %q", mock.lastPath)
	}
}

func TestInstanceService_Resume_NotFound(t *testing.T) {
	mock := &mockAPIService{err: &api.Error{StatusCode: http.StatusNotFound, Message: "Instance not found"}}
	result, err := createTestInstanceService(mock).Resume(context.Background(), WithOrg(pauseOrg), WithProject(pauseProject), WithInstance(pauseInstance))
	if result != nil {
		t.Error("expected nil result on error")
	}
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || !apiErr.IsNotFound() {
		t.Fatalf("expected a not-found *api.Error, got %T: %v", err, err)
	}
}
