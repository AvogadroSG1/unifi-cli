package domain

// WLAN represents a UniFi wireless network configuration.
type WLAN struct {
	ID       string `json:"_id"      table:"id"`
	Name     string `json:"name"     table:"name"`
	Security string `json:"security" table:"security"`
	Enabled  bool   `json:"enabled"  table:"enabled"`
}
