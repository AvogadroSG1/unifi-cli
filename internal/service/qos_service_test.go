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
