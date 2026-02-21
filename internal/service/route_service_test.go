package service

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRouteService_List(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/rest/routing", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{
					"_id":                    "rt001",
					"name":                   "VPN Route",
					"static-route_network":   "10.0.0.0/24",
					"static-route_nexthop":   "192.168.1.1",
					"static-route_distance":  1,
					"enabled":                true,
					"type":                   "static-route",
				},
				{
					"_id":                    "rt002",
					"name":                   "Office Route",
					"static-route_network":   "172.16.0.0/16",
					"static-route_nexthop":   "192.168.1.254",
					"static-route_distance":  10,
					"enabled":                false,
					"type":                   "static-route",
				},
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewRouteService(client)

	routes, err := svc.List(ctx)
	require.NoError(t, err)

	require.Len(t, routes, 2)
	assert.Equal(t, "VPN Route", routes[0].Name)
	assert.Equal(t, "10.0.0.0/24", routes[0].Network)
	assert.Equal(t, "192.168.1.1", routes[0].NextHop)
	assert.Equal(t, 1, routes[0].Distance)
	assert.True(t, routes[0].Enabled)
	assert.False(t, routes[1].Enabled)
}

func TestRouteService_Create(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/s/default/rest/routing", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "Lab Route", payload["name"])
		assert.Equal(t, "10.10.0.0/24", payload["static-route_network"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{"_id": "rt003", "name": "Lab Route", "static-route_network": "10.10.0.0/24"},
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewRouteService(client)

	result, err := svc.Create(ctx, map[string]any{
		"name":                  "Lab Route",
		"static-route_network": "10.10.0.0/24",
		"static-route_nexthop": "192.168.1.1",
		"type":                 "static-route",
	})
	require.NoError(t, err)
	assert.Equal(t, "rt003", result["_id"])
}

func TestRouteService_Update(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/rest/routing/rt001", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{"_id": "rt001", "name": "VPN Route", "static-route_network": "10.0.0.0/24", "static-route_nexthop": "192.168.1.1"},
			},
		})
	})
	mux.HandleFunc("PUT /api/s/default/rest/routing/rt001", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "Updated Route", payload["name"])
		assert.Equal(t, "10.0.0.0/24", payload["static-route_network"]) // preserved
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewRouteService(client)

	err := svc.Update(ctx, "rt001", map[string]any{"name": "Updated Route"})
	require.NoError(t, err)
}
