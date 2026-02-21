package domain

// Device represents a UniFi network device (AP, switch, gateway, etc.).
type Device struct {
	ID      string `json:"_id"      table:"id"`
	MAC     string `json:"mac"      table:"mac"`
	Name    string `json:"name"     table:"name"`
	Model   string `json:"model"    table:"model"`
	Type    string `json:"type"     table:"type"`
	State   int    `json:"state"    table:"state"`
	Adopted bool   `json:"adopted"  table:"adopted"`
	Version string `json:"version"  table:"version"`
	IP      string `json:"ip"       table:"ip"`
}
