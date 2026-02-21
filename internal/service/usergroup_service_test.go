package service

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserGroupService_List(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/rest/usergroup", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{
					"_id":               "abc123",
					"name":              "Default",
					"qos_rate_max_down": -1,
					"qos_rate_max_up":   -1,
				},
				{
					"_id":               "def456",
					"name":              "Limited",
					"qos_rate_max_down": 5000,
					"qos_rate_max_up":   1000,
				},
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewUserGroupService(client)

	groups, err := svc.List(ctx)
	require.NoError(t, err)

	require.Len(t, groups, 2)
	assert.Equal(t, "Default", groups[0].Name)
	assert.Equal(t, -1, groups[0].QoSRateMaxDown)
	assert.Equal(t, "Limited", groups[1].Name)
	assert.Equal(t, 5000, groups[1].QoSRateMaxDown)
	assert.Equal(t, 1000, groups[1].QoSRateMaxUp)
}

func TestUserGroupService_Create(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/s/default/rest/usergroup", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "Guests", payload["name"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{"_id": "ug003", "name": "Guests"},
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewUserGroupService(client)

	result, err := svc.Create(ctx, map[string]any{
		"name":              "Guests",
		"qos_rate_max_down": float64(2000),
	})
	require.NoError(t, err)
	assert.Equal(t, "ug003", result["_id"])
}

func TestUserGroupService_Update(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/rest/usergroup/ug001", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{"_id": "ug001", "name": "Default", "qos_rate_max_down": float64(-1)},
			},
		})
	})
	mux.HandleFunc("PUT /api/s/default/rest/usergroup/ug001", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "Renamed", payload["name"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewUserGroupService(client)

	err := svc.Update(ctx, "ug001", map[string]any{"name": "Renamed"})
	require.NoError(t, err)
}
