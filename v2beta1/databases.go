package v2beta1

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/neo4j-contrib/aura-go-sdk/internal/api"
	"github.com/neo4j-contrib/aura-go-sdk/internal/utils"
)

// ============================================================================
// Types
// ============================================================================

// GetDatabaseResponse wraps the single database returned by the API.
type GetDatabaseResponse struct {
	Data DatabaseResponse `json:"data"`
}

// CreateDatabaseResponse wraps the response from creating a database that is returned by the API.
type CreateDatabaseResponse struct {
	Data DatabaseResponse `json:"data"`
}

// ListDatabasesResponse wraps the list of databases returned by the API.
type ListDatabasesResponse struct {
	Data []DatabaseResponse `json:"data"`
}

// DeleteDatabaseResponse wraps the delete database response returned by the API.
type DeleteDatabaseResponse struct {
	Data DatabaseResponse `json:"data"`
}

// DatabaseResponse represents a single Aura database.
type DatabaseResponse struct {
	ID string `json:"id"`
}

// RestoreDatabaseRequest selects the backup to restore a database from. The
// request body precedes the trailing scope options. BackupID is the ID a
// DatabaseBackups call returns, such as "backup-5678"; it is checked with the
// same rule as DatabaseBackups.Get.
type RestoreDatabaseRequest struct {
	BackupID string `json:"backup_id"`
}

// ============================================================================
// Service
// ============================================================================

// databaseService handles database operations for the v2beta1 API.
//
// It is scoped through the client-level default scope; each call may override
// individual fields of it via the ScopeOption values passed to the method.
type databaseService struct {
	api          api.RequestService
	timeout      time.Duration
	logger       *slog.Logger
	defaultScope requestScope
}

// List returns all databases on the instance selected by the scope options,
// inheriting any unset field from the client's default scope.
func (s *databaseService) List(ctx context.Context, opts ...ScopeOption) (*ListDatabasesResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	sc := resolveScope(s.defaultScope, opts)

	if err := utils.Validate(ctx, s.logger,
		utils.OrganizationID(sc.orgID),
		utils.ProjectID(sc.projectID),
		utils.InstanceID(sc.instanceID),
	); err != nil {
		return nil, err
	}

	s.logger.DebugContext(ctx, "listing databases",
		slog.String("orgID", sc.orgID),
		slog.String("projectID", sc.projectID),
		slog.String("instanceID", sc.instanceID),
	)

	path := utils.DatabasesPath(sc.orgID, sc.projectID, sc.instanceID)
	resp, err := s.api.Get(ctx, path)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to list instance databases",
			slog.String("instanceID", sc.instanceID),
			slog.String("error", err.Error()),
		)
		return nil, err
	}

	var result ListDatabasesResponse
	if err := json.Unmarshal(resp.Body, &result); err != nil {
		s.logger.ErrorContext(ctx, "failed to unmarshal list databases response", slog.String("error", err.Error()))
		return nil, err
	}

	s.logger.DebugContext(ctx, "databases listed successfully",
		slog.String("instanceID", sc.instanceID),
		slog.Int("count", len(result.Data)),
	)

	return &result, nil
}

// Get returns information about a single database selected by the scope options,
// inheriting any unset field from the client's default scope.
func (s *databaseService) Get(ctx context.Context, opts ...ScopeOption) (*GetDatabaseResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	sc, err := s.databaseScope(ctx, opts)
	if err != nil {
		return nil, err
	}

	s.logger.DebugContext(ctx, "getting database",
		slog.String("orgID", sc.orgID),
		slog.String("projectID", sc.projectID),
		slog.String("instanceID", sc.instanceID),
		slog.String("databaseID", sc.databaseID),
	)

	resp, err := s.api.Get(ctx, utils.SingleDatabasePath(sc.orgID, sc.projectID, sc.instanceID, sc.databaseID))
	return s.databaseResult(ctx, opGetDatabase, sc, resp, err)
}

// Create provisions a new database for the instance selected by the scope options.
func (s *databaseService) Create(ctx context.Context, opts ...ScopeOption) (*CreateDatabaseResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	sc := resolveScope(s.defaultScope, opts)

	if err := utils.Validate(ctx, s.logger,
		utils.OrganizationID(sc.orgID),
		utils.ProjectID(sc.projectID),
		utils.InstanceID(sc.instanceID),
	); err != nil {
		return nil, err
	}

	s.logger.DebugContext(ctx, "creating database",
		slog.String("orgID", sc.orgID),
		slog.String("projectID", sc.projectID),
		slog.String("instanceID", sc.instanceID),
	)

	path := utils.DatabasesPath(sc.orgID, sc.projectID, sc.instanceID)
	resp, err := s.api.Post(ctx, path, "")
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to create database",
			slog.String("instanceID", sc.instanceID),
			slog.String("error", err.Error()),
		)
		return nil, err
	}

	var result CreateDatabaseResponse
	if err := json.Unmarshal(resp.Body, &result); err != nil {
		s.logger.ErrorContext(ctx, "failed to unmarshal create database response", slog.String("error", err.Error()))
		return nil, err
	}

	s.logger.DebugContext(ctx, "database created successfully",
		slog.String("instanceID", sc.instanceID),
	)

	return &result, nil
}

// Delete removes the database selected by the scope options from an instance.
func (s *databaseService) Delete(ctx context.Context, opts ...ScopeOption) (*DeleteDatabaseResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	sc, err := s.databaseScope(ctx, opts)
	if err != nil {
		return nil, err
	}

	s.logger.DebugContext(ctx, "deleting database",
		slog.String("orgID", sc.orgID),
		slog.String("projectID", sc.projectID),
		slog.String("instanceID", sc.instanceID),
		slog.String("databaseID", sc.databaseID),
	)

	path := utils.SingleDatabasePath(sc.orgID, sc.projectID, sc.instanceID, sc.databaseID)
	resp, err := s.api.Delete(ctx, path)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to delete database",
			slog.String("instanceID", sc.instanceID),
			slog.String("databaseID", sc.databaseID),
			slog.String("error", err.Error()),
		)
		return nil, err
	}

	if len(resp.Body) == 0 {
		s.logger.InfoContext(ctx, "database deleted successfully",
			slog.String("instanceID", sc.instanceID),
			slog.String("databaseID", sc.databaseID),
		)
		return &DeleteDatabaseResponse{}, nil
	}

	var result DeleteDatabaseResponse
	if err := json.Unmarshal(resp.Body, &result); err != nil {
		s.logger.ErrorContext(ctx, "failed to unmarshal delete database response", slog.String("error", err.Error()))
		return nil, err
	}

	s.logger.InfoContext(ctx, "database deleted successfully",
		slog.String("instanceID", sc.instanceID),
		slog.String("databaseID", sc.databaseID),
	)

	return &result, nil
}

// Promote promotes the replica database selected by the scope options to a
// standalone database: it stops replicating from its upstream database and
// starts accepting writes. Promotion cannot be undone. The API answers 202
// while the promotion completes asynchronously.
func (s *databaseService) Promote(ctx context.Context, opts ...ScopeOption) (*GetDatabaseResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	sc, err := s.databaseScope(ctx, opts)
	if err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "promoting database",
		slog.String("orgID", sc.orgID),
		slog.String("projectID", sc.projectID),
		slog.String("instanceID", sc.instanceID),
		slog.String("databaseID", sc.databaseID),
	)

	resp, err := s.api.Post(ctx, utils.DatabasePromotePath(sc.orgID, sc.projectID, sc.instanceID, sc.databaseID), "")
	return s.databaseResult(ctx, opPromoteDatabase, sc, resp, err)
}

// databaseOp names an operation that answers with a single database, together
// with the level its success is logged at: Debug for reads, Info for mutations.
type databaseOp struct {
	name  string
	level slog.Level
}

var (
	opGetDatabase     = databaseOp{name: "get", level: slog.LevelDebug}
	opPromoteDatabase = databaseOp{name: "promote", level: slog.LevelInfo}
)

// databaseResult finishes an operation that answers with a single database: it
// logs and returns a request error, or decodes the response into a
// GetDatabaseResponse and logs success at the operation's level.
func (s *databaseService) databaseResult(ctx context.Context, op databaseOp, sc requestScope, resp *api.Response, err error) (*GetDatabaseResponse, error) {
	if err != nil {
		s.logger.ErrorContext(ctx, "database operation failed",
			slog.String("operation", op.name),
			slog.String("instanceID", sc.instanceID),
			slog.String("databaseID", sc.databaseID),
			slog.String("error", err.Error()),
		)
		return nil, err
	}

	var result GetDatabaseResponse
	if err := json.Unmarshal(resp.Body, &result); err != nil {
		s.logger.ErrorContext(ctx, "failed to unmarshal database response", slog.String("operation", op.name), slog.String("error", err.Error()))
		return nil, err
	}

	s.logger.Log(ctx, op.level, "database operation succeeded",
		slog.String("operation", op.name),
		slog.String("instanceID", sc.instanceID),
		slog.String("databaseID", sc.databaseID),
	)
	return &result, nil
}

// Restore restores the database selected by the scope options from the backup
// named in req. The API answers 202 with no body and restores the database
// asynchronously; poll Get to track progress.
func (s *databaseService) Restore(ctx context.Context, req *RestoreDatabaseRequest, opts ...ScopeOption) error {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	if req == nil {
		err := errors.New("request must not be nil")
		s.logger.ErrorContext(ctx, "nil restore database request", slog.String("error", err.Error()))
		return err
	}
	// The backup ID comes from the body, not a scope option, so it keeps the
	// shared format rule but names the request field when it is missing.
	backupID := utils.DatabaseBackupID(req.BackupID)
	backupID.MissingMsg = "BackupID must be set in RestoreDatabaseRequest"
	if err := utils.Validate(ctx, s.logger, backupID); err != nil {
		return err
	}

	sc, err := s.databaseScope(ctx, opts)
	if err != nil {
		return err
	}

	s.logger.InfoContext(ctx, "restoring database",
		slog.String("orgID", sc.orgID),
		slog.String("projectID", sc.projectID),
		slog.String("instanceID", sc.instanceID),
		slog.String("databaseID", sc.databaseID),
		slog.String("backupID", req.BackupID),
	)

	body, err := json.Marshal(req)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to marshal restore database request", slog.String("error", err.Error()))
		return err
	}

	if _, err := s.api.Post(ctx, utils.DatabaseRestorePath(sc.orgID, sc.projectID, sc.instanceID, sc.databaseID), string(body)); err != nil {
		s.logger.ErrorContext(ctx, "failed to restore database",
			slog.String("instanceID", sc.instanceID),
			slog.String("databaseID", sc.databaseID),
			slog.String("error", err.Error()),
		)
		return err
	}

	s.logger.InfoContext(ctx, "database restore accepted",
		slog.String("instanceID", sc.instanceID),
		slog.String("databaseID", sc.databaseID),
	)
	return nil
}

// databaseScope resolves the scope for an operation on a single database and
// validates the org, project, instance and database it needs.
func (s *databaseService) databaseScope(ctx context.Context, opts []ScopeOption) (requestScope, error) {
	sc := resolveScope(s.defaultScope, opts)
	err := utils.Validate(ctx, s.logger,
		utils.OrganizationID(sc.orgID),
		utils.ProjectID(sc.projectID),
		utils.InstanceID(sc.instanceID),
		utils.DatabaseID(sc.databaseID),
	)
	return sc, err
}
