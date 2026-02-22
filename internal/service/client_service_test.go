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
	require.ErrorIs(t, err, ErrClientNotFoundByIP)
	assert.Contains(t, err.Error(), "10.0.0.1")
}

func TestClientService_Block(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/s/default/cmd/stamgr", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]string
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "block-sta", payload["cmd"])
		assert.Equal(t, "aa:bb:cc:dd:ee:ff", payload["mac"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewClientService(client)

	err := svc.Block(ctx, "aa:bb:cc:dd:ee:ff")
	require.NoError(t, err)
}

func TestClientService_Unblock(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/s/default/cmd/stamgr", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]string
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "unblock-sta", payload["cmd"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewClientService(client)

	err := svc.Unblock(ctx, "aa:bb:cc:dd:ee:ff")
	require.NoError(t, err)
}

func TestClientService_Reconnect(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/s/default/cmd/stamgr", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]string
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "kick-sta", payload["cmd"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewClientService(client)

	err := svc.Reconnect(ctx, "aa:bb:cc:dd:ee:ff")
	require.NoError(t, err)
}

func TestClientService_AuthorizeGuest(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/s/default/cmd/stamgr", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "authorize-guest", payload["cmd"])
		assert.Equal(t, "aa:bb:cc:dd:ee:ff", payload["mac"])
		assert.InDelta(t, float64(60), payload["minutes"], 0.01)
		assert.InDelta(t, float64(1024), payload["up"], 0.01)
		assert.InDelta(t, float64(2048), payload["down"], 0.01)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewClientService(client)

	err := svc.AuthorizeGuest(ctx, AuthorizeGuestParams{
		MAC:     "aa:bb:cc:dd:ee:ff",
		Minutes: 60,
		Up:      1024,
		Down:    2048,
	})
	require.NoError(t, err)
}

func TestClientService_UnauthorizeGuest(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/s/default/cmd/stamgr", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]string
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "unauthorize-guest", payload["cmd"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewClientService(client)

	err := svc.UnauthorizeGuest(ctx, "aa:bb:cc:dd:ee:ff")
	require.NoError(t, err)
}

func TestClientService_Rename(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/rest/user", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{"_id": "c001", "mac": "aa:bb:cc:dd:ee:ff", "name": "Old Name"},
			},
		})
	})
	mux.HandleFunc("PUT /api/s/default/rest/user/c001", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]string
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "New Name", payload["name"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewClientService(client)

	err := svc.Rename(ctx, "aa:bb:cc:dd:ee:ff", "New Name")
	require.NoError(t, err)
}

func TestClientService_LookupByMAC_NotFound(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/rest/user", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewClientService(client)

	_, err := svc.LookupByMAC(ctx, "aa:bb:cc:dd:ee:ff")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrClientNotFound)
}

func TestClientService_SetIP(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/rest/user", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{"_id": "c001", "mac": "aa:bb:cc:dd:ee:ff", "name": "Test"},
			},
		})
	})
	mux.HandleFunc("PUT /api/s/default/rest/user/c001", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "192.168.1.100", payload["fixed_ip"])
		assert.Equal(t, true, payload["use_fixedip"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewClientService(client)

	useFixed := true
	err := svc.SetIP(ctx, SetIPParams{
		MAC:        "aa:bb:cc:dd:ee:ff",
		FixedIP:    "192.168.1.100",
		UseFixedIP: &useFixed,
	})
	require.NoError(t, err)
}
