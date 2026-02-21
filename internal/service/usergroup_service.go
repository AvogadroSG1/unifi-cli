package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/domain"
)

// UserGroupService provides operations for user groups.
type UserGroupService struct {
	client *api.Client
}

// NewUserGroupService creates a UserGroupService.
func NewUserGroupService(client *api.Client) *UserGroupService {
	return &UserGroupService{client: client}
}

// List retrieves all user groups.
func (s *UserGroupService) List(ctx context.Context) ([]domain.UserGroup, error) {
	data, err := s.client.Get(ctx, "rest/usergroup")
	if err != nil {
		return nil, fmt.Errorf("listing user groups: %w", err)
	}

	var groups []domain.UserGroup
	if err := json.Unmarshal(data, &groups); err != nil {
		return nil, fmt.Errorf("parsing user groups: %w", err)
	}

	return groups, nil
}
