package v2beta1_test

import (
	"context"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"time"

	v2beta1 "github.com/neo4j-contrib/aura-go-sdk/v2beta1"
)

// These examples run under go test (ADR-0013): each prints what it does, and
// the // Output: comment is checked, so the documented calls cannot rot.

const (
	exampleOrg      = "11111111-1111-1111-1111-111111111111"
	exampleProject  = "22222222-2222-2222-2222-222222222222"
	otherProject    = "33333333-3333-3333-3333-333333333333"
	exampleInstance = "a1b2c3d4"
)

// Canned v2beta1 responses the examples reply with.
const (
	instancesListed  = `{"data":[{"id":"` + exampleInstance + `","name":"orders","status":"running"}]}`
	instanceAccepted = `{"data":{"id":"` + exampleInstance + `","name":"orders","status":"creating"}}`
	// IP filter endpoints send the filter with no data envelope.
	ipFilterCreated = `{"id":"12345678","name":"office"}`
)

// exampleServer stands in for https://api.neo4j.io. It answers the OAuth
// token request, prints the method and path of every API request, so an
// example's output shows which endpoint a call reached, and replies to each
// with the status and body the example supplies.
func exampleServer(status int, body string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/oauth/token" {
			_, _ = io.WriteString(w, `{"access_token":"example","token_type":"Bearer","expires_in":3600}`)
			return
		}
		fmt.Println(r.Method, r.URL.Path)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
}

// Set the organization and project once on the client; every call then
// inherits them.
func Example() {
	srv := exampleServer(http.StatusOK, instancesListed)
	defer srv.Close()

	client, err := v2beta1.NewClient(
		v2beta1.WithCredentials("client-id", "client-secret"),
		v2beta1.WithInsecureBaseURL(srv.URL), // omit to use https://api.neo4j.io
		v2beta1.WithDefaultOrg(exampleOrg),
		v2beta1.WithDefaultProject(exampleProject),
	)
	if err != nil {
		log.Fatal(err)
	}

	instances, err := client.Instances.List(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	for _, inst := range instances.Data {
		fmt.Println(inst.ID, inst.Name, inst.Status)
	}
	// Output:
	// GET /v2beta1/organizations/11111111-1111-1111-1111-111111111111/projects/22222222-2222-2222-2222-222222222222/instances
	// a1b2c3d4 orders running
}

// A per-call option overrides the client default for that call only, and
// when the same option is passed twice the last one wins.
func ExampleWithProject() {
	srv := exampleServer(http.StatusOK, instancesListed)
	defer srv.Close()

	client, err := v2beta1.NewClient(
		v2beta1.WithCredentials("client-id", "client-secret"),
		v2beta1.WithInsecureBaseURL(srv.URL),
		v2beta1.WithDefaultOrg(exampleOrg),
		v2beta1.WithDefaultProject(exampleProject),
	)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	// Override the default project for one call.
	if _, err := client.Instances.List(ctx, v2beta1.WithProject(otherProject)); err != nil {
		log.Fatal(err)
	}

	// A stored option set, with an override appended: the last option wins.
	scope := []v2beta1.ScopeOption{v2beta1.WithProject(exampleProject)}
	if _, err := client.Instances.List(ctx, append(scope, v2beta1.WithProject(otherProject))...); err != nil {
		log.Fatal(err)
	}
	// Output:
	// GET /v2beta1/organizations/11111111-1111-1111-1111-111111111111/projects/33333333-3333-3333-3333-333333333333/instances
	// GET /v2beta1/organizations/11111111-1111-1111-1111-111111111111/projects/33333333-3333-3333-3333-333333333333/instances
}

// An operation with a request body takes the body first; scope options
// trail it.
func ExampleInstanceService_Create() {
	srv := exampleServer(http.StatusAccepted, instanceAccepted)
	defer srv.Close()

	client, err := v2beta1.NewClient(
		v2beta1.WithCredentials("client-id", "client-secret"),
		v2beta1.WithInsecureBaseURL(srv.URL),
		v2beta1.WithDefaultOrg(exampleOrg),
	)
	if err != nil {
		log.Fatal(err)
	}

	resp, err := client.Instances.Create(context.Background(),
		&v2beta1.CreateInstanceRequest{
			Name:          "orders",
			CloudProvider: v2beta1.CloudProviderGCP,
			Region:        "europe-west1",
			Type:          v2beta1.InstanceTypeProfessionalDB,
			Memory:        "2GB",
		},
		v2beta1.WithProject(exampleProject),
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("created", resp.Data.ID)
	// Output:
	// POST /v2beta1/organizations/11111111-1111-1111-1111-111111111111/projects/22222222-2222-2222-2222-222222222222/instances
	// created a1b2c3d4
}

// Restore takes its request body first too; the instance comes from a
// trailing scope option.
func ExampleInstanceService_Restore() {
	srv := exampleServer(http.StatusAccepted, instanceAccepted)
	defer srv.Close()

	client, err := v2beta1.NewClient(
		v2beta1.WithCredentials("client-id", "client-secret"),
		v2beta1.WithInsecureBaseURL(srv.URL),
		v2beta1.WithDefaultOrg(exampleOrg),
		v2beta1.WithDefaultProject(exampleProject),
	)
	if err != nil {
		log.Fatal(err)
	}

	_, err = client.Instances.Restore(context.Background(),
		&v2beta1.RestoreInstanceRequest{LatestBefore: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)},
		v2beta1.WithInstance(exampleInstance),
	)
	if err != nil {
		log.Fatal(err)
	}
	// Output:
	// POST /v2beta1/organizations/11111111-1111-1111-1111-111111111111/projects/22222222-2222-2222-2222-222222222222/instances/a1b2c3d4/restore
}

// A database restore names its backup in the request body, which comes first;
// the instance is a client default and the database a trailing scope option.
func ExampleDatabaseService_Restore() {
	srv := exampleServer(http.StatusAccepted, "")
	defer srv.Close()

	client, err := v2beta1.NewClient(
		v2beta1.WithCredentials("client-id", "client-secret"),
		v2beta1.WithInsecureBaseURL(srv.URL),
		v2beta1.WithDefaultOrg(exampleOrg),
		v2beta1.WithDefaultProject(exampleProject),
		v2beta1.WithDefaultInstance(exampleInstance),
	)
	if err != nil {
		log.Fatal(err)
	}

	err = client.Databases.Restore(context.Background(),
		&v2beta1.RestoreDatabaseRequest{BackupID: "backup-5678"},
		v2beta1.WithDatabase("12345678"),
	)
	if err != nil {
		log.Fatal(err)
	}
	// Output:
	// POST /v2beta1/organizations/11111111-1111-1111-1111-111111111111/projects/22222222-2222-2222-2222-222222222222/instances/a1b2c3d4/databases/12345678/restore
}

// A missing id is reported before any request is sent, naming the option
// that supplies it.
func ExampleWithOrg() {
	client, err := v2beta1.NewClient(
		v2beta1.WithCredentials("client-id", "client-secret"),
		v2beta1.WithLogger(slog.New(slog.DiscardHandler)),
	)
	if err != nil {
		log.Fatal(err)
	}

	_, err = client.Instances.List(context.Background())
	fmt.Println(err)
	// Output:
	// organization ID is required: provide it via the WithOrg call option or WithDefaultOrg client option
}

// IPFilterService.Create takes its request body first; the organization comes
// from the client default.
func ExampleIPFilterService_Create() {
	srv := exampleServer(http.StatusOK, ipFilterCreated)
	defer srv.Close()

	client, err := v2beta1.NewClient(
		v2beta1.WithCredentials("client-id", "client-secret"),
		v2beta1.WithInsecureBaseURL(srv.URL),
		v2beta1.WithDefaultOrg(exampleOrg),
	)
	if err != nil {
		log.Fatal(err)
	}

	resp, err := client.IPFilters.Create(context.Background(), &v2beta1.CreateIPFilterRequest{
		Name:      "office",
		AllowList: []v2beta1.IPFilterAllowListEntry{{Address: "203.0.113.0", PrefixLen: 24}},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("created", resp.Data.ID, resp.Data.Name)
	// Output:
	// POST /v2beta1/organizations/11111111-1111-1111-1111-111111111111/ip-filters
	// created 12345678 office
}
