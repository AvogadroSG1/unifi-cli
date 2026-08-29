package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/domain"
)

// Sentinel errors for system service.
var (
	ErrNoSystemInfo   = errors.New("no system info returned")
	ErrNoSNMPSettings = errors.New("no SNMP settings returned")
)

const (
	secondsPerMinute = 60
	secondsPerHour   = 3600
	secondsPerDay    = 86400
)

// SystemService provides operations for system information and health.
type SystemService struct {
	client *api.Client
}

// NewSystemService creates a SystemService.
func NewSystemService(client *api.Client) *SystemService {
	return &SystemService{client: client}
}

// GetSystemInfo retrieves controller system information.
func (s *SystemService) GetSystemInfo(ctx context.Context) (*domain.SystemInfo, error) {
	data, err := s.client.Get(ctx, "stat/sysinfo")
	if err != nil {
		return nil, fmt.Errorf("getting system info: %w", err)
	}

	var infos []domain.SystemInfo
	if err := json.Unmarshal(data, &infos); err != nil {
		return nil, fmt.Errorf("parsing system info: %w", err)
	}

	if len(infos) == 0 {
		return nil, ErrNoSystemInfo
	}

	info := &infos[0]

	// Populate display fields.
	if len(info.IPAddrs) > 0 {
		info.IPAddr = strings.Join(info.IPAddrs, ", ")
	}

	info.UptimeDisplay = formatUptime(info.Uptime)

	return info, nil
}

// GetNetworkHealth retrieves network health data.
func (s *SystemService) GetNetworkHealth(ctx context.Context) ([]domain.NetworkHealth, error) {
	data, err := s.client.Get(ctx, "stat/health")
	if err != nil {
		return nil, fmt.Errorf("getting network health: %w", err)
	}

	var health []domain.NetworkHealth
	if err := json.Unmarshal(data, &health); err != nil {
		return nil, fmt.Errorf("parsing network health: %w", err)
	}

	return health, nil
}

// GetSiteSettings retrieves site-level settings.
func (s *SystemService) GetSiteSettings(ctx context.Context) ([]domain.SiteSetting, error) {
	data, err := s.client.Get(ctx, "get/setting")
	if err != nil {
		return nil, fmt.Errorf("getting site settings: %w", err)
	}

	var settings []domain.SiteSetting
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil, fmt.Errorf("parsing site settings: %w", err)
	}

	return settings, nil
}

// GetSNMPSettings retrieves SNMP configuration.
func (s *SystemService) GetSNMPSettings(ctx context.Context) (*domain.SNMPSettings, error) {
	data, err := s.client.Get(ctx, "get/setting/snmp")
	if err != nil {
		return nil, fmt.Errorf("getting SNMP settings: %w", err)
	}

	var settings []domain.SNMPSettings
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil, fmt.Errorf("parsing SNMP settings: %w", err)
	}

	if len(settings) == 0 {
		return nil, ErrNoSNMPSettings
	}

	return &settings[0], nil
}

func formatUptime(seconds int64) string {
	days := seconds / secondsPerDay
	hours := (seconds % secondsPerDay) / secondsPerHour
	minutes := (seconds % secondsPerHour) / secondsPerMinute

	return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
}

// UpdateSNMPSettings updates SNMP configuration.
func (s *SystemService) UpdateSNMPSettings(ctx context.Context, enabled bool, community string) error {
	// GET existing settings to obtain the _id for the PUT.
	existing, err := s.GetSNMPSettings(ctx)
	if err != nil {
		return err
	}

	payload := map[string]any{
		fieldEnabled: enabled,
	}

	if community != "" {
		payload["community"] = community
	}

	_, err = s.client.Put(ctx, "set/setting/snmp/"+existing.ID, payload)
	if err != nil {
		return fmt.Errorf("updating SNMP settings: %w", err)
	}

	return nil
}
