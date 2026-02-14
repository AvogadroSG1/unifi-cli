package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRequestBuilder_V1Path_Direct(t *testing.T) {
	t.Parallel()

	rb := NewRequestBuilder("default", false)

	tests := []struct {
		suffix   string
		expected string
	}{
		{"stat/sta", "/api/s/default/stat/sta"},
		{"rest/user", "/api/s/default/rest/user"},
		{"stat/sysinfo", "/api/s/default/stat/sysinfo"},
		{"cmd/stamgr", "/api/s/default/cmd/stamgr"},
		{"rest/portforward", "/api/s/default/rest/portforward"},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.expected, rb.V1Path(tt.suffix))
	}
}

func TestRequestBuilder_V1Path_Proxy(t *testing.T) {
	t.Parallel()

	rb := NewRequestBuilder("default", true)

	tests := []struct {
		suffix   string
		expected string
	}{
		{"stat/sta", "/proxy/network/api/s/default/stat/sta"},
		{"rest/user", "/proxy/network/api/s/default/rest/user"},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.expected, rb.V1Path(tt.suffix))
	}
}

func TestRequestBuilder_V2Path_Direct(t *testing.T) {
	t.Parallel()

	rb := NewRequestBuilder("default", false)

	tests := []struct {
		suffix   string
		expected string
	}{
		{"firewall-policies", "/v2/api/site/default/firewall-policies"},
		{"trafficroutes", "/v2/api/site/default/trafficroutes"},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.expected, rb.V2Path(tt.suffix))
	}
}

func TestRequestBuilder_V2Path_Proxy(t *testing.T) {
	t.Parallel()

	rb := NewRequestBuilder("default", true)

	expected := "/proxy/network/v2/api/site/default/firewall-policies"
	assert.Equal(t, expected, rb.V2Path("firewall-policies"))
}

func TestRequestBuilder_CustomSite(t *testing.T) {
	t.Parallel()

	rb := NewRequestBuilder("lab", false)

	assert.Equal(t, "/api/s/lab/stat/sta", rb.V1Path("stat/sta"))
	assert.Equal(t, "/v2/api/site/lab/trafficroutes", rb.V2Path("trafficroutes"))
}

func TestRequestBuilder_LoginPath(t *testing.T) {
	t.Parallel()

	direct := NewRequestBuilder("default", false)
	assert.Equal(t, "/api/login", direct.LoginPath())

	proxy := NewRequestBuilder("default", true)
	assert.Equal(t, "/api/auth/login", proxy.LoginPath())
}

func TestRequestBuilder_LogoutPath(t *testing.T) {
	t.Parallel()

	direct := NewRequestBuilder("default", false)
	assert.Equal(t, "/api/logout", direct.LogoutPath())

	proxy := NewRequestBuilder("default", true)
	assert.Equal(t, "/api/auth/logout", proxy.LogoutPath())
}
