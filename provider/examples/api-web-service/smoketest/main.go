package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

type apiResponse struct {
	Service string `json:"service"`
	Method  string `json:"method"`
	Path    string `json:"path"`
	Message string `json:"message"`
	Body    string `json:"body"`
}

func main() {
	originArg := flag.String("origin", "https://localhost", "PingAccess engine origin, for example https://localhost")
	prefixArg := flag.String("prefix", "pa-demo", "Terraform application_prefix used for the demo applications")
	flag.Parse()

	origin, err := parseOrigin(*originArg)
	if err != nil {
		fail("invalid engine origin: %v", err)
	}
	prefixPattern := regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9-]{1,24}$`)
	if !prefixPattern.MatchString(*prefixArg) {
		fail("invalid application prefix %q", *prefixArg)
	}

	// The example targets a local development instance that commonly uses a
	// self-signed certificate. Do not use this smoke test for production hosts.
	transport := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 10 * time.Second}

	apiRoot := "/" + *prefixArg + "-api"
	webRoot := "/" + *prefixArg + "-web"

	checks := []struct {
		name string
		run  func() error
	}{
		{
			name: "API hello",
			run: func() error {
				var result apiResponse
				if err := requestJSON(client, origin, "api.example.test", http.MethodGet, apiRoot+"/v1/hello", nil, &result); err != nil {
					return err
				}
				if result.Service != "api" || result.Method != http.MethodGet || result.Path != apiRoot+"/v1/hello" || result.Message != "hello from the demo API" {
					return fmt.Errorf("unexpected response: %+v", result)
				}
				return nil
			},
		},
		{
			name: "API JSON echo",
			run: func() error {
				payload := []byte(`{"hello":"world"}`)
				var result apiResponse
				if err := requestJSON(client, origin, "api.example.test", http.MethodPost, apiRoot+"/v1/echo", payload, &result); err != nil {
					return err
				}
				if result.Service != "api" || result.Method != http.MethodPost || result.Path != apiRoot+"/v1/echo" || result.Body != string(payload) {
					return fmt.Errorf("unexpected response: %+v", result)
				}
				return nil
			},
		},
		{
			name: "web page",
			run: func() error {
				body, err := request(client, origin, "web.example.test", http.MethodGet, webRoot+"/", nil)
				if err != nil {
					return err
				}
				content := string(body)
				if !strings.Contains(content, "<h1>Demo web service</h1>") || !strings.Contains(content, "Request path: "+webRoot+"/") {
					return fmt.Errorf("unexpected response body: %s", content)
				}
				return nil
			},
		},
	}

	failed := 0
	for _, check := range checks {
		if err := check.run(); err != nil {
			fmt.Fprintf(os.Stderr, "[FAIL] %s: %v\n", check.name, err)
			failed++
			continue
		}
		fmt.Printf("[PASS] %s\n", check.name)
	}
	if failed > 0 {
		os.Exit(1)
	}
}

func parseOrigin(value string) (*url.URL, error) {
	origin, err := url.Parse(value)
	if err != nil {
		return nil, err
	}
	if (origin.Scheme != "http" && origin.Scheme != "https") || origin.Host == "" || origin.RawQuery != "" || origin.Fragment != "" {
		return nil, fmt.Errorf("expected an http(s) origin without query or fragment, got %q", value)
	}
	origin.Path = strings.TrimRight(origin.Path, "/")
	return origin, nil
}

func requestJSON(client *http.Client, origin *url.URL, host, method, requestPath string, payload []byte, destination *apiResponse) error {
	body, err := request(client, origin, host, method, requestPath, payload)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, destination); err != nil {
		return fmt.Errorf("decode JSON response: %w; body=%s", err, body)
	}
	return nil
}

func request(client *http.Client, origin *url.URL, host, method, requestPath string, payload []byte) ([]byte, error) {
	target := *origin
	target.Path = strings.TrimRight(origin.Path, "/") + requestPath
	var body io.Reader
	if payload != nil {
		body = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, target.String(), body)
	if err != nil {
		return nil, err
	}
	req.Host = host
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s returned HTTP %d: %s", target.String(), resp.StatusCode, strings.TrimSpace(string(responseBody)))
	}
	return responseBody, nil
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(2)
}
