package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/domain"
)

// FirewallService provides operations for firewall policies, zones, and IP groups (V2 API).
type FirewallService struct {
	client *api.Client
}

// NewFirewallService creates a FirewallService.
func NewFirewallService(client *api.Client) *FirewallService {
	return &FirewallService{client: client}
}

// ListPolicies retrieves all firewall policies.
func (s *FirewallService) ListPolicies(ctx context.Context) ([]domain.FirewallPolicy, error) {
	data, err := s.client.GetV2(ctx, "firewall-policies")
	if err != nil {
		return nil, fmt.Errorf("listing firewall policies: %w", err)
	}

	var policies []domain.FirewallPolicy
	if err := json.Unmarshal(data, &policies); err != nil {
		return nil, fmt.Errorf("parsing firewall policies: %w", err)
	}

	return policies, nil
}

// ListZones retrieves all firewall zones.
func (s *FirewallService) ListZones(ctx context.Context) ([]domain.FirewallZone, error) {
	data, err := s.client.GetV2(ctx, "firewall/zones")
	if err != nil {
		return nil, fmt.Errorf("listing firewall zones: %w", err)
	}

	var zones []domain.FirewallZone
	if err := json.Unmarshal(data, &zones); err != nil {
		return nil, fmt.Errorf("parsing firewall zones: %w", err)
	}

	return zones, nil
}

// ListIPGroups retrieves all IP groups.
func (s *FirewallService) ListIPGroups(ctx context.Context) ([]domain.IPGroup, error) {
	data, err := s.client.GetV2(ctx, "ip-groups")
	if err != nil {
		return nil, fmt.Errorf("listing IP groups: %w", err)
	}

	var groups []domain.IPGroup
	if err := json.Unmarshal(data, &groups); err != nil {
		return nil, fmt.Errorf("parsing IP groups: %w", err)
	}

	return groups, nil
}
