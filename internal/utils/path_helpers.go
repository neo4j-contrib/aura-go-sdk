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

// InstanceAction is a state-change action on an instance. Only the constants
// below are valid; the type keeps arbitrary strings out of the request path.
type InstanceAction string

// The instance state-change actions the API offers.
const (
	InstanceActionPause  InstanceAction = "pause"
	InstanceActionResume InstanceAction = "resume"
)

// InstanceActionPath returns the endpoint path for a state-change action on an
// instance
func InstanceActionPath(orgID, projectID, instanceID string, action InstanceAction) string {
	return resourcePath("organizations", orgID, "projects", projectID, "instances", instanceID, string(action))
}

// DatabasesPath returns the endpoint path for the databases of an instance
func DatabasesPath(orgID, projectID, instanceID string) string {
	return resourcePath("organizations", orgID, "projects", projectID, "instances", instanceID, "databases")
}

// SingleDatabasePath returns the endpoint path for a database in an instance
func SingleDatabasePath(orgID, projectID, instanceID, databaseID string) string {
	return resourcePath("organizations", orgID, "projects", projectID, "instances", instanceID, "databases", databaseID)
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
