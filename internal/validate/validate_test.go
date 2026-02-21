package validate

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequired(t *testing.T) {
	t.Parallel()

	assert.NoError(t, Required("name", "hello"))
	assert.NoError(t, Required("name", "a"))

	err := Required("name", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "name is required")

	err = Required("name", "   ")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "name is required")
}

func TestMAC(t *testing.T) {
	t.Parallel()

	assert.NoError(t, MAC("aa:bb:cc:dd:ee:ff"))
	assert.NoError(t, MAC("AA:BB:CC:DD:EE:FF"))
	assert.NoError(t, MAC("00:11:22:33:44:55"))

	assert.Error(t, MAC(""))
	assert.Error(t, MAC("aabbccddeeff"))
	assert.Error(t, MAC("aa:bb:cc:dd:ee"))
	assert.Error(t, MAC("aa:bb:cc:dd:ee:ff:00"))
	assert.Error(t, MAC("zz:bb:cc:dd:ee:ff"))
	assert.Error(t, MAC("aa-bb-cc-dd-ee-ff"))
}

func TestCIDR(t *testing.T) {
	t.Parallel()

	assert.NoError(t, CIDR("192.168.1.0/24"))
	assert.NoError(t, CIDR("10.0.0.0/8"))
	assert.NoError(t, CIDR("fd00::/64"))

	assert.Error(t, CIDR("192.168.1.0"))
	assert.Error(t, CIDR("not-a-cidr"))
	assert.Error(t, CIDR(""))
}

func TestPort(t *testing.T) {
	t.Parallel()

	assert.NoError(t, Port("1"))
	assert.NoError(t, Port("80"))
	assert.NoError(t, Port("443"))
	assert.NoError(t, Port("65535"))

	assert.Error(t, Port("0"))
	assert.Error(t, Port("65536"))
	assert.Error(t, Port("-1"))
	assert.Error(t, Port("abc"))
	assert.Error(t, Port(""))
}

func TestPortOrRange(t *testing.T) {
	t.Parallel()

	assert.NoError(t, PortOrRange("80"))
	assert.NoError(t, PortOrRange("8000-8080"))
	assert.NoError(t, PortOrRange("1-65535"))

	assert.Error(t, PortOrRange("0"))
	assert.Error(t, PortOrRange("8080-8000"))
	assert.Error(t, PortOrRange("80-80"))
	assert.Error(t, PortOrRange("abc"))
	assert.Error(t, PortOrRange("80-abc"))
}

func TestIP(t *testing.T) {
	t.Parallel()

	assert.NoError(t, IP("192.168.1.1"))
	assert.NoError(t, IP("10.0.0.1"))
	assert.NoError(t, IP("::1"))
	assert.NoError(t, IP("fe80::1"))

	assert.Error(t, IP(""))
	assert.Error(t, IP("not-an-ip"))
	assert.Error(t, IP("999.999.999.999"))
	assert.Error(t, IP("192.168.1"))
}
