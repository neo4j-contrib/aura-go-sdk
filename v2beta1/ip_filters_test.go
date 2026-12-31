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
// ipFilterService tests
// ============================================================================

const (
	orgIPFOrg     = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	orgIPFID      = "12345678"
	orgIPFList    = "organizations/" + orgIPFOrg + "/ip-filters"
	orgIPFOnePath = orgIPFList + "/" + orgIPFID

	// The spec's IpFilter example plus updated_at; the API sends it with no data
	// envelope and the service wraps it in Data.
	orgIPFBody = `{"allow_list":[{"address":"192.168.1.1","description":"Office Network","prefix_len":24}],` +
		`"filtered_entities":{"instances":["some-instance-id"],"organizations":[],"projects":[]},` +
		`"filtering_disabled":false,"id":"12345678","name":"My IP filter","organization_id":"example-org-id",` +
		`"updated_at":"2026-01-01T00:00:00Z"}`
)

func createTestIPFilterService(mock *mockAPIService) *ipFilterService {
	return &ipFilterService{api: mock, timeout: 30 * time.Second, logger: testLogger()}
}

func createTestIPFilterServiceWithDefaultScope(mock *mockAPIService, def requestScope) *ipFilterService {
	return &ipFilterService{api: mock, timeout: 30 * time.Second, logger: testLogger(), defaultScope: def}
}

func createTestIPFilterServiceWithTimeout(mock api.RequestService, timeout time.Duration) *ipFilterService {
	return &ipFilterService{api: mock, timeout: timeout, logger: testLogger()}
}

// expectedOrgIPFilter is orgIPFBody decoded.
func expectedOrgIPFilter() IPFilter {
	updatedAt := mustParseTime("2026-01-01T00:00:00Z")
	return IPFilter{
		ID:               "12345678",
		Name:             "My IP filter",
		OrganizationID:   "example-org-id",
		AllowList:        []IPFilterAllowListEntry{{Address: "192.168.1.1", PrefixLen: 24, Description: "Office Network"}},
		FilteredEntities: IPFilterFilteredEntities{Instances: []string{"some-instance-id"}, Organizations: []string{}, Projects: []string{}},
		UpdatedAt:        &updatedAt,
	}
}

// ipFilterOp is one IPFilterService operation, called with the given scope.
type ipFilterOp struct {
	name   string
	method string
	path   string
	byID   bool   // needs WithIPFilter
	okBody []byte // a successful response body; nil when none is read
	call   func(s *ipFilterService, ctx context.Context, opts ...ScopeOption) error
}

var ipFilterOps = []ipFilterOp{
	{"List", http.MethodGet, orgIPFList, false, []byte("[" + orgIPFBody + "]"), func(s *ipFilterService, ctx context.Context, opts ...ScopeOption) error {
		_, err := s.List(ctx, opts...)
		return err
	}},
	{"Create", http.MethodPost, orgIPFList, false, []byte(orgIPFBody), func(s *ipFilterService, ctx context.Context, opts ...ScopeOption) error {
		_, err := s.Create(ctx, &CreateIPFilterRequest{Name: "office"}, opts...)
		return err
	}},
	{"Get", http.MethodGet, orgIPFOnePath, true, []byte(orgIPFBody), func(s *ipFilterService, ctx context.Context, opts ...ScopeOption) error {
		_, err := s.Get(ctx, opts...)
		return err
	}},
	{"Update", http.MethodPatch, orgIPFOnePath, true, []byte(orgIPFBody), func(s *ipFilterService, ctx context.Context, opts ...ScopeOption) error {
		_, err := s.Update(ctx, &UpdateIPFilterRequest{Name: strPtr("office")}, opts...)
		return err
	}},
	{"Delete", http.MethodDelete, orgIPFOnePath, true, nil, func(s *ipFilterService, ctx context.Context, opts ...ScopeOption) error {
		return s.Delete(ctx, opts...)
	}},
}

// fullScope is the scope op needs, given per call.
func (op ipFilterOp) fullScope() []ScopeOption {
	if op.byID {
		return []ScopeOption{WithOrg(orgIPFOrg), WithIPFilter(orgIPFID)}
	}
	return []ScopeOption{WithOrg(orgIPFOrg)}
}

func TestIPFilterService_List_Success(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: []byte("[" + orgIPFBody + "]")}}

	result, err := createTestIPFilterService(mock).List(context.Background(), WithOrg(orgIPFOrg))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastMethod != http.MethodGet || mock.lastPath != orgIPFList {
		t.Errorf("expected GET %q, got %s %q", orgIPFList, mock.lastMethod, mock.lastPath)
	}
	assertSameJSON(t, "IP filters", result, ListIPFiltersResponse{Data: []IPFilter{expectedOrgIPFilter()}})
}

func TestIPFilterService_List_EmptyResult(t *testing.T) {
	for _, body := range []string{"[]", "null"} {
		t.Run(body, func(t *testing.T) {
			mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: []byte(body)}}

			result, err := createTestIPFilterService(mock).List(context.Background(), WithOrg(orgIPFOrg))
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if len(result.Data) != 0 {
				t.Errorf("expected no IP filters, got %#v", result.Data)
			}
		})
	}
}

func TestIPFilterService_Create_Success(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: []byte(orgIPFBody)}}
	req := &CreateIPFilterRequest{
		Name:             "My IP filter",
		Description:      "Office only",
		AllowList:        []IPFilterAllowListEntry{{Address: "192.168.1.1", PrefixLen: 24, Description: "Office Network"}},
		FilteredEntities: &IPFilterFilteredEntities{Instances: []string{"some-instance-id"}},
	}

	result, err := createTestIPFilterService(mock).Create(context.Background(), req, WithOrg(orgIPFOrg))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastMethod != http.MethodPost || mock.lastPath != orgIPFList {
		t.Errorf("expected POST %q, got %s %q", orgIPFList, mock.lastMethod, mock.lastPath)
	}
	assertBody(t, mock.lastBody, map[string]any{
		"name":              "My IP filter",
		"description":       "Office only",
		"allow_list":        []any{map[string]any{"address": "192.168.1.1", "prefix_len": 24, "description": "Office Network"}},
		"filtered_entities": map[string]any{"instances": []any{"some-instance-id"}},
	})
	assertSameJSON(t, "IP filter", result, GetIPFilterResponse{Data: expectedOrgIPFilter()})
}

// Unset optional fields are left out of the create body.
func TestIPFilterService_Create_OmitsUnsetFields(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: []byte(orgIPFBody)}}

	_, err := createTestIPFilterService(mock).Create(context.Background(), &CreateIPFilterRequest{Name: "office"}, WithOrg(orgIPFOrg))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	assertBody(t, mock.lastBody, map[string]any{"name": "office"})
}

func TestIPFilterService_Get_Success(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: []byte(orgIPFBody)}}

	result, err := createTestIPFilterService(mock).Get(context.Background(), WithOrg(orgIPFOrg), WithIPFilter(orgIPFID))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastMethod != http.MethodGet || mock.lastPath != orgIPFOnePath {
		t.Errorf("expected GET %q, got %s %q", orgIPFOnePath, mock.lastMethod, mock.lastPath)
	}
	assertSameJSON(t, "IP filter", result, GetIPFilterResponse{Data: expectedOrgIPFilter()})
}

func TestIPFilterService_Update_Success(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: []byte(orgIPFBody)}}
	disabled := true
	req := &UpdateIPFilterRequest{Name: strPtr("renamed"), FilteringDisabled: &disabled}

	result, err := createTestIPFilterService(mock).Update(context.Background(), req, WithOrg(orgIPFOrg), WithIPFilter(orgIPFID))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastMethod != http.MethodPatch || mock.lastPath != orgIPFOnePath {
		t.Errorf("expected PATCH %q, got %s %q", orgIPFOnePath, mock.lastMethod, mock.lastPath)
	}
	assertBody(t, mock.lastBody, map[string]any{"name": "renamed", "filtering_disabled": true})
	assertSameJSON(t, "IP filter", result, GetIPFilterResponse{Data: expectedOrgIPFilter()})
}

// A set but empty AllowList is sent, so an update can clear the allow list.
func TestIPFilterService_Update_ClearsAllowList(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: []byte(orgIPFBody)}}
	empty := []IPFilterAllowListEntry{}

	_, err := createTestIPFilterService(mock).Update(context.Background(), &UpdateIPFilterRequest{AllowList: &empty}, WithOrg(orgIPFOrg), WithIPFilter(orgIPFID))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	assertBody(t, mock.lastBody, map[string]any{"allow_list": []any{}})
}

func TestIPFilterService_Delete_Success(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusNoContent}}

	if err := createTestIPFilterService(mock).Delete(context.Background(), WithOrg(orgIPFOrg), WithIPFilter(orgIPFID)); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastMethod != http.MethodDelete || mock.lastPath != orgIPFOnePath {
		t.Errorf("expected DELETE %q, got %s %q", orgIPFOnePath, mock.lastMethod, mock.lastPath)
	}
}

// A nil body is rejected before any scope check or API call.
func TestIPFilterService_NilRequest(t *testing.T) {
	mock := &mockAPIService{}
	s := createTestIPFilterService(mock)

	if _, err := s.Create(context.Background(), nil, WithOrg(orgIPFOrg)); err == nil || err.Error() != "request must not be nil" {
		t.Errorf("Create(nil) error = %v, want \"request must not be nil\"", err)
	}
	if _, err := s.Update(context.Background(), nil, WithOrg(orgIPFOrg), WithIPFilter(orgIPFID)); err == nil || err.Error() != "request must not be nil" {
		t.Errorf("Update(nil) error = %v, want \"request must not be nil\"", err)
	}
	if mock.lastMethod != "" {
		t.Errorf("expected no API call, got %s %q", mock.lastMethod, mock.lastPath)
	}
}

func TestIPFilterService_InvalidID(t *testing.T) {
	const (
		missingOrg      = "organization ID is required: provide it via the WithOrg call option or WithDefaultOrg client option"
		invalidOrg      = "organization ID must be an hex string formatted as xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
		invalidIPFilter = "IP filter ID must be 1 to 128 letters, digits, '-' or '_'"
	)
	tests := []struct {
		name     string
		opts     []ScopeOption
		wantErr  string
		byIDOnly bool
	}{
		{"missing org", []ScopeOption{WithIPFilter(orgIPFID)}, missingOrg, false},
		{"malformed org", []ScopeOption{WithOrg("not-a-uuid"), WithIPFilter(orgIPFID)}, invalidOrg, false},
		{"missing IP filter", []ScopeOption{WithOrg(orgIPFOrg)}, "IP filter ID is required: provide it via the WithIPFilter call option", true},
		{"IP filter with slash", []ScopeOption{WithOrg(orgIPFOrg), WithIPFilter("a/b")}, invalidIPFilter, true},
		{"IP filter dot segment", []ScopeOption{WithOrg(orgIPFOrg), WithIPFilter("..")}, invalidIPFilter, true},
	}
	for _, op := range ipFilterOps {
		for _, tt := range tests {
			if tt.byIDOnly && !op.byID {
				continue
			}
			t.Run(op.name+"/"+tt.name, func(t *testing.T) {
				mock := &mockAPIService{}
				err := op.call(createTestIPFilterService(mock), context.Background(), tt.opts...)
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				if mock.lastMethod != "" {
					t.Errorf("expected no API call, got %s %q", mock.lastMethod, mock.lastPath)
				}
			})
		}
	}
}

func TestIPFilterService_NotFound(t *testing.T) {
	for _, op := range ipFilterOps {
		t.Run(op.name, func(t *testing.T) {
			mock := &mockAPIService{err: &api.Error{StatusCode: http.StatusNotFound, Message: "not found"}}
			err := op.call(createTestIPFilterService(mock), context.Background(), op.fullScope()...)
			var apiErr *api.Error
			if !errors.As(err, &apiErr) || !apiErr.IsNotFound() {
				t.Fatalf("expected a not-found *api.Error, got %v", err)
			}
		})
	}
}

func TestIPFilterService_AuthenticationError(t *testing.T) {
	for _, op := range ipFilterOps {
		t.Run(op.name, func(t *testing.T) {
			mock := &mockAPIService{err: &api.Error{StatusCode: http.StatusUnauthorized, Message: "unauthorized"}}
			err := op.call(createTestIPFilterService(mock), context.Background(), op.fullScope()...)
			var apiErr *api.Error
			if !errors.As(err, &apiErr) || !apiErr.IsUnauthorized() {
				t.Fatalf("expected an unauthorized *api.Error, got %v", err)
			}
		})
	}
}

func TestIPFilterService_MalformedResponse(t *testing.T) {
	for _, op := range ipFilterOps {
		if op.okBody == nil {
			continue // no response body is read
		}
		t.Run(op.name, func(t *testing.T) {
			mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: []byte("{not json")}}
			var syntaxErr *json.SyntaxError
			if err := op.call(createTestIPFilterService(mock), context.Background(), op.fullScope()...); !errors.As(err, &syntaxErr) {
				t.Fatalf("expected a *json.SyntaxError, got %v", err)
			}
		})
	}
}

func TestIPFilterService_ContextTimeout(t *testing.T) {
	for _, op := range ipFilterOps {
		t.Run(op.name, func(t *testing.T) {
			mock := &mockAPIServiceWithDelay{response: &api.Response{StatusCode: http.StatusOK, Body: op.okBody}, delay: 2 * time.Second}

			start := time.Now()
			err := op.call(createTestIPFilterServiceWithTimeout(mock, 100*time.Millisecond), context.Background(), op.fullScope()...)
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("expected context.DeadlineExceeded, got %v", err)
			}
			if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
				t.Errorf("timeout took too long: %v (expected ~100ms)", elapsed)
			}
		})
	}
}

func TestIPFilterService_QuickCancellation(t *testing.T) {
	for _, op := range ipFilterOps {
		t.Run(op.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			mock := &mockAPIServiceWithDelay{response: &api.Response{StatusCode: http.StatusOK, Body: op.okBody}}

			err := op.call(createTestIPFilterServiceWithTimeout(mock, 30*time.Second), ctx, op.fullScope()...)
			if !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("expected a context error, got %v", err)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Scope precedence
// ---------------------------------------------------------------------------

// With the whole scope in the client default, no options are needed.
func TestIPFilterService_DefaultScope(t *testing.T) {
	for _, op := range ipFilterOps {
		t.Run(op.name, func(t *testing.T) {
			mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: op.okBody}}
			s := createTestIPFilterServiceWithDefaultScope(mock, requestScope{orgID: orgIPFOrg, ipFilterID: orgIPFID})

			if err := op.call(s, context.Background()); err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if mock.lastMethod != op.method || mock.lastPath != op.path {
				t.Errorf("expected %s %q, got %s %q", op.method, op.path, mock.lastMethod, mock.lastPath)
			}
		})
	}
}

// The org comes from the default; the IP filter is given per call.
func TestIPFilterService_DefaultScopeAndPerCallIPFilter(t *testing.T) {
	for _, op := range ipFilterOps {
		if !op.byID {
			continue
		}
		t.Run(op.name, func(t *testing.T) {
			mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: op.okBody}}
			s := createTestIPFilterServiceWithDefaultScope(mock, requestScope{orgID: orgIPFOrg})

			if err := op.call(s, context.Background(), WithIPFilter(orgIPFID)); err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if mock.lastPath != op.path {
				t.Errorf("expected path %q, got %q", op.path, mock.lastPath)
			}
		})
	}
}

// A per-call org overrides the default org.
func TestIPFilterService_PerCallOverride(t *testing.T) {
	const otherOrg = "99999999-8888-7777-6666-555555555555"
	for _, op := range ipFilterOps {
		t.Run(op.name, func(t *testing.T) {
			mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: op.okBody}}
			s := createTestIPFilterServiceWithDefaultScope(mock, requestScope{orgID: otherOrg, ipFilterID: orgIPFID})

			if err := op.call(s, context.Background(), WithOrg(orgIPFOrg)); err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if mock.lastPath != op.path {
				t.Errorf("expected path %q, got %q", op.path, mock.lastPath)
			}
		})
	}
}

// When an option is passed twice, the last one wins.
func TestIPFilterService_LastOptionWins(t *testing.T) {
	for _, op := range ipFilterOps {
		t.Run(op.name, func(t *testing.T) {
			mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: op.okBody}}
			opts := []ScopeOption{WithOrg("99999999-8888-7777-6666-555555555555"), WithIPFilter("first"), WithOrg(orgIPFOrg), WithIPFilter(orgIPFID)}

			if err := op.call(createTestIPFilterService(mock), context.Background(), opts...); err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if mock.lastPath != op.path {
				t.Errorf("expected path %q, got %q", op.path, mock.lastPath)
			}
		})
	}
}

// Body-first with the scope from the client default: the body is sent and the
// default scope selects the path.
func TestIPFilterService_DefaultScopeBodyFirst(t *testing.T) {
	mock := &mockAPIService{response: &api.Response{StatusCode: http.StatusOK, Body: []byte(orgIPFBody)}}
	s := createTestIPFilterServiceWithDefaultScope(mock, requestScope{orgID: orgIPFOrg, ipFilterID: orgIPFID})

	if _, err := s.Create(context.Background(), &CreateIPFilterRequest{Name: "office"}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if mock.lastPath != orgIPFList {
		t.Errorf("Create path = %q, want %q", mock.lastPath, orgIPFList)
	}
	assertBody(t, mock.lastBody, map[string]any{"name": "office"})

	if _, err := s.Update(context.Background(), &UpdateIPFilterRequest{Description: strPtr("office")}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if mock.lastPath != orgIPFOnePath {
		t.Errorf("Update path = %q, want %q", mock.lastPath, orgIPFOnePath)
	}
	assertBody(t, mock.lastBody, map[string]any{"description": "office"})
}

// The live API sends updated_at as an HTTP date, not the RFC 3339 of the spec.
func TestIPFilters_HTTPDateUpdatedAt(t *testing.T) {
	body := strings.Replace(orgIPFBody, "2026-01-01T00:00:00Z", "Fri, 21 Aug 2026 17:06:22 GMT", 1)
	want := mustParseTime("2026-08-21T17:06:22Z")
	scope := requestScope{orgID: orgIPFOrg, projectID: orgIPFOrg, instanceID: "abcdef12", ipFilterID: orgIPFID}
	response := func(body string) *mockAPIService {
		return &mockAPIService{response: &api.Response{StatusCode: 200, Body: []byte(body)}}
	}

	list, err := createTestIPFilterServiceWithDefaultScope(response("["+body+"]"), scope).List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	one, err := createTestIPFilterServiceWithDefaultScope(response(body), scope).Get(context.Background())
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	instances := &instanceService{
		api:     response(strings.Replace(body, "{", `{"status":"ACTIVE",`, 1)),
		timeout: 30 * time.Second, logger: testLogger(), defaultScope: scope,
	}
	applied, err := instances.GetIPFilter(context.Background())
	if err != nil {
		t.Fatalf("GetIPFilter: %v", err)
	}
	if applied.Data.Status != IPFilterStatusActive || applied.Data.ID != orgIPFID {
		t.Errorf("GetIPFilter = %+v", applied.Data)
	}

	for name, got := range map[string]*time.Time{
		"List": list.Data[0].UpdatedAt, "Get": one.Data.UpdatedAt, "GetIPFilter": applied.Data.UpdatedAt,
	} {
		if got == nil || !got.Equal(want) {
			t.Errorf("%s UpdatedAt = %v, want %v", name, got, want)
		}
	}
}
