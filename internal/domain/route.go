package domain

// Route represents a UniFi static route.
type Route struct {
	ID       string `json:"_id"                     table:"id"`
	Name     string `json:"name"                    table:"name"`
	Network  string `json:"static-route_network"    table:"network"`
	NextHop  string `json:"static-route_nexthop"    table:"nexthop"`
	Distance int    `json:"static-route_distance"   table:"distance"`
	Enabled  bool   `json:"enabled"                 table:"enabled"`
	Type     string `json:"type"                    table:"type"`
}
