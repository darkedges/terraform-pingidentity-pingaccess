package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"pingaccess-emulator/provider/internal/client"
)

func TestEngineConfigArtifactUsesPost(t *testing.T) {
	var receivedMethod, receivedPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedMethod = r.Method
		receivedPath = r.RequestURI
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`"engine-config"`))
	}))
	defer server.Close()

	apiClient, err := client.New(client.Config{BaseURL: server.URL, ContextPath: "/pa-admin-api/v3"})
	if err != nil {
		t.Fatal(err)
	}
	ds := NewEngineConfigDataSource().(*artifactDataSource)
	ds.client = apiClient
	result, err := ds.fetch(context.Background(), "engine/with space")
	if err != nil {
		t.Fatal(err)
	}
	if result != "engine-config" {
		t.Fatalf("unexpected config response: %#v", result)
	}
	if receivedMethod != http.MethodPost {
		t.Fatalf("request method = %s, want POST", receivedMethod)
	}
	if receivedPath != "/pa-admin-api/v3/engines/engine%2Fwith%20space/config" {
		t.Fatalf("request path = %q", receivedPath)
	}
}

func TestArtifactDataSourceDefaultsToGet(t *testing.T) {
	var receivedMethod string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`"artifact"`))
	}))
	defer server.Close()

	apiClient, err := client.New(client.Config{BaseURL: server.URL, ContextPath: "/pa-admin-api/v3"})
	if err != nil {
		t.Fatal(err)
	}
	ds := &artifactDataSource{client: apiClient, pathFormat: "certificates/%s/file"}
	if _, err := ds.fetch(context.Background(), "42"); err != nil {
		t.Fatal(err)
	}
	if receivedMethod != http.MethodGet {
		t.Fatalf("default artifact request method = %s, want GET", receivedMethod)
	}
}

func TestDescriptorDataSourceUsesAllowlistedEndpointAndEscapesType(t *testing.T) {
	var receivedPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedPath = r.RequestURI
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"className":"com.example.Plugin"}`))
	}))
	defer server.Close()

	apiClient, err := client.New(client.Config{BaseURL: server.URL, ContextPath: "/pa-admin-api/v3"})
	if err != nil {
		t.Fatal(err)
	}
	ds := &descriptorDataSource{client: apiClient}
	result, err := ds.fetch(context.Background(), "rules/descriptors", "com.example/Plugin with space")
	if err != nil {
		t.Fatal(err)
	}
	if result.(map[string]any)["className"] != "com.example.Plugin" {
		t.Fatalf("unexpected descriptor response: %#v", result)
	}
	if receivedPath != "/pa-admin-api/v3/rules/descriptors/com.example%2FPlugin%20with%20space" {
		t.Fatalf("request path = %q", receivedPath)
	}
	if _, err := ds.fetch(context.Background(), "users", "Administrator"); err == nil {
		t.Fatal("descriptor data source accepted a non-descriptor endpoint")
	}
}
