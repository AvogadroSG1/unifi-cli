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
	require.ErrorIs(t, err, ErrRequired)
	assert.Contains(t, err.Error(), "name")

	err = Required("name", "   ")
	require.Error(t, err)
	require.ErrorIs(t, err, ErrRequired)
	assert.Contains(t, err.Error(), "name")
}

func TestMAC(t *testing.T) {
	t.Parallel()

	assert.NoError(t, MAC("aa:bb:cc:dd:ee:ff"))
	assert.NoError(t, MAC("AA:BB:CC:DD:EE:FF"))
	assert.NoError(t, MAC("00:11:22:33:44:55"))

	require.Error(t, MAC(""))
	require.Error(t, MAC("aabbccddeeff"))
	require.Error(t, MAC("aa:bb:cc:dd:ee"))
	require.Error(t, MAC("aa:bb:cc:dd:ee:ff:00"))
	require.Error(t, MAC("zz:bb:cc:dd:ee:ff"))
	require.Error(t, MAC("aa-bb-cc-dd-ee-ff"))
}

func TestCIDR(t *testing.T) {
	t.Parallel()

	assert.NoError(t, CIDR("192.168.1.0/24"))
	assert.NoError(t, CIDR("10.0.0.0/8"))
	assert.NoError(t, CIDR("fd00::/64"))

	require.Error(t, CIDR("192.168.1.0"))
	require.Error(t, CIDR("not-a-cidr"))
	require.Error(t, CIDR(""))
}

func TestPort(t *testing.T) {
	t.Parallel()

	assert.NoError(t, Port("1"))
	assert.NoError(t, Port("80"))
	assert.NoError(t, Port("443"))
	assert.NoError(t, Port("65535"))

	require.Error(t, Port("0"))
	require.Error(t, Port("65536"))
	require.Error(t, Port("-1"))
	require.Error(t, Port("abc"))
	require.Error(t, Port(""))
}

func TestPortOrRange(t *testing.T) {
	t.Parallel()

	assert.NoError(t, PortOrRange("80"))
	assert.NoError(t, PortOrRange("8000-8080"))
	assert.NoError(t, PortOrRange("1-65535"))

	require.Error(t, PortOrRange("0"))
	require.Error(t, PortOrRange("8080-8000"))
	require.Error(t, PortOrRange("80-80"))
	require.Error(t, PortOrRange("abc"))
	require.Error(t, PortOrRange("80-abc"))
}

func TestIP(t *testing.T) {
	t.Parallel()

	assert.NoError(t, IP("192.168.1.1"))
	assert.NoError(t, IP("10.0.0.1"))
	assert.NoError(t, IP("::1"))
	assert.NoError(t, IP("fe80::1"))

	require.Error(t, IP(""))
	require.Error(t, IP("not-an-ip"))
	require.Error(t, IP("999.999.999.999"))
	require.Error(t, IP("192.168.1"))
}

func TestOneOfEach(t *testing.T) {
	t.Parallel()

	allowed := []string{"LOW", "MEDIUM", "HIGH", "VERY_HIGH"}

	assert.NoError(t, OneOfEach("severity", nil, allowed))
	assert.NoError(t, OneOfEach("severity", []string{"LOW"}, allowed))
	assert.NoError(t, OneOfEach("severity", []string{"HIGH", "VERY_HIGH"}, allowed))

	err := OneOfEach("severity", []string{"BOGUS"}, allowed)
	require.Error(t, err)
	require.ErrorIs(t, err, ErrNotAllowed)
	assert.Contains(t, err.Error(), "severity")
	assert.Contains(t, err.Error(), "BOGUS")
	assert.Contains(t, err.Error(), "LOW")

	err = OneOfEach("severity", []string{"HIGH", "nope"}, allowed)
	require.Error(t, err)
	require.ErrorIs(t, err, ErrNotAllowed)
}
