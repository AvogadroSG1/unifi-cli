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
