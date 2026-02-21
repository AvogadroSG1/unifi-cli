package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/domain"
)

// HotspotService provides operations for hotspot vouchers.
type HotspotService struct {
	client *api.Client
}

// NewHotspotService creates a HotspotService.
func NewHotspotService(client *api.Client) *HotspotService {
	return &HotspotService{client: client}
}

// ListVouchers retrieves all hotspot vouchers.
func (s *HotspotService) ListVouchers(ctx context.Context) ([]domain.Voucher, error) {
	data, err := s.client.Get(ctx, "stat/voucher")
	if err != nil {
		return nil, fmt.Errorf("listing vouchers: %w", err)
	}

	var vouchers []domain.Voucher
	if err := json.Unmarshal(data, &vouchers); err != nil {
		return nil, fmt.Errorf("parsing vouchers: %w", err)
	}

	return vouchers, nil
}
