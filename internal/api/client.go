package api

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/cookiejar"
	"strconv"
	"time"

	"github.com/AvogadroSG1/unifi-cli/internal/config"
)

const (
	defaultTimeout    = 30 * time.Second
	maxRetries        = 2
	retryBaseDelay    = time.Second
	csrfHeaderName  = "X-Csrf-Token"
	contentTypeJSON = "application/json"
)

// Client is the UniFi API client that handles authentication, request routing,
// and response parsing for both V1 and V2 API endpoints.
type Client struct {
	httpClient *http.Client
	baseURL    string
	username   string
	password   string
	csrfToken  string
	isProxy    bool
	paths      *RequestBuilder
	verbose    bool
}

// NewClient creates a new UniFi API client from the given configuration.
func NewClient(cfg *config.Config) (*Client, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("creating cookie jar: %w", err)
	}

	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: !cfg.VerifySSL, //nolint:gosec // User-configurable for self-signed certs.
		},
	}

	timeout := defaultTimeout
	if cfg.Timeout > 0 {
		timeout = time.Duration(cfg.Timeout) * time.Second
	}

	httpClient := &http.Client{
		Jar:       jar,
		Transport: transport,
		Timeout:   timeout,
	}

	baseURL := "https://" + net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))

	return &Client{
		httpClient: httpClient,
		baseURL:    baseURL,
		username:   cfg.Username,
		password:   cfg.Password,
		verbose:    cfg.Verbose,
	}, nil
}

// NewClientForTest creates a Client with a pre-configured HTTP client.
// This is intended for use in tests with httptest.Server.
func NewClientForTest(httpClient *http.Client, baseURL, username, password string) *Client {
	return &Client{
		httpClient: httpClient,
		baseURL:    baseURL,
		username:   username,
		password:   password,
	}
}

// Connect authenticates and detects the controller type.
func (c *Client) Connect(ctx context.Context, controllerType ControllerType) error {
	// Determine if this is a UniFi OS (proxy) controller.
	isProxy, err := c.detectControllerType(ctx, controllerType)
	if err != nil {
		return err
	}

	c.isProxy = isProxy
	c.paths = NewRequestBuilder("default", isProxy)

	// Login.
	csrfToken, err := login(ctx, c.httpClient, c.baseURL, c.paths.LoginPath(), c.username, c.password)
	if err != nil {
		return err
	}

	c.csrfToken = csrfToken

	// Post-login verification if auto-detecting.
	if controllerType == ControllerTypeAuto {
		postIsProxy, postErr := detectPostLogin(ctx, c.httpClient, c.baseURL)
		if postErr == nil && postIsProxy != isProxy {
			c.logVerbose("Post-login detection changed proxy mode: %v → %v", isProxy, postIsProxy)
			c.isProxy = postIsProxy
			c.paths = NewRequestBuilder("default", postIsProxy)
		}
	}

	return nil
}

// ConnectWithSite authenticates and sets the working site.
func (c *Client) ConnectWithSite(ctx context.Context, controllerType ControllerType, site string) error {
	if err := c.Connect(ctx, controllerType); err != nil {
		return err
	}

	c.paths = NewRequestBuilder(site, c.isProxy)

	return nil
}

// Close logs out and cleans up resources.
func (c *Client) Close(ctx context.Context) {
	if c.paths != nil {
		_ = logout(ctx, c.httpClient, c.baseURL, c.paths.LogoutPath(), c.csrfToken) //nolint:errcheck // Best-effort logout on close.
	}
}

// Get performs a GET request against a V1 endpoint and returns parsed data.
func (c *Client) Get(ctx context.Context, v1Suffix string) (json.RawMessage, error) {
	return c.doV1(ctx, http.MethodGet, v1Suffix, nil)
}

// Post performs a POST request against a V1 endpoint.
func (c *Client) Post(ctx context.Context, v1Suffix string, payload any) (json.RawMessage, error) {
	return c.doV1(ctx, http.MethodPost, v1Suffix, payload)
}

// Put performs a PUT request against a V1 endpoint.
func (c *Client) Put(ctx context.Context, v1Suffix string, payload any) (json.RawMessage, error) {
	return c.doV1(ctx, http.MethodPut, v1Suffix, payload)
}

// Delete performs a DELETE request against a V1 endpoint.
func (c *Client) Delete(ctx context.Context, v1Suffix string) (json.RawMessage, error) {
	return c.doV1(ctx, http.MethodDelete, v1Suffix, nil)
}

// GetV2 performs a GET request against a V2 endpoint.
func (c *Client) GetV2(ctx context.Context, v2Suffix string) (json.RawMessage, error) {
	return c.doV2(ctx, http.MethodGet, v2Suffix, nil)
}

// PostV2 performs a POST request against a V2 endpoint.
func (c *Client) PostV2(ctx context.Context, v2Suffix string, payload any) (json.RawMessage, error) {
	return c.doV2(ctx, http.MethodPost, v2Suffix, payload)
}

// PutV2 performs a PUT request against a V2 endpoint.
func (c *Client) PutV2(ctx context.Context, v2Suffix string, payload any) (json.RawMessage, error) {
	return c.doV2(ctx, http.MethodPut, v2Suffix, payload)
}

// DeleteV2 performs a DELETE request against a V2 endpoint.
func (c *Client) DeleteV2(ctx context.Context, v2Suffix string) (json.RawMessage, error) {
	return c.doV2(ctx, http.MethodDelete, v2Suffix, nil)
}

func (c *Client) doV1(ctx context.Context, method, suffix string, payload any) (json.RawMessage, error) {
	path := c.paths.V1Path(suffix)

	body, err := c.doRequest(ctx, method, path, payload)
	if err != nil {
		return nil, err
	}

	return ParseV1Response(body)
}

func (c *Client) doV2(ctx context.Context, method, suffix string, payload any) (json.RawMessage, error) {
	path := c.paths.V2Path(suffix)

	body, err := c.doRequest(ctx, method, path, payload)
	if err != nil {
		return nil, err
	}

	return ParseV2Response(body)
}

func (c *Client) doRequest(ctx context.Context, method, path string, payload any) ([]byte, error) {
	var bodyReader io.Reader

	if payload != nil {
		jsonBytes, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("marshaling request body: %w", err)
		}

		bodyReader = bytes.NewReader(jsonBytes)
	}

	url := c.baseURL + path

	for attempt := range maxRetries + 1 {
		body, err := c.executeRequest(ctx, method, url, bodyReader, payload)
		if err == nil {
			return body, nil
		}

		// Retry on auth errors (session expired) — re-login and retry once.
		if isAuthError(err) && attempt == 0 {
			c.logVerbose("Session expired, re-authenticating...")

			reAuthErr := c.reAuthenticate(ctx)
			if reAuthErr != nil {
				return nil, reAuthErr
			}

			// Rebuild body reader for retry.
			if payload != nil {
				jsonBytes, marshalErr := json.Marshal(payload)
				if marshalErr != nil {
					return nil, fmt.Errorf("marshaling request body: %w", marshalErr)
				}

				bodyReader = bytes.NewReader(jsonBytes)
			}

			continue
		}

		// Retry on transient errors with backoff.
		if isTransientError(err) && attempt < maxRetries {
			delay := retryBaseDelay * time.Duration(1<<uint(attempt))
			c.logVerbose("Retrying in %v (attempt %d/%d): %v", delay, attempt+1, maxRetries, err)

			select {
			case <-time.After(delay):
				// Rebuild body reader for retry.
				if payload != nil {
					jsonBytes, marshalErr := json.Marshal(payload)
					if marshalErr != nil {
						return nil, fmt.Errorf("marshaling request body: %w", marshalErr)
					}

					bodyReader = bytes.NewReader(jsonBytes)
				}

				continue
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		return nil, err
	}

	return nil, fmt.Errorf("%s %s: %w", method, path, ErrMaxRetries)
}

func (c *Client) executeRequest(ctx context.Context, method, url string, body io.Reader, _ any) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Content-Type", contentTypeJSON)

	if c.csrfToken != "" {
		req.Header.Set(csrfHeaderName, c.csrfToken)
	}

	c.logVerbose("%s %s", method, url)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, &ConnectionError{
			Host:  c.baseURL,
			Cause: err,
		}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	c.logVerbose("← %d (%d bytes)", resp.StatusCode, len(respBody))

	// Update CSRF token if returned in response.
	if token := resp.Header.Get(csrfHeaderName); token != "" {
		c.csrfToken = token
	}

	if resp.StatusCode >= http.StatusBadRequest {
		return nil, &APIError{
			StatusCode: resp.StatusCode,
			Message:    string(respBody),
			Endpoint:   url,
		}
	}

	return respBody, nil
}

func (c *Client) reAuthenticate(ctx context.Context) error {
	csrfToken, err := login(ctx, c.httpClient, c.baseURL, c.paths.LoginPath(), c.username, c.password)
	if err != nil {
		return fmt.Errorf("re-authentication failed: %w", err)
	}

	c.csrfToken = csrfToken

	return nil
}

func (c *Client) detectControllerType(ctx context.Context, controllerType ControllerType) (bool, error) {
	switch controllerType {
	case ControllerTypeProxy:
		return true, nil
	case ControllerTypeDirect:
		return false, nil
	default:
		// Disable redirects temporarily for detection.
		originalRedirect := c.httpClient.CheckRedirect
		c.httpClient.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		}

		defer func() {
			c.httpClient.CheckRedirect = originalRedirect
		}()

		return detectPreLoginWithRetry(ctx, c.httpClient, c.baseURL, c.verbose)
	}
}

func (c *Client) logVerbose(format string, args ...any) {
	if c.verbose {
		log.Printf("[unifi] "+format, args...)
	}
}

func isAuthError(err error) bool {
	var apiErr *APIError
	if ok := errorAs(err, &apiErr); ok {
		return apiErr.StatusCode == http.StatusUnauthorized
	}

	return false
}

func isTransientError(err error) bool {
	var apiErr *APIError
	if ok := errorAs(err, &apiErr); ok {
		return apiErr.StatusCode >= http.StatusInternalServerError ||
			apiErr.StatusCode == http.StatusTooManyRequests
	}

	var connErr *ConnectionError

	return errorAs(err, &connErr)
}

// errorAs is a type-safe wrapper around errors.As to avoid
// lint issues with interface returns.
func errorAs[T error](err error, target *T) bool {
	if err == nil {
		return false
	}

	//nolint:errorlint // Using generic wrapper for type-safe errors.As
	for e := err; e != nil; {
		if t, ok := e.(T); ok {
			*target = t

			return true
		}

		u, ok := e.(interface{ Unwrap() error })
		if !ok {
			return false
		}

		e = u.Unwrap()
	}

	return false
}
