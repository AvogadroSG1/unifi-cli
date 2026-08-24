package domain

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRadioChannel_UnmarshalJSON(t *testing.T) {
	t.Parallel()

	// Access points report a number; gateways on automatic selection report
	// the string "auto". Both must decode.
	for _, tc := range []struct {
		in   string
		want int
	}{
		{`11`, 11},
		{`"11"`, 11},
		{`"auto"`, ChannelAuto},
		{`0`, ChannelAuto},
	} {
		var c RadioChannel
		require.NoError(t, json.Unmarshal([]byte(tc.in), &c), "input %s", tc.in)
		assert.Equal(t, tc.want, c.Int(), "input %s", tc.in)
	}
}

func TestRadioChannel_UnmarshalJSON_Invalid(t *testing.T) {
	t.Parallel()

	var c RadioChannel
	require.Error(t, json.Unmarshal([]byte(`"not-a-channel"`), &c))
	require.Error(t, json.Unmarshal([]byte(`{}`), &c))
}

func TestRadioChannel_MarshalJSON(t *testing.T) {
	t.Parallel()

	out, err := json.Marshal(RadioChannel(36))
	require.NoError(t, err)
	assert.JSONEq(t, `36`, string(out))
}

func TestFlexString_UnmarshalJSON(t *testing.T) {
	t.Parallel()

	// The same controller reports radio ht as "20" on one radio and 20 on
	// another, so a strict type would fail the whole device list.
	for _, tc := range []struct {
		in   string
		want string
	}{
		{`"20"`, "20"},
		{`20`, "20"},
		{`"80"`, "80"},
		{`160`, "160"},
	} {
		var f FlexString
		require.NoError(t, json.Unmarshal([]byte(tc.in), &f), "input %s", tc.in)
		assert.Equal(t, tc.want, f.String(), "input %s", tc.in)
	}
}

func TestFlexString_RoundTrip(t *testing.T) {
	t.Parallel()

	var f FlexString
	require.NoError(t, json.Unmarshal([]byte(`20`), &f))

	out, err := json.Marshal(f)
	require.NoError(t, err)
	assert.JSONEq(t, `"20"`, string(out))
}
