package domain

// TrafficRoute represents a UniFi traffic route (V2 API).
type TrafficRoute struct {
	ID         string `json:"_id"                  table:"id"`
	Name       string `json:"name"                 table:"name"`
	Enabled    bool   `json:"enabled"              table:"enabled"`
	Interface  string `json:"interface"             table:"interface"`
	KillSwitch bool   `json:"kill_switch_enabled"  table:"kill_switch"`
}
