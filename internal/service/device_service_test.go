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
