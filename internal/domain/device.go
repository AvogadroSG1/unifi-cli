package domain

// Device represents a UniFi network device.
type Device struct {
	ID      string `json:"_id"     table:"id"`
	MAC     string `json:"mac"     table:"mac"`
	Name    string `json:"name"    table:"name"`
	Model   string `json:"model"   table:"model"`
	Type    string `json:"type"    table:"type"`
	State   int    `json:"state"   table:"state"`
	Adopted bool   `json:"adopted" table:"adopted"`
	Version string `json:"version" table:"version"`
	IP      string `json:"ip"      table:"ip"`

	// RadioTable is the per-radio configuration. Only access points populate it;
	// gateways and switches omit it entirely.
	RadioTable []Radio `json:"radio_table" table:"-"`
	// RadioTableStats is the per-radio runtime telemetry, joined to RadioTable on Name.
	RadioTableStats []RadioStats `json:"radio_table_stats" table:"-"`
}

// Radio is one entry of a device's radio_table (the configured state of a radio).
type Radio struct {
	// Name is the driver interface name. It is model-dependent -- UAL6 reports
	// ra0/rai0 while UAP6MP reports wifi0/wifi1 -- so it is only stable within a
	// single device. Match on Radio for band selection.
	Name string `json:"name"`
	// Radio is the band code: "ng" (2.4 GHz), "na" (5 GHz) or "6e" (6 GHz).
	Radio string `json:"radio"`
	// Channel is an int on access points but the string "auto" on gateways using
	// automatic selection, so it is decoded leniently. See Channel.Int.
	Channel RadioChannel `json:"channel"`
	// HT is the configured channel width. Controllers are inconsistent about its
	// type -- "20" on some radios and 20 on others, sometimes within one payload --
	// so it is decoded leniently. RadioStats.BW is the reliable width source.
	HT          FlexString `json:"ht"`
	TxPowerMode string     `json:"tx_power_mode"`
	TxPower     int        `json:"tx_power"`
	MaxTxPower  int        `json:"max_txpower"`
	MinTxPower  int        `json:"min_txpower"`
	MinRSSI     int        `json:"min_rssi"`
	HasDFS      bool       `json:"has_dfs"`
	NSS         int        `json:"nss"`
}

// RadioStats is one entry of a device's radio_table_stats (runtime telemetry).
type RadioStats struct {
	Name         string       `json:"name"`
	Radio        string       `json:"radio"`
	Channel      RadioChannel `json:"channel"`
	BW           int          `json:"bw"`
	TxPower      int          `json:"tx_power"`
	NumSta       int          `json:"num_sta"`
	CuTotal      int          `json:"cu_total"`
	CuSelfTx     int          `json:"cu_self_tx"`
	CuSelfRx     int          `json:"cu_self_rx"`
	TxPackets    int64        `json:"tx_packets"`
	TxRetries    int64        `json:"tx_retries"`
	TxRetriesPct float64      `json:"tx_retries_pct"`
	Satisfaction int          `json:"satisfaction"`
	State        string       `json:"state"`
}

// DeviceRadio is the flattened per-radio view rendered by `devices radios`.
// The table formatter reflects over struct tags and cannot render nesting, so
// the radio_table/radio_table_stats join is materialised into a flat row.
type DeviceRadio struct {
	Device    string `json:"device"    table:"device"`
	MAC       string `json:"mac"       table:"mac"`
	Band      string `json:"band"      table:"band"`
	Radio     string `json:"radio"     table:"radio"`
	Interface string `json:"interface" table:"interface"`
	Channel   int    `json:"channel"   table:"channel"`
	Width     int    `json:"width"     table:"width"`
	Clients   int    `json:"clients"   table:"clients"`
	// UtilTotal is total channel utilisation; UtilOther is the share attributable
	// to transmitters other than this radio (cu_total - cu_self_tx - cu_self_rx),
	// which is what distinguishes a busy AP from a congested channel.
	UtilTotal    int     `json:"util_total"     table:"util%"`
	UtilOther    int     `json:"util_other"     table:"other%"`
	TxPower      int     `json:"tx_power"       table:"tx_power"`
	TxRetriesPct float64 `json:"tx_retries_pct" table:"retry%"`
	Satisfaction int     `json:"satisfaction"   table:"satisfaction"`
	State        string  `json:"state"          table:"state"`
}

// NeighborAP is a deduplicated neighbouring access point from stat/rogueap.
type NeighborAP struct {
	BSSID string `json:"bssid" table:"bssid"`
	ESSID string `json:"essid" table:"essid"`
	Band  string `json:"band"  table:"band"`
	// Channel is the neighbour's channel. Note the controller's `rssi` field on
	// this endpoint is a 0-100 quality score, not dBm -- Signal is the dBm value.
	Channel  int    `json:"channel"  table:"channel"`
	BW       int    `json:"bw"       table:"width"`
	Signal   int    `json:"signal"   table:"signal"`
	Security string `json:"security" table:"security"`
	Age      int64  `json:"age"      table:"age"`
}
