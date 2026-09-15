package client_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"pingaccess-emulator/provider/internal/client"
)

func TestClientBuildsPingAccessRequests(t *testing.T) {
	var gotPath, gotHeader, gotUser string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotHeader = r.Header.Get("X-Xsrf-Header")
		gotUser, _, _ = r.BasicAuth()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"version":"9.1.0.1"}`))
	}))
	t.Cleanup(server.Close)

	c, err := client.New(client.Config{BaseURL: server.URL, ContextPath: "/pa-admin-api/v3", Username: "Administrator", Password: "2Access"})
	if err != nil {
		t.Fatal(err)
	}
	version, err := c.Version(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if version.Version != "9.1.0.1" || gotPath != "/pa-admin-api/v3/version" || gotHeader != "PingAccess" || gotUser != "Administrator" {
		t.Fatalf("unexpected request/response: version=%q path=%q header=%q user=%q", version.Version, gotPath, gotHeader, gotUser)
	}
}

func TestClientAcceptsEverySuccessStatusUsedByRealAndEmulatedAPIs(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":101}`))
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	c, err := client.New(client.Config{BaseURL: server.URL, ContextPath: "/pa-admin-api/v3"})
	if err != nil {
		t.Fatal(err)
	}
	var created map[string]any
	if err := c.Create(context.Background(), "sites", map[string]any{"name": "test"}, &created); err != nil {
		t.Fatal(err)
	}
	if err := c.Delete(context.Background(), "sites", "101"); err != nil {
		t.Fatal(err)
	}
}

func TestClientRejectsPathsThatEscapePingAccessContext(t *testing.T) {
	var requests int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)
	c, err := client.New(client.Config{BaseURL: server.URL, ContextPath: "/pa-admin-api/v3", Username: "Administrator", Password: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	for _, apiPath := range []string{
		"https://example.invalid/collect",
		"../users",
		"%2e%2e/users",
		"users?includeSecrets=true",
		"users#fragment",
	} {
		t.Run(apiPath, func(t *testing.T) {
			if err := c.Do(context.Background(), http.MethodGet, apiPath, nil, nil); err == nil {
				t.Fatalf("Do(%q) succeeded, want an invalid API path error", apiPath)
			}
		})
	}
	if requests != 0 {
		t.Fatalf("invalid API paths caused %d HTTP requests, want none", requests)
	}
}

func TestIsNotFoundRecognizesPingAccessMissingResource422(t *testing.T) {
	err := &client.APIError{StatusCode: http.StatusUnprocessableEntity, Body: `{"flash":["Shared secret with id '2' does not exist."]}`}
	if !client.IsNotFound(err) {
		t.Fatal("expected PingAccess missing-resource 422 to be treated as not found")
	}
}
