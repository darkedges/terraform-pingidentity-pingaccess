package emulator

import (
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const DefaultContextPath = "/pa-admin-api/v3"
const DefaultVersion = "9.1.0.1"

// Options controls the externally visible behavior of the emulator.
type Options struct {
	ContextPath string
	Version     string
	Username    string
	Password    string
	Logger      *slog.Logger
}

// RequestRecord is a sanitized record of a call received by the emulator.
// Authorization headers are deliberately not retained.
type RequestRecord struct {
	Time   time.Time `json:"time"`
	Method string    `json:"method"`
	Path   string    `json:"path"`
	Query  string    `json:"query,omitempty"`
	Body   any       `json:"body,omitempty"`
}

// Seed describes optional initial emulator state. Paths are relative to the
// PingAccess context, for example "/sites" or "/rules/descriptors".
type Seed struct {
	Collections map[string][]map[string]any `json:"collections"`
	Singletons  map[string]map[string]any   `json:"singletons"`
	Descriptors map[string][]map[string]any `json:"descriptors"`
}

// Server is a stateful, concurrency-safe PingAccess Admin API emulator.
type Server struct {
	mu          sync.RWMutex
	contextPath string
	version     string
	username    string
	password    string
	logger      *slog.Logger
	nextID      int64
	collections map[string]map[string]map[string]any
	singletons  map[string]map[string]any
	descriptors map[string][]map[string]any
	requests    []RequestRecord
}

var collectionPaths = []string{
	"/highAvailability/loadBalancingStrategies",
	"/highAvailability/availabilityProfiles",
	"/globalUnprotectedResources",
	"/trustedCertificateGroups",
	"/accessTokenValidators",
	"/thirdPartyServices",
	"/siteAuthenticators",
	"/identityMappings",
	"/riskPolicies",
	"/rejectionHandlers",
	"/sharedSecrets",
	"/notificationPublishers",
	"/proxies",
	"/redirects",
	"/acme/servers",
	"/adminConfig/replicaAdmins",
	"/agents",
	"/authenticationChallengePolicies",
	"/authnReqLists",
	"/engines",
	"/hsmProviders",
	"/pingone/connections",
	"/rulesets",
	"/sidebandClients",
	"/availabilityProfiles",
	"/loadBalancingStrategies",
	"/authnReqLists",
	"/engineListeners",
	"/httpsListeners",
	"/hsmProviders",
	"/virtualhosts",
	"/applications",
	"/certificates",
	"/acme/servers",
	"/webSessions",
	"/keyPairs",
	"/rulesets",
	"/sites",
	"/rules",
}

var singletonDefaults = map[string]map[string]any{
	"/authTokenManagement": {
		"issuer": "PingAccessAuthToken", "keyRollEnabled": true,
		"keyRollPeriodInHours": float64(24), "signingAlgorithm": "P-256",
	},
	"/httpConfig/request/hostSource":     {"source": "HostHeader"},
	"/httpConfig/request/ipSource":       {"headerNameList": []any{"X-Forwarded-For"}, "listValueLocation": "FIRST", "fallbackToLastHopIp": true},
	"/httpConfig/request/protocolSource": {"headerName": "X-Forwarded-Proto"},
	"/extendedProperties":                {"properties": []any{}},
	"/keyPairs/oauthOpenIdConnect":       {"enabled": false},
	"/oauth/authServer": {
		"auditLevel": "OFF", "cacheTokens": false,
		"clientCredentials": map[string]any{"clientId": "", "credentialsType": "SECRET", "keyPairId": float64(0)},
		"dpopSettings":      map[string]any{"dpopType": "OFF", "nonceRequired": false, "dpopProofLifetime": float64(120)},
		"description":       nil, "introspectionEndpoint": nil, "issuerEndpoint": nil,
		"privateKeyJwtAudienceType": "AUDIENCE", "secure": true, "sendAudience": false,
		"subjectAttributeName": nil, "targets": []any{}, "tokenEndpoint": nil,
		"tokenTimeToLiveSeconds": float64(-1), "trustedCertificateGroupId": float64(0), "useProxy": false,
	},
	"/webSessionManagement": {
		"keyRollEnabled": true, "keyRollPeriodInHours": float64(24), "issuer": "PingAccess",
		"signingAlgorithm": "HS256", "cookieName": "PA_TOKEN", "sessionStateCookieName": "PA_SESSION_STATE",
		"loginStateCookieName": "PA_LOGIN_STATE", "updateTokenWindowInSeconds": float64(0),
		"encryptionAlgorithm": "A256GCM", "nonceCookieTimeToLiveInMinutes": float64(0), "nonceSameSite": "Legacy",
	},
	"/license":                         {},
	"/unknownResources/settings":       {"errorStatusCode": float64(404), "errorTemplateFile": "unknown-resource.vm", "errorContentType": "HTML", "agentDefaultMode": "DENY", "agentDefaultCacheTTL": float64(300), "auditLevel": "OFF"},
	"/pingfederate":                    {},
	"/pingfederate/accessTokens":       {},
	"/pingfederate/admin":              {"authenticationType": "Basic", "adminUsername": "Administrator", "host": "localhost", "port": float64(9999), "secure": true, "skipHostnameVerification": false, "useProxy": false, "auditLevel": "OFF", "trustedCertificateGroupId": float64(0)},
	"/pingfederate/runtime":            {"targets": []any{}, "host": "localhost", "port": float64(9031), "secure": true, "backChannelSecure": true, "useSlo": false, "useProxy": false, "auditLevel": "OFF", "availabilityProfileId": float64(0), "loadBalancingStrategyId": float64(0), "trustedCertificateGroupId": float64(0)},
	"/environment":                     {"name": "PingAccess", "version": DefaultVersion, "mode": "emulator"},
	"/httpConfig/monitoring":           {"enabled": false},
	"/logSettings":                     {"auditLevel": "OFF"},
	"/tokenProvider/settings":          {},
	"/oauthKeyManagement":              {},
	"/oauthKeyManagement/keySet":       {"nonce": "emulator-nonce", "keySet": "emulator-key-set"},
	"/oidc/provider":                   {"issuer": "https://oidc.example", "trustedCertificateGroupId": float64(0), "useProxy": false, "useSlo": false, "trackIdToken": false, "requestSupportedScopesOnly": false, "auditLevel": "OFF"},
	"/pingone/advancedIdentityCloud":   {},
	"/pingone/customers":               {},
	"/notificationPublishers/settings": {},
	"/webSessionManagement/keySet":     {},
	"/applications/reserved":           {"contextRoot": "/pa-reserved"},
}

// New returns an initialized emulator. Authentication is disabled unless both
// Username and Password are non-empty.
func New(opts Options) *Server {
	contextPath := strings.TrimSpace(opts.ContextPath)
	if contextPath == "" {
		contextPath = DefaultContextPath
	}
	contextPath = "/" + strings.Trim(contextPath, "/")
	version := strings.TrimSpace(opts.Version)
	if version == "" {
		version = DefaultVersion
	}
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}

	s := &Server{
		contextPath: contextPath,
		version:     version,
		username:    opts.Username,
		password:    opts.Password,
		logger:      logger,
		nextID:      100,
		collections: make(map[string]map[string]map[string]any),
		singletons:  make(map[string]map[string]any),
		descriptors: defaultDescriptors(),
	}
	s.resetLocked()
	return s
}

// ContextPath is the URL prefix on which the PingAccess API is served.
func (s *Server) ContextPath() string { return s.contextPath }

// LoadSeed merges collections, singleton values, and descriptor catalogs into
// the emulator. It can be called before serving or while the server is running.
func (s *Server) LoadSeed(reader io.Reader) error {
	decoder := json.NewDecoder(reader)
	decoder.UseNumber()
	var seed Seed
	if err := decoder.Decode(&seed); err != nil {
		return fmt.Errorf("decode seed: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for path, items := range seed.Collections {
		path = normalizeSeedPath(path)
		if s.collections[path] == nil {
			s.collections[path] = make(map[string]map[string]any)
		}
		for _, original := range items {
			item := normalizeNumbers(cloneMap(original)).(map[string]any)
			id := seedID(item["id"])
			if id == "" {
				s.nextID++
				id = strconv.FormatInt(s.nextID, 10)
				item["id"] = idValue(path, id)
			} else if numeric, err := strconv.ParseInt(id, 10, 64); err == nil && numeric > s.nextID {
				s.nextID = numeric
			}
			s.collections[path][id] = item
		}
	}
	for path, value := range seed.Singletons {
		s.singletons[normalizeSeedPath(path)] = normalizeNumbers(cloneMap(value)).(map[string]any)
	}
	for path, items := range seed.Descriptors {
		s.descriptors[normalizeSeedPath(path)] = normalizeNumbers(cloneValue(items)).([]map[string]any)
	}
	return nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/healthz" {
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "version": s.version})
		return
	}
	if strings.HasPrefix(r.URL.Path, "/__emulator/") {
		s.handleControl(w, r)
		return
	}
	if r.URL.Path != s.contextPath && !strings.HasPrefix(r.URL.Path, s.contextPath+"/") {
		writeError(w, http.StatusNotFound, "path is outside the configured PingAccess context")
		return
	}
	if !s.authorized(r) {
		w.Header().Set("WWW-Authenticate", `Basic realm="PingAccess"`)
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 10<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "request body is too large or unreadable")
		return
	}
	s.record(r, body)
	path := strings.TrimPrefix(r.URL.Path, s.contextPath)
	if path == "" {
		path = "/"
	}
	s.logger.Debug("PingAccess API call", "method", r.Method, "path", path)

	if s.handleSpecial(w, r, path, body) {
		return
	}
	if s.handleApplicationResources(w, r, path, body) {
		return
	}
	if s.handleSingleton(w, r, path, body) {
		return
	}
	if s.handleCollection(w, r, path, body) {
		return
	}
	writeError(w, http.StatusNotFound, "endpoint is not implemented by the emulator")
}

func (s *Server) authorized(r *http.Request) bool {
	if s.username == "" || s.password == "" {
		return true
	}
	username, password, ok := r.BasicAuth()
	if !ok {
		return false
	}
	userMatch := subtle.ConstantTimeCompare([]byte(username), []byte(s.username)) == 1
	passwordMatch := subtle.ConstantTimeCompare([]byte(password), []byte(s.password)) == 1
	return userMatch && passwordMatch
}

func (s *Server) record(r *http.Request, body []byte) {
	record := RequestRecord{Time: time.Now().UTC(), Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery}
	if len(body) > 0 {
		if err := json.Unmarshal(body, &record.Body); err != nil {
			record.Body = string(body)
		}
	}
	s.mu.Lock()
	s.requests = append(s.requests, record)
	s.mu.Unlock()
}

func (s *Server) handleControl(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/__emulator/requests" && r.Method == http.MethodGet:
		s.mu.RLock()
		result := append([]RequestRecord(nil), s.requests...)
		s.mu.RUnlock()
		writeJSON(w, http.StatusOK, map[string]any{"items": result})
	case r.URL.Path == "/__emulator/state" && r.Method == http.MethodGet:
		s.mu.RLock()
		state := map[string]any{
			"collections": cloneValue(s.collections),
			"singletons":  cloneValue(s.singletons),
		}
		s.mu.RUnlock()
		writeJSON(w, http.StatusOK, state)
	case r.URL.Path == "/__emulator/reset" && r.Method == http.MethodPost:
		s.mu.Lock()
		s.resetLocked()
		s.requests = nil
		s.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Allow", "GET, POST")
		writeError(w, http.StatusNotFound, "unknown emulator control endpoint")
	}
}

func (s *Server) handleSpecial(w http.ResponseWriter, r *http.Request, path string, body []byte) bool {
	switch {
	case path == "/version" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"version": s.version})
		return true
	case path == "/adminSessionInfo" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"authenticated": true, "username": "Administrator"})
		return true
	case path == "/adminSessionInfo/checkOnly" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"valid": true})
		return true
	case path == "/adminConfig" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"auditLevel": "OFF"})
		return true
	case strings.HasPrefix(path, "/adminConfig/replicaAdmins/") && strings.HasSuffix(path, "/config") && r.Method == http.MethodPost:
		writeJSON(w, http.StatusOK, map[string]any{"configuration": map[string]any{}, "version": s.version})
		return true
	case path == "/auth/basic" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"enabled": true})
		return true
	case path == "/auth/oauth" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"enabled": false})
		return true
	case path == "/auth/oidc" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"enabled": false})
		return true
	case path == "/auth/tokenProvider" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"type": "PingFederate"})
		return true
	case path == "/auth/webSession" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"enabled": true})
		return true
	case path == "/authTokenManagement/keySet" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"keys": []any{}})
		return true
	case path == "/users" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{map[string]any{"id": 1, "username": "Administrator", "firstLogin": false, "showTutorial": false}}})
		return true
	case path == "/defaults/entities/application" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"applicationType": "Web", "destination": "Site"})
		return true
	case path == "/auth/tokenProvider/metadata" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{})
		return true
	case path == "/auth/oidc/scopes" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{}})
		return true
	case path == "/oidc/provider/metadata" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{})
		return true
	case path == "/pingfederate/metadata" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{})
		return true
	case path == "/pingfederate/runtime/metadata" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{})
		return true
	case path == "/pingone/advancedIdentityCloud/metadata" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{})
		return true
	case path == "/pingone/customers/metadata" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{})
		return true
	case strings.HasPrefix(path, "/pingone/connections/") && strings.HasSuffix(path, "/metadata") && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{})
		return true
	case path == "/config/export" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"version": s.version, "data": map[string]any{}, "encryptionKey": map[string]any{}, "masterKeys": map[string]any{}})
		return true
	case path == "/config/import" && r.Method == http.MethodPost:
		if _, err := decodeObject(body); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
		} else {
			writeJSON(w, http.StatusOK, map[string]any{"status": "SUCCESS"})
		}
		return true
	case path == "/config/export/workflows" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{}})
		return true
	case path == "/config/export/workflows" && r.Method == http.MethodPost:
		writeJSON(w, http.StatusOK, map[string]any{"id": "export-1", "status": "SUCCESS"})
		return true
	case strings.HasPrefix(path, "/config/export/workflows/") && strings.HasSuffix(path, "/data") && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"version": s.version, "data": map[string]any{}, "encryptionKey": map[string]any{}, "masterKeys": map[string]any{}})
		return true
	case path == "/config/import/workflows" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{}})
		return true
	case path == "/config/import/workflows" && r.Method == http.MethodPost:
		if _, err := decodeObject(body); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
		} else {
			writeJSON(w, http.StatusOK, map[string]any{"id": "import-1", "status": "SUCCESS"})
		}
		return true
	case path == "/backup" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"status": "SUCCESS"})
		return true
	case path == "/engines/registration/token" && r.Method == http.MethodPost:
		writeJSON(w, http.StatusOK, map[string]any{"token": "emulator-engine-registration-token"})
		return true
	case path == "/adminConfig/replicaAdmin/promote" && r.Method == http.MethodPost:
		writeJSON(w, http.StatusOK, map[string]any{"status": "PROMOTED"})
		return true
	case path == "/pingfederate/runtime/metadata" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{})
		return true
	case path == "/rulesets/elementTypes" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{map[string]any{"name": "Rule"}, map[string]any{"name": "RuleSet"}}})
		return true
	case path == "/rulesets/successCriteria" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{map[string]any{"name": "SuccessIfAllSucceed"}, map[string]any{"name": "SuccessIfAnyOneSucceeds"}}})
		return true
	case path == "/applications/resources/methods" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"items": []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD"}})
		return true
	case path == "/applications/resources/responseGenerators/descriptors" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{}})
		return true
	case path == "/agents/certificates" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{}})
		return true
	case path == "/engines/certificates" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{}})
		return true
	case strings.HasPrefix(path, "/agents/certificates/") && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, "-----BEGIN CERTIFICATE-----\nQUdFTlQ=\n-----END CERTIFICATE-----\n")
		return true
	case strings.HasPrefix(path, "/engines/certificates/") && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, "-----BEGIN CERTIFICATE-----\nRU5HSU5F\n-----END CERTIFICATE-----\n")
		return true
	case strings.HasPrefix(path, "/agents/") && strings.Contains(path, "/config/") && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, "agent-config-emulator")
		return true
	case strings.HasPrefix(path, "/engines/") && strings.HasSuffix(path, "/config") && r.Method == http.MethodPost:
		writeJSON(w, http.StatusOK, "engine-config-emulator")
		return true
	case strings.HasPrefix(path, "/applications/") && strings.HasSuffix(path, "/resourceMatchingEvaluationOrder") && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"entries": []any{}})
		return true
	case strings.HasPrefix(path, "/applications/") && strings.HasSuffix(path, "/resources/autoOrder") && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"resourceIds": []any{}})
		return true
	case strings.HasPrefix(path, "/notificationPublishers/") && strings.HasSuffix(path, "/actions") && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{}})
		return true
	case strings.HasPrefix(path, "/notificationPublishers/") && strings.HasSuffix(path, "/invokeAction") && r.Method == http.MethodPost:
		writeJSON(w, http.StatusOK, map[string]any{"status": "SUCCESS"})
		return true
	case path == "/keyPairs/keyAlgorithms" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"items": []string{"RSA", "EC"}})
		return true
	case path == "/keyPairs/subjectAlternativeTypes" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{map[string]any{"name": "DNS"}, map[string]any{"name": "IP"}}})
		return true
	case path == "/webSessionManagement/cookieTypes" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{"Encrypted", "Signed"}})
		return true
	case path == "/webSessionManagement/encryptionAlgorithms" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{"A256GCM"}})
		return true
	case path == "/webSessionManagement/oidcLoginTypes" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{"Code", "Implicit"}})
		return true
	case path == "/webSessionManagement/oidcScopes" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{"openid", "profile", "email"}})
		return true
	case path == "/webSessionManagement/requestPreservationTypes" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{"FORM_POST", "NONE"}})
		return true
	case path == "/webSessionManagement/signingAlgorithms" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{"HS256", "RS256"}})
		return true
	case path == "/webSessionManagement/webStorageTypes" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{"SessionStorage", "LocalStorage"}})
		return true
	case path == "/keyPairs/oauthOpenIdConnect/JWKS" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"keys": []any{}})
		return true
	case path == "/engines/status" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"currentServerTime": time.Now().UnixMilli(), "enginesStatus": map[string]any{}})
		return true
	case path == "/adminConfig/replicaAdmin/status" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"identifier": "", "configurationLastModified": ""})
		return true
	}
	if s.handleACMENested(w, r, path, body) {
		return true
	}

	if items, ok := s.descriptors[path]; ok && r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, map[string]any{"items": cloneValue(items)})
		return true
	}
	if r.Method == http.MethodGet {
		for descriptorPath, items := range s.descriptors {
			prefix := descriptorPath + "/"
			if !strings.HasPrefix(path, prefix) {
				continue
			}
			className, _ := url.PathUnescape(strings.TrimPrefix(path, prefix))
			for _, item := range items {
				if item["className"] == className {
					writeJSON(w, http.StatusOK, cloneValue(item))
					return true
				}
			}
			writeError(w, http.StatusNotFound, "descriptor was not found")
			return true
		}
	}

	if (path == "/keyPairs/generate" || path == "/keyPairs/import") && r.Method == http.MethodPost {
		item, err := decodeObject(body)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return true
		}
		if commonName, ok := item["commonName"].(string); ok {
			item["subjectCn"] = commonName
			item["subjectDn"] = "CN=" + commonName
		}
		item["csrPending"] = false
		item["status"] = "VALID"
		s.create(w, "/keyPairs", item)
		return true
	}

	if strings.HasPrefix(path, "/keyPairs/") {
		parts := strings.Split(strings.Trim(path, "/"), "/")
		if len(parts) == 4 && parts[2] == "chainCertificates" && r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNoContent)
			return true
		}
		if len(parts) == 3 {
			id, action := parts[1], parts[2]
			switch {
			case action == "certificate" && r.Method == http.MethodGet:
				writeJSON(w, http.StatusOK, "-----BEGIN CERTIFICATE-----\nRU1VTEFURUQ=\n-----END CERTIFICATE-----\n")
				return true
			case action == "csr" && r.Method == http.MethodGet:
				writeJSON(w, http.StatusOK, "-----BEGIN CERTIFICATE REQUEST-----\nRU1VTEFURUQ=\n-----END CERTIFICATE REQUEST-----\n")
				return true
			case action == "csr" && (r.Method == http.MethodPost || r.Method == http.MethodPut):
				s.writeExisting(w, "/keyPairs", id)
				return true
			case action == "pem" && r.Method == http.MethodPost:
				writeJSON(w, http.StatusOK, "-----BEGIN ENCRYPTED PRIVATE KEY-----\nRU1VTEFURUQ=\n-----END ENCRYPTED PRIVATE KEY-----\n")
				return true
			case action == "pkcs12" && r.Method == http.MethodPost:
				writeJSON(w, http.StatusOK, "")
				return true
			}
		}
	}

	if strings.HasPrefix(path, "/certificates/") && strings.HasSuffix(path, "/file") && r.Method == http.MethodGet {
		parts := strings.Split(strings.Trim(path, "/"), "/")
		if len(parts) == 3 {
			s.mu.RLock()
			item := s.collections["/certificates"][parts[1]]
			s.mu.RUnlock()
			if item == nil {
				writeError(w, http.StatusNotFound, "certificate was not found")
				return true
			}
			encoded, _ := item["fileData"].(string)
			decoded, err := base64.StdEncoding.DecodeString(encoded)
			if err != nil {
				decoded = []byte(encoded)
			}
			writeJSON(w, http.StatusOK, string(decoded))
			return true
		}
	}

	if path == "/acme/servers/default" {
		if r.Method == http.MethodGet {
			s.mu.RLock()
			items := s.collections["/acme/servers"]
			var item map[string]any
			for _, candidate := range items {
				if enabled, _ := candidate["enabled"].(bool); enabled {
					item = candidate
					break
				}
			}
			s.mu.RUnlock()
			if item == nil {
				writeError(w, http.StatusNotFound, "default ACME server was not found")
			} else {
				writeJSON(w, http.StatusOK, cloneValue(item))
			}
			return true
		}
	}
	return false
}

func (s *Server) handleACMENested(w http.ResponseWriter, r *http.Request, path string, body []byte) bool {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 4 || parts[0] != "acme" || parts[1] != "servers" || parts[3] != "accounts" {
		return false
	}
	serverID := parts[2]
	accountsPath := "/acme/servers/" + serverID + "/accounts"
	if len(parts) == 4 {
		switch r.Method {
		case http.MethodGet:
			s.mu.RLock()
			items := make([]map[string]any, 0, len(s.collections[accountsPath]))
			for _, item := range s.collections[accountsPath] {
				items = append(items, cloneMap(item))
			}
			s.mu.RUnlock()
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		case http.MethodPost:
			item, err := decodeObject(body)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return true
			}
			id := s.createACMEItem(accountsPath, "account", serverID, "", item)
			writeJSON(w, http.StatusCreated, id)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method is not allowed")
		}
		return true
	}
	accountID := parts[4]
	accountPath := accountsPath + "/" + accountID
	if len(parts) == 5 {
		if r.Method == http.MethodGet {
			s.writeACMEExisting(w, accountsPath, accountID)
			return true
		}
		if r.Method == http.MethodDelete {
			return s.deleteACMEItem(w, accountsPath, accountID)
		}
		return false
	}
	if len(parts) < 6 || parts[5] != "certificateRequests" {
		return false
	}
	requestsPath := accountPath + "/certificateRequests"
	if len(parts) == 6 {
		switch r.Method {
		case http.MethodGet:
			s.mu.RLock()
			items := make([]map[string]any, 0, len(s.collections[requestsPath]))
			for _, item := range s.collections[requestsPath] {
				items = append(items, cloneMap(item))
			}
			s.mu.RUnlock()
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		case http.MethodPost:
			item, err := decodeObject(body)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return true
			}
			id := s.createACMEItem(requestsPath, "certificate-request", serverID, accountID, item)
			writeJSON(w, http.StatusCreated, id)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method is not allowed")
		}
		return true
	}
	requestID := parts[6]
	if len(parts) == 7 && r.Method == http.MethodGet {
		s.writeACMEExisting(w, requestsPath, requestID)
		return true
	}
	if len(parts) == 7 && r.Method == http.MethodDelete {
		return s.deleteACMEItem(w, requestsPath, requestID)
	}
	return false
}

func (s *Server) createACMEItem(collection, kind, serverID, accountID string, item map[string]any) map[string]any {
	s.mu.Lock()
	s.nextID++
	id := fmt.Sprintf("%s-%d", kind, s.nextID)
	if s.collections[collection] == nil {
		s.collections[collection] = make(map[string]map[string]any)
	}
	item["id"] = id
	item["acmeServerId"] = serverID
	if accountID != "" {
		item["acmeAccountId"] = accountID
	}
	s.collections[collection][id] = cloneMap(item)
	result := cloneMap(item)
	s.mu.Unlock()
	return result
}

func (s *Server) writeACMEExisting(w http.ResponseWriter, collection, id string) {
	s.mu.RLock()
	item := cloneMap(s.collections[collection][id])
	s.mu.RUnlock()
	if item == nil {
		writeError(w, http.StatusNotFound, "ACME resource was not found")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) deleteACMEItem(w http.ResponseWriter, collection, id string) bool {
	s.mu.Lock()
	_, ok := s.collections[collection][id]
	if ok {
		delete(s.collections[collection], id)
	}
	s.mu.Unlock()
	if !ok {
		writeError(w, http.StatusNotFound, "ACME resource was not found")
		return true
	}
	w.WriteHeader(http.StatusNoContent)
	return true
}

func (s *Server) handleApplicationResources(w http.ResponseWriter, r *http.Request, path string, body []byte) bool {
	if path == "/applications/resources" && r.Method == http.MethodGet {
		s.mu.RLock()
		items := make([]map[string]any, 0)
		for collection, values := range s.collections {
			if strings.HasPrefix(collection, "/applications/") && strings.HasSuffix(collection, "/resources") {
				for _, item := range values {
					items = append(items, cloneMap(item))
				}
			}
		}
		s.mu.RUnlock()
		writeJSON(w, http.StatusOK, map[string]any{"items": filterAndSort(items, r.URL.Query())})
		return true
	}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 3 || parts[0] != "applications" || parts[2] != "resources" {
		return false
	}
	if len(parts) > 4 || parts[1] == "" {
		return false
	}
	collection := "/applications/" + parts[1] + "/resources"
	if len(parts) == 3 {
		s.handleCollectionRoot(w, r, collection, body)
		return true
	}
	if parts[3] == "autoOrder" && r.Method == http.MethodGet {
		s.mu.RLock()
		ids := make([]any, 0, len(s.collections[collection]))
		for _, item := range s.collections[collection] {
			ids = append(ids, item["id"])
		}
		s.mu.RUnlock()
		writeJSON(w, http.StatusOK, map[string]any{"resourceOrder": ids})
		return true
	}
	s.handleCollectionItem(w, r, collection, parts[3], body)
	return true
}

func (s *Server) handleSingleton(w http.ResponseWriter, r *http.Request, path string, body []byte) bool {
	if _, ok := singletonDefaults[path]; !ok {
		return false
	}
	switch r.Method {
	case http.MethodGet:
		s.mu.RLock()
		item := cloneMap(s.singletons[path])
		s.mu.RUnlock()
		writeJSON(w, http.StatusOK, item)
	case http.MethodPut:
		item, err := decodeObject(body)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return true
		}
		s.mu.Lock()
		s.singletons[path] = cloneMap(item)
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, item)
	case http.MethodDelete:
		s.mu.Lock()
		s.singletons[path] = cloneMap(singletonDefaults[path])
		s.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Allow", "GET, PUT, DELETE")
		writeError(w, http.StatusMethodNotAllowed, "method is not allowed")
	}
	return true
}

func (s *Server) handleCollection(w http.ResponseWriter, r *http.Request, path string, body []byte) bool {
	for _, collection := range collectionPaths {
		if path == collection {
			s.handleCollectionRoot(w, r, collection, body)
			return true
		}
		prefix := collection + "/"
		if strings.HasPrefix(path, prefix) && !strings.Contains(strings.TrimPrefix(path, prefix), "/") {
			s.handleCollectionItem(w, r, collection, strings.TrimPrefix(path, prefix), body)
			return true
		}
	}
	return false
}

func (s *Server) handleCollectionRoot(w http.ResponseWriter, r *http.Request, collection string, body []byte) {
	switch r.Method {
	case http.MethodGet:
		s.mu.RLock()
		items := make([]map[string]any, 0, len(s.collections[collection]))
		for _, item := range s.collections[collection] {
			items = append(items, cloneMap(item))
		}
		s.mu.RUnlock()
		writeJSON(w, http.StatusOK, map[string]any{"items": filterAndSort(items, r.URL.Query())})
	case http.MethodPost:
		item, err := decodeObject(body)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if collection == "/certificates" {
			item["status"] = "VALID"
		}
		s.create(w, collection, item)
	default:
		w.Header().Set("Allow", "GET, POST")
		writeError(w, http.StatusMethodNotAllowed, "method is not allowed")
	}
}

func (s *Server) handleCollectionItem(w http.ResponseWriter, r *http.Request, collection, id string, body []byte) {
	switch r.Method {
	case http.MethodGet:
		s.writeExisting(w, collection, id)
	case http.MethodPut, http.MethodPatch:
		incoming, err := decodeObject(body)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		s.mu.Lock()
		existing := s.collections[collection][id]
		if existing == nil {
			s.mu.Unlock()
			writeError(w, http.StatusNotFound, "resource was not found")
			return
		}
		for key, value := range incoming {
			existing[key] = value
		}
		existing["id"] = idValue(collection, id)
		result := cloneMap(existing)
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, result)
	case http.MethodDelete:
		s.mu.Lock()
		_, ok := s.collections[collection][id]
		if ok {
			delete(s.collections[collection], id)
		}
		s.mu.Unlock()
		if !ok {
			writeError(w, http.StatusNotFound, "resource was not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Allow", "GET, PUT, PATCH, DELETE")
		writeError(w, http.StatusMethodNotAllowed, "method is not allowed")
	}
}

func (s *Server) create(w http.ResponseWriter, collection string, item map[string]any) {
	s.mu.Lock()
	s.nextID++
	id := strconv.FormatInt(s.nextID, 10)
	item["id"] = idValue(collection, id)
	if s.collections[collection] == nil {
		s.collections[collection] = make(map[string]map[string]any)
	}
	s.collections[collection][id] = cloneMap(item)
	result := cloneMap(item)
	s.mu.Unlock()
	writeJSON(w, http.StatusCreated, result)
}

func (s *Server) writeExisting(w http.ResponseWriter, collection, id string) {
	s.mu.RLock()
	item := cloneMap(s.collections[collection][id])
	s.mu.RUnlock()
	if item == nil {
		writeError(w, http.StatusNotFound, "resource was not found")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) resetLocked() {
	s.nextID = 100
	s.collections = make(map[string]map[string]map[string]any)
	for _, path := range collectionPaths {
		s.collections[path] = make(map[string]map[string]any)
	}
	s.collections["/httpsListeners"] = map[string]map[string]any{
		"1": {"id": float64(1), "name": "ADMIN", "keyPairId": float64(0), "useServerCipherSuiteOrder": false},
		"2": {"id": float64(2), "name": "AGENT", "keyPairId": float64(0), "useServerCipherSuiteOrder": false},
		"3": {"id": float64(3), "name": "ENGINE", "keyPairId": float64(0), "useServerCipherSuiteOrder": false},
		"4": {"id": float64(4), "name": "CONFIG QUERY", "keyPairId": float64(0), "useServerCipherSuiteOrder": false},
		"5": {"id": float64(5), "name": "SIDEBAND", "keyPairId": float64(0), "useServerCipherSuiteOrder": false},
	}
	s.singletons = make(map[string]map[string]any, len(singletonDefaults))
	for path, value := range singletonDefaults {
		s.singletons[path] = cloneMap(value)
	}
	if environment := s.singletons["/environment"]; environment != nil {
		environment["version"] = s.version
	}
}

func idValue(collection, id string) any {
	if collection == "/acme/servers" || collection == "/thirdPartyServices" {
		return id
	}
	n, _ := strconv.ParseFloat(id, 64)
	return n
}

func normalizeSeedPath(path string) string {
	return "/" + strings.Trim(path, "/")
}

func seedID(value any) string {
	switch value := value.(type) {
	case nil:
		return ""
	case string:
		return value
	case float64:
		return strconv.FormatInt(int64(value), 10)
	case json.Number:
		return value.String()
	default:
		return fmt.Sprint(value)
	}
}

func decodeObject(body []byte) (map[string]any, error) {
	if len(body) == 0 {
		return nil, fmt.Errorf("a JSON object request body is required")
	}
	var result map[string]any
	decoder := json.NewDecoder(strings.NewReader(string(body)))
	decoder.UseNumber()
	if err := decoder.Decode(&result); err != nil {
		return nil, fmt.Errorf("invalid JSON request body: %w", err)
	}
	if result == nil {
		return nil, fmt.Errorf("a JSON object request body is required")
	}
	return normalizeNumbers(result).(map[string]any), nil
}

func normalizeNumbers(value any) any {
	switch value := value.(type) {
	case json.Number:
		if number, err := value.Int64(); err == nil {
			return float64(number)
		}
		if number, err := value.Float64(); err == nil {
			return number
		}
		return value.String()
	case map[string]any:
		for key, child := range value {
			value[key] = normalizeNumbers(child)
		}
		return value
	case []any:
		for i, child := range value {
			value[i] = normalizeNumbers(child)
		}
		return value
	default:
		return value
	}
}

func filterAndSort(items []map[string]any, query url.Values) []map[string]any {
	result := make([]map[string]any, 0, len(items))
	name := query.Get("name")
	alias := query.Get("alias")
	filter := strings.ToLower(query.Get("filter"))
	for _, item := range items {
		if name != "" && fmt.Sprint(item["name"]) != name {
			continue
		}
		if alias != "" && fmt.Sprint(item["alias"]) != alias {
			continue
		}
		if filter != "" {
			candidate := strings.ToLower(fmt.Sprint(item["name"]) + " " + fmt.Sprint(item["alias"]))
			if !strings.Contains(candidate, filter) {
				continue
			}
		}
		result = append(result, item)
	}
	sort.Slice(result, func(i, j int) bool {
		left, _ := strconv.Atoi(fmt.Sprint(result[i]["id"]))
		right, _ := strconv.Atoi(fmt.Sprint(result[j]["id"]))
		return left < right
	})
	return result
}

func defaultDescriptors() map[string][]map[string]any {
	makeDescriptors := func(classes ...string) []map[string]any {
		items := make([]map[string]any, 0, len(classes))
		for _, className := range classes {
			items = append(items, map[string]any{
				"className": className, "configurationFields": []any{},
				"label": className, "type": className,
			})
		}
		return items
	}
	return map[string][]map[string]any{
		"/accessTokenValidators/descriptors": makeDescriptors(
			"com.pingidentity.pa.accesstokenvalidators.JwksEndpoint",
		),
		"/siteAuthenticators/descriptors": makeDescriptors(
			"com.pingidentity.pa.siteauthenticators.BasicAuthTargetSiteAuthenticator",
			"com.pingidentity.pa.siteauthenticators.MutualTlsSiteAuthenticator",
		),
		"/rules/descriptors": makeDescriptors(
			"com.pingidentity.pa.policy.CIDRPolicyInterceptor",
		),
		"/identityMappings/descriptors": makeDescriptors(
			"com.pingidentity.pa.identitymappings.HeaderIdentityMapping",
		),
		"/highAvailability/availabilityProfiles/descriptors": makeDescriptors(
			"com.pingidentity.pa.ha.availability.ondemand.OnDemandAvailabilityPlugin",
		),
		"/highAvailability/loadBalancingStrategies/descriptors": makeDescriptors(
			"com.pingidentity.pa.ha.lb.header.HeaderBasedLoadBalancingPlugin",
		),
		"/hsmProviders/descriptors": makeDescriptors(
			"com.pingidentity.pa.hsm.cloudhsm.plugin.AwsCloudHsmProvider",
			"com.pingidentity.pa.hsm.pkcs11.plugin.PKCS11HsmProvider",
		),
		"/applications/resources/responseGenerators/descriptors": {},
	}
}

func cloneMap(input map[string]any) map[string]any {
	if input == nil {
		return nil
	}
	return cloneValue(input)
}

func cloneValue[T any](input T) T {
	encoded, _ := json.Marshal(input)
	var result T
	_ = json.Unmarshal(encoded, &result)
	return result
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{"message": message})
}
