package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/AvogadroSG1/unifi-cli/internal/domain"
)

// Errors returned by WLAN configuration operations.
var (
	// ErrWLANNotFound is returned when no WLAN matches a given name.
	ErrWLANNotFound = errors.New("WLAN not found")
	// ErrWLANNameAmbiguous is returned when a name matches more than one WLAN.
	ErrWLANNameAmbiguous = errors.New("WLAN name matches multiple networks")
	// ErrWLANWriteNotPersisted is returned when the controller accepts a WLAN
	// write with rc:ok but a read-back shows the values did not change.
	ErrWLANWriteNotPersisted = errors.New("controller accepted the WLAN update but did not persist it")
)

// Controller field names used on the WLAN object. fieldID, fieldEnabled,
// fieldCmd, and fieldMAC are also reused as generic payload/response keys by
// other services in this package (client, device, event, hotspot).
const (
	fieldID                       = "_id"
	fieldName                     = "name"
	fieldEnabled                  = "enabled"
	fieldCmd                      = "cmd"
	fieldMAC                      = "mac"
	fieldPassphrase               = "x_passphrase"
	fieldIAPPKey                  = "x_iapp_key"
	fieldPassword                 = "x_password"
	fieldMulticastEnhance         = "mcastenhance_enabled"
	fieldMinrateSettingPreference = "minrate_setting_preference"
	fieldMinrateNGDataRateKbps    = "minrate_ng_data_rate_kbps"
	fieldMinrateNGEnabled         = "minrate_ng_enabled"
	fieldMinrateNADataRateKbps    = "minrate_na_data_rate_kbps"
	fieldMinrateNAEnabled         = "minrate_na_enabled"
)

// redactedFields are secrets masked in any displayed WLAN object. They are
// still round-tripped unmodified on write -- the controller's full-object PUT
// requires them -- but they must never reach stdout or a confirmation preview.
var redactedFields = []string{fieldPassphrase, fieldIAPPKey}

// unverifiableFields cannot be checked after a write: the controller never
// returns them in the form they were sent.
var unverifiableFields = map[string]bool{
	fieldPassphrase: true,
	fieldIAPPKey:    true,
	fieldPassword:   true,
}

// absentMeansDefault lists keys the controller omits from a persisted object
// when they hold their default value. An absent key here means the default was
// applied, not that the write was dropped.
var absentMeansDefault = map[string]any{fieldEnabled: true}

// minrateRateFields maps a per-band minimum rate to the flag that enables it.
var minrateRateFields = map[string]string{
	fieldMinrateNGDataRateKbps: fieldMinrateNGEnabled,
	fieldMinrateNADataRateKbps: fieldMinrateNAEnabled,
}

// LookupWLANByName finds a WLAN by its SSID, case-insensitively.
func (s *NetworkService) LookupWLANByName(ctx context.Context, name string) (*domain.WLAN, error) {
	wlans, err := s.ListWLANs(ctx)
	if err != nil {
		return nil, err
	}

	var matches []domain.WLAN

	for _, w := range wlans {
		if strings.EqualFold(w.Name, name) {
			matches = append(matches, w)
		}
	}

	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("%w: %s", ErrWLANNotFound, name)
	case 1:
		return &matches[0], nil
	default:
		return nil, fmt.Errorf("%w: %s", ErrWLANNameAmbiguous, name)
	}
}

// ApplyMinRateDependencies expands a minimum-rate change into the full set of
// fields the controller needs to honour it.
//
// A bare minrate_*_data_rate_kbps write is silently recomputed away: the
// controller only respects a manual rate when the rate mode is "manual" and
// the band's own enable flag is set. Values the caller supplied explicitly are
// left alone, so this only fills in what was omitted.
func ApplyMinRateDependencies(updates map[string]any) map[string]any {
	var rateFields []string

	for field := range minrateRateFields {
		if _, ok := updates[field]; ok {
			rateFields = append(rateFields, field)
		}
	}

	if len(rateFields) == 0 {
		return updates
	}

	sort.Strings(rateFields)

	expanded := make(map[string]any, len(updates)+len(rateFields)+1)
	for k, v := range updates {
		expanded[k] = v
	}

	if _, ok := expanded[fieldMinrateSettingPreference]; !ok {
		expanded[fieldMinrateSettingPreference] = "manual"
	}

	for _, field := range rateFields {
		enableField := minrateRateFields[field]
		if _, ok := expanded[enableField]; !ok {
			expanded[enableField] = true
		}
	}

	return expanded
}

// SetWLANConfig applies configuration changes to a WLAN and verifies they stuck.
//
// Unlike UpdateWLAN this expands min-rate dependencies and re-reads the object
// afterwards, because some controller versions answer the rest/wlanconf PUT
// with rc:ok and silently discard the write.
func (s *NetworkService) SetWLANConfig(ctx context.Context, id string, updates map[string]any) (map[string]any, error) {
	if len(updates) == 0 {
		return nil, nil
	}

	expanded := ApplyMinRateDependencies(updates)

	if err := s.UpdateWLAN(ctx, id, expanded); err != nil {
		return nil, err
	}

	if err := s.verifyWLANWrite(ctx, id, expanded); err != nil {
		return nil, err
	}

	return expanded, nil
}

// verifyWLANWrite re-reads a WLAN and reports any requested key that did not
// persist.
func (s *NetworkService) verifyWLANWrite(ctx context.Context, id string, requested map[string]any) error {
	current, err := s.GetRawWLAN(ctx, id)
	if err != nil {
		return fmt.Errorf("verifying WLAN update %s: %w", id, err)
	}

	var dropped []string

	for k, want := range requested {
		if unverifiableFields[k] {
			continue
		}

		got, present := current[k]
		if !present {
			// A missing key may just mean the controller omitted a default.
			if def, ok := absentMeansDefault[k]; ok && jsonEqual(def, want) {
				continue
			}

			dropped = append(dropped, fmt.Sprintf("%s (wanted %v, absent on read-back)", k, want))

			continue
		}

		if !jsonEqual(got, want) {
			dropped = append(dropped, fmt.Sprintf("%s (wanted %v, got %v)", k, want, got))
		}
	}

	if len(dropped) > 0 {
		sort.Strings(dropped)
		return fmt.Errorf("%w: %v", ErrWLANWriteNotPersisted, dropped)
	}

	return nil
}

// RedactWLAN returns a copy of a raw WLAN object with secrets masked.
// Use it on every display path; never on the merge path feeding a PUT.
func RedactWLAN(wlan map[string]any) map[string]any {
	redacted := make(map[string]any, len(wlan))
	for k, v := range wlan {
		redacted[k] = v
	}

	for _, field := range redactedFields {
		if v, ok := redacted[field]; ok {
			if s, isString := v.(string); isString && s == "" {
				continue
			}

			redacted[field] = "***REDACTED***"
		}
	}

	return redacted
}
