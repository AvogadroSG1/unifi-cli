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

func TestFirewallService_TogglePolicy(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /v2/api/site/default/firewall-policies/fp001", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"_id": "fp001", "name": "Block IoT", "enabled": false,
		})
	})
	mux.HandleFunc("PUT /v2/api/site/default/firewall-policies/fp001", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, true, payload["enabled"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"_id": "fp001", "enabled": true})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewFirewallService(client)

	newState, err := svc.TogglePolicy(ctx, "fp001")
	require.NoError(t, err)
	assert.True(t, newState)
}

func TestFirewallService_CreatePolicy(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /v2/api/site/default/firewall-policies", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "Block Gaming", payload["name"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"_id": "fp003", "name": "Block Gaming", "enabled": true,
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewFirewallService(client)

	result, err := svc.CreatePolicy(ctx, map[string]any{
		"name":    "Block Gaming",
		"enabled": true,
	})
	require.NoError(t, err)
	assert.Equal(t, "fp003", result["_id"])
}

func TestFirewallService_DeletePolicy(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /v2/api/site/default/firewall-policies/fp001", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewFirewallService(client)

	err := svc.DeletePolicy(ctx, "fp001")
	require.NoError(t, err)
}
