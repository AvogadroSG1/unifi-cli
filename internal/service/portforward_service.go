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
