package domain

// PortForward represents a UniFi port forwarding rule.
type PortForward struct {
	ID      string `json:"_id"      table:"id"`
	Name    string `json:"name"     table:"name"`
	Enabled bool   `json:"enabled"  table:"enabled"`
	DstPort string `json:"dst_port" table:"dst_port"`
	FwdPort string `json:"fwd_port" table:"fwd_port"`
	FwdIP   string `json:"fwd"      table:"fwd_ip"`
	Proto   string `json:"proto"    table:"proto"`
}
