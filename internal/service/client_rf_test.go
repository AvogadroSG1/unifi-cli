package service

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AvogadroSG1/unifi-cli/internal/domain"
)

// testWiredMAC stands in for any wired client's MAC in these tests.
const testWiredMAC = "aa:bb:cc:dd:ee:ff"

func TestRetryPct(t *testing.T) {
	t.Parallel()

	pct, ok := RetryPct(17544, 17997)
	require.True(t, ok)
	assert.InDelta(t, 97.48, pct, 0.01)

	// An idle client has no packets to divide by. Returning not-ok keeps NaN
	// and +Inf out of the output.
	_, ok = RetryPct(0, 0)
	assert.False(t, ok)

	_, ok = RetryPct(5, 0)
	assert.False(t, ok)
}

func TestToClientListRows_SortsWorstRetryFirst(t *testing.T) {
	t.Parallel()

	clients := []domain.Client{
		{MAC: "aa", Name: "good", TxRetries: 1, TxPackets: 1000},
		{MAC: "bb", Name: "bad", TxRetries: 900, TxPackets: 1000},
		{MAC: "cc", Name: "middling", TxRetries: 300, TxPackets: 1000},
	}

	rows := ToClientListRows(clients)

	assert.Equal(t, []string{"bad", "middling", "good"},
		[]string{rows[0].Name, rows[1].Name, rows[2].Name})
}

func TestToClientListRows_WiredClientHasNoRFValues(t *testing.T) {
	t.Parallel()

	rows := ToClientListRows([]domain.Client{
		{MAC: testWiredMAC, Hostname: "WorkLaptop", IsWired: true},
	})

	require.Len(t, rows, 1)
	row := rows[0]

	// A wired client has no RF data. Dashes beat zeros, which would read as a
	// real (and alarming) measurement.
	assert.Equal(t, "wired", row.Band)
	assert.Equal(t, notApplicable, row.Signal)
	assert.Equal(t, notApplicable, row.SNR)
	assert.Equal(t, notApplicable, row.Retry)
	assert.Nil(t, row.RetryPct)
	assert.Nil(t, row.SNRDB)
	assert.Equal(t, "WorkLaptop", row.Name, "hostname should stand in for a missing name")
}

func TestToClientListRows_IdleClientHasNoRetryFigure(t *testing.T) {
	t.Parallel()

	rows := ToClientListRows([]domain.Client{
		{MAC: "aa", Name: "idle", Radio: "ng", Signal: -50, Noise: -95},
	})

	assert.Equal(t, notApplicable, rows[0].Retry)
	assert.Nil(t, rows[0].RetryPct)
	// SNR is still computable from signal and noise.
	assert.Equal(t, "45", rows[0].SNR)
	require.NotNil(t, rows[0].SNRDB)
	assert.Equal(t, 45, *rows[0].SNRDB)
}

func TestClientService_ListOnline_ParsesRFFields(t *testing.T) {
	t.Parallel()

	clients := loadFixture(t, "clients.json")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/stat/sta", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(v1Response(t, clients))
	})

	client, ctx := setupTestClient(t, mux)

	got, err := NewClientService(client).ListOnline(ctx)
	require.NoError(t, err)

	var bulb domain.Client

	for _, c := range got {
		if c.Name == "Bulb - Entry Way" {
			bulb = c
		}
	}

	require.NotEmpty(t, bulb.MAC, "fixture should contain the worst-retry client")
	assert.Equal(t, -64, bulb.Signal)
	assert.Equal(t, -96, bulb.Noise)
	assert.Equal(t, int64(17544), bulb.TxRetries)
	assert.Equal(t, int64(17997), bulb.TxPackets)

	rows := ToClientListRows(got)
	assert.Equal(t, "Bulb - Entry Way", rows[0].Name, "worst retry rate should sort first")
	assert.Equal(t, "97.5", rows[0].Retry)
	assert.Equal(t, "32", rows[0].SNR)
}

func TestSummariseChannels(t *testing.T) {
	t.Parallel()

	usage := SummariseChannels([]domain.NeighborAP{
		{BSSID: "a", Channel: 6, Signal: -55},  // strong
		{BSSID: "b", Channel: 6, Signal: -70},  // medium
		{BSSID: "c", Channel: 6, Signal: -85},  // weak
		{BSSID: "d", Channel: 11, Signal: -60}, // medium: boundary is exclusive
	}, nil)

	require.Len(t, usage, 2)

	assert.Equal(t, 6, usage[0].Channel)
	assert.Equal(t, 3, usage[0].Total)
	assert.Equal(t, 1, usage[0].Strong)
	assert.Equal(t, 1, usage[0].Medium)
	assert.Equal(t, 1, usage[0].Weak)

	assert.Equal(t, 11, usage[1].Channel)
	assert.Equal(t, 1, usage[1].Medium)
}

func TestSummariseChannels_IncludesEmptyChannels(t *testing.T) {
	t.Parallel()

	// Channel 1 has no neighbours. It must still appear, because "clean" is
	// the answer being looked for and absence would hide it.
	usage := SummariseChannels([]domain.NeighborAP{
		{BSSID: "a", Channel: 6, Signal: -55},
		{BSSID: "b", Channel: 11, Signal: -70},
	}, NonOverlapping24GHzChannels)

	require.Len(t, usage, 3)
	assert.Equal(t, 1, usage[0].Channel)
	assert.Equal(t, 0, usage[0].Total)
	assert.Equal(t, 6, usage[1].Channel)
	assert.Equal(t, 1, usage[1].Total)
	assert.Equal(t, 11, usage[2].Channel)
}
