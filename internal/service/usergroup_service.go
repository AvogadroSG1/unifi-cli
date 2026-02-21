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

// GetRaw retrieves a single user group as a raw map.
func (s *UserGroupService) GetRaw(ctx context.Context, id string) (map[string]any, error) {
	data, err := s.client.Get(ctx, fmt.Sprintf("rest/usergroup/%s", id))
	if err != nil {
		return nil, fmt.Errorf("getting user group %s: %w", id, err)
	}

	return parseFirstV1Object(data, "user group")
}

// Create creates a new user group.
func (s *UserGroupService) Create(ctx context.Context, params map[string]any) (map[string]any, error) {
	data, err := s.client.Post(ctx, "rest/usergroup", params)
	if err != nil {
		return nil, fmt.Errorf("creating user group: %w", err)
	}

	return parseFirstV1Object(data, "user group")
}

// Update merges updates into an existing user group.
func (s *UserGroupService) Update(ctx context.Context, id string, updates map[string]any) error {
	existing, err := s.GetRaw(ctx, id)
	if err != nil {
		return err
	}

	for k, v := range updates {
		existing[k] = v
	}

	_, err = s.client.Put(ctx, fmt.Sprintf("rest/usergroup/%s", id), existing)
	if err != nil {
		return fmt.Errorf("updating user group %s: %w", id, err)
	}

	return nil
}
