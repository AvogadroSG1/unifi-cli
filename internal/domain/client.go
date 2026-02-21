package domain

// Client represents a UniFi network client (station).
type Client struct {
	ID       string `json:"_id"      table:"id"`
	MAC      string `json:"mac"      table:"mac"`
	Name     string `json:"name"     table:"name"`
	Hostname string `json:"hostname" table:"hostname"`
	IP       string `json:"ip"       table:"ip"`
	RxBytes  int64  `json:"rx_bytes" table:"rx_bytes"`
	TxBytes  int64  `json:"tx_bytes" table:"tx_bytes"`
	Blocked  bool   `json:"blocked"  table:"blocked"`
}
