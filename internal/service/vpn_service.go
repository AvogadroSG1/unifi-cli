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

func isVPNPurpose(purpose string) bool {
	lower := strings.ToLower(purpose)

	return strings.Contains(lower, "vpn") ||
		strings.Contains(lower, "wireguard") ||
		strings.Contains(lower, "openvpn")
}
