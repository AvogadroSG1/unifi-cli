package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestServer creates an httptest server that simulates a UniFi controller.
func newTestServer(t *testing.T, handler http.Handler) *httptest.Server {
	t.Helper()

	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)

	return server
}

func TestClient_ConnectAndGet_Standalone(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()

	// Pre-login detection: standalone controller redirects.
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/manage", http.StatusFound)

			return
		}

		w.WriteHeader(http.StatusNotFound)
	})

	// Login endpoint.
	mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	// Post-login detection: direct endpoint works.
	mux.HandleFunc("GET /api/self/sites", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]string{{"name": "default"}},
		})
	})

	// Post-login detection: proxy endpoint fails.
	mux.HandleFunc("GET /proxy/network/api/self/sites", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	// System info endpoint.
	mux.HandleFunc("GET /api/s/default/stat/sysinfo", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{
					"version":  "7.5.187",
					"hostname": "unifi",
					"uptime":   12345,
				},
			},
		})
	})

	// Logout.
	mux.HandleFunc("POST /api/logout", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	server := newTestServer(t, mux)

	// Create client using test server's HTTP client (handles TLS).
	client := &Client{
		httpClient: server.Client(),
		baseURL:    server.URL,
		username:   "admin",
		password:   "admin",
	}

	ctx := context.Background()

	// Use Direct mode to skip pre-login detection redirect handling in tests.
	err := client.ConnectWithSite(ctx, ControllerTypeDirect, "default")
	require.NoError(t, err)

	defer client.Close(ctx)

	data, err := client.Get(ctx, "stat/sysinfo")
	require.NoError(t, err)

	var infos []map[string]any
	require.NoError(t, json.Unmarshal(data, &infos))
	require.Len(t, infos, 1)
	assert.Equal(t, "7.5.187", infos[0]["version"])
}

func TestClient_ConnectAndGet_Proxy(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()

	// Login endpoint for UniFi OS.
	mux.HandleFunc("POST /api/auth/login", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Csrf-Token", "test-csrf-token")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	// System info via proxy path.
	mux.HandleFunc("GET /proxy/network/api/s/default/stat/sysinfo", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{
					"version":  "8.0.28",
					"hostname": "udm-pro",
					"uptime":   99999,
				},
			},
		})
	})

	// Logout.
	mux.HandleFunc("POST /api/auth/logout", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	server := newTestServer(t, mux)

	client := &Client{
		httpClient: server.Client(),
		baseURL:    server.URL,
		username:   "admin",
		password:   "admin",
	}

	ctx := context.Background()

	err := client.ConnectWithSite(ctx, ControllerTypeProxy, "default")
	require.NoError(t, err)

	defer client.Close(ctx)

	data, err := client.Get(ctx, "stat/sysinfo")
	require.NoError(t, err)

	var infos []map[string]any
	require.NoError(t, json.Unmarshal(data, &infos))
	require.Len(t, infos, 1)
	assert.Equal(t, "8.0.28", infos[0]["version"])
}

func TestClient_AuthError(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"meta":{"rc":"error","msg":"Invalid credentials"}}`))
	})

	server := newTestServer(t, mux)

	client := &Client{
		httpClient: server.Client(),
		baseURL:    server.URL,
		username:   "admin",
		password:   "wrong",
	}

	err := client.Connect(context.Background(), ControllerTypeDirect)

	require.Error(t, err)

	var authErr *AuthError
	assert.True(t, errorAs(err, &authErr))
}

func TestParseControllerType(t *testing.T) {
	t.Parallel()

	assert.Equal(t, ControllerTypeAuto, ParseControllerType("auto"))
	assert.Equal(t, ControllerTypeAuto, ParseControllerType(""))
	assert.Equal(t, ControllerTypeAuto, ParseControllerType("unknown"))
	assert.Equal(t, ControllerTypeProxy, ParseControllerType("proxy"))
	assert.Equal(t, ControllerTypeDirect, ParseControllerType("direct"))
}

func TestClient_V2Endpoint(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	})

	mux.HandleFunc("GET /v2/api/site/default/firewall-policies", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"_id":"abc","name":"test-policy"}]`))
	})

	mux.HandleFunc("POST /api/logout", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	server := newTestServer(t, mux)

	client := &Client{
		httpClient: server.Client(),
		baseURL:    server.URL,
		username:   "admin",
		password:   "admin",
	}

	ctx := context.Background()
	require.NoError(t, client.ConnectWithSite(ctx, ControllerTypeDirect, "default"))

	defer client.Close(ctx)

	data, err := client.GetV2(ctx, "firewall-policies")
	require.NoError(t, err)

	var policies []map[string]any
	require.NoError(t, json.Unmarshal(data, &policies))
	require.Len(t, policies, 1)
	assert.Equal(t, "test-policy", policies[0]["name"])
}
