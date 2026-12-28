// Path helpers for the v2beta1 resource spine. Every v2beta1 service builds
// its complete request target, query string included, with one of these;
// services never concatenate path segments or queries themselves (ADR-0003).
// TestNoHandBuiltPaths in v2beta1 enforces it.

package utils

import (
	"net/url"
	"strings"
	"time"
)

// ===============================================================================
// Helper functions for building endpoint paths
// ===============================================================================
func resourcePath(parts ...string) string {
	return strings.Join(parts, "/")
}

// OrganizationsPath returns the endpoint path for the organization collection
func OrganizationsPath() string {
	return resourcePath("organizations")
}

// SingleOrgPath returns the endpoint path for a single OrgID
func SingleOrgPath(orgID string) string {
	return resourcePath("organizations", orgID)
}

// OrgInvitesPath returns the endpoint path for org invites
func OrgInvitesPath(orgID string) string {
	return resourcePath("organizations", orgID, "invites")
}

// SingleInvitePath returns the endpoint path for a single org invite
func SingleInvitePath(orgID, inviteID string) string {
	return resourcePath("organizations", orgID, "invites", inviteID)
}

// IPFiltersPath returns the endpoint path for an org's IP filters
func IPFiltersPath(orgID string) string {
	return resourcePath("organizations", orgID, "ip-filters")
}

// SingleIPFilterPath returns the endpoint path for a single org IP filter
func SingleIPFilterPath(orgID, ipFilterID string) string {
	return resourcePath("organizations", orgID, "ip-filters", ipFilterID)
}

// OrgUsersPath returns the endpoint path for org users
func OrgUsersPath(orgID string) string {
	return resourcePath("organizations", orgID, "users")
}

// SingleOrgUserPath returns the endpoint path for a single org user
func SingleOrgUserPath(orgID, userID string) string {
	return resourcePath("organizations", orgID, "users", userID)
}

// ProjectsPath returns the endpoint path for projects under OrgID
func ProjectsPath(orgID string) string {
	return resourcePath("organizations", orgID, "projects")
}

// SingleProjectPath returns the endpoint path for a project
func SingleProjectPath(orgID, projectID string) string {
	return resourcePath("organizations", orgID, "projects", projectID)
}

// ProjectRestorePath returns the endpoint path for restoring a project that is
// pending deletion
func ProjectRestorePath(orgID, projectID string) string {
	return resourcePath("organizations", orgID, "projects", projectID, "restore")
}

// InstancesPath returns the endpoint path for instances in an org/project
func InstancesPath(orgID, projectID string) string {
	return resourcePath("organizations", orgID, "projects", projectID, "instances")
}

// SingleInstancePath returns the endpoint path for an instance
func SingleInstancePath(orgID, projectID, instanceID string) string {
	return resourcePath("organizations", orgID, "projects", projectID, "instances", instanceID)
}

// InstanceRestorePointPath returns the request target for an instance's
// restore point at or before latestBefore. The time is sent as RFC 3339 and
// query-encoded, so a "+hh:mm" offset survives.
func InstanceRestorePointPath(orgID, projectID, instanceID string, latestBefore time.Time) string {
	q := url.Values{"latest_before": {latestBefore.Format(time.RFC3339)}}
	return resourcePath("organizations", orgID, "projects", projectID, "instances", instanceID, "restore-point") + "?" + q.Encode()
}

// InstanceBackupsPath returns the endpoint path for requesting a whole-instance
// backup, which creates a restore point
func InstanceBackupsPath(orgID, projectID, instanceID string) string {
	return resourcePath("organizations", orgID, "projects", projectID, "instances", instanceID, "backups")
}

// InstanceIPFiltersPath returns the endpoint path for the IP filter applied to
// an instance
func InstanceIPFiltersPath(orgID, projectID, instanceID string) string {
	return resourcePath("organizations", orgID, "projects", projectID, "instances", instanceID, "ip-filters")
}

// InstancePausePath returns the endpoint path for pausing an instance
func InstancePausePath(orgID, projectID, instanceID string) string {
	return resourcePath("organizations", orgID, "projects", projectID, "instances", instanceID, "pause")
}

// InstanceRestorePath returns the endpoint path for restoring an instance to a
// restore point
func InstanceRestorePath(orgID, projectID, instanceID string) string {
	return resourcePath("organizations", orgID, "projects", projectID, "instances", instanceID, "restore")
}

// InstanceResumePath returns the endpoint path for resuming an instance
func InstanceResumePath(orgID, projectID, instanceID string) string {
	return resourcePath("organizations", orgID, "projects", projectID, "instances", instanceID, "resume")
}

// DatabasesPath returns the endpoint path for the databases of an instance
func DatabasesPath(orgID, projectID, instanceID string) string {
	return resourcePath("organizations", orgID, "projects", projectID, "instances", instanceID, "databases")
}

// SingleDatabasePath returns the endpoint path for a database in an instance
func SingleDatabasePath(orgID, projectID, instanceID, databaseID string) string {
	return resourcePath("organizations", orgID, "projects", projectID, "instances", instanceID, "databases", databaseID)
}

// DatabaseRestorePath returns the endpoint path for restoring a database from a
// backup
func DatabaseRestorePath(orgID, projectID, instanceID, databaseID string) string {
	return resourcePath("organizations", orgID, "projects", projectID, "instances", instanceID, "databases", databaseID, "restore")
}

// DatabasePromotePath returns the endpoint path for promoting a replica database
func DatabasePromotePath(orgID, projectID, instanceID, databaseID string) string {
	return resourcePath("organizations", orgID, "projects", projectID, "instances", instanceID, "databases", databaseID, "promote")
}

// BackupsPath returns the endpoint path for backups of a database
func BackupsPath(orgID, projectID, instanceID, databaseID string) string {
	return resourcePath("organizations", orgID, "projects", projectID, "instances", instanceID, "databases", databaseID, "backups")
}

// SingleBackupPath returns the endpoint path for a single backup of a database
func SingleBackupPath(orgID, projectID, instanceID, databaseID, backupID string) string {
	return resourcePath("organizations", orgID, "projects", projectID, "instances", instanceID, "databases", databaseID, "backups", backupID)
}

// ProjectUsersPath returns the endpoint path for users in a project
func ProjectUsersPath(orgID, projectID string) string {
	return resourcePath("organizations", orgID, "projects", projectID, "users")
}

// SingleProjectUserPath returns the endpoint path for a single user in a project
func SingleProjectUserPath(orgID, projectID, userID string) string {
	return resourcePath("organizations", orgID, "projects", projectID, "users", userID)
}
