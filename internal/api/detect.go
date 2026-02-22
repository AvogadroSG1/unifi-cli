package api

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"
)

const (
	detectMaxAttempts = 3
	detectBaseDelay   = time.Second
)

// ControllerType represents the detected UniFi controller type.
type ControllerType int

const (
	// ControllerTypeAuto means auto-detect (default).
	ControllerTypeAuto ControllerType = iota
	// ControllerTypeProxy means UniFi OS (Dream Machine, etc.) with /proxy/network prefix.
	ControllerTypeProxy
	// ControllerTypeDirect means standalone controller without prefix.
	ControllerTypeDirect
)

// ParseControllerType parses a controller type string.
func ParseControllerType(s string) ControllerType {
	switch s {
	case "proxy":
		return ControllerTypeProxy
	case "direct":
		return ControllerTypeDirect
	default:
		return ControllerTypeAuto
	}
}

// detectPreLogin probes the base URL without credentials to determine
// if this is a UniFi OS controller (returns 200) or standalone (redirects).
func detectPreLogin(ctx context.Context, httpClient *http.Client, baseURL string) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL, http.NoBody)
	if err != nil {
		return false, fmt.Errorf("creating detection request: %w", err)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return false, &ConnectionError{
			Host:  baseURL,
			Cause: err,
		}
	}
	defer resp.Body.Close()

	// UniFi OS returns 200 at base URL.
	// Standalone controllers redirect (301/302/307/308).
	isUniFiOS := resp.StatusCode == http.StatusOK

	return isUniFiOS, nil
}

// detectPreLoginWithRetry wraps detectPreLogin with exponential backoff.
// Matches the Python MCP behavior: 3 attempts with delays of 1s, 2s, 4s.
func detectPreLoginWithRetry(ctx context.Context, httpClient *http.Client, baseURL string, verbose bool) (bool, error) {
	var lastErr error

	for attempt := range detectMaxAttempts {
		if err := ctx.Err(); err != nil {
			return false, err
		}

		isProxy, err := detectPreLogin(ctx, httpClient, baseURL)
		if err == nil {
			return isProxy, nil
		}

		lastErr = err

		if attempt < detectMaxAttempts-1 {
			delay := detectBaseDelay * time.Duration(1<<uint(attempt))
			if verbose {
				log.Printf("[unifi] Detection attempt %d/%d failed, retrying in %v: %v",
					attempt+1, detectMaxAttempts, delay, err)
			}

			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return false, ctx.Err()
			}
		}
	}

	return false, fmt.Errorf("detection failed after %d attempts: %w", detectMaxAttempts, lastErr)
}

// detectPostLogin verifies the controller type after successful authentication
// by probing both proxy and direct API endpoints.
func detectPostLogin(ctx context.Context, httpClient *http.Client, baseURL string) (bool, error) {
	proxyURL := baseURL + "/proxy/network/api/self/sites"
	directURL := baseURL + "/api/self/sites"

	proxyCh := make(chan bool, 1)
	directCh := make(chan bool, 1)

	// Probe both endpoints concurrently.
	go func() {
		proxyCh <- probeEndpoint(ctx, httpClient, proxyURL)
	}()
	go func() {
		directCh <- probeEndpoint(ctx, httpClient, directURL)
	}()

	proxyOK := <-proxyCh
	directOK := <-directCh

	// If both succeed, prefer direct (FR-012 rule from Python implementation).
	if proxyOK && directOK {
		return false, nil
	}

	if proxyOK {
		return true, nil
	}

	if directOK {
		return false, nil
	}

	return false, errors.New("post-login detection: neither proxy nor direct endpoint responded")
}

// probeEndpoint checks if an endpoint returns a successful response.
func probeEndpoint(ctx context.Context, httpClient *http.Client, url string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return false
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}
