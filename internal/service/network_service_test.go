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
