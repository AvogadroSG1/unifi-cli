package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/domain"
)

// RouteService provides operations for static routes.
type RouteService struct {
	client *api.Client
}

// NewRouteService creates a RouteService.
func NewRouteService(client *api.Client) *RouteService {
	return &RouteService{client: client}
}

// List retrieves all static routes.
func (s *RouteService) List(ctx context.Context) ([]domain.Route, error) {
	data, err := s.client.Get(ctx, "rest/routing")
	if err != nil {
		return nil, fmt.Errorf("listing routes: %w", err)
	}

	var routes []domain.Route
	if err := json.Unmarshal(data, &routes); err != nil {
		return nil, fmt.Errorf("parsing routes: %w", err)
	}

	return routes, nil
}

// GetRaw retrieves a single route as a raw map.
func (s *RouteService) GetRaw(ctx context.Context, id string) (map[string]any, error) {
	data, err := s.client.Get(ctx, fmt.Sprintf("rest/routing/%s", id))
	if err != nil {
		return nil, fmt.Errorf("getting route %s: %w", id, err)
	}

	return parseFirstV1Object(data, "route")
}

// Create creates a new static route.
func (s *RouteService) Create(ctx context.Context, params map[string]any) (map[string]any, error) {
	data, err := s.client.Post(ctx, "rest/routing", params)
	if err != nil {
		return nil, fmt.Errorf("creating route: %w", err)
	}

	return parseFirstV1Object(data, "route")
}

// Update merges updates into an existing static route.
func (s *RouteService) Update(ctx context.Context, id string, updates map[string]any) error {
	existing, err := s.GetRaw(ctx, id)
	if err != nil {
		return err
	}

	for k, v := range updates {
		existing[k] = v
	}

	_, err = s.client.Put(ctx, fmt.Sprintf("rest/routing/%s", id), existing)
	if err != nil {
		return fmt.Errorf("updating route %s: %w", id, err)
	}

	return nil
}
