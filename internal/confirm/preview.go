package confirm

import (
	"fmt"
	"sort"
	"strings"
)

// FormatAction formats a simple action preview for display.
//
// Example output:
//
//	Action: Block client aa:bb:cc:dd:ee:ff
//	  Name: Peters Mac
//	  IP:   192.168.1.10
func FormatAction(action, resource, identifier string, details map[string]string) string {
	var b strings.Builder

	fmt.Fprintf(&b, "Action: %s %s %s\n", action, resource, identifier)

	if len(details) > 0 {
		// Sort keys for deterministic output.
		keys := make([]string, 0, len(details))
		for k := range details {
			keys = append(keys, k)
		}

		sort.Strings(keys)

		// Find max key length for alignment.
		maxLen := 0
		for _, k := range keys {
			if len(k) > maxLen {
				maxLen = len(k)
			}
		}

		for _, k := range keys {
			fmt.Fprintf(&b, "  %-*s  %s\n", maxLen, k+":", details[k])
		}
	}

	return b.String()
}

// FormatDiff formats an update preview showing old → new values.
//
// Example output:
//
//	Action: Update network "Office LAN" (abc123)
//	Changes:
//	  name: "Office LAN" → "Main Office LAN"
//	  vlan: 10 → 20
func FormatDiff(action, resource, identifier string, existing, updates map[string]any) string {
	var b strings.Builder

	fmt.Fprintf(&b, "Action: %s %s %s\n", action, resource, identifier)

	if len(updates) == 0 {
		b.WriteString("  (no changes)\n")

		return b.String()
	}

	b.WriteString("Changes:\n")

	// Sort keys for deterministic output.
	keys := make([]string, 0, len(updates))
	for k := range updates {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	for _, k := range keys {
		oldVal := existing[k]
		newVal := updates[k]

		fmt.Fprintf(&b, "  %s: %v → %v\n", k, formatValue(oldVal), formatValue(newVal))
	}

	return b.String()
}

func formatValue(v any) string {
	if v == nil {
		return "<unset>"
	}

	switch val := v.(type) {
	case string:
		return fmt.Sprintf("%q", val)
	default:
		return fmt.Sprintf("%v", val)
	}
}
