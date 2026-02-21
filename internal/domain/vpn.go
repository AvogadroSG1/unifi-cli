package domain

// VPN represents a UniFi VPN configuration (filtered from networkconf).
type VPN struct {
	ID      string `json:"_id"      table:"id"`
	Name    string `json:"name"     table:"name"`
	Purpose string `json:"purpose"  table:"purpose"`
	VPNType string `json:"vpn_type" table:"vpn_type"`
	Enabled bool   `json:"enabled"  table:"enabled"`
}
