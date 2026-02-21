package service

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTrafficRouteService_List(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	// V2 path: /v2/api/site/{site}/{suffix}
	mux.HandleFunc("GET /v2/api/site/default/trafficroutes", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{
				"_id":                  "tr001",
				"name":                 "VPN Route",
				"enabled":              true,
				"interface":            "wg0",
				"kill_switch_enabled":  true,
			},
			{
				"_id":                  "tr002",
				"name":                 "Direct Route",
				"enabled":              false,
				"interface":            "eth0",
				"kill_switch_enabled":  false,
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewTrafficRouteService(client)

	routes, err := svc.List(ctx)
	require.NoError(t, err)

	require.Len(t, routes, 2)
	assert.Equal(t, "VPN Route", routes[0].Name)
	assert.True(t, routes[0].Enabled)
	assert.Equal(t, "wg0", routes[0].Interface)
	assert.True(t, routes[0].KillSwitch)
	assert.False(t, routes[1].Enabled)
}

func TestTrafficRouteService_Toggle(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /v2/api/site/default/trafficroutes/tr001", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"_id": "tr001", "name": "VPN Route", "enabled": true,
		})
	})
	mux.HandleFunc("PUT /v2/api/site/default/trafficroutes/tr001", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, false, payload["enabled"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"_id": "tr001", "enabled": false})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewTrafficRouteService(client)

	newState, err := svc.Toggle(ctx, "tr001")
	require.NoError(t, err)
	assert.False(t, newState)
}

func TestTrafficRouteService_Delete(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /v2/api/site/default/trafficroutes/tr001", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewTrafficRouteService(client)

	err := svc.Delete(ctx, "tr001")
	require.NoError(t, err)
}
