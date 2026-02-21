package domain

// QoSRule represents a UniFi QoS rule (V2 API).
type QoSRule struct {
	ID      string `json:"_id"     table:"id"`
	Name    string `json:"name"    table:"name"`
	Enabled bool   `json:"enabled" table:"enabled"`
}
