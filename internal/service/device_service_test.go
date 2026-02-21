package service

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeviceService_List(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/stat/device", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{
					"_id":     "dev001",
					"mac":     "aa:bb:cc:dd:ee:01",
					"name":    "Living Room AP",
					"model":   "U7PG2",
					"type":    "uap",
					"state":   1,
					"adopted": true,
					"version": "6.6.65",
					"ip":      "192.168.1.2",
				},
				{
					"_id":     "dev002",
					"mac":     "aa:bb:cc:dd:ee:02",
					"name":    "Main Switch",
					"model":   "US8P150",
					"type":    "usw",
					"state":   1,
					"adopted": true,
					"version": "6.6.65",
					"ip":      "192.168.1.3",
				},
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewDeviceService(client)

	devices, err := svc.List(ctx)
	require.NoError(t, err)

	require.Len(t, devices, 2)
	assert.Equal(t, "Living Room AP", devices[0].Name)
	assert.Equal(t, "uap", devices[0].Type)
	assert.Equal(t, 1, devices[0].State)
	assert.True(t, devices[0].Adopted)
	assert.Equal(t, "6.6.65", devices[0].Version)
	assert.Equal(t, "Main Switch", devices[1].Name)
	assert.Equal(t, "usw", devices[1].Type)
}

func TestDeviceService_Reboot(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/s/default/cmd/devmgr", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]string
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "restart", payload["cmd"])
		assert.Equal(t, "aa:bb:cc:dd:ee:01", payload["mac"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewDeviceService(client)

	err := svc.Reboot(ctx, "aa:bb:cc:dd:ee:01")
	require.NoError(t, err)
}

func TestDeviceService_Rename(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/stat/device", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{"_id": "dev001", "mac": "aa:bb:cc:dd:ee:01", "name": "Old AP Name"},
			},
		})
	})
	mux.HandleFunc("PUT /api/s/default/rest/device/dev001", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]string
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "New AP Name", payload["name"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewDeviceService(client)

	err := svc.Rename(ctx, "aa:bb:cc:dd:ee:01", "New AP Name")
	require.NoError(t, err)
}

func TestDeviceService_Adopt(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/s/default/cmd/devmgr", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]string
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "adopt", payload["cmd"])
		assert.Equal(t, "aa:bb:cc:dd:ee:01", payload["mac"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewDeviceService(client)

	err := svc.Adopt(ctx, "aa:bb:cc:dd:ee:01")
	require.NoError(t, err)
}

func TestDeviceService_Upgrade(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/s/default/cmd/devmgr", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]string
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "upgrade", payload["cmd"])
		assert.Equal(t, "aa:bb:cc:dd:ee:01", payload["mac"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewDeviceService(client)

	err := svc.Upgrade(ctx, "aa:bb:cc:dd:ee:01")
	require.NoError(t, err)
}

func TestDeviceService_LookupByMAC_NotFound(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/stat/device", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewDeviceService(client)

	_, err := svc.LookupByMAC(ctx, "aa:bb:cc:dd:ee:01")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrDeviceNotFound)
}
