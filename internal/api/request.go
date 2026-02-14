package api

import "fmt"

// APIVersion represents the UniFi API version.
type APIVersion int

const (
	// V1 is the legacy API using /api/s/{site}/... paths.
	V1 APIVersion = iota
	// V2 is the newer API using /v2/api/site/{site}/... paths.
	V2
)

// RequestBuilder constructs API paths for both V1 and V2 endpoints.
type RequestBuilder struct {
	site    string
	isProxy bool // true for UniFi OS (adds /proxy/network prefix)
}

// NewRequestBuilder creates a RequestBuilder for the given site.
func NewRequestBuilder(site string, isProxy bool) *RequestBuilder {
	return &RequestBuilder{
		site:    site,
		isProxy: isProxy,
	}
}

// V1Path builds a V1 API path: /api/s/{site}/{suffix}
// For UniFi OS, prepends /proxy/network.
//
// Examples:
//   - V1Path("stat/sta")  → /api/s/default/stat/sta
//   - V1Path("rest/user") → /proxy/network/api/s/default/rest/user (UniFi OS)
func (rb *RequestBuilder) V1Path(suffix string) string {
	path := fmt.Sprintf("/api/s/%s/%s", rb.site, suffix)
	if rb.isProxy {
		return "/proxy/network" + path
	}

	return path
}

// V2Path builds a V2 API path: /v2/api/site/{site}/{suffix}
// For UniFi OS, prepends /proxy/network.
//
// Examples:
//   - V2Path("firewall-policies") → /v2/api/site/default/firewall-policies
//   - V2Path("trafficroutes")     → /proxy/network/v2/api/site/default/trafficroutes (UniFi OS)
func (rb *RequestBuilder) V2Path(suffix string) string {
	path := fmt.Sprintf("/v2/api/site/%s/%s", rb.site, suffix)
	if rb.isProxy {
		return "/proxy/network" + path
	}

	return path
}

// LoginPath returns the login endpoint path.
// UniFi OS uses /api/auth/login, Standalone uses /api/login.
func (rb *RequestBuilder) LoginPath() string {
	if rb.isProxy {
		return "/api/auth/login"
	}

	return "/api/login"
}

// LogoutPath returns the logout endpoint path.
func (rb *RequestBuilder) LogoutPath() string {
	if rb.isProxy {
		return "/api/auth/logout"
	}

	return "/api/logout"
}
