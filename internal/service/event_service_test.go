package service

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEventService_ListEvents(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/s/default/stat/event", func(w http.ResponseWriter, r *http.Request) {
		// Verify the POST body contains filter params.
		var payload map[string]int
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, 100, payload["_limit"])
		assert.Equal(t, 24, payload["within"])

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{
					"_id":      "evt001",
					"datetime": 1700000000000,
					"msg":      "Client connected",
					"key":      "EVT_WU_Connected",
				},
				{
					"_id":      "evt002",
					"datetime": 1700001000000,
					"msg":      "AP restarted",
					"key":      "EVT_AP_Restarted",
				},
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewEventService(client)

	events, err := svc.ListEvents(ctx, 100, 24)
	require.NoError(t, err)

	require.Len(t, events, 2)
	assert.Equal(t, "Client connected", events[0].Message)
	assert.Equal(t, "EVT_WU_Connected", events[0].Type)
	assert.Equal(t, "AP restarted", events[1].Message)
}

func TestEventService_ListAlarms(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/stat/alarm", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{
					"_id":      "alm001",
					"key":      "EVT_IPS_IpsAlert",
					"msg":      "Threat detected",
					"archived": false,
				},
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewEventService(client)

	alarms, err := svc.ListAlarms(ctx)
	require.NoError(t, err)

	require.Len(t, alarms, 1)
	assert.Equal(t, "Threat detected", alarms[0].Message)
	assert.Equal(t, "EVT_IPS_IpsAlert", alarms[0].Severity)
	assert.False(t, alarms[0].Archived)
}

func TestEventService_ArchiveAlarm(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/s/default/cmd/evtmgr", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]string
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "archive-alarm", payload["cmd"])
		assert.Equal(t, "alm001", payload["_id"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewEventService(client)

	err := svc.ArchiveAlarm(ctx, "alm001")
	require.NoError(t, err)
}

func TestEventService_ArchiveAllAlarms(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/s/default/cmd/evtmgr", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]string
		_ = json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "archive-all-alarms", payload["cmd"])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewEventService(client)

	err := svc.ArchiveAllAlarms(ctx)
	require.NoError(t, err)
}
