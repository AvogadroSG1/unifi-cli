package validate

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBand(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		in   string
		want string
	}{
		{"2g", RadioNG},
		{"2.4g", RadioNG},
		{"2.4GHz", RadioNG},
		{"NG", RadioNG},
		{" 5g ", RadioNA},
		{"5GHz", RadioNA},
		{"na", RadioNA},
	} {
		got, err := Band(tc.in)
		require.NoError(t, err, "input %q", tc.in)
		assert.Equal(t, tc.want, got, "input %q", tc.in)
	}
}

func TestBand_Invalid(t *testing.T) {
	t.Parallel()

	for _, in := range []string{"", "6g", "2.5g", "wifi0"} {
		_, err := Band(in)
		require.ErrorIs(t, err, ErrInvalidBand, "input %q", in)
	}
}

func TestChannel_Valid(t *testing.T) {
	t.Parallel()

	require.NoError(t, Channel(RadioNG, 1))
	require.NoError(t, Channel(RadioNG, 6))
	require.NoError(t, Channel(RadioNG, 11))
	require.NoError(t, Channel(RadioNA, 36))
	require.NoError(t, Channel(RadioNA, 161))

	// Zero means automatic selection and is valid on any band.
	require.NoError(t, Channel(RadioNG, 0))
	require.NoError(t, Channel(RadioNA, 0))
}

func TestChannel_RejectsWrongBand(t *testing.T) {
	t.Parallel()

	// A 5 GHz channel on the 2.4 GHz radio is the mistake most worth catching
	// before it reaches the controller.
	err := Channel(RadioNG, 36)
	require.ErrorIs(t, err, ErrInvalidChannel)
	assert.Contains(t, err.Error(), "allowed:")

	require.ErrorIs(t, Channel(RadioNA, 6), ErrInvalidChannel)
	require.ErrorIs(t, Channel(RadioNG, 15), ErrInvalidChannel)
}

func TestChannel_UnknownRadio(t *testing.T) {
	t.Parallel()

	require.ErrorIs(t, Channel("6e", 37), ErrInvalidBand)
}

func TestTxPowerMode(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		in   string
		want string
		ok   bool
	}{
		{TxPowerLow, TxPowerLow, true},
		{TxPowerMedium, TxPowerMedium, true},
		{TxPowerHigh, TxPowerHigh, true},
		{TxPowerAuto, TxPowerAuto, true},
		{TxPowerCustom, TxPowerCustom, true},
		{"  MEDIUM  ", TxPowerMedium, true},
		{"maximum", "", false},
		{"", "", false},
	} {
		got, err := TxPowerMode(tc.in)
		if tc.ok {
			require.NoError(t, err, tc.in)
			assert.Equal(t, tc.want, got)

			continue
		}

		require.ErrorIs(t, err, ErrInvalidTxPowerMode, tc.in)
	}
}

func TestTxPowerDBm(t *testing.T) {
	t.Parallel()

	require.NoError(t, TxPowerDBm(17, 6, 26))
	require.NoError(t, TxPowerDBm(6, 6, 26))
	require.NoError(t, TxPowerDBm(26, 6, 26))

	// A device that advertises no range cannot be checked against one.
	require.NoError(t, TxPowerDBm(99, 0, 0))

	require.ErrorIs(t, TxPowerDBm(5, 6, 26), ErrTxPowerOutOfRange)
	require.ErrorIs(t, TxPowerDBm(27, 6, 26), ErrTxPowerOutOfRange)
}
