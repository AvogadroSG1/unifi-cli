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

// GetRaw retrieves a single traffic route as a raw map.
func (s *TrafficRouteService) GetRaw(ctx context.Context, id string) (map[string]any, error) {
	data, err := s.client.GetV2(ctx, fmt.Sprintf("trafficroutes/%s", id))
	if err != nil {
		return nil, fmt.Errorf("getting traffic route %s: %w", id, err)
	}

	return parseV2Object(data, "traffic route")
}

// Toggle flips the enabled state of a traffic route.
func (s *TrafficRouteService) Toggle(ctx context.Context, id string) (bool, error) {
	existing, err := s.GetRaw(ctx, id)
	if err != nil {
		return false, err
	}

	currentEnabled, _ := existing["enabled"].(bool)
	newEnabled := !currentEnabled

	payload := map[string]any{"enabled": newEnabled}

	_, err = s.client.PutV2(ctx, fmt.Sprintf("trafficroutes/%s", id), payload)
	if err != nil {
		return false, fmt.Errorf("toggling traffic route %s: %w", id, err)
	}

	return newEnabled, nil
}

// Delete deletes a traffic route.
func (s *TrafficRouteService) Delete(ctx context.Context, id string) error {
	_, err := s.client.DeleteV2(ctx, fmt.Sprintf("trafficroutes/%s", id))
	if err != nil {
		return fmt.Errorf("deleting traffic route %s: %w", id, err)
	}

	return nil
}
