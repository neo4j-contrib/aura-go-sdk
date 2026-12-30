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
// it leaves open (e.g. a database backup ID). Each shape pairs the pattern a
// value must match with the rule its invalid-ID message states, so Validate
// needs no dispatch on the shape.
type idShape struct {
	pattern *regexp.Regexp
	rule    string // completes "<name> must be …"
}

var (
	shortIDShape = idShape{
		pattern: regexp.MustCompile(`^[0-9a-fA-F]{8}$`),
		rule:    "an 8-character hex string formatted as xxxxxxxx",
	}
	uuidShape = idShape{
		pattern: regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`),
		rule:    "an hex string formatted as xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
	}
	// opaqueShape admits ids whose format the API leaves open, as long as
	// they are safe as a single URL path segment.
	opaqueShape = idShape{
		pattern: regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`),
		rule:    "1 to 128 letters, digits, '-' or '_'",
	}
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

// newRequiredID builds every constructor's RequiredID. The invalid message is
// always "<name> must be <shape rule>"; the missing message is passed whole,
// since a scope ID names its option (newScopeID) and a request-body ID names
// its field.
func newRequiredID(name, value string, shape idShape, missingMsg string) RequiredID {
	return RequiredID{
		Name:       name,
		Value:      value,
		Pattern:    shape.pattern,
		MissingMsg: missingMsg,
		InvalidMsg: name + " must be " + shape.rule,
	}
}

// newScopeID builds the RequiredID of an ID supplied through scope options.
// Its missing message is "<name> is required: provide it via <options>", as
// the v2beta1 ID validation hints require.
func newScopeID(name, value string, shape idShape, options string) RequiredID {
	return newRequiredID(name, value, shape, name+" is required: provide it via "+options)
}

// constructors for the different IDs we need to validate
// Each constructor takes only the value, since the rest is fixed per ID type.

// OrganizationID checks Organization ID is a long form UUID xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
func OrganizationID(value string) RequiredID {
	return newScopeID("organization ID", value, uuidShape,
		"the WithOrg call option or WithDefaultOrg client option")
}

// ProjectID checks project ID is a long form UUID xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
func ProjectID(value string) RequiredID {
	return newScopeID("project ID", value, uuidShape,
		"the WithProject call option or WithDefaultProject client option")
}

// InstanceID checks instance ID is a short form UUID xxxxxxxx
func InstanceID(value string) RequiredID {
	return newScopeID("instance ID", value, shortIDShape,
		"the WithInstance call option or WithDefaultInstance client option")
}

// DatabaseID checks database ID is a short form UUID xxxxxxxx
func DatabaseID(value string) RequiredID {
	return newScopeID("database ID", value, shortIDShape,
		"the WithDatabase call option")
}

// databaseBackupName is the name DatabaseBackupID and DatabaseBackupIDInRequest
// share; both use opaqueShape, so they reject the same values with the same
// message.
const databaseBackupName = "database backup ID"

// DatabaseBackupID checks that the database backup ID is an opaque id safe as
// one URL path segment. The v2beta1 API types it only as a string (its example
// is "backup-5678"), unlike the v1 snapshot ID, which is a UUID.
func DatabaseBackupID(value string) RequiredID {
	return newScopeID(databaseBackupName, value, opaqueShape,
		"the WithBackup call option")
}

// DatabaseBackupIDInRequest checks a database backup ID carried in a request
// body, such as RestoreDatabaseRequest.BackupID. Only its missing-ID message
// differs from DatabaseBackupID's, naming the request field rather than a
// scope option.
func DatabaseBackupIDInRequest(value string) RequiredID {
	return newRequiredID(databaseBackupName, value, opaqueShape,
		"BackupID must be set in RestoreDatabaseRequest")
}

// UserID checks that the supplied value is a long-form UUID xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx.
func UserID(value string) RequiredID {
	return newScopeID("user ID", value, uuidShape,
		"the WithUser call option")
}

// InviteID checks that the supplied value is a long-form UUID xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx.
func InviteID(value string) RequiredID {
	return newScopeID("invite ID", value, uuidShape,
		"the WithInvite call option")
}

// IPFilterID checks that the IP filter ID is an opaque id safe as one URL path
// segment; the v2beta1 API types it only as a string (its example is
// "12345678").
func IPFilterID(value string) RequiredID {
	return newScopeID("IP filter ID", value, opaqueShape,
		"the WithIPFilter call option")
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
