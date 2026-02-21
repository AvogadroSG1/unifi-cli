package service

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPortForwardService_List(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/rest/portforward", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"meta": map[string]string{"rc": "ok"},
			"data": []map[string]any{
				{
					"_id":      "pf001",
					"name":     "Web Server",
					"enabled":  true,
					"dst_port": "80",
					"fwd_port": "8080",
					"fwd":      "192.168.1.100",
					"proto":    "tcp",
				},
				{
					"_id":      "pf002",
					"name":     "SSH",
					"enabled":  false,
					"dst_port": "2222",
					"fwd_port": "22",
					"fwd":      "192.168.1.50",
					"proto":    "tcp",
				},
			},
		})
	})

	client, ctx := setupTestClient(t, mux)
	svc := NewPortForwardService(client)

	rules, err := svc.List(ctx)
	require.NoError(t, err)

	require.Len(t, rules, 2)
	assert.Equal(t, "Web Server", rules[0].Name)
	assert.True(t, rules[0].Enabled)
	assert.Equal(t, "80", rules[0].DstPort)
	assert.Equal(t, "8080", rules[0].FwdPort)
	assert.Equal(t, "192.168.1.100", rules[0].FwdIP)
	assert.Equal(t, "tcp", rules[0].Proto)
	assert.False(t, rules[1].Enabled)
}
