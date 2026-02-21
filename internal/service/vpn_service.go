package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/domain"
)

// VPNService provides operations for VPN configurations.
// VPN configs are stored in networkconf and identified by purpose containing "vpn".
type VPNService struct {
	client *api.Client
}

// NewVPNService creates a VPNService.
func NewVPNService(client *api.Client) *VPNService {
	return &VPNService{client: client}
}

// List retrieves VPN configurations filtered from networkconf.
func (s *VPNService) List(ctx context.Context) ([]domain.VPN, error) {
	data, err := s.client.Get(ctx, "rest/networkconf")
	if err != nil {
		return nil, fmt.Errorf("listing VPN configs: %w", err)
	}

	var allNetworks []domain.VPN
	if err := json.Unmarshal(data, &allNetworks); err != nil {
		return nil, fmt.Errorf("parsing network configs: %w", err)
	}

	var vpns []domain.VPN

	for _, n := range allNetworks {
		if isVPNPurpose(n.Purpose) {
			vpns = append(vpns, n)
		}
	}

	return vpns, nil
}

// GetRaw retrieves a single VPN config as a raw map.
func (s *VPNService) GetRaw(ctx context.Context, id string) (map[string]any, error) {
	data, err := s.client.Get(ctx, fmt.Sprintf("rest/networkconf/%s", id))
	if err != nil {
		return nil, fmt.Errorf("getting VPN config %s: %w", id, err)
	}

	return parseFirstV1Object(data, "VPN config")
}

// Toggle flips the enabled state of a VPN configuration.
func (s *VPNService) Toggle(ctx context.Context, id string) (bool, error) {
	existing, err := s.GetRaw(ctx, id)
	if err != nil {
		return false, err
	}

	currentEnabled, _ := existing["enabled"].(bool)
	newEnabled := !currentEnabled

	payload := map[string]any{"enabled": newEnabled}

	_, err = s.client.Put(ctx, fmt.Sprintf("rest/networkconf/%s", id), payload)
	if err != nil {
		return false, fmt.Errorf("toggling VPN %s: %w", id, err)
	}

	return newEnabled, nil
}

// SetState explicitly sets the enabled state of a VPN configuration.
func (s *VPNService) SetState(ctx context.Context, id string, enabled bool) error {
	payload := map[string]any{"enabled": enabled}

	_, err := s.client.Put(ctx, fmt.Sprintf("rest/networkconf/%s", id), payload)
	if err != nil {
		return fmt.Errorf("setting VPN %s state: %w", id, err)
	}

	return nil
}

func isVPNPurpose(purpose string) bool {
	lower := strings.ToLower(purpose)

	return strings.Contains(lower, "vpn") ||
		strings.Contains(lower, "wireguard") ||
		strings.Contains(lower, "openvpn")
}
