package service

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQoSService_List(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	// V2 path: /v2/api/site/{site}/{suffix}
	mux.HandleFunc("GET /v2/api/site/default/qos-rules", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// V2 returns raw array (no envelope)
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{
				"_id":     "qos001",
				"name":    "Gaming Priority",
				"enabled": true,
			},
			{
				"_id":     "qos002",
				"name":    "IoT Throttle",
				"enabled": false,
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewQoSService(client)

	rules, err := svc.List(ctx)
	require.NoError(t, err)

	require.Len(t, rules, 2)
	assert.Equal(t, "Gaming Priority", rules[0].Name)
	assert.True(t, rules[0].Enabled)
	assert.Equal(t, "IoT Throttle", rules[1].Name)
	assert.False(t, rules[1].Enabled)
}

func TestQoSService_Toggle(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /v2/api/site/default/qos-rules/qos001", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"_id": "qos001", "name": "Gaming Priority", "enabled": true,
		})
	})
	mux.HandleFunc("PUT /v2/api/site/default/qos-rules/qos001", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, false, payload["enabled"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"_id": "qos001", "enabled": false})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewQoSService(client)

	newState, err := svc.Toggle(ctx, "qos001")
	require.NoError(t, err)
	assert.False(t, newState)
}

func TestQoSService_Create(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /v2/api/site/default/qos-rules", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "Streaming", payload["name"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"_id": "qos003", "name": "Streaming", "enabled": true,
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewQoSService(client)

	result, err := svc.Create(ctx, map[string]any{
		"name":    "Streaming",
		"enabled": true,
	})
	require.NoError(t, err)
	assert.Equal(t, "qos003", result["_id"])
}

func TestQoSService_Update(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /v2/api/site/default/qos-rules/qos001", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"_id": "qos001", "name": "Gaming Priority", "enabled": true,
		})
	})
	mux.HandleFunc("PUT /v2/api/site/default/qos-rules/qos001", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "Updated Gaming", payload["name"])
		assert.Equal(t, true, payload["enabled"]) // preserved
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"_id": "qos001", "name": "Updated Gaming"})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewQoSService(client)

	err := svc.Update(ctx, "qos001", map[string]any{"name": "Updated Gaming"})
	require.NoError(t, err)
}

func TestQoSService_Delete(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /v2/api/site/default/qos-rules/qos001", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewQoSService(client)

	err := svc.Delete(ctx, "qos001")
	require.NoError(t, err)
}
