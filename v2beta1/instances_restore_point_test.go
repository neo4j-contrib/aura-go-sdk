package v2beta1

import (
	"bytes"
	"context"
	"encoding/json"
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
	want := InstanceRestorePoint{
		SystemDatabase: RestorePointSystemDatabase{Backup: &RestorePointBackup{CreatedAt: mustParseTime("2024-01-01T00:00:00Z")}},
		UserDatabases: []RestorePointUserDatabase{
			{DatabaseID: "db1", Backup: &RestorePointBackup{CreatedAt: mustParseTime("2023-12-31T23:30:00Z"), ID: "b1"}},
			{DatabaseID: "db2"},
		},
	}
	got, err := json.Marshal(result.Data)
	if err != nil {
		t.Fatalf("marshal decoded restore point: %v", err)
	}
	exp, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal expected restore point: %v", err)
	}
	if !bytes.Equal(got, exp) {
		t.Errorf("decoded restore point = %s, want %s", got, exp)
	}
}
