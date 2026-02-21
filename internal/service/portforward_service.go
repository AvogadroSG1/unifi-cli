package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/domain"
)

// PortForwardService provides operations for port forwarding rules.
type PortForwardService struct {
	client *api.Client
}

// NewPortForwardService creates a PortForwardService.
func NewPortForwardService(client *api.Client) *PortForwardService {
	return &PortForwardService{client: client}
}

// List retrieves all port forwarding rules.
func (s *PortForwardService) List(ctx context.Context) ([]domain.PortForward, error) {
	data, err := s.client.Get(ctx, "rest/portforward")
	if err != nil {
		return nil, fmt.Errorf("listing port forwards: %w", err)
	}

	var rules []domain.PortForward
	if err := json.Unmarshal(data, &rules); err != nil {
		return nil, fmt.Errorf("parsing port forwards: %w", err)
	}

	return rules, nil
}

// GetRaw retrieves a single port forward rule as a raw map.
func (s *PortForwardService) GetRaw(ctx context.Context, id string) (map[string]any, error) {
	data, err := s.client.Get(ctx, fmt.Sprintf("rest/portforward/%s", id))
	if err != nil {
		return nil, fmt.Errorf("getting port forward %s: %w", id, err)
	}

	return parseFirstV1Object(data, "port forward")
}

// Toggle flips the enabled state of a port forward rule.
func (s *PortForwardService) Toggle(ctx context.Context, id string) (bool, error) {
	existing, err := s.GetRaw(ctx, id)
	if err != nil {
		return false, err
	}

	currentEnabled, _ := existing["enabled"].(bool)
	newEnabled := !currentEnabled

	payload := map[string]any{"enabled": newEnabled}

	_, err = s.client.Put(ctx, fmt.Sprintf("rest/portforward/%s", id), payload)
	if err != nil {
		return false, fmt.Errorf("toggling port forward %s: %w", id, err)
	}

	return newEnabled, nil
}

// Create creates a new port forwarding rule.
func (s *PortForwardService) Create(ctx context.Context, params map[string]any) (map[string]any, error) {
	data, err := s.client.Post(ctx, "rest/portforward", params)
	if err != nil {
		return nil, fmt.Errorf("creating port forward: %w", err)
	}

	return parseFirstV1Object(data, "port forward")
}

// Update merges updates into an existing port forwarding rule.
func (s *PortForwardService) Update(ctx context.Context, id string, updates map[string]any) error {
	existing, err := s.GetRaw(ctx, id)
	if err != nil {
		return err
	}

	for k, v := range updates {
		existing[k] = v
	}

	_, err = s.client.Put(ctx, fmt.Sprintf("rest/portforward/%s", id), existing)
	if err != nil {
		return fmt.Errorf("updating port forward %s: %w", id, err)
	}

	return nil
}

// Delete deletes a port forwarding rule.
func (s *PortForwardService) Delete(ctx context.Context, id string) error {
	_, err := s.client.Delete(ctx, fmt.Sprintf("rest/portforward/%s", id))
	if err != nil {
		return fmt.Errorf("deleting port forward %s: %w", id, err)
	}

	return nil
}
