package emulator

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProviderBootstrapEndpoints(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)

	version := requestJSON(t, server.Client(), http.MethodGet, server.URL+DefaultContextPath+"/version", nil, http.StatusOK)
	if version["version"] != DefaultVersion {
		t.Fatalf("unexpected version response: %#v", version)
	}

	paths := []string{
		"/accessTokenValidators/descriptors",
		"/siteAuthenticators/descriptors",
		"/rules/descriptors",
		"/identityMappings/descriptors",
		"/highAvailability/availabilityProfiles/descriptors",
	}
	for _, path := range paths {
		response := requestJSON(t, server.Client(), http.MethodGet, server.URL+DefaultContextPath+path, nil, http.StatusOK)
		items, ok := response["items"].([]any)
		if !ok || len(items) == 0 {
			t.Fatalf("descriptor endpoint %s returned no items: %#v", path, response)
		}
	}
	rule := requestJSON(t, server.Client(), http.MethodGet, server.URL+DefaultContextPath+"/rules/descriptors/com.pingidentity.pa.policy.CIDRPolicyInterceptor", nil, http.StatusOK)
	if rule["className"] != "com.pingidentity.pa.policy.CIDRPolicyInterceptor" {
		t.Fatalf("unexpected type-specific rule descriptor: %#v", rule)
	}
}

func TestReadOnlyMetadataEndpoints(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	paths := []string{
		"/environment", "/adminSessionInfo", "/adminSessionInfo/checkOnly",
		"/adminConfig", "/adminConfig/replicaAdmins", "/auth/basic", "/auth/oauth", "/auth/oidc",
		"/auth/tokenProvider", "/auth/webSession", "/authTokenManagement/keySet",
		"/config/import/workflows", "/config/export/workflows/export-1/data", "/users",
		"/httpConfig/monitoring", "/logSettings", "/defaults/entities/application",
		"/auth/tokenProvider/metadata", "/auth/oidc/scopes", "/oidc/provider/metadata",
		"/pingfederate/metadata", "/pingfederate/runtime/metadata",
		"/pingone/advancedIdentityCloud/metadata", "/pingone/customers/metadata", "/pingone/connections/1/metadata",
		"/keyPairs/keyAlgorithms", "/keyPairs/subjectAlternativeTypes", "/applications/resources/methods",
		"/applications/resources",
		"/rulesets/elementTypes", "/rulesets/successCriteria", "/webSessionManagement/cookieTypes",
		"/webSessionManagement/encryptionAlgorithms", "/webSessionManagement/oidcLoginTypes",
		"/webSessionManagement/oidcScopes", "/webSessionManagement/requestPreservationTypes",
		"/webSessionManagement/signingAlgorithms", "/webSessionManagement/webStorageTypes",
		"/applications/reserved", "/applications/resources/responseGenerators/descriptors",
		"/agents/certificates", "/engines/certificates",
		"/applications/1/resourceMatchingEvaluationOrder", "/applications/1/resources/autoOrder",
	}
	for _, path := range paths {
		requestJSON(t, server.Client(), http.MethodGet, server.URL+DefaultContextPath+path, nil, http.StatusOK)
	}
	replicaConfig := requestJSON(t, server.Client(), http.MethodPost, server.URL+DefaultContextPath+"/adminConfig/replicaAdmins/replica-1/config", nil, http.StatusOK)
	if replicaConfig["version"] != DefaultVersion {
		t.Fatalf("unexpected replica configuration response: %#v", replicaConfig)
	}
}

func TestCollectionCRUDAndFiltering(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	baseURL := server.URL + DefaultContextPath + "/sites"

	created := requestJSON(t, server.Client(), http.MethodPost, baseURL, map[string]any{
		"name": "terraform-site", "targets": []any{},
	}, http.StatusCreated)
	if created["id"] != float64(101) {
		t.Fatalf("expected generated numeric ID, got %#v", created)
	}

	read := requestJSON(t, server.Client(), http.MethodGet, baseURL+"/101", nil, http.StatusOK)
	if read["name"] != "terraform-site" {
		t.Fatalf("stored object was not returned: %#v", read)
	}

	updated := requestJSON(t, server.Client(), http.MethodPut, baseURL+"/101", map[string]any{
		"name": "terraform-site-updated", "maxConnections": 50,
	}, http.StatusOK)
	if updated["maxConnections"] != float64(50) || updated["id"] != float64(101) {
		t.Fatalf("update did not preserve the server-assigned ID: %#v", updated)
	}

	list := requestJSON(t, server.Client(), http.MethodGet, baseURL+"?filter=updated", nil, http.StatusOK)
	items := list["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("expected one filtered item, got %#v", list)
	}

	requestJSON(t, server.Client(), http.MethodDelete, baseURL+"/101", nil, http.StatusNoContent)
	requestJSON(t, server.Client(), http.MethodGet, baseURL+"/101", nil, http.StatusNotFound)
}

func TestGlobalUnprotectedResourceCRUD(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	endpoint := server.URL + DefaultContextPath + "/globalUnprotectedResources"
	created := requestJSON(t, server.Client(), http.MethodPost, endpoint, map[string]any{
		"name": "health", "wildcardPath": "/health/*", "auditLevel": "ON", "enabled": true,
	}, http.StatusCreated)
	if created["name"] != "health" || created["wildcardPath"] != "/health/*" {
		t.Fatalf("global unprotected resource was not created: %#v", created)
	}
	id := jsonNumber(created["id"].(float64))
	read := requestJSON(t, server.Client(), http.MethodGet, endpoint+"/"+id, nil, http.StatusOK)
	if read["enabled"] != true {
		t.Fatalf("global unprotected resource was not persisted: %#v", read)
	}
	requestJSON(t, server.Client(), http.MethodDelete, endpoint+"/"+id, nil, http.StatusNoContent)
}

func TestThirdPartyServiceCRUD(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	endpoint := server.URL + DefaultContextPath + "/thirdPartyServices"
	created := requestJSON(t, server.Client(), http.MethodPost, endpoint, map[string]any{
		"name": "token-service", "targets": []string{"tokens.example.test:443"},
		"secure": true, "maxConnections": 20, "trustedCertificateGroupId": 1,
	}, http.StatusCreated)
	if created["name"] != "token-service" || created["secure"] != true {
		t.Fatalf("third-party service was not created: %#v", created)
	}
	id := created["id"].(string)
	updated := requestJSON(t, server.Client(), http.MethodPut, endpoint+"/"+id, map[string]any{
		"name": "token-service", "targets": []string{"tokens.example.test:8443"}, "secure": true,
	}, http.StatusOK)
	if updated["targets"].([]any)[0] != "tokens.example.test:8443" {
		t.Fatalf("third-party service update failed: %#v", updated)
	}
	requestJSON(t, server.Client(), http.MethodDelete, endpoint+"/"+id, nil, http.StatusNoContent)
}

func TestSiteAuthenticatorCRUD(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	endpoint := server.URL + DefaultContextPath + "/siteAuthenticators"
	created := requestJSON(t, server.Client(), http.MethodPost, endpoint, map[string]any{
		"className": "com.example.BasicAuthenticator", "name": "basic", "configuration": map[string]any{"realm": "users"},
	}, http.StatusCreated)
	if created["className"] != "com.example.BasicAuthenticator" {
		t.Fatalf("site authenticator was not created: %#v", created)
	}
	id := jsonNumber(created["id"].(float64))
	updated := requestJSON(t, server.Client(), http.MethodPut, endpoint+"/"+id, map[string]any{
		"className": "com.example.BasicAuthenticator", "name": "basic", "configuration": map[string]any{"realm": "admins"},
	}, http.StatusOK)
	if updated["configuration"].(map[string]any)["realm"] != "admins" {
		t.Fatalf("site authenticator update failed: %#v", updated)
	}
	requestJSON(t, server.Client(), http.MethodDelete, endpoint+"/"+id, nil, http.StatusNoContent)
}

func TestRiskPolicyCRUD(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	endpoint := server.URL + DefaultContextPath + "/riskPolicies"
	created := requestJSON(t, server.Client(), http.MethodPost, endpoint, map[string]any{
		"className": "com.example.RiskPolicy", "name": "risk", "configuration": map[string]any{"threshold": 5},
	}, http.StatusCreated)
	if created["name"] != "risk" {
		t.Fatalf("risk policy was not created: %#v", created)
	}
	id := jsonNumber(created["id"].(float64))
	updated := requestJSON(t, server.Client(), http.MethodPut, endpoint+"/"+id, map[string]any{
		"className": "com.example.RiskPolicy", "name": "risk", "configuration": map[string]any{"threshold": 10},
	}, http.StatusOK)
	if updated["configuration"].(map[string]any)["threshold"] != float64(10) {
		t.Fatalf("risk policy update failed: %#v", updated)
	}
	requestJSON(t, server.Client(), http.MethodDelete, endpoint+"/"+id, nil, http.StatusNoContent)
}

func TestRejectionHandlerCRUD(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	endpoint := server.URL + DefaultContextPath + "/rejectionHandlers"
	created := requestJSON(t, server.Client(), http.MethodPost, endpoint, map[string]any{
		"className": "com.example.JsonRejectionHandler", "name": "json", "configuration": map[string]any{"status": 401},
	}, http.StatusCreated)
	if created["name"] != "json" {
		t.Fatalf("rejection handler was not created: %#v", created)
	}
	id := jsonNumber(created["id"].(float64))
	updated := requestJSON(t, server.Client(), http.MethodPut, endpoint+"/"+id, map[string]any{
		"className": "com.example.JsonRejectionHandler", "name": "json", "configuration": map[string]any{"status": 403},
	}, http.StatusOK)
	if updated["configuration"].(map[string]any)["status"] != float64(403) {
		t.Fatalf("rejection handler update failed: %#v", updated)
	}
	requestJSON(t, server.Client(), http.MethodDelete, endpoint+"/"+id, nil, http.StatusNoContent)
}

func TestSharedSecretCRUD(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	endpoint := server.URL + DefaultContextPath + "/sharedSecrets"
	created := requestJSON(t, server.Client(), http.MethodPost, endpoint, map[string]any{
		"secret": map[string]any{"value": "s3cret"},
	}, http.StatusCreated)
	if created["secret"].(map[string]any)["value"] != "s3cret" {
		t.Fatalf("shared secret was not created: %#v", created)
	}
	id := jsonNumber(created["id"].(float64))
	read := requestJSON(t, server.Client(), http.MethodGet, endpoint+"/"+id, nil, http.StatusOK)
	if read["secret"].(map[string]any)["value"] != "s3cret" {
		t.Fatalf("shared secret was not persisted: %#v", read)
	}
	requestJSON(t, server.Client(), http.MethodDelete, endpoint+"/"+id, nil, http.StatusNoContent)
}

func TestNotificationPublisherCRUD(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	endpoint := server.URL + DefaultContextPath + "/notificationPublishers"
	created := requestJSON(t, server.Client(), http.MethodPost, endpoint, map[string]any{
		"className": "com.example.WebhookPublisher", "name": "webhook", "configuration": map[string]any{"url": "https://example.test/hook"},
	}, http.StatusCreated)
	if created["name"] != "webhook" {
		t.Fatalf("notification publisher was not created: %#v", created)
	}
	id := jsonNumber(created["id"].(float64))
	updated := requestJSON(t, server.Client(), http.MethodPut, endpoint+"/"+id, map[string]any{
		"className": "com.example.WebhookPublisher", "name": "webhook", "configuration": map[string]any{"url": "https://example.test/updated"},
	}, http.StatusOK)
	if updated["configuration"].(map[string]any)["url"] != "https://example.test/updated" {
		t.Fatalf("notification publisher update failed: %#v", updated)
	}
	requestJSON(t, server.Client(), http.MethodDelete, endpoint+"/"+id, nil, http.StatusNoContent)
}

func TestProxyCRUD(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	endpoint := server.URL + DefaultContextPath + "/proxies"
	created := requestJSON(t, server.Client(), http.MethodPost, endpoint, map[string]any{
		"name": "corp-proxy", "host": "proxy.example.test", "port": 8080,
		"requiresAuthentication": true, "username": "proxy-user", "password": map[string]any{"value": "secret"},
	}, http.StatusCreated)
	if created["host"] != "proxy.example.test" || created["password"].(map[string]any)["value"] != "secret" {
		t.Fatalf("proxy was not created: %#v", created)
	}
	id := jsonNumber(created["id"].(float64))
	updated := requestJSON(t, server.Client(), http.MethodPut, endpoint+"/"+id, map[string]any{
		"name": "corp-proxy", "host": "proxy.example.test", "port": 8081,
	}, http.StatusOK)
	if updated["port"] != float64(8081) {
		t.Fatalf("proxy update failed: %#v", updated)
	}
	requestJSON(t, server.Client(), http.MethodDelete, endpoint+"/"+id, nil, http.StatusNoContent)
}

func TestNestedApplicationResourceCRUD(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	baseURL := server.URL + DefaultContextPath + "/applications/42/resources"

	created := requestJSON(t, server.Client(), http.MethodPost, baseURL, map[string]any{
		"name": "root", "pathPrefixes": []string{"/"},
	}, http.StatusCreated)
	id := created["id"].(float64)

	itemURL := baseURL + "/" + jsonNumber(id)
	read := requestJSON(t, server.Client(), http.MethodGet, itemURL, nil, http.StatusOK)
	if read["name"] != "root" {
		t.Fatalf("nested resource was not persisted: %#v", read)
	}

	global := requestJSON(t, server.Client(), http.MethodGet, server.URL+DefaultContextPath+"/applications/resources", nil, http.StatusOK)
	if len(global["items"].([]any)) != 1 {
		t.Fatalf("global resource list did not include nested resource: %#v", global)
	}
}

func TestKeyPairExportActions(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	baseURL := server.URL + DefaultContextPath
	created := requestJSON(t, server.Client(), http.MethodPost, baseURL+"/keyPairs/generate", map[string]any{"alias": "exportable", "commonName": "export.example"}, http.StatusCreated)
	id := jsonNumber(created["id"].(float64))
	body := map[string]any{"password": map[string]any{"value": "export-password"}}
	pem := requestAnyJSON(t, server.Client(), http.MethodPost, baseURL+"/keyPairs/"+id+"/pem", body, http.StatusOK)
	if !strings.Contains(pem.(string), "BEGIN ENCRYPTED PRIVATE KEY") {
		t.Fatalf("unexpected PEM export: %#v", pem)
	}
	requestAnyJSON(t, server.Client(), http.MethodPost, baseURL+"/keyPairs/"+id+"/pkcs12", body, http.StatusOK)
}

func TestACMENestedLifecycle(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	baseURL := server.URL + DefaultContextPath + "/acme/servers/server-1/accounts"
	account := requestJSON(t, server.Client(), http.MethodPost, baseURL, map[string]any{"keyAlgorithm": "RSA"}, http.StatusCreated)
	accountID := account["id"].(string)
	requestURL := baseURL + "/" + accountID + "/certificateRequests"
	request := requestJSON(t, server.Client(), http.MethodPost, requestURL, map[string]any{"keyPairId": 101}, http.StatusCreated)
	requestID := request["id"].(string)
	read := requestJSON(t, server.Client(), http.MethodGet, requestURL+"/"+requestID, nil, http.StatusOK)
	if read["acmeAccountId"] != accountID {
		t.Fatalf("certificate request was not associated with account: %#v", read)
	}
	requestJSON(t, server.Client(), http.MethodDelete, requestURL+"/"+requestID, nil, http.StatusNoContent)
	requestJSON(t, server.Client(), http.MethodDelete, baseURL+"/"+accountID, nil, http.StatusNoContent)
}

func TestNotificationActionInvocation(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	endpoint := server.URL + DefaultContextPath + "/notificationPublishers/pub-1/actions/action-1/invokeAction"
	result := requestJSON(t, server.Client(), http.MethodPost, endpoint, nil, http.StatusOK)
	if result["status"] != "SUCCESS" {
		t.Fatalf("unexpected action response: %#v", result)
	}
}

func TestEngineConfigAction(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	result := requestAnyJSON(t, server.Client(), http.MethodPost, server.URL+DefaultContextPath+"/engines/1/config", nil, http.StatusOK)
	if result != "engine-config-emulator" {
		t.Fatalf("unexpected engine config response: %#v", result)
	}
}

func TestAgentAndEngineArtifacts(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	agent := requestAnyJSON(t, server.Client(), http.MethodGet, server.URL+DefaultContextPath+"/agents/1/config/secret-1", nil, http.StatusOK)
	if !strings.Contains(agent.(string), "agent-config") {
		t.Fatalf("unexpected agent config response: %#v", agent)
	}
	certificate := requestAnyJSON(t, server.Client(), http.MethodGet, server.URL+DefaultContextPath+"/agents/certificates/1", nil, http.StatusOK)
	if !strings.Contains(certificate.(string), "BEGIN CERTIFICATE") {
		t.Fatalf("unexpected agent certificate response: %#v", certificate)
	}
}

func TestSingletonUpdateAndReset(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	endpoint := server.URL + DefaultContextPath + "/authTokenManagement"

	updated := requestJSON(t, server.Client(), http.MethodPut, endpoint, map[string]any{
		"issuer": "terraform", "keyRollEnabled": false,
	}, http.StatusOK)
	if updated["issuer"] != "terraform" {
		t.Fatalf("singleton update failed: %#v", updated)
	}

	requestJSON(t, server.Client(), http.MethodDelete, endpoint, nil, http.StatusNoContent)
	reset := requestJSON(t, server.Client(), http.MethodGet, endpoint, nil, http.StatusOK)
	if reset["issuer"] != "PingAccessAuthToken" {
		t.Fatalf("singleton was not reset to its PingAccess default: %#v", reset)
	}
}

func TestWebSessionManagementSingletonUpdateAndReset(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	endpoint := server.URL + DefaultContextPath + "/webSessionManagement"
	initial := requestJSON(t, server.Client(), http.MethodGet, endpoint, nil, http.StatusOK)
	if initial["nonceSameSite"] != "Legacy" {
		t.Fatalf("unexpected web-session management defaults: %#v", initial)
	}
	updated := requestJSON(t, server.Client(), http.MethodPut, endpoint, map[string]any{
		"keyRollEnabled": false, "nonceSameSite": "Strict", "cookieName": "CUSTOM_TOKEN",
	}, http.StatusOK)
	if updated["keyRollEnabled"] != false || updated["nonceSameSite"] != "Strict" {
		t.Fatalf("web-session management update failed: %#v", updated)
	}
	requestJSON(t, server.Client(), http.MethodDelete, endpoint, nil, http.StatusNoContent)
	reset := requestJSON(t, server.Client(), http.MethodGet, endpoint, nil, http.StatusOK)
	if reset["nonceSameSite"] != "Legacy" || reset["cookieName"] != "PA_TOKEN" {
		t.Fatalf("web-session management singleton was not reset: %#v", reset)
	}
}

func TestUnknownResourcesSettingsSingletonUpdateAndReset(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	endpoint := server.URL + DefaultContextPath + "/unknownResources/settings"
	initial := requestJSON(t, server.Client(), http.MethodGet, endpoint, nil, http.StatusOK)
	if initial["agentDefaultMode"] != "DENY" || initial["errorStatusCode"] != float64(404) {
		t.Fatalf("unexpected unknown-resource defaults: %#v", initial)
	}
	updated := requestJSON(t, server.Client(), http.MethodPut, endpoint, map[string]any{"agentDefaultMode": "PASSTHROUGH", "errorStatusCode": 410}, http.StatusOK)
	if updated["agentDefaultMode"] != "PASSTHROUGH" || updated["errorStatusCode"] != float64(410) {
		t.Fatalf("unknown-resource settings update failed: %#v", updated)
	}
	requestJSON(t, server.Client(), http.MethodDelete, endpoint, nil, http.StatusNoContent)
	reset := requestJSON(t, server.Client(), http.MethodGet, endpoint, nil, http.StatusOK)
	if reset["agentDefaultMode"] != "DENY" {
		t.Fatalf("unknown-resource settings were not reset: %#v", reset)
	}
}

func TestOperationalSingletonSettings(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	base := server.URL + DefaultContextPath
	checks := []struct {
		path string
		body map[string]any
	}{
		{"extendedProperties", map[string]any{"properties": []any{map[string]any{"name": "tenant", "multivalued": false}}}},
		{"httpConfig/request/hostSource", map[string]any{"source": "Forwarded"}},
		{"httpConfig/request/ipSource", map[string]any{"headerNameList": []string{"X-Real-IP"}, "listValueLocation": "LAST"}},
		{"httpConfig/request/protocolSource", map[string]any{"headerName": "X-Forwarded-Proto"}},
		{"keyPairs/oauthOpenIdConnect", map[string]any{"enabled": true, "rsa256ActiveCertRef": 1}},
	}
	for _, check := range checks {
		endpoint := base + "/" + check.path
		updated := requestJSON(t, server.Client(), http.MethodPut, endpoint, check.body, http.StatusOK)
		if len(updated) == 0 {
			t.Fatalf("singleton %s returned an empty response", check.path)
		}
		requestJSON(t, server.Client(), http.MethodGet, endpoint, nil, http.StatusOK)
		requestJSON(t, server.Client(), http.MethodDelete, endpoint, nil, http.StatusNoContent)
	}
	jwks := requestJSON(t, server.Client(), http.MethodGet, base+"/keyPairs/oauthOpenIdConnect/JWKS", nil, http.StatusOK)
	if _, ok := jwks["keys"]; !ok {
		t.Fatalf("JWKS response did not include keys: %#v", jwks)
	}
}

func TestConfigurationExportAndImport(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	base := server.URL + DefaultContextPath
	export := requestJSON(t, server.Client(), http.MethodGet, base+"/config/export", nil, http.StatusOK)
	if export["version"] == nil || export["data"] == nil {
		t.Fatalf("unexpected export response: %#v", export)
	}
	requestJSON(t, server.Client(), http.MethodPost, base+"/config/import", export, http.StatusOK)
	requestJSON(t, server.Client(), http.MethodGet, base+"/config/export/workflows", nil, http.StatusOK)
	requestJSON(t, server.Client(), http.MethodPost, base+"/config/export/workflows", nil, http.StatusOK)
	requestJSON(t, server.Client(), http.MethodGet, base+"/config/import/workflows", nil, http.StatusOK)
}

func TestOperationalActionEndpoints(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	base := server.URL + DefaultContextPath
	for _, path := range []string{"backup", "engines/registration/token", "adminConfig/replicaAdmin/promote"} {
		method := http.MethodGet
		if path != "backup" {
			method = http.MethodPost
		}
		result := requestJSON(t, server.Client(), method, base+"/"+path, nil, http.StatusOK)
		if len(result) == 0 {
			t.Fatalf("action %s returned an empty response", path)
		}
	}
}

func TestRedirectCRUD(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	endpoint := server.URL + DefaultContextPath + "/redirects"
	created := requestJSON(t, server.Client(), http.MethodPost, endpoint, map[string]any{
		"source":       map[string]any{"host": "old.example.test", "port": 80},
		"target":       map[string]any{"host": "new.example.test", "port": 443, "secure": true},
		"responseCode": 301, "auditLevel": "ON",
	}, http.StatusCreated)
	if created["source"].(map[string]any)["host"] != "old.example.test" {
		t.Fatalf("redirect was not created: %#v", created)
	}
	id := jsonNumber(created["id"].(float64))
	updated := requestJSON(t, server.Client(), http.MethodPut, endpoint+"/"+id, map[string]any{
		"source":       map[string]any{"host": "old.example.test", "port": 80},
		"target":       map[string]any{"host": "new.example.test", "port": 8443, "secure": true},
		"responseCode": 302,
	}, http.StatusOK)
	if updated["target"].(map[string]any)["port"] != float64(8443) {
		t.Fatalf("redirect update failed: %#v", updated)
	}
	requestJSON(t, server.Client(), http.MethodDelete, endpoint+"/"+id, nil, http.StatusNoContent)
}

func TestRemainingCollectionRoutes(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	paths := []string{"acme/servers", "adminConfig/replicaAdmins", "agents", "authenticationChallengePolicies", "authnReqLists", "engines", "hsmProviders", "pingone/connections", "rulesets", "sidebandClients"}
	for _, collection := range paths {
		endpoint := server.URL + DefaultContextPath + "/" + collection
		created := requestJSON(t, server.Client(), http.MethodPost, endpoint, map[string]any{"name": "raw-compat", "configuration": map[string]any{"enabled": true}}, http.StatusCreated)
		var id string
		switch value := created["id"].(type) {
		case float64:
			id = jsonNumber(value)
		case string:
			id = value
		default:
			t.Fatalf("route %s did not return a generated ID: %#v", collection, created)
		}
		requestJSON(t, server.Client(), http.MethodGet, endpoint+"/"+id, nil, http.StatusOK)
	}
	requestJSON(t, server.Client(), http.MethodPut, server.URL+DefaultContextPath+"/license", map[string]any{"status": "valid"}, http.StatusOK)
}

func TestOAuthAuthorizationServerSingletonUpdateAndReset(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	endpoint := server.URL + DefaultContextPath + "/oauth/authServer"

	initial := requestJSON(t, server.Client(), http.MethodGet, endpoint, nil, http.StatusOK)
	if initial["auditLevel"] != "OFF" || initial["dpopSettings"].(map[string]any)["dpopType"] != "OFF" {
		t.Fatalf("unexpected OAuth authorization-server defaults: %#v", initial)
	}
	updated := requestJSON(t, server.Client(), http.MethodPut, endpoint, map[string]any{
		"auditLevel": "ON", "subjectAttributeName": "sub", "targets": []string{"localhost:9031"},
		"trustedCertificateGroupId": 1, "dpopSettings": map[string]any{"dpopType": "REQUIRED"},
	}, http.StatusOK)
	if updated["auditLevel"] != "ON" || updated["subjectAttributeName"] != "sub" {
		t.Fatalf("OAuth authorization-server update failed: %#v", updated)
	}

	requestJSON(t, server.Client(), http.MethodDelete, endpoint, nil, http.StatusNoContent)
	reset := requestJSON(t, server.Client(), http.MethodGet, endpoint, nil, http.StatusOK)
	if reset["auditLevel"] != "OFF" || reset["trustedCertificateGroupId"] != float64(0) {
		t.Fatalf("OAuth authorization-server singleton was not reset: %#v", reset)
	}
}

func TestSpecialKeyPairAndCertificateFlows(t *testing.T) {
	server := httptest.NewServer(New(Options{}))
	t.Cleanup(server.Close)
	api := server.URL + DefaultContextPath

	keyPair := requestJSON(t, server.Client(), http.MethodPost, api+"/keyPairs/generate", map[string]any{
		"alias": "terraform-key", "commonName": "example.test",
	}, http.StatusCreated)
	if keyPair["subjectDn"] != "CN=example.test" || keyPair["status"] != "VALID" {
		t.Fatalf("keypair response was not enriched: %#v", keyPair)
	}

	certificate := requestJSON(t, server.Client(), http.MethodPost, api+"/certificates", map[string]any{
		"alias": "terraform-cert", "fileData": "aGVsbG8=",
	}, http.StatusCreated)
	id := jsonNumber(certificate["id"].(float64))
	file := requestAnyJSON(t, server.Client(), http.MethodGet, api+"/certificates/"+id+"/file", nil, http.StatusOK)
	if file != "hello" {
		t.Fatalf("certificate export returned %#v", file)
	}
}

func TestOptionalBasicAuthenticationAndSanitizedRequestLog(t *testing.T) {
	server := httptest.NewServer(New(Options{Username: "Administrator", Password: "2Access"}))
	t.Cleanup(server.Close)
	endpoint := server.URL + DefaultContextPath + "/version"

	requestJSON(t, server.Client(), http.MethodGet, endpoint, nil, http.StatusUnauthorized)
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.SetBasicAuth("Administrator", "2Access")
	response, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("authenticated request returned %d", response.StatusCode)
	}

	log := requestJSON(t, server.Client(), http.MethodGet, server.URL+"/__emulator/requests", nil, http.StatusOK)
	items := log["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("only authorized API calls should be recorded, got %#v", log)
	}
	record := items[0].(map[string]any)
	if _, leaked := record["authorization"]; leaked {
		t.Fatalf("request log leaked authorization data: %#v", record)
	}
}

func TestLoadSeedSupportsCustomPluginClassesAndDataSources(t *testing.T) {
	handler := New(Options{})
	seed := `{
		"collections": {"/certificates": [{"id": 501, "alias": "seeded"}]},
		"descriptors": {"/rules/descriptors": [{"className": "example.CustomRule", "configurationFields": []}]}
	}`
	if err := handler.LoadSeed(bytes.NewBufferString(seed)); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	certificates := requestJSON(t, server.Client(), http.MethodGet, server.URL+DefaultContextPath+"/certificates?alias=seeded", nil, http.StatusOK)
	if len(certificates["items"].([]any)) != 1 {
		t.Fatalf("seeded certificate was not found: %#v", certificates)
	}
	descriptors := requestJSON(t, server.Client(), http.MethodGet, server.URL+DefaultContextPath+"/rules/descriptors", nil, http.StatusOK)
	item := descriptors["items"].([]any)[0].(map[string]any)
	if item["className"] != "example.CustomRule" {
		t.Fatalf("custom descriptor was not loaded: %#v", descriptors)
	}
	created := requestJSON(t, server.Client(), http.MethodPost, server.URL+DefaultContextPath+"/sites", map[string]any{"name": "after-seed"}, http.StatusCreated)
	if created["id"].(float64) <= 501 {
		t.Fatalf("generated ID did not advance beyond seeded IDs: %#v", created)
	}
}

func requestJSON(t *testing.T, client *http.Client, method, endpoint string, body any, status int) map[string]any {
	t.Helper()
	value := requestAnyJSON(t, client, method, endpoint, body, status)
	if status == http.StatusNoContent {
		return nil
	}
	result, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("expected JSON object from %s %s, got %#v", method, endpoint, value)
	}
	return result
}

func requestAnyJSON(t *testing.T, client *http.Client, method, endpoint string, body any, status int) any {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequest(method, endpoint, reader)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	response, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != status {
		payload, _ := io.ReadAll(response.Body)
		t.Fatalf("%s %s returned %d, want %d: %s", method, endpoint, response.StatusCode, status, payload)
	}
	if status == http.StatusNoContent {
		return nil
	}
	var result any
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatalf("decode response from %s %s: %v", method, endpoint, err)
	}
	return result
}

func jsonNumber(value float64) string {
	encoded, _ := json.Marshal(value)
	return string(encoded)
}
