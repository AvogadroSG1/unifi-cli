package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/domain"
)

// ErrClientNotFound is returned when a client cannot be found by MAC.
var ErrClientNotFound = errors.New("client not found")

// ErrClientNotFoundByIP is returned when a client cannot be found by IP.
var ErrClientNotFoundByIP = errors.New("no client found with IP")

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

	return nil, fmt.Errorf("%s: %w", ip, ErrClientNotFoundByIP)
}

// LookupByMAC finds a client by MAC address from the known clients list.
func (s *ClientService) LookupByMAC(ctx context.Context, mac string) (*domain.Client, error) {
	all, err := s.ListAll(ctx)
	if err != nil {
		return nil, err
	}

	for _, c := range all {
		if c.MAC == mac {
			return &c, nil
		}
	}

	return nil, fmt.Errorf("%w: %s", ErrClientNotFound, mac)
}

// Block blocks a client by MAC address.
func (s *ClientService) Block(ctx context.Context, mac string) error {
	payload := map[string]string{
		fieldCmd: "block-sta",
		fieldMAC: mac,
	}

	_, err := s.client.Post(ctx, "cmd/stamgr", payload)
	if err != nil {
		return fmt.Errorf("blocking client %s: %w", mac, err)
	}

	return nil
}

// Unblock unblocks a client by MAC address.
func (s *ClientService) Unblock(ctx context.Context, mac string) error {
	payload := map[string]string{
		fieldCmd: "unblock-sta",
		fieldMAC: mac,
	}

	_, err := s.client.Post(ctx, "cmd/stamgr", payload)
	if err != nil {
		return fmt.Errorf("unblocking client %s: %w", mac, err)
	}

	return nil
}

// Reconnect forces a client to disconnect and reconnect.
func (s *ClientService) Reconnect(ctx context.Context, mac string) error {
	payload := map[string]string{
		fieldCmd: "kick-sta",
		fieldMAC: mac,
	}

	_, err := s.client.Post(ctx, "cmd/stamgr", payload)
	if err != nil {
		return fmt.Errorf("reconnecting client %s: %w", mac, err)
	}

	return nil
}

// AuthorizeGuestParams holds parameters for guest authorization.
type AuthorizeGuestParams struct {
	MAC     string
	Minutes int
	Up      int // optional: upload bandwidth limit in Kbps
	Down    int // optional: download bandwidth limit in Kbps
	Bytes   int // optional: data transfer limit in MB
}

// AuthorizeGuest authorizes a guest client.
func (s *ClientService) AuthorizeGuest(ctx context.Context, params AuthorizeGuestParams) error {
	payload := map[string]any{
		fieldCmd:  "authorize-guest",
		fieldMAC:  params.MAC,
		"minutes": params.Minutes,
	}

	if params.Up > 0 {
		payload["up"] = params.Up
	}

	if params.Down > 0 {
		payload["down"] = params.Down
	}

	if params.Bytes > 0 {
		payload["bytes"] = params.Bytes
	}

	_, err := s.client.Post(ctx, "cmd/stamgr", payload)
	if err != nil {
		return fmt.Errorf("authorizing guest %s: %w", params.MAC, err)
	}

	return nil
}

// UnauthorizeGuest removes authorization for a guest client.
func (s *ClientService) UnauthorizeGuest(ctx context.Context, mac string) error {
	payload := map[string]string{
		fieldCmd: "unauthorize-guest",
		fieldMAC: mac,
	}

	_, err := s.client.Post(ctx, "cmd/stamgr", payload)
	if err != nil {
		return fmt.Errorf("unauthorizing guest %s: %w", mac, err)
	}

	return nil
}

// Rename renames a client. Requires a MAC→ID lookup first.
func (s *ClientService) Rename(ctx context.Context, mac, name string) error {
	found, err := s.LookupByMAC(ctx, mac)
	if err != nil {
		return err
	}

	payload := map[string]string{
		"name": name,
	}

	_, err = s.client.Put(ctx, "rest/user/"+found.ID, payload)
	if err != nil {
		return fmt.Errorf("renaming client %s: %w", mac, err)
	}

	return nil
}

// SetIPParams holds parameters for setting a client's fixed IP.
type SetIPParams struct {
	MAC        string
	FixedIP    string // optional: fixed IP address
	UseFixedIP *bool  // optional: enable/disable fixed IP
	DNSRecord  string // optional: local DNS record
	DNSEnabled *bool  // optional: enable/disable local DNS
}

// SetIP updates a client's IP configuration. Requires a MAC→ID lookup first.
func (s *ClientService) SetIP(ctx context.Context, params SetIPParams) error {
	found, err := s.LookupByMAC(ctx, params.MAC)
	if err != nil {
		return err
	}

	payload := map[string]any{}

	if params.FixedIP != "" {
		payload["fixed_ip"] = params.FixedIP
	}

	if params.UseFixedIP != nil {
		payload["use_fixedip"] = *params.UseFixedIP
	}

	if params.DNSRecord != "" {
		payload["local_dns_record"] = params.DNSRecord
	}

	if params.DNSEnabled != nil {
		payload["local_dns_record_enabled"] = *params.DNSEnabled
	}

	_, err = s.client.Put(ctx, "rest/user/"+found.ID, payload)
	if err != nil {
		return fmt.Errorf("setting IP for client %s: %w", params.MAC, err)
	}

	return nil
}
