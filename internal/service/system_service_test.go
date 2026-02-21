package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
)

// setupTestClient creates a test server and connected api.Client for service tests.
func setupTestClient(t *testing.T, mux *http.ServeMux) (*api.Client, context.Context) {
	t.Helper()

	// Add login/logout handlers.
	mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	})
	mux.HandleFunc("POST /api/logout", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	server := httptest.NewTLSServer(mux)
	t.Cleanup(server.Close)

	client := api.NewClientForTest(server.Client(), server.URL, "admin", "admin")

	ctx := context.Background()

	err := client.ConnectWithSite(ctx, api.ControllerTypeDirect, "default")
	require.NoError(t, err)

	t.Cleanup(func() { client.Close(ctx) })

	return client, ctx
}

func TestSystemService_GetSystemInfo(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/stat/sysinfo", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{
					"version":          "7.5.187",
					"hostname":         "unifi-controller",
					"name":             "My Controller",
					"uptime":           90061,
					"ip_addrs":         []string{"192.168.1.1"},
					"update_available": false,
				},
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewSystemService(client)

	info, err := svc.GetSystemInfo(ctx)
	require.NoError(t, err)

	assert.Equal(t, "7.5.187", info.Version)
	assert.Equal(t, "unifi-controller", info.Hostname)
	assert.Equal(t, "192.168.1.1", info.IPAddr)
	assert.Equal(t, "1d 1h 1m", info.UptimeDisplay)
}

func TestSystemService_GetNetworkHealth(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/stat/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{
					"subsystem":        "wan",
					"status":           "ok",
					"num_user":         15,
					"num_ap":           3,
					"num_adopted":      3,
					"num_disconnected": 0,
				},
				{
					"subsystem": "lan",
					"status":    "ok",
					"num_user":  10,
				},
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewSystemService(client)

	health, err := svc.GetNetworkHealth(ctx)
	require.NoError(t, err)

	require.Len(t, health, 2)
	assert.Equal(t, "wan", health[0].Subsystem)
	assert.Equal(t, "ok", health[0].Status)
	assert.Equal(t, 15, health[0].NumUser)
	assert.Equal(t, "lan", health[1].Subsystem)
}

func TestFormatUptime(t *testing.T) {
	t.Parallel()

	tests := []struct {
		seconds  int64
		expected string
	}{
		{0, "0d 0h 0m"},
		{60, "0d 0h 1m"},
		{3600, "0d 1h 0m"},
		{86400, "1d 0h 0m"},
		{90061, "1d 1h 1m"},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.expected, formatUptime(tt.seconds))
	}
}

func TestSystemService_UpdateSNMPSettings(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/get/setting/snmp", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{
					"_id":       "snmp001",
					"key":       "snmp",
					"community": "public",
					"enabled":   false,
				},
			},
		})
	})
	mux.HandleFunc("PUT /api/s/default/set/setting/snmp/snmp001", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, true, payload["enabled"])
		assert.Equal(t, "private", payload["community"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewSystemService(client)

	err := svc.UpdateSNMPSettings(ctx, true, "private")
	require.NoError(t, err)
}
