package aura_test

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"

	aura "github.com/neo4j-contrib/aura-go-sdk"
)

// These examples run under go test (ADR-0013): the // Output: comment is
// checked, so the documented calls cannot rot.

// exampleServer stands in for https://api.neo4j.io. It answers the OAuth
// token request and prints the method and path of every API request.
func exampleServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/oauth/token" {
			_, _ = io.WriteString(w, `{"access_token":"example","token_type":"Bearer","expires_in":3600}`)
			return
		}
		fmt.Println(r.Method, r.URL.Path)
		_, _ = io.WriteString(w, `{"data":[{"id":"a1b2c3d4","name":"orders","cloud_provider":"gcp"}]}`)
	}))
}

// Create a client with OAuth client credentials and list instances.
func Example() {
	srv := exampleServer()
	defer srv.Close()

	client, err := aura.NewClient(
		aura.WithCredentials("client-id", "client-secret"),
		aura.WithInsecureBaseURL(srv.URL), // omit to use https://api.neo4j.io
	)
	if err != nil {
		log.Fatal(err)
	}

	instances, err := client.Instances.List(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	for _, inst := range instances.Data {
		fmt.Println(inst.ID, inst.Name, inst.CloudProvider)
	}
	// Output:
	// GET /v1/instances
	// a1b2c3d4 orders gcp
}
