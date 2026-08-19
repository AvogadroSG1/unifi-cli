package service

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AvogadroSG1/unifi-cli/internal/output"
)

// wlanMux serves the WLAN endpoints. Writes are mirrored back into the fixture
// when persist is true; when false the controller answers rc:ok and drops the
// change, which is a real behaviour of some controller versions.
func wlanMux(t *testing.T, persist bool, captured *map[string]any) *http.ServeMux {
	t.Helper()

	wlans := loadFixture(t, "wlanconf.json")
	torchwood := fixtureByID(t, wlans, torchwoodID)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/s/default/rest/wlanconf", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(v1Response(t, wlans))
	})

	mux.HandleFunc("GET /api/s/default/rest/wlanconf/"+torchwoodID, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(v1Response(t, []map[string]any{torchwood}))
	})

	mux.HandleFunc("PUT /api/s/default/rest/wlanconf/"+torchwoodID, func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		if !assert.NoError(t, json.NewDecoder(r.Body).Decode(&payload)) {
			return
		}

		if captured != nil {
			*captured = payload
		}

		if persist {
			for k, v := range payload {
				torchwood[k] = v
			}
		}

		_, _ = w.Write(v1Response(t, []map[string]any{torchwood}))
	})

	return mux
}

func TestApplyMinRateDependencies_ExpandsBareRateWrite(t *testing.T) {
	t.Parallel()

	// A lone rate value is silently recomputed away by the controller: the rate
	// mode must be manual and the band flag enabled for it to be honoured.
	got := ApplyMinRateDependencies(map[string]any{fieldMinrateNGDataRateKbps: 6000})

	assert.Equal(t, map[string]any{
		fieldMinrateNGDataRateKbps:    6000,
		fieldMinrateNGEnabled:         true,
		fieldMinrateSettingPreference: "manual",
	}, got)
}

func TestApplyMinRateDependencies_RespectsExplicitValues(t *testing.T) {
	t.Parallel()

	got := ApplyMinRateDependencies(map[string]any{
		fieldMinrateNADataRateKbps:    12000,
		fieldMinrateNAEnabled:         false,
		fieldMinrateSettingPreference: "auto",
	})

	assert.Equal(t, false, got[fieldMinrateNAEnabled], "caller's value must win")
	assert.Equal(t, "auto", got[fieldMinrateSettingPreference], "caller's value must win")
}

func TestApplyMinRateDependencies_LeavesUnrelatedUpdatesAlone(t *testing.T) {
	t.Parallel()

	in := map[string]any{fieldMulticastEnhance: true}
	got := ApplyMinRateDependencies(in)

	assert.Equal(t, in, got)
	assert.NotContains(t, got, fieldMinrateSettingPreference)
}

func TestNetworkService_SetWLANConfig_SendsMinRateTriple(t *testing.T) {
	t.Parallel()

	var captured map[string]any

	client, ctx := setupTestClient(t, wlanMux(t, true, &captured))

	_, err := NewNetworkService(client).SetWLANConfig(ctx, torchwoodID,
		map[string]any{fieldMinrateNGDataRateKbps: 6000})
	require.NoError(t, err)

	assert.InDelta(t, 6000.0, captured[fieldMinrateNGDataRateKbps], 0.001)
	assert.Equal(t, true, captured[fieldMinrateNGEnabled])
	assert.Equal(t, "manual", captured[fieldMinrateSettingPreference])
}

func TestNetworkService_SetWLANConfig_PreservesPassphrase(t *testing.T) {
	t.Parallel()

	var captured map[string]any

	client, ctx := setupTestClient(t, wlanMux(t, true, &captured))

	_, err := NewNetworkService(client).SetWLANConfig(ctx, torchwoodID,
		map[string]any{fieldMulticastEnhance: true})
	require.NoError(t, err)

	// The controller replaces the whole object on PUT, so an untouched
	// passphrase must still be sent or it would be wiped.
	assert.Equal(t, "test-x_passphrase", captured[fieldPassphrase])
	assert.Equal(t, "Torchwood", captured[fieldName])
	assert.Equal(t, true, captured[fieldMulticastEnhance])
}

func TestNetworkService_SetWLANConfig_DetectsSilentlyDiscardedWrite(t *testing.T) {
	t.Parallel()

	client, ctx := setupTestClient(t, wlanMux(t, false, nil))

	_, err := NewNetworkService(client).SetWLANConfig(ctx, torchwoodID,
		map[string]any{fieldMulticastEnhance: true})

	require.ErrorIs(t, err, ErrWLANWriteNotPersisted)
	assert.Contains(t, err.Error(), fieldMulticastEnhance)
}

func TestNetworkService_LookupWLANByName(t *testing.T) {
	t.Parallel()

	client, ctx := setupTestClient(t, wlanMux(t, true, nil))
	svc := NewNetworkService(client)

	wlan, err := svc.LookupWLANByName(ctx, "torchwood")
	require.NoError(t, err)
	assert.Equal(t, torchwoodID, wlan.ID, "lookup should be case-insensitive")

	_, err = svc.LookupWLANByName(ctx, "Nonexistent")
	require.ErrorIs(t, err, ErrWLANNotFound)
}

func TestNetworkService_ListWLANs_ParsesConfigFields(t *testing.T) {
	t.Parallel()

	client, ctx := setupTestClient(t, wlanMux(t, true, nil))

	wlans, err := NewNetworkService(client).ListWLANs(ctx)
	require.NoError(t, err)

	var torchwood = wlans[0]

	for _, w := range wlans {
		if w.ID == torchwoodID {
			torchwood = w
		}
	}

	assert.Equal(t, 1000, torchwood.MinrateNGDataRateKbps)
	assert.True(t, torchwood.MinrateNGEnabled)
	assert.Equal(t, "auto", torchwood.MinrateSettingPreference)
	assert.False(t, torchwood.MulticastEnhanceEnabled)
	assert.Equal(t, "disabled", torchwood.PMFMode)
	assert.Equal(t, []string{"2g", "5g"}, torchwood.WLANBands)
}

func TestRedactWLAN(t *testing.T) {
	t.Parallel()

	original := map[string]any{
		fieldName:       "Torchwood",
		fieldPassphrase: "hunter2",
		fieldIAPPKey:    "deadbeef",
	}

	redacted := RedactWLAN(original)

	assert.Equal(t, "***REDACTED***", redacted[fieldPassphrase])
	assert.Equal(t, "***REDACTED***", redacted[fieldIAPPKey])
	assert.Equal(t, "Torchwood", redacted[fieldName])

	// Redaction must not mutate the object used for the write path.
	assert.Equal(t, "hunter2", original[fieldPassphrase])
}

func TestRedactWLAN_MaskedInEveryOutputFormat(t *testing.T) {
	t.Parallel()

	wlan := map[string]any{
		fieldID:         torchwoodID,
		fieldName:       "Torchwood",
		fieldPassphrase: "correct-horse-battery-staple",
		fieldIAPPKey:    "0000000000000000deadbeefcafef00d",
	}

	for _, format := range []string{"table", "json", "yaml"} {
		var buf bytes.Buffer

		require.NoError(t, output.NewFormatter(format).Format(&buf, RedactWLAN(wlan)))

		rendered := buf.String()
		assert.NotContains(t, rendered, "correct-horse-battery-staple", "format %s leaked the passphrase", format)
		assert.NotContains(t, rendered, "0000000000000000deadbeefcafef00d", "format %s leaked the IAPP key", format)
		assert.Contains(t, rendered, "Torchwood", "format %s should still render the SSID", format)
	}
}
