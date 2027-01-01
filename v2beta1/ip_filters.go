// IP filters are an organization-level resource (each carries organization_id
// and can apply to organizations, projects and instances), so their model and
// IPFilterService live here. The types of InstanceService.GetIPFilter's
// response, which reads the filter applied to one instance, are in instances.go.

package v2beta1

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/neo4j-contrib/aura-go-sdk/internal/api"
	"github.com/neo4j-contrib/aura-go-sdk/internal/utils"
)

// ============================================================================
// Types
// ============================================================================

// IPFilter describes an IP filter rule: the CIDRs it allows and the
// organizations, projects and instances it applies to.
type IPFilter struct {
	ID                string                   `json:"id"`
	Name              string                   `json:"name"`
	Description       string                   `json:"description,omitempty"`
	OrganizationID    string                   `json:"organization_id"`
	AllowList         []IPFilterAllowListEntry `json:"allow_list"`
	FilteredEntities  IPFilterFilteredEntities `json:"filtered_entities"`
	FilteringDisabled bool                     `json:"filtering_disabled"`
	UpdatedAt         *time.Time               `json:"updated_at,omitempty"`
}

// httpDate decodes a timestamp in the HTTP date format the API sends for IP
// filters ("Fri, 21 Aug 2026 17:06:22 GMT"), or in the RFC 3339 format its spec
// describes.
type httpDate time.Time

func (d *httpDate) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	t, err := http.ParseTime(s)
	if err != nil {
		t, err = time.Parse(time.RFC3339, s)
	}
	if err != nil {
		return fmt.Errorf("invalid timestamp %q: %w", s, err)
	}
	*d = httpDate(t)
	return nil
}

// ipFilterBody is an IPFilter as the API sends it. It is a separate type so that
// IPFilter gets no UnmarshalJSON method, which InstanceIPFilter would inherit
// through embedding and so drop its Status.
type ipFilterBody struct {
	IPFilter
	UpdatedAt *httpDate `json:"updated_at"` // shadows IPFilter.UpdatedAt
}

func (b ipFilterBody) filter() IPFilter {
	f := b.IPFilter
	f.UpdatedAt = (*time.Time)(b.UpdatedAt)
	return f
}

// IPFilterAllowListEntry is one CIDR an IP filter allows.
type IPFilterAllowListEntry struct {
	Address     string `json:"address"`
	PrefixLen   int    `json:"prefix_len"`
	Description string `json:"description,omitempty"`
}

// IPFilterFilteredEntities lists the IDs of the entities an IP filter applies to.
type IPFilterFilteredEntities struct {
	Instances     []string `json:"instances,omitempty"`
	Organizations []string `json:"organizations,omitempty"`
	Projects      []string `json:"projects,omitempty"`
}

// IPFilterStatus is the state of an IP filter on an instance.
type IPFilterStatus string

// IP filter status constants returned by the v2beta1 API.
const (
	IPFilterStatusUnknown   IPFilterStatus = "UNKNOWN"
	IPFilterStatusSubmitted IPFilterStatus = "SUBMITTED"
	IPFilterStatusActive    IPFilterStatus = "ACTIVE"
	IPFilterStatusDeleted   IPFilterStatus = "DELETED"
	IPFilterStatusError     IPFilterStatus = "ERROR"
)

// ListIPFiltersResponse wraps the IP filters of an organization in Data, the
// same shape as the other v2beta1 responses. The API itself sends a bare array;
// IPFilterService.List adds the wrapper.
type ListIPFiltersResponse struct {
	Data []IPFilter `json:"data"`
}

// GetIPFilterResponse wraps a single organization IP filter in Data, the same
// shape as the other v2beta1 responses. The API itself sends the filter with no
// data envelope; IPFilterService adds the wrapper.
type GetIPFilterResponse struct {
	Data IPFilter `json:"data"`
}

// CreateIPFilterRequest is the request body for IPFilterService.Create.
//
// The v2beta1 spec does not describe this body; its fields are the writable
// fields of the IP filter the API returns.
type CreateIPFilterRequest struct {
	Name              string                    `json:"name"`
	Description       string                    `json:"description,omitempty"`
	AllowList         []IPFilterAllowListEntry  `json:"allow_list,omitempty"`
	FilteredEntities  *IPFilterFilteredEntities `json:"filtered_entities,omitempty"`
	FilteringDisabled bool                      `json:"filtering_disabled,omitempty"`
}

// UpdateIPFilterRequest is the request body for IPFilterService.Update. Only
// the fields that are set are sent, so a nil field leaves its value unchanged;
// an empty, non-nil AllowList clears the allow list.
//
// The v2beta1 spec does not describe this body; its fields are the writable
// fields of the IP filter the API returns.
type UpdateIPFilterRequest struct {
	Name              *string                   `json:"name,omitempty"`
	Description       *string                   `json:"description,omitempty"`
	AllowList         *[]IPFilterAllowListEntry `json:"allow_list,omitempty"`
	FilteredEntities  *IPFilterFilteredEntities `json:"filtered_entities,omitempty"`
	FilteringDisabled *bool                     `json:"filtering_disabled,omitempty"`
}

// ============================================================================
// Service
// ============================================================================

// ipFilterService handles organization IP filter operations for the v2beta1 API.
//
// It is scoped through org(+IP filter); each call may override individual
// fields of the client's default scope via the ScopeOption values passed to it.
// The API sends IP filters with no data envelope; every method decodes the bare
// body and wraps it in Data.
type ipFilterService struct {
	api          api.RequestService
	timeout      time.Duration
	logger       *slog.Logger
	defaultScope requestScope
}

// orgScope resolves the scope and validates the organization ID.
func (s *ipFilterService) orgScope(ctx context.Context, opts []ScopeOption) (requestScope, error) {
	sc := resolveScope(s.defaultScope, opts)
	return sc, utils.Validate(ctx, s.logger, utils.OrganizationID(sc.orgID))
}

// filterScope resolves the scope and validates the organization and IP filter IDs.
func (s *ipFilterService) filterScope(ctx context.Context, opts []ScopeOption) (requestScope, error) {
	sc := resolveScope(s.defaultScope, opts)
	return sc, utils.Validate(ctx, s.logger, utils.OrganizationID(sc.orgID), utils.IPFilterID(sc.ipFilterID))
}

// decodeIPFilter unmarshals a bare IP filter body and wraps it in Data.
func (s *ipFilterService) decodeIPFilter(ctx context.Context, body []byte) (*GetIPFilterResponse, error) {
	var filter ipFilterBody
	if err := json.Unmarshal(body, &filter); err != nil {
		s.logger.ErrorContext(ctx, "failed to unmarshal IP filter response", slog.String("error", err.Error()))
		return nil, err
	}
	return &GetIPFilterResponse{Data: filter.filter()}, nil
}

// List returns the IP filters of the organization selected by the scope options.
func (s *ipFilterService) List(ctx context.Context, opts ...ScopeOption) (*ListIPFiltersResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	sc, err := s.orgScope(ctx, opts)
	if err != nil {
		return nil, err
	}

	s.logger.DebugContext(ctx, "listing IP filters", slog.String("orgID", sc.orgID))

	resp, err := s.api.Get(ctx, utils.IPFiltersPath(sc.orgID))
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to list IP filters", slog.String("orgID", sc.orgID), slog.String("error", err.Error()))
		return nil, err
	}

	var bodies []ipFilterBody
	if err := json.Unmarshal(resp.Body, &bodies); err != nil {
		s.logger.ErrorContext(ctx, "failed to unmarshal IP filters response", slog.String("error", err.Error()))
		return nil, err
	}

	filters := make([]IPFilter, len(bodies))
	for i, b := range bodies {
		filters[i] = b.filter()
	}

	s.logger.DebugContext(ctx, "IP filters listed successfully", slog.String("orgID", sc.orgID), slog.Int("count", len(filters)))
	return &ListIPFiltersResponse{Data: filters}, nil
}

// Create adds an IP filter to the organization selected by the scope options.
// The request body precedes the trailing scope options.
func (s *ipFilterService) Create(ctx context.Context, req *CreateIPFilterRequest, opts ...ScopeOption) (*GetIPFilterResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	if req == nil {
		return nil, errors.New("request must not be nil")
	}

	sc, err := s.orgScope(ctx, opts)
	if err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "creating IP filter", slog.String("orgID", sc.orgID))

	body, err := json.Marshal(req)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to marshal create IP filter request", slog.String("error", err.Error()))
		return nil, err
	}

	resp, err := s.api.Post(ctx, utils.IPFiltersPath(sc.orgID), string(body))
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to create IP filter", slog.String("orgID", sc.orgID), slog.String("error", err.Error()))
		return nil, err
	}

	result, err := s.decodeIPFilter(ctx, resp.Body)
	if err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "IP filter created successfully", slog.String("orgID", sc.orgID), slog.String("ipFilterID", result.Data.ID))
	return result, nil
}

// Get returns the IP filter selected by the scope options (including
// WithIPFilter).
func (s *ipFilterService) Get(ctx context.Context, opts ...ScopeOption) (*GetIPFilterResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	sc, err := s.filterScope(ctx, opts)
	if err != nil {
		return nil, err
	}

	s.logger.DebugContext(ctx, "getting IP filter", slog.String("orgID", sc.orgID), slog.String("ipFilterID", sc.ipFilterID))

	resp, err := s.api.Get(ctx, utils.SingleIPFilterPath(sc.orgID, sc.ipFilterID))
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to get IP filter", slog.String("orgID", sc.orgID), slog.String("ipFilterID", sc.ipFilterID), slog.String("error", err.Error()))
		return nil, err
	}

	result, err := s.decodeIPFilter(ctx, resp.Body)
	if err != nil {
		return nil, err
	}

	s.logger.DebugContext(ctx, "IP filter retrieved successfully", slog.String("orgID", sc.orgID), slog.String("ipFilterID", sc.ipFilterID))
	return result, nil
}

// Update changes the IP filter selected by the scope options (including
// WithIPFilter). The request body precedes the trailing scope options.
func (s *ipFilterService) Update(ctx context.Context, req *UpdateIPFilterRequest, opts ...ScopeOption) (*GetIPFilterResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	if req == nil {
		return nil, errors.New("request must not be nil")
	}

	sc, err := s.filterScope(ctx, opts)
	if err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "updating IP filter", slog.String("orgID", sc.orgID), slog.String("ipFilterID", sc.ipFilterID))

	body, err := json.Marshal(req)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to marshal update IP filter request", slog.String("error", err.Error()))
		return nil, err
	}

	resp, err := s.api.Patch(ctx, utils.SingleIPFilterPath(sc.orgID, sc.ipFilterID), string(body))
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to update IP filter", slog.String("orgID", sc.orgID), slog.String("ipFilterID", sc.ipFilterID), slog.String("error", err.Error()))
		return nil, err
	}

	result, err := s.decodeIPFilter(ctx, resp.Body)
	if err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "IP filter updated successfully", slog.String("orgID", sc.orgID), slog.String("ipFilterID", sc.ipFilterID))
	return result, nil
}

// Delete removes the IP filter selected by the scope options (including
// WithIPFilter). Returns nil on HTTP 204.
func (s *ipFilterService) Delete(ctx context.Context, opts ...ScopeOption) error {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	sc, err := s.filterScope(ctx, opts)
	if err != nil {
		return err
	}

	s.logger.InfoContext(ctx, "deleting IP filter", slog.String("orgID", sc.orgID), slog.String("ipFilterID", sc.ipFilterID))

	if _, err := s.api.Delete(ctx, utils.SingleIPFilterPath(sc.orgID, sc.ipFilterID)); err != nil {
		s.logger.ErrorContext(ctx, "failed to delete IP filter", slog.String("orgID", sc.orgID), slog.String("ipFilterID", sc.ipFilterID), slog.String("error", err.Error()))
		return err
	}

	s.logger.InfoContext(ctx, "IP filter deleted successfully", slog.String("orgID", sc.orgID), slog.String("ipFilterID", sc.ipFilterID))
	return nil
}
