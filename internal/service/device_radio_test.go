package service

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// radioMux wires up the endpoints a radio read-modify-write touches. Any PUT
// body is captured, and subsequent reads of that device reflect the write so
// verification passes -- unless persist is false, which simulates a controller
// that answers rc:ok and silently discards the change.
func radioMux(t *testing.T, persist bool, captured *map[string]any) *http.ServeMux {
	t.Helper()

	devices := loadFixture(t, "devices.json")
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/s/default/stat/device", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(v1Response(t, devices))
	})

	macByID := map[string]string{
		raiderOneID:   raiderOneMAC,
		marauderID:    marauderMAC,
		baseStarOneID: baseStarOneMAC,
	}

	for _, id := range []string{raiderOneID, marauderID, baseStarOneID} {
		device := fixtureByID(t, devices, id)

		// Reads go through stat/device/{mac}; rest/device is write-only.
		mux.HandleFunc("GET /api/s/default/stat/device/"+macByID[id], func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write(v1Response(t, []map[string]any{device}))
		})

		mux.HandleFunc("PUT /api/s/default/rest/device/"+id, func(w http.ResponseWriter, r *http.Request) {
			var payload map[string]any
			if !assert.NoError(t, json.NewDecoder(r.Body).Decode(&payload)) {
				return
			}

			if captured != nil {
				*captured = payload
			}

			if persist {
				// Mirror the write back into the fixture so the read-back sees it.
				device["radio_table"] = payload["radio_table"]
			}

			_, _ = w.Write(v1Response(t, []map[string]any{device}))
		})
	}

	return mux
}

func TestDeviceService_ListRadios(t *testing.T) {
	t.Parallel()

	client, ctx := setupTestClient(t, radioMux(t, true, nil))

	radios, err := NewDeviceService(client).ListRadios(ctx)
	require.NoError(t, err)

	// Three access points with two radios each. The gateway has no radio_table
	// and must be skipped rather than error.
	assert.Len(t, radios, 6)

	for _, r := range radios {
		assert.NotEqual(t, "Base Star 1", r.Device, "gateway should not appear in the radio list")
	}

	var marauder24 int

	for i, r := range radios {
		if r.MAC == marauderMAC && r.Radio == "ng" {
			marauder24 = i
		}
	}

	got := radios[marauder24]
	assert.Equal(t, "2.4g", got.Band)
	assert.Equal(t, 6, got.Channel)
	assert.Equal(t, 20, got.Width)
	assert.Equal(t, 34, got.Clients)
	assert.Equal(t, 56, got.UtilTotal)
	// cu_total 56 - cu_self_tx 11 - cu_self_rx 0: the airtime this radio is
	// losing to other transmitters, which is the congestion signal.
	assert.Equal(t, 45, got.UtilOther)
	assert.InDelta(t, 14.0, got.TxRetriesPct, 0.001)
}

func TestDeviceService_ListRadios_HandlesHTAsStringAndNumber(t *testing.T) {
	t.Parallel()

	// Raider One reports ht as the string "20" while Marauder reports the
	// integer 20, in the same payload. A strict type would fail the whole list.
	client, ctx := setupTestClient(t, radioMux(t, true, nil))

	devices, err := NewDeviceService(client).List(ctx)
	require.NoError(t, err)

	hts := map[string]string{}

	for _, d := range devices {
		for _, r := range d.RadioTable {
			if r.Radio == "ng" {
				hts[d.MAC] = r.HT.String()
			}
		}
	}

	assert.Equal(t, "20", hts[raiderOneMAC])
	assert.Equal(t, "20", hts[marauderMAC])
}

func TestDeviceService_SetChannel_SendsWholeRadioTable(t *testing.T) {
	t.Parallel()

	var captured map[string]any

	client, ctx := setupTestClient(t, radioMux(t, true, &captured))

	require.NoError(t, NewDeviceService(client).SetChannel(ctx, marauderMAC, "ng", 1))

	// The controller requires the complete table, not just the changed entry.
	table, ok := captured["radio_table"].([]any)
	require.True(t, ok, "radio_table must be present in the PUT body")
	require.Len(t, table, 2)

	// Only radio_table is sent -- this is a partial device PUT.
	assert.Len(t, captured, 1)

	byRadio := map[string]map[string]any{}

	for _, entry := range table {
		e, ok := entry.(map[string]any)
		require.True(t, ok)
		byRadio[e["radio"].(string)] = e
	}

	assert.InDelta(t, 1.0, byRadio["ng"]["channel"], 0.001, "target radio channel should change")
	// The sibling radio must survive untouched, including fields the CLI does
	// not model.
	assert.InDelta(t, 48.0, byRadio["na"]["channel"], 0.001, "sibling radio must be preserved")
	assert.Equal(t, "wifi1", byRadio["na"]["name"])
	assert.InDelta(t, 26.0, byRadio["na"]["max_txpower"], 0.001)
}

func TestDeviceService_SetChannel_MatchesByInterfaceName(t *testing.T) {
	t.Parallel()

	var captured map[string]any

	client, ctx := setupTestClient(t, radioMux(t, true, &captured))

	// Interface names are model-dependent, so both the band code and the
	// driver name must resolve.
	require.NoError(t, NewDeviceService(client).SetChannel(ctx, marauderMAC, "wifi0", 11))

	table := captured["radio_table"].([]any)
	for _, entry := range table {
		e := entry.(map[string]any)
		if e["name"] == "wifi0" {
			assert.InDelta(t, 11.0, e["channel"], 0.001)
		}
	}
}

func TestDeviceService_SetChannel_UnknownRadio(t *testing.T) {
	t.Parallel()

	client, ctx := setupTestClient(t, radioMux(t, true, nil))

	err := NewDeviceService(client).SetChannel(ctx, marauderMAC, "6e", 37)
	require.ErrorIs(t, err, ErrRadioNotFound)
}

func TestDeviceService_SetChannel_DeviceWithoutRadios(t *testing.T) {
	t.Parallel()

	client, ctx := setupTestClient(t, radioMux(t, true, nil))

	// The gateway is returned by stat/device but has no radios at all.
	err := NewDeviceService(client).SetChannel(ctx, baseStarOneMAC, "ng", 1)
	require.ErrorIs(t, err, ErrNoRadios)
}

func TestDeviceService_SetChannel_DetectsSilentlyDiscardedWrite(t *testing.T) {
	t.Parallel()

	// Some controller versions answer the PUT with rc:ok and ignore it. A
	// non-erroring request is not evidence the change landed.
	client, ctx := setupTestClient(t, radioMux(t, false, nil))

	err := NewDeviceService(client).SetChannel(ctx, marauderMAC, "ng", 1)
	require.ErrorIs(t, err, ErrRadioWriteNotPersisted)
	assert.Contains(t, err.Error(), "channel")
}

func TestDeviceService_SetTxPower_SendsModeAndPreservesSiblings(t *testing.T) {
	t.Parallel()

	var captured map[string]any

	client, ctx := setupTestClient(t, radioMux(t, true, &captured))

	require.NoError(t, NewDeviceService(client).SetTxPower(ctx, marauderMAC, "ng", "medium", 0))

	table, ok := captured["radio_table"].([]any)
	require.True(t, ok, "radio_table must be present in the PUT body")
	require.Len(t, table, 2)

	byRadio := map[string]map[string]any{}

	for _, entry := range table {
		e, ok := entry.(map[string]any)
		require.True(t, ok)
		byRadio[e["radio"].(string)] = e
	}

	assert.Equal(t, "medium", byRadio["ng"]["tx_power_mode"])
	// A named step lets the firmware pick the value, so no explicit tx_power
	// is sent alongside it.
	assert.NotContains(t, byRadio["ng"], "tx_power")
	// The sibling radio must survive untouched.
	assert.InDelta(t, 48.0, byRadio["na"]["channel"], 0.001)
	assert.InDelta(t, 26.0, byRadio["na"]["max_txpower"], 0.001)
}

func TestDeviceService_SetTxPower_CustomSendsExplicitDBm(t *testing.T) {
	t.Parallel()

	var captured map[string]any

	client, ctx := setupTestClient(t, radioMux(t, true, &captured))

	require.NoError(t, NewDeviceService(client).SetTxPower(ctx, marauderMAC, "ng", "custom", 17))

	table := captured["radio_table"].([]any)

	for _, entry := range table {
		e := entry.(map[string]any)
		if e["radio"] == "ng" {
			assert.Equal(t, "custom", e["tx_power_mode"])
			assert.InDelta(t, 17.0, e["tx_power"], 0.001)
		}
	}
}

func TestDeviceService_SetTxPower_DetectsSilentlyDiscardedWrite(t *testing.T) {
	t.Parallel()

	client, ctx := setupTestClient(t, radioMux(t, false, nil))

	err := NewDeviceService(client).SetTxPower(ctx, marauderMAC, "ng", "medium", 0)
	require.ErrorIs(t, err, ErrRadioWriteNotPersisted)
	assert.Contains(t, err.Error(), "tx_power_mode")
}

func TestDeviceService_SetTxPower_UnknownRadio(t *testing.T) {
	t.Parallel()

	client, ctx := setupTestClient(t, radioMux(t, true, nil))

	err := NewDeviceService(client).SetTxPower(ctx, marauderMAC, "6e", "low", 0)
	require.ErrorIs(t, err, ErrRadioNotFound)
}

func TestDeviceService_RadioPowerRange(t *testing.T) {
	t.Parallel()

	client, ctx := setupTestClient(t, radioMux(t, true, nil))

	minDBm, maxDBm, err := NewDeviceService(client).RadioPowerRange(ctx, marauderMAC, "na")
	require.NoError(t, err)
	assert.Equal(t, 26, maxDBm)
	assert.GreaterOrEqual(t, maxDBm, minDBm)
}

func TestDeviceService_ListNeighbors_DedupesByBSSID(t *testing.T) {
	t.Parallel()

	rogue := loadFixture(t, "rogueap.json")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/stat/rogueap", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(v1Response(t, rogue))
	})

	client, ctx := setupTestClient(t, mux)

	neighbors, err := NewDeviceService(client).ListNeighbors(ctx, "")
	require.NoError(t, err)

	// Each AP reports the same neighbours, so the deduplicated set must be
	// smaller than the raw payload and contain no repeated BSSID.
	assert.Less(t, len(neighbors), len(rogue))

	seen := map[string]bool{}

	for _, n := range neighbors {
		assert.False(t, seen[n.BSSID], "BSSID %s appears twice", n.BSSID)
		seen[n.BSSID] = true
	}

	// Strongest first.
	for i := 1; i < len(neighbors); i++ {
		assert.GreaterOrEqual(t, neighbors[i-1].Signal, neighbors[i].Signal)
	}
}

func TestDeviceService_ListNeighbors_FiltersByBand(t *testing.T) {
	t.Parallel()

	rogue := loadFixture(t, "rogueap.json")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/s/default/stat/rogueap", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(v1Response(t, rogue))
	})

	client, ctx := setupTestClient(t, mux)

	neighbors, err := NewDeviceService(client).ListNeighbors(ctx, "ng")
	require.NoError(t, err)
	require.NotEmpty(t, neighbors)

	for _, n := range neighbors {
		assert.Equal(t, "2.4g", n.Band)
	}
}
