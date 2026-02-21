package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/domain"
)

// ClientService provides operations for network clients.
type ClientService struct {
	client *api.Client
}

// NewClientService creates a ClientService.
func NewClientService(client *api.Client) *ClientService {
	return &ClientService{client: client}
}

// ListOnline retrieves currently connected clients.
func (s *ClientService) ListOnline(ctx context.Context) ([]domain.Client, error) {
	data, err := s.client.Get(ctx, "stat/sta")
	if err != nil {
		return nil, fmt.Errorf("listing online clients: %w", err)
	}

	var clients []domain.Client
	if err := json.Unmarshal(data, &clients); err != nil {
		return nil, fmt.Errorf("parsing online clients: %w", err)
	}

	return clients, nil
}

// ListAll retrieves all known clients, including offline.
func (s *ClientService) ListAll(ctx context.Context) ([]domain.Client, error) {
	data, err := s.client.Get(ctx, "rest/user")
	if err != nil {
		return nil, fmt.Errorf("listing all clients: %w", err)
	}

	var clients []domain.Client
	if err := json.Unmarshal(data, &clients); err != nil {
		return nil, fmt.Errorf("parsing all clients: %w", err)
	}

	return clients, nil
}

// ListBlocked retrieves clients that are currently blocked.
func (s *ClientService) ListBlocked(ctx context.Context) ([]domain.Client, error) {
	all, err := s.ListAll(ctx)
	if err != nil {
		return nil, err
	}

	var blocked []domain.Client

	for _, c := range all {
		if c.Blocked {
			blocked = append(blocked, c)
		}
	}

	return blocked, nil
}

// LookupByIP finds a client by IP address from the known clients list.
func (s *ClientService) LookupByIP(ctx context.Context, ip string) (*domain.Client, error) {
	all, err := s.ListAll(ctx)
	if err != nil {
		return nil, err
	}

	for _, c := range all {
		if c.IP == ip {
			return &c, nil
		}
	}

	return nil, fmt.Errorf("no client found with IP %s", ip)
}
