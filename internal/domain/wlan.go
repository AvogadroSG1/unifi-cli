package domain

// WLAN represents a UniFi wireless network configuration.
//
// Only the four original fields carry table tags, so `wlans list` output is
// unchanged. `wlans get` renders the raw object, which includes everything the
// controller returns.
type WLAN struct {
	ID       string `json:"_id"      table:"id"`
	Name     string `json:"name"     table:"name"`
	Security string `json:"security" table:"security"`
	Enabled  bool   `json:"enabled"  table:"enabled"`

	WPAMode string `json:"wpa_mode" table:"-"`
	// WLANBand is the legacy singular form ("both"/"2g"/"5g"); WLANBands is the
	// newer array form. Controllers return both, and they must stay consistent.
	WLANBand  string   `json:"wlan_band"  table:"-"`
	WLANBands []string `json:"wlan_bands" table:"-"`
	HideSSID  bool     `json:"hide_ssid"  table:"-"`
	IsGuest   bool     `json:"is_guest"   table:"-"`
	PMFMode   string   `json:"pmf_mode"   table:"-"`

	// MulticastEnhanceEnabled converts multicast to unicast per client. mDNS
	// (Bonjour/HomeKit discovery) depends on it on congested channels, because
	// multicast frames are neither acknowledged nor retried.
	MulticastEnhanceEnabled bool `json:"mcastenhance_enabled" table:"-"`

	// MinrateSettingPreference gates the per-band minimum rates. The controller
	// recomputes the rates and discards manual values unless this is "manual".
	MinrateSettingPreference string `json:"minrate_setting_preference" table:"-"`
	MinrateNGEnabled         bool   `json:"minrate_ng_enabled"         table:"-"`
	MinrateNGDataRateKbps    int    `json:"minrate_ng_data_rate_kbps"  table:"-"`
	MinrateNAEnabled         bool   `json:"minrate_na_enabled"         table:"-"`
	MinrateNADataRateKbps    int    `json:"minrate_na_data_rate_kbps"  table:"-"`

	DTIMMode           string `json:"dtim_mode"            table:"-"`
	DTIMNG             int    `json:"dtim_ng"              table:"-"`
	DTIMNA             int    `json:"dtim_na"              table:"-"`
	FastRoamingEnabled bool   `json:"fast_roaming_enabled" table:"-"`
	BSSTransition      bool   `json:"bss_transition"       table:"-"`
	NetworkConfID      string `json:"networkconf_id"       table:"-"`
	UserGroupID        string `json:"usergroup_id"         table:"-"`
}
