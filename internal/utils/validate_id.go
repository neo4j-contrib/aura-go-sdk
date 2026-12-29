// A single utils.go file was getting a bit large
// And certain helpers are only for v2beta1
// Split apart for the moment whilst v2beta1 endpoints are being developed
// to improve clarity
// Thse are helpers for validating the various UUIDs

package utils

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
)

// ===============================================================================
// Helper functions for validating the various UUIDs used in Aura API
// ===============================================================================

// The Aura API uses three shapes of ID: the 8-4-4-4-12 UUID (e.g. a project
// ID), the 8-character hex short ID (e.g. an instance ID), and an opaque string
// it leaves open (e.g. a database backup ID). Each RequiredID constructor binds
// the pattern for its shape, so Validate needs no dispatch on the shape.
var (
	shortIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}$`)
	uuidPattern    = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	// opaquePattern admits ids whose format the API leaves open, as long as
	// they are safe as a single URL path segment.
	opaquePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)
)

// RequiredID describes a single ID to validate, along with the
// error message to use if it's missing or malformed.
type RequiredID struct {
	Name       string         // human-readable name, e.g. "organization ID"
	Value      string         // the actual value being checked
	Pattern    *regexp.Regexp // the shape a present value must match
	MissingMsg string         // error text if empty
	InvalidMsg string         // error text if present but malformed
}

// constructors for the different IDs we need to validate
// Each constructor takes only the value, since the rest is fixed per ID type.

// OrganizationID checks Organization ID is a long form UUID xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
func OrganizationID(value string) RequiredID {
	return RequiredID{
		Name:       "organization ID",
		Value:      value,
		Pattern:    uuidPattern,
		MissingMsg: "organization ID is required: provide it via the WithOrg call option or WithDefaultOrg client option",
		InvalidMsg: "organization ID must be an hex string formatted as xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
	}
}

// ProjectID checks project ID is a long form UUID xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
func ProjectID(value string) RequiredID {
	return RequiredID{
		Name:       "project ID",
		Value:      value,
		Pattern:    uuidPattern,
		MissingMsg: "project ID is required: provide it via the WithProject call option or WithDefaultProject client option",
		InvalidMsg: "project ID must be an hex string formatted as xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
	}
}

// InstanceID checks instance ID is a short form UUID xxxxxxxx
func InstanceID(value string) RequiredID {
	return RequiredID{
		Name:       "instance ID",
		Value:      value,
		Pattern:    shortIDPattern,
		MissingMsg: "instance ID is required: provide it via the WithInstance call option or WithDefaultInstance client option",
		InvalidMsg: "instance ID must be an 8-character hex string formatted as xxxxxxxx",
	}
}

// DatabaseID checks database ID is a short form UUID xxxxxxxx
func DatabaseID(value string) RequiredID {
	return RequiredID{
		Name:       "database ID",
		Value:      value,
		Pattern:    shortIDPattern,
		MissingMsg: "database ID is required: provide it via the WithDatabase call option",
		InvalidMsg: "database ID must be an 8-character hex string formatted as xxxxxxxx",
	}
}

// DatabaseBackupID checks that the database backup ID is an opaque id safe as
// one URL path segment. The v2beta1 API types it only as a string (its example
// is "backup-5678"), unlike the v1 snapshot ID, which is a UUID.
func DatabaseBackupID(value string) RequiredID {
	return RequiredID{
		Name:       "database backup ID",
		Value:      value,
		Pattern:    opaquePattern,
		MissingMsg: "database backup ID is required: provide it via the WithBackup call option",
		InvalidMsg: "database backup ID must be 1 to 128 letters, digits, '-' or '_'",
	}
}

// DatabaseBackupIDInRequest checks a database backup ID carried in a request
// body, such as RestoreDatabaseRequest.BackupID. It is DatabaseBackupID with
// only the missing-ID message changed, to name the request field rather than a
// scope option, so the two share one pattern and one invalid message.
func DatabaseBackupIDInRequest(value string) RequiredID {
	id := DatabaseBackupID(value)
	id.MissingMsg = "BackupID must be set in RestoreDatabaseRequest"
	return id
}

// UserID checks that the supplied value is a long-form UUID xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx.
func UserID(value string) RequiredID {
	return RequiredID{
		Name:       "user ID",
		Value:      value,
		Pattern:    uuidPattern,
		MissingMsg: "user ID is required: provide it via the WithUser call option",
		InvalidMsg: "user ID must be an hex string formatted as xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
	}
}

// InviteID checks that the supplied value is a long-form UUID xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx.
func InviteID(value string) RequiredID {
	return RequiredID{
		Name:       "invite ID",
		Value:      value,
		Pattern:    uuidPattern,
		MissingMsg: "invite ID is required: provide it via the WithInvite call option",
		InvalidMsg: "invite ID must be an hex string formatted as xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
	}
}

// Validate checks a list of RequiredIDs in order, returning the first
// error encountered (missing or invalid), logging via the given logger.
// This allows us to call it with just a project ID to validate or several IDs as needed by
// some endpoint paths
func Validate(ctx context.Context, logger *slog.Logger, ids ...RequiredID) error {
	for _, id := range ids {
		if id.Value == "" {
			err := errors.New(id.MissingMsg)
			logger.ErrorContext(ctx, fmt.Sprintf("missing %s", id.Name), slog.String("error", err.Error()))
			return err
		}

		if !id.Pattern.MatchString(id.Value) {
			err := errors.New(id.InvalidMsg)
			logger.ErrorContext(ctx, fmt.Sprintf("invalid %s", id.Name), slog.String("error", err.Error()), slog.String("value", id.Value))
			return err
		}
	}
	return nil
}
