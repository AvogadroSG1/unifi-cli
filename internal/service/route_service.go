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
