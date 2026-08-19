package service

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// Device identifiers from testdata/devices.json, captured from a real controller.
const (
	// raiderOne is a UAL6 whose radios are named ra0/rai0 and whose 2.4 GHz
	// radio reports ht as the string "20".
	raiderOneMAC = "f4:e2:c6:64:f2:58"
	raiderOneID  = "65b58fb7c5ab9b592443a31e"
	// marauder is a UAP6MP whose radios are named wifi0/wifi1 and whose 2.4 GHz
	// radio reports ht as the integer 20.
	marauderMAC = "e4:38:83:45:8e:1d"
	marauderID  = "662d72fd4c554f7642013439"
	// baseStarOne is the gateway: it appears in stat/device but has no radios.
	baseStarOneMAC = "e4:38:83:2e:ca:f9"
	baseStarOneID  = "65820fd228ec06520a5b72e2"

	torchwoodID = "65b43d3277efa6152f1069e8"
)

// loadFixture reads a captured controller payload from testdata.
func loadFixture(t *testing.T, name string) []map[string]any {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(t, err)

	var items []map[string]any
	require.NoError(t, json.Unmarshal(raw, &items))

	return items
}

// v1Response wraps items in the V1 envelope the controller returns.
func v1Response(t *testing.T, items []map[string]any) []byte {
	t.Helper()

	body, err := json.Marshal(map[string]any{
		"meta": map[string]any{"rc": "ok"},
		"data": items,
	})
	require.NoError(t, err)

	return body
}

// fixtureByID returns the single item with the given _id.
func fixtureByID(t *testing.T, items []map[string]any, id string) map[string]any {
	t.Helper()

	for _, item := range items {
		if item["_id"] == id {
			return item
		}
	}

	t.Fatalf("no fixture item with _id %q", id)

	return nil
}
