package v2beta1

import (
	"context"
	"time"
)

// OrganizationService defines operations for managing Aura organizations.
type OrganizationService interface {
	// List returns all organizations accessible to the authenticated user. It
	// requires no scope.
	List(ctx context.Context) (*ListOrganizationsResponse, error)
	// Get retrieves details for a specific organization selected by the scope
	// options.
	Get(ctx context.Context, opts ...ScopeOption) (*GetOrganizationResponse, error)
}

// ProjectService defines operations for managing Aura projects within an
// organization.
type ProjectService interface {
	// List returns all projects within the organization selected by the scope
	// options.
	List(ctx context.Context, opts ...ScopeOption) (*ListProjectsResponse, error)
	// Get retrieves details for a specific project selected by the scope options.
	Get(ctx context.Context, opts ...ScopeOption) (*GetProjectResponse, error)
	// Create creates a new project in the organization selected by the scope
	// options; the request body precedes the options.
	Create(ctx context.Context, req *CreateProjectRequest, opts ...ScopeOption) (*CreateProjectResponse, error)
	// Update modifies a specific project selected by the scope options; the
	// request body precedes the options.
	Update(ctx context.Context, req *UpdateProjectRequest, opts ...ScopeOption) (*GetProjectResponse, error)
	// Delete removes a specific project selected by the scope options.
	Delete(ctx context.Context, opts ...ScopeOption) error
	// Restore restores a project selected by the scope options from its
	// pending-deletion state. It requires the organization-admin role.
	Restore(ctx context.Context, opts ...ScopeOption) (*GetProjectResponse, error)
}

// InstanceService defines operations for managing Aura instances within a project.
type InstanceService interface {
	// List returns all instances within the organization and project selected by
	// the scope options.
	List(ctx context.Context, opts ...ScopeOption) (*ListInstancesResponse, error)
	// Get retrieves details for a specific instance selected by the scope options.
	Get(ctx context.Context, opts ...ScopeOption) (*GetInstanceResponse, error)
	// Create provisions a new instance within the organization and project
	// selected by the scope options; the request body precedes the options.
	Create(ctx context.Context, req *CreateInstanceRequest, opts ...ScopeOption) (*CreateInstanceResponse, error)
	// Update modifies a specific instance's configuration, selected by the scope
	// options; the request body precedes the options.
	Update(ctx context.Context, req *UpdateInstanceRequest, opts ...ScopeOption) (*GetInstanceResponse, error)
	// Delete removes a specific instance selected by the scope options.
	Delete(ctx context.Context, opts ...ScopeOption) (*DeleteInstanceResponse, error)
	// CreateRestorePoint requests a whole-instance backup of the instance
	// selected by the scope options, creating a restore point. The backup is
	// asynchronous. Only multi-database instances support it.
	CreateRestorePoint(ctx context.Context, opts ...ScopeOption) error

	// GetIPFilter returns the IP filter applied to the instance selected by the
	// scope options, with its status there, in Data, or nil when none is applied.
	GetIPFilter(ctx context.Context, opts ...ScopeOption) (*GetInstanceIPFilterResponse, error)
	// GetRestorePoint retrieves the restore point for an instance at or before the given time.
	GetRestorePoint(ctx context.Context, latestBefore time.Time, opts ...ScopeOption) (*GetRestorePointResponse, error)
	// Pause pauses the instance selected by the scope options. The pause is
	// asynchronous: the response reflects the instance as the request was
	// accepted; poll Get to track progress.
	Pause(ctx context.Context, opts ...ScopeOption) (*GetInstanceResponse, error)
	// Restore restores the instance selected by the scope options to its restore
	// point for req.LatestBefore; the request body precedes the options. Only
	// multi-database instances support it, and the restore is asynchronous:
	// poll Get to track progress.
	Restore(ctx context.Context, req *RestoreInstanceRequest, opts ...ScopeOption) (*RestoreInstanceResponse, error)
	// Resume resumes a paused instance selected by the scope options.
	Resume(ctx context.Context, opts ...ScopeOption) (*GetInstanceResponse, error)
}

// DatabaseService defines operations for managing Aura databases.
//
// Operations are scoped through org->project->instance->database. The scope is
// supplied per call via ScopeOption values (WithOrg, WithProject, WithInstance,
// WithDatabase) and inherits any unset field from the client's default scope.
type DatabaseService interface {
	// List returns all databases on the instance selected by the scope options.
	List(ctx context.Context, opts ...ScopeOption) (*ListDatabasesResponse, error)
	// Get returns information about a single database selected by the scope options.
	Get(ctx context.Context, opts ...ScopeOption) (*GetDatabaseResponse, error)
	// Create provisions a new database for the instance selected by the scope options.
	Create(ctx context.Context, opts ...ScopeOption) (*CreateDatabaseResponse, error)
	// Delete removes a database selected by the scope options from an instance.
	Delete(ctx context.Context, opts ...ScopeOption) (*DeleteDatabaseResponse, error)
	// Promote promotes the replica database selected by the scope options to a
	// standalone database. Promotion cannot be undone, and it completes
	// asynchronously.
	Promote(ctx context.Context, opts ...ScopeOption) (*GetDatabaseResponse, error)
	// Restore restores the database selected by the scope options from the
	// backup named in req; the request body precedes the options. The restore
	// is asynchronous: poll Get to track progress.
	Restore(ctx context.Context, req *RestoreDatabaseRequest, opts ...ScopeOption) error
}

// DatabaseBackupService defines operations for managing Aura database backups.
//
// Operations are scoped through org->project->instance->database, with WithBackup
// selecting a single backup. The scope inherits any unset field from the client's
// default scope.
type DatabaseBackupService interface {
	// List returns all backups for the database selected by the scope options.
	List(ctx context.Context, opts ...ScopeOption) (*ListBackupsResponse, error)
	// Create triggers a new backup for the database selected by the scope options.
	Create(ctx context.Context, opts ...ScopeOption) (*CreateBackupResponse, error)
	// Get returns information about the single backup selected by the scope
	// options (including WithBackup).
	Get(ctx context.Context, opts ...ScopeOption) (*GetBackupResponse, error)
}

// OrganizationUserService defines operations for managing users within an Aura
// organization.
type OrganizationUserService interface {
	// List returns all users within the organization selected by the scope options.
	List(ctx context.Context, opts ...ScopeOption) (*ListOrganizationUsersResponse, error)
	// Get retrieves details for a specific user selected by the scope options
	// (including WithUser).
	Get(ctx context.Context, opts ...ScopeOption) (*GetOrganizationUserResponse, error)
	// UpdateRole updates the organization roles of a specific user. The request
	// body precedes the scope options, which select org and user.
	UpdateRole(ctx context.Context, req *UpdateOrganizationUserRequest, opts ...ScopeOption) (*GetOrganizationUserResponse, error)
	// Remove removes a user from the organization selected by the scope options
	// (including WithUser).
	Remove(ctx context.Context, opts ...ScopeOption) error
}

// OrganizationInviteService defines operations for managing invites within an Aura
// organization.
type OrganizationInviteService interface {
	// List returns all pending invites within the organization selected by the
	// scope options.
	List(ctx context.Context, opts ...ScopeOption) (*ListOrganizationInvitesResponse, error)
	// Create sends an invite to join the organization selected by the scope
	// options; the request body precedes the options.
	Create(ctx context.Context, req *CreateOrganizationInviteRequest, opts ...ScopeOption) (*CreateOrganizationInviteResponse, error)
	// Delete revokes the invite selected by the scope options (including
	// WithInvite).
	Delete(ctx context.Context, opts ...ScopeOption) error
}

// IPFilterService defines operations for managing the IP filters of an Aura
// organization.
type IPFilterService interface {
	// List returns the IP filters of the organization selected by the scope
	// options.
	List(ctx context.Context, opts ...ScopeOption) (*ListIPFiltersResponse, error)
	// Create adds an IP filter to the organization selected by the scope options;
	// the request body precedes the options.
	Create(ctx context.Context, req *CreateIPFilterRequest, opts ...ScopeOption) (*GetIPFilterResponse, error)
	// Get returns the IP filter selected by the scope options (including
	// WithIPFilter).
	Get(ctx context.Context, opts ...ScopeOption) (*GetIPFilterResponse, error)
	// Update changes the IP filter selected by the scope options (including
	// WithIPFilter); the request body precedes the options.
	Update(ctx context.Context, req *UpdateIPFilterRequest, opts ...ScopeOption) (*GetIPFilterResponse, error)
	// Delete removes the IP filter selected by the scope options (including
	// WithIPFilter).
	Delete(ctx context.Context, opts ...ScopeOption) error
}

// ProjectUserService defines operations for managing users within an Aura project.
type ProjectUserService interface {
	// List returns all users within the organization and project selected by the
	// scope options.
	List(ctx context.Context, opts ...ScopeOption) (*ListProjectUsersResponse, error)
	// Add adds a user to the organization and project selected by the scope
	// options; the request body precedes the options.
	Add(ctx context.Context, req *AddProjectUserRequest, opts ...ScopeOption) error
	// UpdateRole updates the role of a specific user within the organization and
	// project selected by the scope options (including WithUser); the request
	// body precedes the options.
	UpdateRole(ctx context.Context, req *UpdateProjectUserRequest, opts ...ScopeOption) (*GetProjectUserResponse, error)
	// Remove removes a user from the organization and project selected by the
	// scope options (including WithUser).
	Remove(ctx context.Context, opts ...ScopeOption) error
}

// Compile-time interface compliance checks
var (
	_ OrganizationService       = (*organizationService)(nil)
	_ ProjectService            = (*projectService)(nil)
	_ InstanceService           = (*instanceService)(nil)
	_ DatabaseService           = (*databaseService)(nil)
	_ DatabaseBackupService     = (*databaseBackupService)(nil)
	_ OrganizationUserService   = (*organizationUserService)(nil)
	_ OrganizationInviteService = (*organizationInviteService)(nil)
	_ ProjectUserService        = (*projectUserService)(nil)
	_ IPFilterService           = (*ipFilterService)(nil)
)
