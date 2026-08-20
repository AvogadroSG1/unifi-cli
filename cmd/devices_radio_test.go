package cmd

import (
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AvogadroSG1/unifi-cli/internal/domain"
	"github.com/AvogadroSG1/unifi-cli/internal/service"
)

// captureStderr runs fn with os.Stderr redirected and returns what it wrote.
func captureStderr(t *testing.T, fn func()) string {
	t.Helper()

	r, w, err := os.Pipe()
	require.NoError(t, err)

	original := os.Stderr
	os.Stderr = w

	defer func() { os.Stderr = original }()

	fn()
	require.NoError(t, w.Close())

	out, err := io.ReadAll(r)
	require.NoError(t, err)

	return string(out)
}

// This reproduces the state that produced a wrong channel plan: two APs on
// channel 6 and one on channel 11, so nothing was tuned to channel 1. The
// scan reported zero neighbours there, which read as "clean" when it actually
// meant "never looked at" -- channel 1 turned out to be the most crowded of
// the three.
func TestWarnUnscannedChannels_FlagsTheChannelNoRadioOccupies(t *testing.T) {
	radios := []domain.DeviceRadio{
		{Radio: "ng", Channel: 6},
		{Radio: "ng", Channel: 6},
		{Radio: "ng", Channel: 11},
	}

	scanned := service.OccupiedChannels(radios, "ng")
	require.Equal(t, []int{6, 11}, scanned)

	usage := service.SummariseChannels([]domain.NeighborAP{
		{BSSID: "a", Channel: 6, Signal: -55},
		{BSSID: "b", Channel: 11, Signal: -70},
	}, service.NonOverlapping24GHzChannels, scanned)

	out := captureStderr(t, func() { warnUnscannedChannels(usage, scanned) })

	assert.Contains(t, out, "Channel 1 was not scanned")
	assert.Contains(t, out, "unmeasured, not clear")
	assert.Contains(t, out, "6, 11", "the note should say which channels were covered")
}

func TestWarnUnscannedChannels_SilentWhenEveryChannelCovered(t *testing.T) {
	scanned := []int{1, 6, 11}

	usage := service.SummariseChannels([]domain.NeighborAP{
		{BSSID: "a", Channel: 1, Signal: -55},
	}, service.NonOverlapping24GHzChannels, scanned)

	out := captureStderr(t, func() { warnUnscannedChannels(usage, scanned) })

	assert.Empty(t, out, "no warning when every listed channel was measured")
}
