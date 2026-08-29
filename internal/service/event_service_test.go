package service

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
)

// fixedNow pins the service clock so v2 payload timestamps are assertable.
var fixedNow = time.UnixMilli(1700003600000)

// registerV2Probe registers a succeeding system-log/count route so the service
// takes the v2 path.
func registerV2Probe(mux *http.ServeMux) {
	mux.HandleFunc("POST /v2/api/site/default/system-log/count", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"totalElements": 1}`))
	})
}

// sysLogPayload mirrors the v2 system-log request body so handlers can assert
// on typed values instead of float64-laden maps.
type sysLogPayload struct {
	TimestampFrom int64    `json:"timestampFrom"`
	TimestampTo   int64    `json:"timestampTo"`
	Severities    []string `json:"severities"`
	Categories    []string `json:"categories"`
	Type          string   `json:"type"`
	PageNumber    int      `json:"pageNumber"`
	PageSize      int      `json:"pageSize"`
	SearchText    string   `json:"searchText"`
}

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

	events, err := svc.ListEvents(ctx, 100, 24, EventFilter{})
	require.NoError(t, err)

	require.Len(t, events, 2)
	assert.Equal(t, "Client connected", events[0].Message)
	assert.Equal(t, "EVT_WU_Connected", events[0].Type)
	assert.Equal(t, "AP restarted", events[1].Message)
}

func TestEventService_ListEventsV2(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	registerV2Probe(mux)
	mux.HandleFunc("POST /v2/api/site/default/system-log/all", func(w http.ResponseWriter, r *http.Request) {
		var payload sysLogPayload
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&payload))

		// Window: withinHours=24 back from the pinned clock, in ms.
		assert.Equal(t, fixedNow.UnixMilli()-24*3600*1000, payload.TimestampFrom)
		assert.Equal(t, fixedNow.UnixMilli(), payload.TimestampTo)
		assert.Equal(t, []string{"LOW", "MEDIUM", "HIGH", "VERY_HIGH"}, payload.Severities)
		assert.Equal(t, []string{
			"CLIENT_DEVICES", "INTERNET_AND_WAN", "POWER", "SECURITY",
			"UNIFI_DEVICES", "SOFTWARE_UPDATES", "UNIFI_ETHERNET_PORTS", "VPN",
		}, payload.Categories)
		assert.Equal(t, "GENERAL", payload.Type)
		assert.Equal(t, 0, payload.PageNumber)
		assert.Equal(t, 50, payload.PageSize)
		assert.Empty(t, payload.SearchText)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"data":[
			{"id":"log1","key":"TRAFFIC_BLOCKED","timestamp":1700000000000,"severity":"HIGH","category":"SECURITY",
			 "message_raw":"{SRC_CLIENT} was blocked from accessing {DST_IP}",
			 "parameters":{"SRC_CLIENT":{"id":"aa:bb:cc:dd:ee:ff","name":"camera"},"DST_IP":{"id":"52.70.82.252","name":"52.70.82.252"}}},
			{"id":"log2","key":"CLIENT_CONNECTED","timestamp":1700001000000,"severity":"LOW","category":"CLIENT_DEVICES",
			 "message_raw":"Client connected"}
		],"total_element_count":2}]`))
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewEventService(client)
	svc.now = func() time.Time { return fixedNow }

	events, err := svc.ListEvents(ctx, 50, 24, EventFilter{})
	require.NoError(t, err)

	require.Len(t, events, 2)
	assert.Equal(t, "log1", events[0].ID)
	assert.Equal(t, "camera was blocked from accessing 52.70.82.252", events[0].Message)
	assert.Equal(t, "TRAFFIC_BLOCKED", events[0].Type)
	assert.Equal(t, int64(1700000000000), events[0].Timestamp)
	assert.Equal(t, "HIGH", events[0].Severity)
	assert.Equal(t, "SECURITY", events[0].Category)
	assert.Equal(t, "Client connected", events[1].Message)
}

func TestEventService_ListEventsV2CapsPageSize(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	registerV2Probe(mux)
	mux.HandleFunc("POST /v2/api/site/default/system-log/all", func(w http.ResponseWriter, r *http.Request) {
		var payload sysLogPayload
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
		assert.Equal(t, 100, payload.PageSize, "pageSize must be capped at 100")

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"data":[],"total_element_count":0}]`))
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewEventService(client)
	svc.now = func() time.Time { return fixedNow }

	_, err := svc.ListEvents(ctx, 250, 24, EventFilter{})
	require.NoError(t, err)
}

func TestEventService_ListEventsV2Filters(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	registerV2Probe(mux)
	mux.HandleFunc("POST /v2/api/site/default/system-log/all", func(w http.ResponseWriter, r *http.Request) {
		var payload sysLogPayload
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
		assert.Equal(t, "camera", payload.SearchText)
		assert.Equal(t, []string{"HIGH", "VERY_HIGH"}, payload.Severities)
		assert.Equal(t, []string{"SECURITY"}, payload.Categories)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"data":[],"total_element_count":0}]`))
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewEventService(client)
	svc.now = func() time.Time { return fixedNow }

	_, err := svc.ListEvents(ctx, 100, 24, EventFilter{
		Search:     "camera",
		Severities: []string{"HIGH", "VERY_HIGH"},
		Categories: []string{"SECURITY"},
	})
	require.NoError(t, err)
}

func TestEventService_ListEventsV2EmptyFilterSlicesUseDefaults(t *testing.T) {
	t.Parallel()

	// cobra's GetStringSlice returns a non-nil empty slice when a flag is
	// unset; the controller treats empty severities/categories arrays as
	// "match nothing", so empty must fall back to the defaults exactly like
	// nil does.
	mux := http.NewServeMux()
	registerV2Probe(mux)
	mux.HandleFunc("POST /v2/api/site/default/system-log/all", func(w http.ResponseWriter, r *http.Request) {
		var payload sysLogPayload
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
		assert.Equal(t, AllowedSeverities, payload.Severities)
		assert.Equal(t, AllowedCategories, payload.Categories)
		assert.NotEmpty(t, payload.Severities)
		assert.NotEmpty(t, payload.Categories)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"data":[],"total_element_count":0}]`))
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewEventService(client)
	svc.now = func() time.Time { return fixedNow }

	_, err := svc.ListEvents(ctx, 10, 24, EventFilter{
		Severities: []string{},
		Categories: []string{},
	})
	require.NoError(t, err)
}

func TestEventService_ListEventsV2ResponseVariants(t *testing.T) {
	t.Parallel()

	row := `{"id":"log1","key":"K","timestamp":1,"severity":"LOW","category":"POWER","message_raw":"hello"}`

	tests := []struct {
		name string
		body string
		want int
	}{
		{name: "wrapped array", body: `[{"data":[` + row + `],"total_element_count":1}]`, want: 1},
		{name: "wrapped object", body: `{"data":[` + row + `]}`, want: 1},
		{name: "logs object", body: `{"logs":[` + row + `]}`, want: 1},
		{name: "bare array", body: `[` + row + `]`, want: 1},
		{name: "empty array", body: `[]`, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := http.NewServeMux()
			registerV2Probe(mux)
			mux.HandleFunc("POST /v2/api/site/default/system-log/all", func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tt.body))
			})

			client, ctx := setupTestClient(t, mux)
			svc := NewEventService(client)
			svc.now = func() time.Time { return fixedNow }

			events, err := svc.ListEvents(ctx, 10, 24, EventFilter{})
			require.NoError(t, err)
			assert.Len(t, events, tt.want)
		})
	}
}

func TestEventService_ListEventsProbeFailsFallsBackToLegacy(t *testing.T) {
	t.Parallel()

	probeHits := 0

	mux := http.NewServeMux()
	mux.HandleFunc("POST /v2/api/site/default/system-log/count", func(w http.ResponseWriter, _ *http.Request) {
		probeHits++
		http.Error(w, "not found", http.StatusNotFound)
	})
	mux.HandleFunc("POST /api/s/default/stat/event", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{"_id": "evt001", "datetime": 1700000000000, "msg": "Client connected", "key": "EVT_WU_Connected"},
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewEventService(client)
	svc.now = func() time.Time { return fixedNow }

	events, err := svc.ListEvents(ctx, 100, 24, EventFilter{})
	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.Equal(t, "Client connected", events[0].Message)

	// Second call must reuse the cached probe result.
	_, err = svc.ListEvents(ctx, 100, 24, EventFilter{})
	require.NoError(t, err)
	assert.Equal(t, 1, probeHits, "v2 probe must run exactly once per service instance")
}

func TestEventService_ListEventsBothPathsFail(t *testing.T) {
	t.Parallel()

	// No event routes registered at all: the probe 404s, then legacy 404s.
	mux := http.NewServeMux()

	client, ctx := setupTestClient(t, mux)
	svc := NewEventService(client)
	svc.now = func() time.Time { return fixedNow }

	_, err := svc.ListEvents(ctx, 100, 24, EventFilter{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "v2 system-log probe failed",
		"legacy failure after a failed probe must explain the probe failure")
	assert.ErrorIs(t, err, api.ErrNotFound)
}

func TestEventService_ListEventsFiltersRequireV2(t *testing.T) {
	t.Parallel()

	// Probe fails (unregistered route) so the service is on the legacy path,
	// which has no server-side filter support.
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/s/default/stat/event", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []any{},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewEventService(client)
	svc.now = func() time.Time { return fixedNow }

	_, err := svc.ListEvents(ctx, 100, 24, EventFilter{Search: "camera"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "v2 system-log API")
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

func TestEventService_ListAlarmsV2(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	registerV2Probe(mux)
	mux.HandleFunc("POST /v2/api/site/default/system-log/critical", func(w http.ResponseWriter, r *http.Request) {
		var payload sysLogPayload
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&payload))

		// Alarms look back 30 days from the pinned clock.
		assert.Equal(t, fixedNow.UnixMilli()-30*24*3600*1000, payload.TimestampFrom)
		assert.Equal(t, fixedNow.UnixMilli(), payload.TimestampTo)
		assert.Equal(t, []string{"HIGH", "VERY_HIGH"}, payload.Severities)
		assert.Equal(t, "GENERAL", payload.Type)
		assert.Equal(t, 100, payload.PageSize)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"data":[
			{"id":"crit1","key":"THREAT_DETECTED","timestamp":1700000000000,"severity":"VERY_HIGH","category":"SECURITY",
			 "message_raw":"Threat from {SRC_CLIENT}",
			 "parameters":{"SRC_CLIENT":{"id":"aa:bb:cc:dd:ee:ff","hostname":"laptop"}}}
		],"total_element_count":1}]`))
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewEventService(client)
	svc.now = func() time.Time { return fixedNow }

	alarms, err := svc.ListAlarms(ctx)
	require.NoError(t, err)

	require.Len(t, alarms, 1)
	assert.Equal(t, "crit1", alarms[0].ID)
	assert.Equal(t, "VERY_HIGH", alarms[0].Severity)
	assert.Equal(t, "Threat from laptop", alarms[0].Message)
	assert.False(t, alarms[0].Archived)
}

func TestRenderMessage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		entry v2LogEntry
		want  string
	}{
		{
			name: "name preferred over hostname and id",
			entry: v2LogEntry{
				MessageRaw: "{CLIENT} connected",
				Parameters: map[string]v2Actor{
					"CLIENT": {ID: "aa:bb:cc:dd:ee:ff", Name: "camera", Hostname: "cam-host"},
				},
			},
			want: "camera connected",
		},
		{
			name: "hostname when no name",
			entry: v2LogEntry{
				MessageRaw: "{CLIENT} connected",
				Parameters: map[string]v2Actor{
					"CLIENT": {ID: "aa:bb:cc:dd:ee:ff", Hostname: "cam-host"},
				},
			},
			want: "cam-host connected",
		},
		{
			name: "id when no name or hostname",
			entry: v2LogEntry{
				MessageRaw: "{CLIENT} connected",
				Parameters: map[string]v2Actor{
					"CLIENT": {ID: "aa:bb:cc:dd:ee:ff"},
				},
			},
			want: "aa:bb:cc:dd:ee:ff connected",
		},
		{
			name: "unknown placeholder left intact",
			entry: v2LogEntry{
				MessageRaw: "{MYSTERY} did a thing",
				Parameters: map[string]v2Actor{},
			},
			want: "{MYSTERY} did a thing",
		},
		{
			name: "camelCase messageRaw variant",
			entry: v2LogEntry{
				MessageRawCamel: "{CLIENT} roamed",
				Parameters: map[string]v2Actor{
					"CLIENT": {Name: "phone"},
				},
			},
			want: "phone roamed",
		},
		{
			name:  "title fallback when no template",
			entry: v2LogEntry{TitleRaw: "Firmware updated"},
			want:  "Firmware updated",
		},
		{
			name:  "camelCase title fallback",
			entry: v2LogEntry{TitleRawCamel: "Port blocked"},
			want:  "Port blocked",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := tt.entry.renderMessage()
			if got != tt.want {
				t.Errorf("renderMessage() = %q, want %q", got, tt.want)
			}
		})
	}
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
