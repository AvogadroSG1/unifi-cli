package domain

// FirewallPolicy represents a UniFi firewall policy (V2 API).
type FirewallPolicy struct {
	ID         string `json:"_id"        table:"id"`
	Name       string `json:"name"       table:"name"`
	Enabled    bool   `json:"enabled"    table:"enabled"`
	Predefined bool   `json:"predefined" table:"predefined"`
}

// FirewallZone represents a UniFi firewall zone (V2 API).
type FirewallZone struct {
	ID   string `json:"_id"  table:"id"`
	Name string `json:"name" table:"name"`
}

// IPGroup represents a UniFi IP group (V2 API).
type IPGroup struct {
	ID   string `json:"_id"  table:"id"`
	Name string `json:"name" table:"name"`
}
