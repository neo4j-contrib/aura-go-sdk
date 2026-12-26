package v2beta1

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/neo4j-contrib/aura-go-sdk/internal/api"
)

// ============================================================================
// instanceService.GetRestorePoint tests
// ============================================================================

// A non-UTC offset must be query-encoded: an unencoded "+" reaches the server
// as a space.
func TestInstanceService_GetRestorePoint_EncodesOffset(t *testing.T) {
	orgID := "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	projectID := "11111111-2222-3333-4444-555555555555"
	latestBefore := time.Date(2024, 1, 1, 9, 30, 0, 0, time.FixedZone("CEST", 2*60*60))
	mock := &mockAPIService{response: &api.Response{StatusCode: 200, Body: []byte(`{"data":{}}`)}}
	service := createTestInstanceService(mock)
	if _, err := service.GetRestorePoint(context.Background(), latestBefore, WithOrg(orgID), WithProject(projectID), WithInstance("abcdef01")); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	want := "organizations/" + orgID + "/projects/" + projectID +
		"/instances/abcdef01/restore-point?latest_before=2024-01-01T09%3A30%3A00%2B02%3A00"
	if mock.lastPath != want {
		t.Errorf("path = %q, want %q", mock.lastPath, want)
	}
}

func TestInstanceService_GetRestorePoint_Success(t *testing.T) {
	orgID := "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	projectID := "11111111-2222-3333-4444-555555555555"
	instanceID := "abcdef01"
	latestBefore := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	body := []byte(`{"data":{"system_database":{"backup":{"created_at":"2024-01-01T00:00:00Z"}},"user_databases":[{"database_id":"db1","backup":{"created_at":"2023-12-31T23:30:00Z","id":"b1"}},{"database_id":"db2","backup":null}]}}`)
	mock := &mockAPIService{response: &api.Response{StatusCode: 200, Body: body}}
	service := createTestInstanceService(mock)
	result, err := service.GetRestorePoint(context.Background(), latestBefore, WithOrg(orgID), WithProject(projectID), WithInstance(instanceID))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mock.lastMethod != "GET" {
		t.Errorf("expected GET method, got %s", mock.lastMethod)
	}
	if !strings.Contains(mock.lastPath, "/restore-point?latest_before=") {
		t.Errorf("expected restore-point path, got %q", mock.lastPath)
	}
	if got := result.Data.SystemDatabase.Backup.CreatedAt; !got.Equal(latestBefore) {
		t.Errorf("expected system backup created_at %v, got %v", latestBefore, got)
	}
	dbs := result.Data.UserDatabases
	if len(dbs) != 2 {
		t.Fatalf("expected 2 user databases, got %d", len(dbs))
	}
	if want := time.Date(2023, 12, 31, 23, 30, 0, 0, time.UTC); dbs[0].Backup == nil || !dbs[0].Backup.CreatedAt.Equal(want) || dbs[0].Backup.ID != "b1" {
		t.Errorf("expected db1 backup b1 at %v, got %+v", want, dbs[0].Backup)
	}
	if dbs[1].Backup != nil {
		t.Errorf("expected a nil backup for db2, got %+v", dbs[1].Backup)
	}
}
