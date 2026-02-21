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

// GetRawPolicy retrieves a single firewall policy as a raw map.
func (s *FirewallService) GetRawPolicy(ctx context.Context, id string) (map[string]any, error) {
	data, err := s.client.GetV2(ctx, fmt.Sprintf("firewall-policies/%s", id))
	if err != nil {
		return nil, fmt.Errorf("getting firewall policy %s: %w", id, err)
	}

	return parseV2Object(data, "firewall policy")
}

// TogglePolicy flips the enabled state of a firewall policy.
func (s *FirewallService) TogglePolicy(ctx context.Context, id string) (bool, error) {
	existing, err := s.GetRawPolicy(ctx, id)
	if err != nil {
		return false, err
	}

	currentEnabled, _ := existing["enabled"].(bool)
	newEnabled := !currentEnabled

	payload := map[string]any{"enabled": newEnabled}

	_, err = s.client.PutV2(ctx, fmt.Sprintf("firewall-policies/%s", id), payload)
	if err != nil {
		return false, fmt.Errorf("toggling firewall policy %s: %w", id, err)
	}

	return newEnabled, nil
}

// CreatePolicy creates a new firewall policy.
func (s *FirewallService) CreatePolicy(ctx context.Context, params map[string]any) (map[string]any, error) {
	data, err := s.client.PostV2(ctx, "firewall-policies", params)
	if err != nil {
		return nil, fmt.Errorf("creating firewall policy: %w", err)
	}

	return parseV2Object(data, "firewall policy")
}

// DeletePolicy deletes a firewall policy.
func (s *FirewallService) DeletePolicy(ctx context.Context, id string) error {
	_, err := s.client.DeleteV2(ctx, fmt.Sprintf("firewall-policies/%s", id))
	if err != nil {
		return fmt.Errorf("deleting firewall policy %s: %w", id, err)
	}

	return nil
}
