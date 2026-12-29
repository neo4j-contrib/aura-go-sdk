// IP filter types live in their own file, not in instances.go's Types block.
// An IP filter is an organization-level resource (it carries organization_id
// and can apply to organizations, projects and instances), not an instance
// sub-resource like a restore point; InstanceService.GetIPFilter reads the one
// applied to an instance.

package v2beta1

import "time"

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

// InstanceIPFilter is the IP filter applied to an instance, with its status on
// that instance.
type InstanceIPFilter struct {
	IPFilter
	Status IPFilterStatus `json:"status"`
}

// GetInstanceIPFilterResponse wraps the IP filter applied to an instance in
// Data, the same shape as the other v2beta1 responses. The API itself sends the
// filter with no data envelope; GetIPFilter adds the wrapper.
type GetInstanceIPFilterResponse struct {
	Data InstanceIPFilter `json:"data"`
}
