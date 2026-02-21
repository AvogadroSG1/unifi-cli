package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLogin_Standalone_Success(t *testing.T) {
	t.Parallel()

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	t.Cleanup(server.Close)

	csrfToken, err := login(context.Background(), server.Client(), server.URL, "/api/login", "admin", "admin")
	require.NoError(t, err)
	assert.Empty(t, csrfToken, "standalone login should return empty CSRF token")
}

func TestLogin_UniFiOS_ReturnsCSRF(t *testing.T) {
	t.Parallel()

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Csrf-Token", "test-csrf-abc123")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	t.Cleanup(server.Close)

	csrfToken, err := login(context.Background(), server.Client(), server.URL, "/api/auth/login", "admin", "admin")
	require.NoError(t, err)
	assert.Equal(t, "test-csrf-abc123", csrfToken, "UniFi OS login should return CSRF token")
}

func TestLogin_FailedAuth_Returns401(t *testing.T) {
	t.Parallel()

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"meta":{"rc":"error","msg":"Invalid credentials"}}`))
	}))
	t.Cleanup(server.Close)

	_, err := login(context.Background(), server.Client(), server.URL, "/api/login", "admin", "wrong")
	require.Error(t, err)

	var authErr *AuthError
	assert.True(t, errorAs(err, &authErr), "should return AuthError")
}
