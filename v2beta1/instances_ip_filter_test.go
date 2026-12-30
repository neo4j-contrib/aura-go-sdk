package v2beta1

import (
	"bytes"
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
// instanceService.GetIPFilter tests
// ============================================================================

const (
	ipfOrg      = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	ipfProject  = "11111111-2222-3333-4444-555555555555"
	ipfInstance = "abcdef01"
	ipfPath     = "organizations/" + ipfOrg + "/projects/" + ipfProject + "/instances/" + ipfInstance + "/ip-filters"

	// The spec's example response, plus updated_at; the API sends it with no
	// data envelope and GetIPFilter wraps it in Data.
	ipfBody = `{"allow_list":[{"address":"192.168.1.1","description":"Office Network","prefix_len":24}],` +
		`"filtered_entities":{"instances":["some-instance-id"],"organizations":[],"projects":[]},` +
		`"filtering_disabled":false,"id":"12345678","name":"My IP filter","organization_id":"example-org-id",` +
		`"updated_at":"2026-01-01T00:00:00Z","status":"ACTIVE"}`
)

func ipfScope() []ScopeOption {
	return []ScopeOption{WithOrg(ipfOrg), WithProject(ipfProject), WithInstance(ipfInstance)}
}

func TestInstanceService_GetIPFilter_Success(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: []byte(ipfBody)}}

	result, err := createTestInstanceService(mock).GetIPFilter(context.Background(), ipfScope()...)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastMethod != http.MethodGet || mock.lastPath != ipfPath {
		t.Errorf("expected GET %q, got %s %q", ipfPath, mock.lastMethod, mock.lastPath)
	}

	updatedAt := mustParseTime("2026-01-01T00:00:00Z")
	want := GetInstanceIPFilterResponse{Data: InstanceIPFilter{
		IPFilter: IPFilter{
			ID:               "12345678",
			Name:             "My IP filter",
			OrganizationID:   "example-org-id",
			AllowList:        []IPFilterAllowListEntry{{Address: "192.168.1.1", PrefixLen: 24, Description: "Office Network"}},
			FilteredEntities: IPFilterFilteredEntities{Instances: []string{"some-instance-id"}, Organizations: []string{}, Projects: []string{}},
			UpdatedAt:        &updatedAt,
		},
		Status: IPFilterStatusActive,
	}}
	got, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal decoded IP filter: %v", err)
	}
	exp, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal expected IP filter: %v", err)
	}
	if !bytes.Equal(got, exp) {
		t.Errorf("decoded IP filter = %s, want %s", got, exp)
	}
}

// An empty body is treated as no filter applied: nil and no error.
func TestInstanceService_GetIPFilter_NoFilter(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK}}

	result, err := createTestInstanceService(mock).GetIPFilter(context.Background(), ipfScope()...)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result != nil {
		t.Errorf("expected nil filter, got %+v", result)
	}
}

func TestInstanceService_GetIPFilter_InvalidID(t *testing.T) {
	tests := []struct {
		name    string
		opts    []ScopeOption
		wantErr string
	}{
		{"missing org", []ScopeOption{WithProject(ipfProject), WithInstance(ipfInstance)}, "WithOrg"},
		{"missing project", []ScopeOption{WithOrg(ipfOrg), WithInstance(ipfInstance)}, "WithProject"},
		{"missing instance", []ScopeOption{WithOrg(ipfOrg), WithProject(ipfProject)}, "WithInstance"},
		{"malformed instance", []ScopeOption{WithOrg(ipfOrg), WithProject(ipfProject), WithInstance("xyz")}, "instance ID"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockAPIService{}
			_, err := createTestInstanceService(mock).GetIPFilter(context.Background(), tt.opts...)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
			}
			if mock.lastPath != "" {
				t.Errorf("expected no API call, got path %q", mock.lastPath)
			}
		})
	}
}

func TestInstanceService_GetIPFilter_NotFound(t *testing.T) {
	mock := &mockAPIService{err: &api.Error{StatusCode: http.StatusNotFound, Message: "Instance not found"}}

	result, err := createTestInstanceService(mock).GetIPFilter(context.Background(), ipfScope()...)
	if result != nil {
		t.Error("expected nil result on error")
	}
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || !apiErr.IsNotFound() {
		t.Fatalf("expected a not-found *api.Error, got %T: %v", err, err)
	}
}

func TestInstanceService_GetIPFilter_AuthenticationError(t *testing.T) {
	mock := &mockAPIService{err: &api.Error{StatusCode: http.StatusUnauthorized, Message: "Unauthorized"}}

	_, err := createTestInstanceService(mock).GetIPFilter(context.Background(), ipfScope()...)
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || !apiErr.IsUnauthorized() {
		t.Fatalf("expected an unauthorized *api.Error, got %T: %v", err, err)
	}
}

func TestInstanceService_GetIPFilter_MalformedResponse(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: []byte(`not json`)}}

	result, err := createTestInstanceService(mock).GetIPFilter(context.Background(), ipfScope()...)
	if err == nil || result != nil {
		t.Fatalf("expected an unmarshal error and nil result, got %v, %+v", err, result)
	}
}

func TestInstanceService_GetIPFilter_ContextTimeout(t *testing.T) {
	mock := &mockAPIServiceWithDelay{response: &api.Response{StatusCode: http.StatusOK, Body: []byte(ipfBody)}, delay: 2 * time.Second}

	_, err := createTestInstanceServiceWithTimeout(mock, 100*time.Millisecond).GetIPFilter(context.Background(), ipfScope()...)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}
}

func TestInstanceService_GetIPFilter_QuickCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	mock := &mockAPIServiceWithDelay{response: &api.Response{StatusCode: http.StatusOK, Body: []byte(ipfBody)}}

	_, err := createTestInstanceServiceWithTimeout(mock, 30*time.Second).GetIPFilter(ctx, ipfScope()...)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestInstanceService_GetIPFilter_DefaultScope(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: []byte(ipfBody)}}
	service := createTestInstanceServiceWithDefaultScope(mock, requestScope{orgID: ipfOrg, projectID: ipfProject, instanceID: ipfInstance})

	if _, err := service.GetIPFilter(context.Background()); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastPath != ipfPath {
		t.Errorf("expected default-scope path %q, got %q", ipfPath, mock.lastPath)
	}
}

func TestInstanceService_GetIPFilter_PerCallOverride(t *testing.T) {
	const otherInstance = "12345678"
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: []byte(ipfBody)}}
	service := createTestInstanceServiceWithDefaultScope(mock, requestScope{orgID: ipfOrg, projectID: ipfProject, instanceID: ipfInstance})

	if _, err := service.GetIPFilter(context.Background(), WithInstance(otherInstance)); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	want := "organizations/" + ipfOrg + "/projects/" + ipfProject + "/instances/" + otherInstance + "/ip-filters"
	if mock.lastPath != want {
		t.Errorf("expected overridden path %q, got %q", want, mock.lastPath)
	}
}

func TestInstanceService_GetIPFilter_LastOptionWins(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: []byte(ipfBody)}}

	_, err := createTestInstanceService(mock).GetIPFilter(context.Background(), WithOrg(ipfOrg), WithProject(ipfProject), WithInstance("12345678"), WithInstance(ipfInstance))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastPath != ipfPath {
		t.Errorf("expected last-option-wins path %q, got %q", ipfPath, mock.lastPath)
	}
}
