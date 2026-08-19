package validate

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Sentinel errors for radio input validation.
var (
	ErrInvalidBand    = errors.New("invalid band: must be 2g or 5g")
	ErrInvalidChannel = errors.New("invalid channel for band")
)

// Band codes as the controller names them in radio_table.
const (
	// RadioNG is the controller's band code for 2.4 GHz.
	RadioNG = "ng"
	// RadioNA is the controller's band code for 5 GHz.
	RadioNA = "na"
)

// bandAliases maps user-facing band names onto controller radio codes. The
// controller's own codes are accepted too, so `--band ng` works for anyone
// reading radio_table directly.
var bandAliases = map[string]string{
	"2g":     RadioNG,
	"2.4g":   RadioNG,
	"2.4ghz": RadioNG,
	"ng":     RadioNG,
	"5g":     RadioNA,
	"5ghz":   RadioNA,
	"na":     RadioNA,
}

// channelsByRadio lists the channels each band accepts.
//
// The 5 GHz set is the US (FCC) allocation, which is what this controller's
// country setting uses. Other regulatory domains differ -- notably channel 144
// and the UNII-4 range. The controller enforces its own regulatory rules and
// will reject an out-of-domain channel, so this is a fast-fail convenience,
// not the authority.
var channelsByRadio = map[string][]int{
	RadioNG: {1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14},
	RadioNA: {
		36, 40, 44, 48, // UNII-1
		52, 56, 60, 64, // UNII-2A (DFS)
		100, 104, 108, 112, 116, 120, 124, 128, 132, 136, 140, 144, // UNII-2C (DFS)
		149, 153, 157, 161, 165, // UNII-3
	},
}

// Band normalises a user-supplied band name to a controller radio code
// ("ng" or "na").
func Band(value string) (string, error) {
	radio, ok := bandAliases[strings.ToLower(strings.TrimSpace(value))]
	if !ok {
		return "", fmt.Errorf("%q: %w", value, ErrInvalidBand)
	}

	return radio, nil
}

// Channel validates a channel number against a controller radio code, as
// returned by Band. Channel 0 means automatic selection and is always allowed.
func Channel(radio string, channel int) error {
	if channel == 0 {
		return nil
	}

	allowed, ok := channelsByRadio[radio]
	if !ok {
		return fmt.Errorf("%q: %w", radio, ErrInvalidBand)
	}

	for _, c := range allowed {
		if c == channel {
			return nil
		}
	}

	return fmt.Errorf("%d: %w %s (allowed: %s)", channel, ErrInvalidChannel, radio, formatChannels(allowed))
}

func formatChannels(channels []int) string {
	sorted := make([]int, len(channels))
	copy(sorted, channels)
	sort.Ints(sorted)

	parts := make([]string, len(sorted))
	for i, c := range sorted {
		parts[i] = strconv.Itoa(c)
	}

	return strings.Join(parts, ", ")
}
