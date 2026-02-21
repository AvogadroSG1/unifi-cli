package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/domain"
)

// TrafficRouteService provides operations for traffic routes (V2 API).
type TrafficRouteService struct {
	client *api.Client
}

// NewTrafficRouteService creates a TrafficRouteService.
func NewTrafficRouteService(client *api.Client) *TrafficRouteService {
	return &TrafficRouteService{client: client}
}

// List retrieves all traffic routes.
func (s *TrafficRouteService) List(ctx context.Context) ([]domain.TrafficRoute, error) {
	data, err := s.client.GetV2(ctx, "trafficroutes")
	if err != nil {
		return nil, fmt.Errorf("listing traffic routes: %w", err)
	}

	var routes []domain.TrafficRoute
	if err := json.Unmarshal(data, &routes); err != nil {
		return nil, fmt.Errorf("parsing traffic routes: %w", err)
	}

	return routes, nil
}
