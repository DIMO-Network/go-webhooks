package webhooks

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultBaseURL is the production endpoint of the Vehicle Triggers API.
const DefaultBaseURL = "https://vehicle-triggers-api.dimo.zone"

// userAgent is sent with every request.
const userAgent = "dimo-go-webhooks/0.1"

// Client is a client for the DIMO Vehicle Triggers API.
// Use NewClient to construct one.
type Client struct {
	baseURL      string
	httpClient   *http.Client
	developerJWT string
	userAgent    string
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL overrides the API base URL. Trailing slashes are trimmed.
func WithBaseURL(u string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(u, "/") }
}

// WithHTTPClient overrides the underlying *http.Client.
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) { c.httpClient = h }
}

// WithDeveloperJWT sets the Developer JWT used for Bearer authentication.
func WithDeveloperJWT(jwt string) Option {
	return func(c *Client) { c.developerJWT = jwt }
}

// WithUserAgent overrides the User-Agent header.
func WithUserAgent(ua string) Option {
	return func(c *Client) { c.userAgent = ua }
}

// NewClient constructs a Client. The Developer JWT is required for all API
// calls; set it with WithDeveloperJWT or update it later via SetDeveloperJWT.
func NewClient(opts ...Option) *Client {
	c := &Client{
		baseURL:    DefaultBaseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		userAgent:  userAgent,
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// SetDeveloperJWT updates the Developer JWT. Safe to call between requests,
// not safe to call concurrently with in-flight requests.
func (c *Client) SetDeveloperJWT(jwt string) { c.developerJWT = jwt }

// do performs an HTTP request, marshals body as JSON if non-nil, and decodes
// the response into out if non-nil. Non-2xx responses return *APIError.
func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	var reqBody io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("webhooks: marshal request: %w", err)
		}
		reqBody = bytes.NewReader(buf)
	}

	url := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		return fmt.Errorf("webhooks: new request: %w", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if c.developerJWT != "" {
		req.Header.Set("Authorization", "Bearer "+c.developerJWT)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("webhooks: %s %s: %w", method, url, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("webhooks: read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &APIError{
			StatusCode: resp.StatusCode,
			Status:     resp.Status,
			Method:     method,
			URL:        url,
			Body:       respBody,
		}
	}

	if out == nil || len(respBody) == 0 {
		return nil
	}
	if err := json.Unmarshal(respBody, out); err != nil {
		return fmt.Errorf("webhooks: decode response: %w", err)
	}
	return nil
}
