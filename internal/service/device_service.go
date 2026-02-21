package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/domain"
)

// ErrDeviceNotFound is returned when a device cannot be found by MAC.
var ErrDeviceNotFound = fmt.Errorf("device not found")

// DeviceService provides operations for network devices.
type DeviceService struct {
	client *api.Client
}

// NewDeviceService creates a DeviceService.
func NewDeviceService(client *api.Client) *DeviceService {
	return &DeviceService{client: client}
}

// List retrieves all adopted devices.
func (s *DeviceService) List(ctx context.Context) ([]domain.Device, error) {
	data, err := s.client.Get(ctx, "stat/device")
	if err != nil {
		return nil, fmt.Errorf("listing devices: %w", err)
	}

	var devices []domain.Device
	if err := json.Unmarshal(data, &devices); err != nil {
		return nil, fmt.Errorf("parsing devices: %w", err)
	}

	return devices, nil
}

// LookupByMAC finds a device by MAC address.
func (s *DeviceService) LookupByMAC(ctx context.Context, mac string) (*domain.Device, error) {
	devices, err := s.List(ctx)
	if err != nil {
		return nil, err
	}

	for _, d := range devices {
		if d.MAC == mac {
			return &d, nil
		}
	}

	return nil, fmt.Errorf("%w: %s", ErrDeviceNotFound, mac)
}

// Reboot restarts a device by MAC address.
func (s *DeviceService) Reboot(ctx context.Context, mac string) error {
	payload := map[string]string{
		"cmd": "restart",
		"mac": mac,
	}

	_, err := s.client.Post(ctx, "cmd/devmgr", payload)
	if err != nil {
		return fmt.Errorf("rebooting device %s: %w", mac, err)
	}

	return nil
}

// Rename renames a device. Requires a MAC→ID lookup first.
func (s *DeviceService) Rename(ctx context.Context, mac, name string) error {
	found, err := s.LookupByMAC(ctx, mac)
	if err != nil {
		return err
	}

	payload := map[string]string{
		"name": name,
	}

	_, err = s.client.Put(ctx, fmt.Sprintf("rest/device/%s", found.ID), payload)
	if err != nil {
		return fmt.Errorf("renaming device %s: %w", mac, err)
	}

	return nil
}

// Adopt adopts a device by MAC address.
func (s *DeviceService) Adopt(ctx context.Context, mac string) error {
	payload := map[string]string{
		"cmd": "adopt",
		"mac": mac,
	}

	_, err := s.client.Post(ctx, "cmd/devmgr", payload)
	if err != nil {
		return fmt.Errorf("adopting device %s: %w", mac, err)
	}

	return nil
}

// Upgrade triggers a firmware upgrade for a device by MAC address.
func (s *DeviceService) Upgrade(ctx context.Context, mac string) error {
	payload := map[string]string{
		"cmd": "upgrade",
		"mac": mac,
	}

	_, err := s.client.Post(ctx, "cmd/devmgr", payload)
	if err != nil {
		return fmt.Errorf("upgrading device %s: %w", mac, err)
	}

	return nil
}
