package domain

// SystemInfo contains core UniFi controller system information.
type SystemInfo struct {
	Version         string   `json:"version"         table:"version"`
	Build           string   `json:"build"           table:"build"`
	Hostname        string   `json:"hostname"        table:"hostname"`
	Name            string   `json:"name"            table:"name"`
	IPAddrs         []string `json:"ip_addrs"      table:"-"`
	IPAddr          string   `json:"-"               table:"ip"`
	Uptime          int64    `json:"uptime"          table:"uptime"`
	UptimeDisplay   string   `json:"-"               table:"uptime_display"`
	UpdateAvailable bool     `json:"update_available" table:"update"`
}

// NetworkHealth contains health data for a network subsystem.
type NetworkHealth struct {
	Subsystem       string `json:"subsystem"         table:"subsystem"`
	Status          string `json:"status"            table:"status"`
	NumUser         int    `json:"num_user"          table:"users"`
	NumGuest        int    `json:"num_guest"         table:"guests"`
	NumAP           int    `json:"num_ap"            table:"aps"`
	NumAdopted      int    `json:"num_adopted"       table:"adopted"`
	NumPending      int    `json:"num_pending"       table:"pending"`
	NumDisconnected int    `json:"num_disconnected"  table:"disconnected"`
	TxBytesR        int64  `json:"tx_bytes-r"        table:"-"`
	RxBytesR        int64  `json:"rx_bytes-r"        table:"-"`
}

// SiteSetting contains a site-level setting.
type SiteSetting struct {
	ID   string `json:"_id"   table:"id"`
	Key  string `json:"key"   table:"key"`
	Name string `json:"name"  table:"name"`
}

// SNMPSettings contains SNMP configuration.
type SNMPSettings struct {
	ID        string `json:"_id"        table:"id"`
	Key       string `json:"key"        table:"key"`
	Community string `json:"community"  table:"community"`
	Enabled   bool   `json:"enabled"    table:"enabled"`
}
