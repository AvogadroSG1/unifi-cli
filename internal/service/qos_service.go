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
