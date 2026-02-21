package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/domain"
)

// QoSService provides operations for QoS rules (V2 API).
type QoSService struct {
	client *api.Client
}

// NewQoSService creates a QoSService.
func NewQoSService(client *api.Client) *QoSService {
	return &QoSService{client: client}
}

// List retrieves all QoS rules.
func (s *QoSService) List(ctx context.Context) ([]domain.QoSRule, error) {
	data, err := s.client.GetV2(ctx, "qos-rules")
	if err != nil {
		return nil, fmt.Errorf("listing QoS rules: %w", err)
	}

	var rules []domain.QoSRule
	if err := json.Unmarshal(data, &rules); err != nil {
		return nil, fmt.Errorf("parsing QoS rules: %w", err)
	}

	return rules, nil
}

// GetRaw retrieves a single QoS rule as a raw map.
func (s *QoSService) GetRaw(ctx context.Context, id string) (map[string]any, error) {
	data, err := s.client.GetV2(ctx, fmt.Sprintf("qos-rules/%s", id))
	if err != nil {
		return nil, fmt.Errorf("getting QoS rule %s: %w", id, err)
	}

	return parseV2Object(data, "QoS rule")
}

// Toggle flips the enabled state of a QoS rule.
func (s *QoSService) Toggle(ctx context.Context, id string) (bool, error) {
	existing, err := s.GetRaw(ctx, id)
	if err != nil {
		return false, err
	}

	currentEnabled, _ := existing["enabled"].(bool)
	newEnabled := !currentEnabled

	payload := map[string]any{"enabled": newEnabled}

	_, err = s.client.PutV2(ctx, fmt.Sprintf("qos-rules/%s", id), payload)
	if err != nil {
		return false, fmt.Errorf("toggling QoS rule %s: %w", id, err)
	}

	return newEnabled, nil
}

// Create creates a new QoS rule.
func (s *QoSService) Create(ctx context.Context, params map[string]any) (map[string]any, error) {
	data, err := s.client.PostV2(ctx, "qos-rules", params)
	if err != nil {
		return nil, fmt.Errorf("creating QoS rule: %w", err)
	}

	return parseV2Object(data, "QoS rule")
}

// Update merges updates into an existing QoS rule.
func (s *QoSService) Update(ctx context.Context, id string, updates map[string]any) error {
	existing, err := s.GetRaw(ctx, id)
	if err != nil {
		return err
	}

	for k, v := range updates {
		existing[k] = v
	}

	_, err = s.client.PutV2(ctx, fmt.Sprintf("qos-rules/%s", id), existing)
	if err != nil {
		return fmt.Errorf("updating QoS rule %s: %w", id, err)
	}

	return nil
}

// Delete deletes a QoS rule.
func (s *QoSService) Delete(ctx context.Context, id string) error {
	_, err := s.client.DeleteV2(ctx, fmt.Sprintf("qos-rules/%s", id))
	if err != nil {
		return fmt.Errorf("deleting QoS rule %s: %w", id, err)
	}

	return nil
}
