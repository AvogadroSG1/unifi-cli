package domain

// UserGroup represents a UniFi user group with optional QoS limits.
type UserGroup struct {
	ID             string `json:"_id"               table:"id"`
	Name           string `json:"name"              table:"name"`
	QoSRateMaxDown int    `json:"qos_rate_max_down" table:"max_down"`
	QoSRateMaxUp   int    `json:"qos_rate_max_up"   table:"max_up"`
}
