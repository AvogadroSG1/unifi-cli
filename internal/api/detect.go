package api

import (
	"context"
	"fmt"
	"net/http"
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
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL, nil)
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

	return false, fmt.Errorf("post-login detection: neither proxy nor direct endpoint responded")
}

// probeEndpoint checks if an endpoint returns a successful response.
func probeEndpoint(ctx context.Context, httpClient *http.Client, url string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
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
