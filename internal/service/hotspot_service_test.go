package service

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHotspotService_ListVouchers(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/stat/voucher", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{
					"_id":         "v001",
					"code":        "12345-67890",
					"quota":       1,
					"duration":    1440,
					"create_time": 1700000000,
					"note":        "Guest access",
				},
				{
					"_id":         "v002",
					"code":        "11111-22222",
					"quota":       0,
					"duration":    480,
					"create_time": 1700001000,
					"note":        "",
				},
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewHotspotService(client)

	vouchers, err := svc.ListVouchers(ctx)
	require.NoError(t, err)

	require.Len(t, vouchers, 2)
	assert.Equal(t, "12345-67890", vouchers[0].Code)
	assert.Equal(t, 1, vouchers[0].Quota)
	assert.Equal(t, 1440, vouchers[0].Duration)
	assert.Equal(t, "Guest access", vouchers[0].Note)
	assert.Equal(t, 0, vouchers[1].Quota)
}
