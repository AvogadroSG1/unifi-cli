package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDetectPreLogin_ProxyReturns200(t *testing.T) {
	t.Parallel()

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	client := server.Client()
	// Disable redirects for detection.
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}

	isProxy, err := detectPreLogin(context.Background(), client, server.URL)
	require.NoError(t, err)
	assert.True(t, isProxy, "200 from base URL should indicate UniFi OS (proxy)")
}

func TestDetectPreLogin_StandaloneRedirects(t *testing.T) {
	t.Parallel()

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/manage", http.StatusFound)
	}))
	t.Cleanup(server.Close)

	client := server.Client()
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}

	isProxy, err := detectPreLogin(context.Background(), client, server.URL)
	require.NoError(t, err)
	assert.False(t, isProxy, "302 redirect should indicate standalone (direct)")
}

func TestDetectPostLogin_BothSucceed_PreferDirect(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /proxy/network/api/self/sites", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /api/self/sites", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	server := httptest.NewTLSServer(mux)
	t.Cleanup(server.Close)

	isProxy, err := detectPostLogin(context.Background(), server.Client(), server.URL)
	require.NoError(t, err)
	assert.False(t, isProxy, "FR-012: when both endpoints succeed, prefer direct")
}

func TestDetectPreLoginWithRetry_SucceedsOnSecondAttempt(t *testing.T) {
	t.Parallel()

	var attempts atomic.Int32

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n := attempts.Add(1)
		if n == 1 {
			// First attempt: simulate connection error by closing.
			hj, ok := w.(http.Hijacker)
			if ok {
				conn, _, _ := hj.Hijack()
				conn.Close()

				return
			}
		}
		// Second attempt: success with 200 (proxy/UniFi OS).
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	client := server.Client()
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}

	isProxy, err := detectPreLoginWithRetry(context.Background(), client, server.URL, true)
	require.NoError(t, err)
	assert.True(t, isProxy, "should succeed on second attempt and detect proxy")
	assert.GreaterOrEqual(t, int(attempts.Load()), 2, "should have attempted at least twice")
}

func TestDetectPreLoginWithRetry_AllAttemptsFail(t *testing.T) {
	t.Parallel()

	var attempts atomic.Int32

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		// Every attempt: simulate connection error.
		hj, ok := w.(http.Hijacker)
		if ok {
			conn, _, _ := hj.Hijack()
			conn.Close()

			return
		}
		// Fallback if hijack not supported.
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)

	client := server.Client()
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}

	_, err := detectPreLoginWithRetry(context.Background(), client, server.URL, false)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "detection failed after")
	assert.Equal(t, int32(3), attempts.Load(), "should have attempted exactly 3 times")
}

func TestDetectPreLoginWithRetry_ContextCancelled(t *testing.T) {
	t.Parallel()

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hj, ok := w.(http.Hijacker)
		if ok {
			conn, _, _ := hj.Hijack()
			conn.Close()

			return
		}
	}))
	t.Cleanup(server.Close)

	client := server.Client()
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately.

	_, err := detectPreLoginWithRetry(ctx, client, server.URL, false)
	require.Error(t, err)
	assert.ErrorIs(t, err, context.Canceled)
}

func TestDetectPostLogin_OnlyProxySucceeds(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /proxy/network/api/self/sites", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /api/self/sites", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	server := httptest.NewTLSServer(mux)
	t.Cleanup(server.Close)

	isProxy, err := detectPostLogin(context.Background(), server.Client(), server.URL)
	require.NoError(t, err)
	assert.True(t, isProxy, "only proxy succeeded → isProxy=true")
}

func TestDetectPostLogin_OnlyDirectSucceeds(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /proxy/network/api/self/sites", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	mux.HandleFunc("GET /api/self/sites", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	server := httptest.NewTLSServer(mux)
	t.Cleanup(server.Close)

	isProxy, err := detectPostLogin(context.Background(), server.Client(), server.URL)
	require.NoError(t, err)
	assert.False(t, isProxy, "only direct succeeded → isProxy=false")
}

func TestDetectPostLogin_NeitherSucceeds(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /proxy/network/api/self/sites", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	mux.HandleFunc("GET /api/self/sites", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	server := httptest.NewTLSServer(mux)
	t.Cleanup(server.Close)

	_, err := detectPostLogin(context.Background(), server.Client(), server.URL)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "neither proxy nor direct")
}
