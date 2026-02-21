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

// GetRawNetwork retrieves a single network as a raw map.
func (s *NetworkService) GetRawNetwork(ctx context.Context, id string) (map[string]any, error) {
	data, err := s.client.Get(ctx, fmt.Sprintf("rest/networkconf/%s", id))
	if err != nil {
		return nil, fmt.Errorf("getting network %s: %w", id, err)
	}

	return parseFirstV1Object(data, "network")
}

// GetRawWLAN retrieves a single WLAN as a raw map.
func (s *NetworkService) GetRawWLAN(ctx context.Context, id string) (map[string]any, error) {
	data, err := s.client.Get(ctx, fmt.Sprintf("rest/wlanconf/%s", id))
	if err != nil {
		return nil, fmt.Errorf("getting WLAN %s: %w", id, err)
	}

	return parseFirstV1Object(data, "WLAN")
}

// ToggleWLAN flips the enabled state of a WLAN.
func (s *NetworkService) ToggleWLAN(ctx context.Context, id string) (bool, error) {
	existing, err := s.GetRawWLAN(ctx, id)
	if err != nil {
		return false, err
	}

	currentEnabled, _ := existing["enabled"].(bool)
	newEnabled := !currentEnabled

	payload := map[string]any{"enabled": newEnabled}

	_, err = s.client.Put(ctx, fmt.Sprintf("rest/wlanconf/%s", id), payload)
	if err != nil {
		return false, fmt.Errorf("toggling WLAN %s: %w", id, err)
	}

	return newEnabled, nil
}

// CreateNetwork creates a new network configuration.
func (s *NetworkService) CreateNetwork(ctx context.Context, params map[string]any) (map[string]any, error) {
	data, err := s.client.Post(ctx, "rest/networkconf", params)
	if err != nil {
		return nil, fmt.Errorf("creating network: %w", err)
	}

	return parseFirstV1Object(data, "network")
}

// UpdateNetwork merges updates into an existing network configuration.
func (s *NetworkService) UpdateNetwork(ctx context.Context, id string, updates map[string]any) error {
	existing, err := s.GetRawNetwork(ctx, id)
	if err != nil {
		return err
	}

	for k, v := range updates {
		existing[k] = v
	}

	_, err = s.client.Put(ctx, fmt.Sprintf("rest/networkconf/%s", id), existing)
	if err != nil {
		return fmt.Errorf("updating network %s: %w", id, err)
	}

	return nil
}

// DeleteNetwork deletes a network configuration.
func (s *NetworkService) DeleteNetwork(ctx context.Context, id string) error {
	_, err := s.client.Delete(ctx, fmt.Sprintf("rest/networkconf/%s", id))
	if err != nil {
		return fmt.Errorf("deleting network %s: %w", id, err)
	}

	return nil
}

// CreateWLAN creates a new wireless network.
func (s *NetworkService) CreateWLAN(ctx context.Context, params map[string]any) (map[string]any, error) {
	data, err := s.client.Post(ctx, "rest/wlanconf", params)
	if err != nil {
		return nil, fmt.Errorf("creating WLAN: %w", err)
	}

	return parseFirstV1Object(data, "WLAN")
}

// UpdateWLAN merges updates into an existing WLAN.
func (s *NetworkService) UpdateWLAN(ctx context.Context, id string, updates map[string]any) error {
	existing, err := s.GetRawWLAN(ctx, id)
	if err != nil {
		return err
	}

	for k, v := range updates {
		existing[k] = v
	}

	_, err = s.client.Put(ctx, fmt.Sprintf("rest/wlanconf/%s", id), existing)
	if err != nil {
		return fmt.Errorf("updating WLAN %s: %w", id, err)
	}

	return nil
}

// DeleteWLAN deletes a wireless network.
func (s *NetworkService) DeleteWLAN(ctx context.Context, id string) error {
	_, err := s.client.Delete(ctx, fmt.Sprintf("rest/wlanconf/%s", id))
	if err != nil {
		return fmt.Errorf("deleting WLAN %s: %w", id, err)
	}

	return nil
}
