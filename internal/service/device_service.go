package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/domain"
)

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
