package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/domain"
)

// NetworkService provides operations for networks and WLANs.
type NetworkService struct {
	client *api.Client
}

// NewNetworkService creates a NetworkService.
func NewNetworkService(client *api.Client) *NetworkService {
	return &NetworkService{client: client}
}

// ListNetworks retrieves all network configurations.
func (s *NetworkService) ListNetworks(ctx context.Context) ([]domain.Network, error) {
	data, err := s.client.Get(ctx, "rest/networkconf")
	if err != nil {
		return nil, fmt.Errorf("listing networks: %w", err)
	}

	var networks []domain.Network
	if err := json.Unmarshal(data, &networks); err != nil {
		return nil, fmt.Errorf("parsing networks: %w", err)
	}

	return networks, nil
}

// ListWLANs retrieves all wireless network configurations.
func (s *NetworkService) ListWLANs(ctx context.Context) ([]domain.WLAN, error) {
	data, err := s.client.Get(ctx, "rest/wlanconf")
	if err != nil {
		return nil, fmt.Errorf("listing WLANs: %w", err)
	}

	var wlans []domain.WLAN
	if err := json.Unmarshal(data, &wlans); err != nil {
		return nil, fmt.Errorf("parsing WLANs: %w", err)
	}

	return wlans, nil
}
