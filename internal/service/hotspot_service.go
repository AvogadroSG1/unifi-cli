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

// CreateVoucherParams holds parameters for voucher creation.
type CreateVoucherParams struct {
	ExpireMinutes int
	Count         int
	Quota         int    // 0 = unlimited
	Note          string // optional
	Up            int    // optional: upload bandwidth limit in Kbps
	Down          int    // optional: download bandwidth limit in Kbps
	Bytes         int    // optional: data transfer limit in MB
}

// CreateVoucher creates hotspot vouchers.
func (s *HotspotService) CreateVoucher(ctx context.Context, params CreateVoucherParams) error {
	payload := map[string]any{
		fieldCmd: "create-voucher",
		"expire": params.ExpireMinutes,
		"n":      params.Count,
	}

	if params.Quota > 0 {
		payload["quota"] = params.Quota
	}

	if params.Note != "" {
		payload["note"] = params.Note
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

	_, err := s.client.Post(ctx, "cmd/hotspot", payload)
	if err != nil {
		return fmt.Errorf("creating voucher: %w", err)
	}

	return nil
}

// RevokeVoucher revokes a voucher by ID.
func (s *HotspotService) RevokeVoucher(ctx context.Context, id string) error {
	payload := map[string]string{
		fieldCmd: "delete-voucher",
		"_id":    id,
	}

	_, err := s.client.Post(ctx, "cmd/hotspot", payload)
	if err != nil {
		return fmt.Errorf("revoking voucher %s: %w", id, err)
	}

	return nil
}
