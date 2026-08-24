package domain

// Client represents a UniFi network client (station).
//
// The RF fields are only populated by stat/sta (`clients list`); rest/user
// (`clients all`, `clients blocked`) does not return them. They are tagged
// table:"-" so those commands keep their narrow table, and `clients list`
// renders ClientListRow instead. JSON and YAML output carry them everywhere.
type Client struct {
	ID       string `json:"_id"      table:"id"`
	MAC      string `json:"mac"      table:"mac"`
	Name     string `json:"name"     table:"name"`
	Hostname string `json:"hostname" table:"hostname"`
	IP       string `json:"ip"       table:"ip"`
	RxBytes  int64  `json:"rx_bytes" table:"rx_bytes"`
	TxBytes  int64  `json:"tx_bytes" table:"tx_bytes"`
	Blocked  bool   `json:"blocked"  table:"blocked"`

	IsWired bool `json:"is_wired" table:"-"`
	// Signal and Noise are dBm. SNR is derived, not reported.
	Signal int `json:"signal" table:"-"`
	Noise  int `json:"noise"  table:"-"`
	// RSSI on this endpoint is a signal-above-noise figure, not the dBm value.
	// Prefer Signal.
	RSSI       int    `json:"rssi"        table:"-"`
	Channel    int    `json:"channel"     table:"-"`
	Radio      string `json:"radio"       table:"-"`
	RadioProto string `json:"radio_proto" table:"-"`
	TxRate     int64  `json:"tx_rate"     table:"-"`
	RxRate     int64  `json:"rx_rate"     table:"-"`
	// TxRetries and TxPackets are cumulative counters. The controller does not
	// report a retry percentage for clients (unlike radios), so it is computed.
	TxRetries    int64  `json:"tx_retries"   table:"-"`
	TxPackets    int64  `json:"tx_packets"   table:"-"`
	APMAC        string `json:"ap_mac"       table:"-"`
	ESSID        string `json:"essid"        table:"-"`
	Satisfaction int    `json:"satisfaction" table:"-"`
}

// ClientListRow is the view rendered by `clients list`.
//
// The table-tagged fields are formatted for reading: RF columns are strings so
// a wired client shows a dash rather than a misleading zero. Everything the
// narrower pre-RF struct exposed is still carried, tagged table:"-", so JSON
// and YAML consumers keep every field they had plus the new RF data.
type ClientListRow struct {
	Name    string `json:"name"    table:"name"`
	MAC     string `json:"mac"     table:"mac"`
	IP      string `json:"ip"      table:"ip"`
	AP      string `json:"ap"      table:"ap"`
	Band    string `json:"band"    table:"band"`
	Channel string `json:"channel" table:"channel"`
	Proto   string `json:"proto"   table:"proto"`
	Signal  string `json:"signal"  table:"signal"`
	SNR     string `json:"snr"     table:"snr"`
	Retry   string `json:"retry"   table:"retry%"`
	TxRate  string `json:"tx_rate" table:"tx_rate"`
	Blocked bool   `json:"blocked" table:"blocked"`

	// Machine-readable fields, hidden from the table to keep it legible.
	ID       string `json:"_id"      table:"-"`
	Hostname string `json:"hostname" table:"-"`
	ESSID    string `json:"essid"    table:"-"`
	IsWired  bool   `json:"is_wired" table:"-"`
	RxBytes  int64  `json:"rx_bytes" table:"-"`
	TxBytes  int64  `json:"tx_bytes" table:"-"`

	SignalDBm    int    `json:"signal_dbm"   table:"-"`
	NoiseDBm     int    `json:"noise_dbm"    table:"-"`
	ChannelNum   int    `json:"channel_num"  table:"-"`
	Radio        string `json:"radio"        table:"-"`
	TxRateKbps   int64  `json:"tx_rate_kbps" table:"-"`
	RxRateKbps   int64  `json:"rx_rate_kbps" table:"-"`
	TxRetries    int64  `json:"tx_retries"   table:"-"`
	TxPackets    int64  `json:"tx_packets"   table:"-"`
	Satisfaction int    `json:"satisfaction" table:"-"`

	// SNRDB and RetryPct are derived, not reported by the controller.
	// They are null for clients where they cannot be computed.
	SNRDB    *int     `json:"snr_db"    table:"-"`
	RetryPct *float64 `json:"retry_pct" table:"-"`
}
