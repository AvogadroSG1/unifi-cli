package service

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVPNService_List(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/rest/networkconf", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{
					"_id":     "net001",
					"name":    "LAN",
					"purpose": "corporate",
					"enabled": true,
				},
				{
					"_id":      "vpn001",
					"name":     "Site-to-Site VPN",
					"purpose":  "vpn-client",
					"vpn_type": "ipsec-vpn",
					"enabled":  true,
				},
				{
					"_id":      "vpn002",
					"name":     "Remote Access",
					"purpose":  "remote-user-vpn",
					"vpn_type": "wireguard-server",
					"enabled":  false,
				},
				{
					"_id":     "net002",
					"name":    "IoT",
					"purpose": "corporate",
					"enabled": true,
				},
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewVPNService(client)

	vpns, err := svc.List(ctx)
	require.NoError(t, err)

	require.Len(t, vpns, 2)
	assert.Equal(t, "Site-to-Site VPN", vpns[0].Name)
	assert.Equal(t, "vpn-client", vpns[0].Purpose)
	assert.Equal(t, "ipsec-vpn", vpns[0].VPNType)
	assert.True(t, vpns[0].Enabled)
	assert.Equal(t, "Remote Access", vpns[1].Name)
	assert.Equal(t, "remote-user-vpn", vpns[1].Purpose)
	assert.False(t, vpns[1].Enabled)
}

func TestVPNService_List_NoVPNs(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/rest/networkconf", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{
					"_id":     "net001",
					"name":    "LAN",
					"purpose": "corporate",
					"enabled": true,
				},
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewVPNService(client)

	vpns, err := svc.List(ctx)
	require.NoError(t, err)
	assert.Empty(t, vpns)
}
