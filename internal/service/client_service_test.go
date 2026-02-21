package service

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClientService_ListOnline(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/stat/sta", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{
					"_id":      "c001",
					"mac":      "aa:bb:cc:dd:ee:ff",
					"name":     "Peters Mac",
					"hostname": "peters-mac",
					"ip":       "192.168.1.10",
					"rx_bytes": 1024000,
					"tx_bytes": 512000,
					"blocked":  false,
				},
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewClientService(client)

	clients, err := svc.ListOnline(ctx)
	require.NoError(t, err)

	require.Len(t, clients, 1)
	assert.Equal(t, "aa:bb:cc:dd:ee:ff", clients[0].MAC)
	assert.Equal(t, "Peters Mac", clients[0].Name)
	assert.Equal(t, "192.168.1.10", clients[0].IP)
	assert.Equal(t, int64(1024000), clients[0].RxBytes)
}

func TestClientService_ListBlocked(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/rest/user", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{
					"_id":     "c001",
					"mac":     "aa:bb:cc:dd:ee:ff",
					"name":    "Good Device",
					"ip":      "192.168.1.10",
					"blocked": false,
				},
				{
					"_id":     "c002",
					"mac":     "11:22:33:44:55:66",
					"name":    "Bad Device",
					"ip":      "192.168.1.20",
					"blocked": true,
				},
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewClientService(client)

	blocked, err := svc.ListBlocked(ctx)
	require.NoError(t, err)

	require.Len(t, blocked, 1)
	assert.Equal(t, "Bad Device", blocked[0].Name)
	assert.True(t, blocked[0].Blocked)
}

func TestClientService_LookupByIP(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/rest/user", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{
					"_id":  "c001",
					"mac":  "aa:bb:cc:dd:ee:ff",
					"name": "Peters Mac",
					"ip":   "192.168.1.10",
				},
				{
					"_id":  "c002",
					"mac":  "11:22:33:44:55:66",
					"name": "Phone",
					"ip":   "192.168.1.20",
				},
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewClientService(client)

	found, err := svc.LookupByIP(ctx, "192.168.1.20")
	require.NoError(t, err)
	assert.Equal(t, "Phone", found.Name)

	_, err = svc.LookupByIP(ctx, "10.0.0.1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no client found with IP 10.0.0.1")
}
