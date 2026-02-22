package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// loginPayload is the JSON body for UniFi login.
type loginPayload struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// login authenticates against the UniFi controller and stores session cookies.
// Returns the CSRF token (if present) for UniFi OS controllers.
func login(ctx context.Context, httpClient *http.Client, baseURL, loginPath, username, password string) (string, error) {
	payload := loginPayload{
		Username: username,
		Password: password,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshaling login payload: %w", err)
	}

	url := baseURL + loginPath

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("creating login request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", &ConnectionError{
			Host:  baseURL,
			Cause: err,
		}
	}
	defer resp.Body.Close()

	// Read response body for error details.
	respBody, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return "", fmt.Errorf("reading login response: %w", readErr)
	}

	if resp.StatusCode != http.StatusOK {
		msg := string(respBody)
		if msg == "" {
			msg = resp.Status
		}

		return "", &AuthError{
			Message: msg,
		}
	}

	// Extract CSRF token from response headers (UniFi OS).
	csrfToken := resp.Header.Get("X-Csrf-Token")

	return csrfToken, nil
}

// logout ends the session on the UniFi controller.
func logout(ctx context.Context, httpClient *http.Client, baseURL, logoutPath, csrfToken string) error {
	url := baseURL + logoutPath

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, http.NoBody)
	if err != nil {
		return fmt.Errorf("creating logout request: %w", err)
	}

	if csrfToken != "" {
		req.Header.Set("X-Csrf-Token", csrfToken)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("logout request: %w", err)
	}
	defer resp.Body.Close()

	return nil
}
