package domain

// Network represents a UniFi network configuration.
type Network struct {
	ID          string `json:"_id"          table:"id"`
	Name        string `json:"name"         table:"name"`
	Purpose     string `json:"purpose"      table:"purpose"`
	VLANEnabled bool   `json:"vlan_enabled" table:"vlan_enabled"`
	VLAN        int    `json:"vlan"         table:"vlan"`
	Enabled     bool   `json:"enabled"      table:"enabled"`
}
