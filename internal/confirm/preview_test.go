package confirm

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFormatAction_WithDetails(t *testing.T) {
	t.Parallel()

	result := FormatAction("Block", "client", "aa:bb:cc:dd:ee:ff", map[string]string{
		"Name": "Peters Mac",
		"IP":   "192.168.1.10",
	})

	assert.Contains(t, result, "Action: Block client aa:bb:cc:dd:ee:ff")
	assert.Contains(t, result, "IP:")
	assert.Contains(t, result, "192.168.1.10")
	assert.Contains(t, result, "Name:")
	assert.Contains(t, result, "Peters Mac")
}

func TestFormatAction_NoDetails(t *testing.T) {
	t.Parallel()

	result := FormatAction("Reboot", "device", "aa:bb:cc:dd:ee:ff", nil)

	assert.Contains(t, result, "Action: Reboot device aa:bb:cc:dd:ee:ff")
	assert.NotContains(t, result, "  ")
}

func TestFormatDiff_WithChanges(t *testing.T) {
	t.Parallel()

	existing := map[string]any{
		"name": "Office LAN",
		"vlan": float64(10),
	}
	updates := map[string]any{
		"name": "Main Office LAN",
		"vlan": float64(20),
	}

	result := FormatDiff("Update", "network", `"Office LAN" (abc123)`, existing, updates)

	assert.Contains(t, result, `Action: Update network "Office LAN" (abc123)`)
	assert.Contains(t, result, "Changes:")
	assert.Contains(t, result, `name: "Office LAN"`)
	assert.Contains(t, result, `"Main Office LAN"`)
	assert.Contains(t, result, "vlan: 10")
	assert.Contains(t, result, "20")
}

func TestFormatDiff_NoChanges(t *testing.T) {
	t.Parallel()

	result := FormatDiff("Update", "network", "abc123", map[string]any{}, map[string]any{})

	assert.Contains(t, result, "(no changes)")
}

func TestFormatDiff_NilExisting(t *testing.T) {
	t.Parallel()

	updates := map[string]any{
		"name": "New Name",
	}

	result := FormatDiff("Update", "network", "abc123", nil, updates)

	assert.Contains(t, result, "name: <unset>")
	assert.Contains(t, result, `"New Name"`)
}

func TestFormatAction_DeterministicOrder(t *testing.T) {
	t.Parallel()

	details := map[string]string{
		"Zulu":  "last",
		"Alpha": "first",
		"Mike":  "middle",
	}

	result1 := FormatAction("Test", "resource", "id", details)
	result2 := FormatAction("Test", "resource", "id", details)

	assert.Equal(t, result1, result2, "output should be deterministic")
}
