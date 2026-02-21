package service

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFirewallService_ListPolicies(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /v2/api/site/default/firewall-policies", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{
				"_id":        "fw001",
				"name":       "Allow LAN",
				"enabled":    true,
				"predefined": true,
			},
			{
				"_id":        "fw002",
				"name":       "Block IoT",
				"enabled":    false,
				"predefined": false,
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewFirewallService(client)

	policies, err := svc.ListPolicies(ctx)
	require.NoError(t, err)

	require.Len(t, policies, 2)
	assert.Equal(t, "Allow LAN", policies[0].Name)
	assert.True(t, policies[0].Enabled)
	assert.True(t, policies[0].Predefined)
	assert.Equal(t, "Block IoT", policies[1].Name)
	assert.False(t, policies[1].Predefined)
}

func TestFirewallService_ListZones(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /v2/api/site/default/firewall/zones", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"_id": "z001", "name": "Internal"},
			{"_id": "z002", "name": "External"},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewFirewallService(client)

	zones, err := svc.ListZones(ctx)
	require.NoError(t, err)

	require.Len(t, zones, 2)
	assert.Equal(t, "Internal", zones[0].Name)
	assert.Equal(t, "External", zones[1].Name)
}

func TestFirewallService_ListIPGroups(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /v2/api/site/default/ip-groups", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"_id": "ig001", "name": "RFC1918"},
			{"_id": "ig002", "name": "Trusted Hosts"},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewFirewallService(client)

	groups, err := svc.ListIPGroups(ctx)
	require.NoError(t, err)

	require.Len(t, groups, 2)
	assert.Equal(t, "RFC1918", groups[0].Name)
	assert.Equal(t, "Trusted Hosts", groups[1].Name)
}
