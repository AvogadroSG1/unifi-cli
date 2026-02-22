package service

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNetworkService_ListNetworks(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/rest/networkconf", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{
					"_id":          "net001",
					"name":         "LAN",
					"purpose":      "corporate",
					"vlan_enabled": false,
					"vlan":         0,
					"enabled":      true,
				},
				{
					"_id":          "net002",
					"name":         "IoT",
					"purpose":      "corporate",
					"vlan_enabled": true,
					"vlan":         100,
					"enabled":      true,
				},
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewNetworkService(client)

	networks, err := svc.ListNetworks(ctx)
	require.NoError(t, err)

	require.Len(t, networks, 2)
	assert.Equal(t, "LAN", networks[0].Name)
	assert.Equal(t, "corporate", networks[0].Purpose)
	assert.False(t, networks[0].VLANEnabled)
	assert.Equal(t, "IoT", networks[1].Name)
	assert.True(t, networks[1].VLANEnabled)
	assert.Equal(t, 100, networks[1].VLAN)
}

func TestNetworkService_ListWLANs(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/rest/wlanconf", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{
					"_id":      "wlan001",
					"name":     "HomeWiFi",
					"security": "wpapsk",
					"enabled":  true,
				},
				{
					"_id":      "wlan002",
					"name":     "GuestWiFi",
					"security": "open",
					"enabled":  false,
				},
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewNetworkService(client)

	wlans, err := svc.ListWLANs(ctx)
	require.NoError(t, err)

	require.Len(t, wlans, 2)
	assert.Equal(t, "HomeWiFi", wlans[0].Name)
	assert.Equal(t, "wpapsk", wlans[0].Security)
	assert.True(t, wlans[0].Enabled)
	assert.Equal(t, "GuestWiFi", wlans[1].Name)
	assert.False(t, wlans[1].Enabled)
}

func TestNetworkService_ToggleWLAN(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/rest/wlanconf/wlan001", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{"_id": "wlan001", "name": "HomeWiFi", "enabled": true},
			},
		})
	})
	mux.HandleFunc("PUT /api/s/default/rest/wlanconf/wlan001", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, false, payload["enabled"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewNetworkService(client)

	newState, err := svc.ToggleWLAN(ctx, "wlan001")
	require.NoError(t, err)
	assert.False(t, newState)
}

func TestNetworkService_CreateNetwork(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/s/default/rest/networkconf", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "Office", payload["name"])
		assert.Equal(t, "corporate", payload["purpose"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{"_id": "net003", "name": "Office", "purpose": "corporate"},
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewNetworkService(client)

	result, err := svc.CreateNetwork(ctx, map[string]any{
		"name":    "Office",
		"purpose": "corporate",
	})
	require.NoError(t, err)
	assert.Equal(t, "net003", result["_id"])
	assert.Equal(t, "Office", result["name"])
}

func TestNetworkService_UpdateNetwork(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/rest/networkconf/net001", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{"_id": "net001", "name": "LAN", "purpose": "corporate", "vlan": float64(0)},
			},
		})
	})
	mux.HandleFunc("PUT /api/s/default/rest/networkconf/net001", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "Main LAN", payload["name"])
		assert.InDelta(t, float64(10), payload["vlan"], 0.01)
		assert.Equal(t, "corporate", payload["purpose"]) // preserved from existing
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewNetworkService(client)

	err := svc.UpdateNetwork(ctx, "net001", map[string]any{
		"name": "Main LAN",
		"vlan": float64(10),
	})
	require.NoError(t, err)
}

func TestNetworkService_DeleteNetwork(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/s/default/rest/networkconf/net001", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewNetworkService(client)

	err := svc.DeleteNetwork(ctx, "net001")
	require.NoError(t, err)
}

func TestNetworkService_CreateWLAN(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/s/default/rest/wlanconf", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "NewWiFi", payload["name"])
		assert.Equal(t, "wpapsk", payload["security"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{"_id": "wlan003", "name": "NewWiFi", "security": "wpapsk"},
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewNetworkService(client)

	result, err := svc.CreateWLAN(ctx, map[string]any{
		"name":     "NewWiFi",
		"security": "wpapsk",
	})
	require.NoError(t, err)
	assert.Equal(t, "wlan003", result["_id"])
	assert.Equal(t, "NewWiFi", result["name"])
}

func TestNetworkService_UpdateWLAN(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/rest/wlanconf/wlan001", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{"_id": "wlan001", "name": "HomeWiFi", "security": "wpapsk", "enabled": true},
			},
		})
	})
	mux.HandleFunc("PUT /api/s/default/rest/wlanconf/wlan001", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "UpdatedWiFi", payload["name"])
		assert.Equal(t, "wpapsk", payload["security"]) // preserved from existing
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewNetworkService(client)

	err := svc.UpdateWLAN(ctx, "wlan001", map[string]any{
		"name": "UpdatedWiFi",
	})
	require.NoError(t, err)
}

func TestNetworkService_DeleteWLAN(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/s/default/rest/wlanconf/wlan001", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewNetworkService(client)

	err := svc.DeleteWLAN(ctx, "wlan001")
	require.NoError(t, err)
}
