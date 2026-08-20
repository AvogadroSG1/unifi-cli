package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"github.com/AvogadroSG1/unifi-cli/internal/domain"
	"github.com/AvogadroSG1/unifi-cli/internal/validate"
)

// Errors returned by the radio and neighbour operations.
var (
	// ErrNoRadios is returned for a device that has no radio_table at all --
	// gateways and switches, which stat/device returns alongside access points.
	ErrNoRadios = errors.New("device has no radios")
	// ErrRadioNotFound is returned when a device has radios but none match the
	// requested band or interface name.
	ErrRadioNotFound = errors.New("radio not found on device")
	// ErrRadioWriteNotPersisted is returned when the controller accepts a radio
	// write with rc:ok but a read-back shows the value did not change.
	ErrRadioWriteNotPersisted = errors.New("controller accepted the radio update but did not persist it")
)

// bandLabels maps controller radio codes to the labels used in output.
var bandLabels = map[string]string{
	"ng": "2.4g",
	"na": "5g",
	"6e": "6g",
}

// BandLabel returns a human-readable band name for a controller radio code,
// falling back to the code itself for bands we do not know about.
func BandLabel(radio string) string {
	if label, ok := bandLabels[radio]; ok {
		return label
	}

	return radio
}

// GetRaw retrieves a device as an untyped map, preserving fields the typed
// domain.Device does not model. Required for read-modify-write updates, where
// dropping unmodelled fields would clobber them.
//
// Devices are read through stat/device, not rest/device: the REST collection is
// write-only on this API and a GET against rest/device/{id} returns 404. Writes
// still go to rest/device/{id}.
func (s *DeviceService) GetRaw(ctx context.Context, mac string) (map[string]any, error) {
	data, err := s.client.Get(ctx, "stat/device/"+mac)
	if err != nil {
		return nil, fmt.Errorf("getting device %s: %w", mac, err)
	}

	device, err := parseFirstV1Object(data, "device")
	if err != nil {
		return nil, fmt.Errorf("getting device %s: %w", mac, err)
	}

	return device, nil
}

// ListRadios returns a flattened per-radio view across all access points.
//
// This is a pure transform over List() -- stat/device already carries both
// radio_table and radio_table_stats, so no extra request is made. Devices
// without radios are skipped rather than treated as an error.
func (s *DeviceService) ListRadios(ctx context.Context) ([]domain.DeviceRadio, error) {
	devices, err := s.List(ctx)
	if err != nil {
		return nil, err
	}

	var radios []domain.DeviceRadio

	for _, d := range devices {
		if len(d.RadioTable) == 0 {
			continue
		}

		// radio_table_stats keys off the driver interface name, which is stable
		// within a device even though it varies across models.
		statsByName := make(map[string]domain.RadioStats, len(d.RadioTableStats))
		for _, st := range d.RadioTableStats {
			statsByName[st.Name] = st
		}

		for _, r := range d.RadioTable {
			row := domain.DeviceRadio{
				Device:    d.Name,
				MAC:       d.MAC,
				Band:      BandLabel(r.Radio),
				Radio:     r.Radio,
				Interface: r.Name,
				Channel:   r.Channel.Int(),
				TxPower:   r.TxPower,
			}

			if st, ok := statsByName[r.Name]; ok {
				row.Channel = st.Channel.Int()
				row.Width = st.BW
				row.Clients = st.NumSta
				row.UtilTotal = st.CuTotal
				// Airtime consumed by everything other than this radio. A high
				// figure here means a congested channel, not a busy AP.
				row.UtilOther = st.CuTotal - st.CuSelfTx - st.CuSelfRx
				row.TxPower = st.TxPower
				row.TxRetriesPct = st.TxRetriesPct
				row.Satisfaction = st.Satisfaction
				row.State = st.State
			}

			radios = append(radios, row)
		}
	}

	return radios, nil
}

// UpdateRadio applies settings to one radio of a device.
//
// The controller requires the complete radio_table array on write, so the
// existing table is fetched, the matching entry is modified in place, and the
// whole array is sent back. Sibling radios are passed through untouched --
// including fields this CLI does not model.
//
// radioOrName matches against either the band code ("ng"/"na") or the driver
// interface name ("ra0"/"wifi0"), since the latter is model-dependent.
func (s *DeviceService) UpdateRadio(ctx context.Context, mac, radioOrName string, updates map[string]any) error {
	if len(updates) == 0 {
		return nil
	}

	device, err := s.GetRaw(ctx, mac)
	if err != nil {
		return err
	}

	id, ok := device["_id"].(string)
	if !ok || id == "" {
		return fmt.Errorf("device %s: missing _id in payload", mac)
	}

	table, err := radioTableOf(device)
	if err != nil {
		return fmt.Errorf("device %s: %w", mac, err)
	}

	matched := false

	for _, entry := range table {
		if !radioMatches(entry, radioOrName) {
			continue
		}

		for k, v := range updates {
			entry[k] = v
		}

		matched = true

		break
	}

	if !matched {
		return fmt.Errorf("device %s: %w: %s", mac, ErrRadioNotFound, radioOrName)
	}

	// A partial top-level PUT: only radio_table is sent, but that key must carry
	// the complete array. The existing Rename() proves partial device PUTs work.
	if _, err := s.client.Put(ctx, "rest/device/"+id, map[string]any{"radio_table": table}); err != nil {
		return fmt.Errorf("updating radio %s on device %s: %w", radioOrName, mac, err)
	}

	return s.verifyRadioUpdate(ctx, mac, radioOrName, updates)
}

// verifyRadioUpdate re-reads the device and confirms the requested keys stuck.
//
// Some controller versions answer a rest/ PUT with rc:ok and silently discard
// the write, so a non-erroring request is not evidence of success.
func (s *DeviceService) verifyRadioUpdate(ctx context.Context, mac, radioOrName string, updates map[string]any) error {
	device, err := s.GetRaw(ctx, mac)
	if err != nil {
		return fmt.Errorf("verifying radio update on %s: %w", mac, err)
	}

	table, err := radioTableOf(device)
	if err != nil {
		return fmt.Errorf("verifying radio update on %s: %w", mac, err)
	}

	for _, entry := range table {
		if !radioMatches(entry, radioOrName) {
			continue
		}

		var dropped []string

		for k, want := range updates {
			if !jsonEqual(entry[k], want) {
				dropped = append(dropped, fmt.Sprintf("%s (wanted %v, got %v)", k, want, entry[k]))
			}
		}

		if len(dropped) > 0 {
			sort.Strings(dropped)
			return fmt.Errorf("%w: %v", ErrRadioWriteNotPersisted, dropped)
		}

		return nil
	}

	return fmt.Errorf("verifying radio update on %s: %w: %s", mac, ErrRadioNotFound, radioOrName)
}

// SetChannel sets the channel of one radio on a device.
func (s *DeviceService) SetChannel(ctx context.Context, mac, radioOrName string, channel int) error {
	return s.UpdateRadio(ctx, mac, radioOrName, map[string]any{"channel": channel})
}

// SetTxPower sets the transmit power of one radio on a device.
//
// mode is one of low/medium/high/auto/custom. The dBm argument is only sent
// for "custom" -- for the named steps the firmware picks the value, and
// writing tx_power alongside them is ignored at best and confusing at worst.
//
// Reducing transmit power is the first step of RF tuning, ahead of channel
// planning: an AP transmitting far louder than its clients can answer produces
// oversized cells and clients that associate from beyond their own usable
// range, which shows up as TX retries rather than as poor signal.
func (s *DeviceService) SetTxPower(ctx context.Context, mac, radioOrName, mode string, dbm int) error {
	updates := map[string]any{"tx_power_mode": mode}
	if mode == validate.TxPowerCustom {
		updates["tx_power"] = dbm
	}

	return s.UpdateRadio(ctx, mac, radioOrName, updates)
}

// RadioPowerRange reports the dBm range a device advertises for one radio, so
// a custom value can be checked before it is sent. A zero/zero result means
// the device did not advertise a range.
func (s *DeviceService) RadioPowerRange(ctx context.Context, mac, radioOrName string) (minDBm, maxDBm int, err error) {
	device, err := s.GetRaw(ctx, mac)
	if err != nil {
		return 0, 0, err
	}

	table, err := radioTableOf(device)
	if err != nil {
		return 0, 0, fmt.Errorf("device %s: %w", mac, err)
	}

	for _, entry := range table {
		if !radioMatches(entry, radioOrName) {
			continue
		}

		return intFromAny(entry["min_txpower"]), intFromAny(entry["max_txpower"]), nil
	}

	return 0, 0, fmt.Errorf("device %s: %w: %s", mac, ErrRadioNotFound, radioOrName)
}

// intFromAny coerces a JSON number, which decodes as float64, to int. Values
// that are absent or of an unexpected type yield 0, which callers treat as
// "not advertised".
func intFromAny(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case json.Number:
		i, err := n.Int64()
		if err != nil {
			return 0
		}

		return int(i)
	default:
		return 0
	}
}

// radioTableOf extracts the radio_table array from a raw device payload as
// mutable maps.
func radioTableOf(device map[string]any) ([]map[string]any, error) {
	raw, ok := device["radio_table"].([]any)
	if !ok || len(raw) == 0 {
		return nil, ErrNoRadios
	}

	table := make([]map[string]any, 0, len(raw))

	for _, item := range raw {
		entry, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%w: malformed radio_table entry", ErrNoRadios)
		}

		table = append(table, entry)
	}

	return table, nil
}

// radioMatches reports whether a radio_table entry is the one identified by
// either its band code or its driver interface name.
func radioMatches(entry map[string]any, radioOrName string) bool {
	if radio, ok := entry["radio"].(string); ok && radio == radioOrName {
		return true
	}

	name, ok := entry["name"].(string)

	return ok && name == radioOrName
}

// jsonEqual compares a value read back from JSON against a value we sent.
// Numbers survive a JSON round trip as float64, so a sent int and a read-back
// float64 of the same value must compare equal.
func jsonEqual(got, want any) bool {
	gotNum, gotOK := toFloat(got)
	wantNum, wantOK := toFloat(want)

	if gotOK && wantOK {
		return gotNum == wantNum
	}

	return got == want
}

func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}
