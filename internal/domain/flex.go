package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
)

// Sentinel errors for the lenient decoders.
var (
	// ErrUnexpectedJSONType is returned when a leniently-typed field arrives as
	// neither a JSON string nor a JSON number.
	ErrUnexpectedJSONType = errors.New("expected a JSON string or number")
	// ErrUnrecognisedChannel is returned for a channel string that is neither a
	// number nor "auto".
	ErrUnrecognisedChannel = errors.New("unrecognised radio channel")
)

// ChannelAuto is the canonical value for a radio on automatic channel selection.
// The controller reports this as the string "auto" rather than a number.
const ChannelAuto = 0

// RadioChannel decodes a UniFi radio channel, which arrives either as a number
// (access points) or as the string "auto" (gateways using automatic selection).
// "auto" canonicalises to ChannelAuto.
type RadioChannel int

// UnmarshalJSON implements json.Unmarshaler.
func (c *RadioChannel) UnmarshalJSON(data []byte) error {
	var n int
	if err := json.Unmarshal(data, &n); err == nil {
		*c = RadioChannel(n)
		return nil
	}

	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("radio channel: %w, got %s", ErrUnexpectedJSONType, data)
	}

	if s == "auto" {
		*c = ChannelAuto
		return nil
	}

	n, err := strconv.Atoi(s)
	if err != nil {
		return fmt.Errorf("%w: %q", ErrUnrecognisedChannel, s)
	}

	*c = RadioChannel(n)

	return nil
}

// MarshalJSON implements json.Marshaler.
func (c RadioChannel) MarshalJSON() ([]byte, error) {
	return json.Marshal(int(c))
}

// Int returns the channel number, or ChannelAuto for automatic selection.
func (c RadioChannel) Int() int { return int(c) }

// FlexString decodes a field the controller types inconsistently as either a
// JSON string or a JSON number. Radio `ht` is the motivating case: the same
// controller reports "20" on one radio and 20 on another.
type FlexString string

// UnmarshalJSON implements json.Unmarshaler.
func (f *FlexString) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*f = FlexString(s)
		return nil
	}

	var n json.Number
	if err := json.Unmarshal(data, &n); err != nil {
		return fmt.Errorf("%w, got %s", ErrUnexpectedJSONType, data)
	}

	*f = FlexString(n.String())

	return nil
}

// MarshalJSON implements json.Marshaler.
func (f FlexString) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(f))
}

// String returns the value as a string.
func (f FlexString) String() string { return string(f) }
