package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

type response struct {
	Service string `json:"service"`
	Status  string `json:"status,omitempty"`
	Method  string `json:"method,omitempty"`
	Path    string `json:"path,omitempty"`
	Message string `json:"message,omitempty"`
	Body    string `json:"body,omitempty"`
}

func main() {
	kind := strings.ToLower(os.Getenv("SERVICE_KIND"))
	if kind != "api" && kind != "web" {
		log.Fatalf("SERVICE_KIND must be api or web, got %q", kind)
	}

	port := os.Getenv("PORT")
	if port == "" {
		if kind == "api" {
			port = "8081"
		} else {
			port = "8082"
		}
	}

	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, response{Service: kind, Status: "ok"})
	})

	if kind == "api" {
		http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/v1/hello"):
				writeJSON(w, http.StatusOK, response{Service: "api", Method: r.Method, Path: r.URL.Path, Message: "hello from the demo API"})
			case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/v1/echo"):
				body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
				if err != nil {
					http.Error(w, "request body too large or unreadable", http.StatusBadRequest)
					return
				}
				writeJSON(w, http.StatusOK, response{Service: "api", Method: r.Method, Path: r.URL.Path, Body: string(body)})
			default:
				writeJSON(w, http.StatusNotFound, response{Service: "api", Method: r.Method, Path: r.URL.Path, Message: "try GET /api/v1/hello or POST /api/v1/echo"})
			}
		})
	} else {
		http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/debug") {
				renderAuthDebug(w, r)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = fmt.Fprintf(w, "<!doctype html><html><head><title>PingAccess demo web</title></head><body><h1>Demo web service</h1><p>Served by the local web backend.</p><p>Request path: %s</p></body></html>", htmlEscape(r.URL.Path))
		})
	}

	server := &http.Server{Addr: ":" + port, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("starting %s demo backend on :%s", kind, port)
	log.Fatal(server.ListenAndServe())
}

// renderAuthDebug is intentionally a local-demo diagnostic. PingAccess may
// terminate OIDC and forward claims as headers rather than forwarding the raw
// ID/access token. We decode any JWT found in an inbound header, but never
// render the raw token value.
func renderAuthDebug(w http.ResponseWriter, r *http.Request) {
	type headerValue struct{ Name, Value string }
	headers := make([]headerValue, 0)
	var tokens []string
	for name, values := range r.Header {
		for _, value := range values {
			if payload, ok := decodeJWTPayload(value); ok {
				tokens = append(tokens, fmt.Sprintf("%s: %s", name, payload))
			}
			display := value
			if strings.EqualFold(name, "Authorization") || strings.EqualFold(name, "Cookie") {
				display = "<redacted>"
			} else if _, ok := decodeJWTPayload(value); ok {
				display = "<redacted JWT; decoded payload shown above>"
			}
			headers = append(headers, headerValue{name, display})
		}
	}
	sort.Slice(headers, func(i, j int) bool { return strings.ToLower(headers[i].Name) < strings.ToLower(headers[j].Name) })
	sort.Strings(tokens)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprint(w, "<!doctype html><html><head><title>PingAccess auth diagnostics</title></head><body><h1>PingAccess authentication diagnostics</h1><p>This local-demo page shows inbound headers and decoded JWT payloads. Raw credentials and tokens are never displayed.</p>")
	_, _ = fmt.Fprint(w, "<h2>Decoded JWT payloads</h2>")
	if len(tokens) == 0 {
		_, _ = fmt.Fprint(w, "<p>No JWT was forwarded to the backend. PingAccess commonly terminates OIDC and exposes session claims through headers instead of forwarding the original token.</p>")
	} else {
		_, _ = fmt.Fprint(w, "<ul>")
		for _, token := range tokens {
			parts := strings.SplitN(token, ": ", 2)
			_, _ = fmt.Fprintf(w, "<li><strong>%s</strong><pre>%s</pre></li>", htmlEscape(parts[0]), htmlEscape(parts[1]))
		}
		_, _ = fmt.Fprint(w, "</ul>")
	}
	_, _ = fmt.Fprint(w, "<h2>Inbound headers</h2><table><tr><th>Header</th><th>Value</th></tr>")
	for _, header := range headers {
		_, _ = fmt.Fprintf(w, "<tr><td>%s</td><td>%s</td></tr>", htmlEscape(header.Name), htmlEscape(header.Value))
	}
	_, _ = fmt.Fprint(w, "</table></body></html>")
}

func decodeJWTPayload(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(strings.ToLower(value), "bearer ") {
		value = strings.TrimSpace(value[len("Bearer "):])
	}
	parts := strings.Split(value, ".")
	if len(parts) != 3 {
		return "", false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || !json.Valid(payload) {
		return "", false
	}
	var decoded any
	if err := json.Unmarshal(payload, &decoded); err != nil {
		return "", false
	}
	redactTokenClaims(decoded)
	pretty, err := json.MarshalIndent(decoded, "", "  ")
	if err != nil {
		return "", false
	}
	return string(pretty), true
}

func redactTokenClaims(value any) {
	switch current := value.(type) {
	case map[string]any:
		for key, nested := range current {
			if strings.EqualFold(key, "access_token") || strings.EqualFold(key, "id_token") {
				if nested != nil {
					current[key] = "<redacted token>"
				}
				continue
			}
			redactTokenClaims(nested)
		}
	case []any:
		for _, nested := range current {
			redactTokenClaims(nested)
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, value response) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func htmlEscape(value string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;", "'", "&#39;").Replace(value)
}
