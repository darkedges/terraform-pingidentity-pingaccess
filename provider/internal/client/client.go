package client

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
)

// Config contains the PingAccess Admin API connection settings.
type Config struct {
	BaseURL            string
	ContextPath        string
	Username           string
	Password           string
	InsecureSkipVerify bool
}

// Client is a deliberately small PingAccess 9.1 Admin API client. Terraform
// resources own their API models; this keeps the provider schema stable even
// when a generated client changes shape between PingAccess releases.
type Client struct {
	baseURL  *url.URL
	username string
	password string
	http     *http.Client
}

type Version struct {
	Version string `json:"version"`
}

// APIError describes a non-2xx response from PingAccess.
type APIError struct {
	Method     string
	URL        string
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	if e.Body == "" {
		return fmt.Sprintf("PingAccess %s %s returned HTTP %d", e.Method, e.URL, e.StatusCode)
	}
	return fmt.Sprintf("PingAccess %s %s returned HTTP %d: %s", e.Method, e.URL, e.StatusCode, e.Body)
}

func New(config Config) (*Client, error) {
	base, err := url.Parse(strings.TrimSpace(config.BaseURL))
	if err != nil {
		return nil, fmt.Errorf("parse base_url: %w", err)
	}
	if base.Scheme != "http" && base.Scheme != "https" {
		return nil, fmt.Errorf("base_url must use http or https")
	}
	if base.Host == "" {
		return nil, fmt.Errorf("base_url must include a host")
	}
	contextPath := "/" + strings.Trim(config.ContextPath, "/")
	base.Path = path.Join(strings.TrimSuffix(base.Path, "/"), contextPath) + "/"
	base.RawQuery = ""
	base.Fragment = ""

	transport := http.DefaultTransport.(*http.Transport).Clone()
	if config.InsecureSkipVerify {
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} // #nosec G402 -- explicitly configured by the user.
	}
	return &Client{
		baseURL:  base,
		username: config.Username,
		password: config.Password,
		http:     &http.Client{Transport: transport},
	}, nil
}

func (c *Client) Version(ctx context.Context) (Version, error) {
	var result Version
	err := c.Do(ctx, http.MethodGet, "version", nil, &result)
	return result, err
}

func (c *Client) Create(ctx context.Context, collection string, body, result any) error {
	return c.Do(ctx, http.MethodPost, collection, body, result)
}

func (c *Client) Read(ctx context.Context, collection, id string, result any) error {
	return c.Do(ctx, http.MethodGet, path.Join(collection, url.PathEscape(id)), nil, result)
}

func (c *Client) Update(ctx context.Context, collection, id string, body, result any) error {
	return c.Do(ctx, http.MethodPut, path.Join(collection, url.PathEscape(id)), body, result)
}

func (c *Client) Delete(ctx context.Context, collection, id string) error {
	return c.Do(ctx, http.MethodDelete, path.Join(collection, url.PathEscape(id)), nil, nil)
}

func (c *Client) Do(ctx context.Context, method, relativePath string, body, result any) error {
	reference, err := url.Parse(strings.TrimLeft(relativePath, "/"))
	if err != nil {
		return fmt.Errorf("parse relative API path: %w", err)
	}
	if reference.IsAbs() || reference.Host != "" || reference.User != nil || reference.RawQuery != "" || reference.Fragment != "" {
		return fmt.Errorf("API path must be relative to the configured PingAccess context")
	}
	for _, segment := range strings.Split(reference.EscapedPath(), "/") {
		decoded, err := url.PathUnescape(segment)
		if err != nil || decoded == "." || decoded == ".." {
			return fmt.Errorf("API path must not contain dot segments")
		}
	}
	endpoint := c.baseURL.ResolveReference(reference)
	if endpoint.Scheme != c.baseURL.Scheme || endpoint.Host != c.baseURL.Host || !strings.HasPrefix(endpoint.Path, c.baseURL.Path) {
		return fmt.Errorf("API path escaped the configured PingAccess context")
	}
	var requestBody io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode request body: %w", err)
		}
		requestBody = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint.String(), requestBody)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Xsrf-Header", "PingAccess")
	if c.username != "" || c.password != "" {
		req.SetBasicAuth(c.username, c.password)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("send %s request: %w", method, err)
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &APIError{Method: method, URL: endpoint.String(), StatusCode: resp.StatusCode, Body: strings.TrimSpace(string(payload))}
	}
	if result == nil || len(bytes.TrimSpace(payload)) == 0 {
		return nil
	}
	if err := json.Unmarshal(payload, result); err != nil {
		return fmt.Errorf("decode %s response: %w", method, err)
	}
	return nil
}

func IsNotFound(err error) bool {
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	if apiErr.StatusCode == http.StatusNotFound {
		return true
	}
	// PingAccess uses HTTP 422 for some missing collection members (notably
	// shared secrets), with a body such as "does not exist" or "not found".
	if apiErr.StatusCode == http.StatusUnprocessableEntity {
		body := strings.ToLower(apiErr.Body)
		return strings.Contains(body, "does not exist") || strings.Contains(body, "not found")
	}
	return false
}
