package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/domain"
)

// EventService provides operations for events and alarms.
type EventService struct {
	client *api.Client
}

// NewEventService creates an EventService.
func NewEventService(client *api.Client) *EventService {
	return &EventService{client: client}
}

// ListEvents retrieves events using POST with filter parameters.
func (s *EventService) ListEvents(ctx context.Context, limit int, withinHours int) ([]domain.Event, error) {
	payload := map[string]int{
		"_limit": limit,
		"within": withinHours,
	}

	data, err := s.client.Post(ctx, "stat/event", payload)
	if err != nil {
		return nil, fmt.Errorf("listing events: %w", err)
	}

	var events []domain.Event
	if err := json.Unmarshal(data, &events); err != nil {
		return nil, fmt.Errorf("parsing events: %w", err)
	}

	return events, nil
}

// ListAlarms retrieves all alarms.
func (s *EventService) ListAlarms(ctx context.Context) ([]domain.Alarm, error) {
	data, err := s.client.Get(ctx, "stat/alarm")
	if err != nil {
		return nil, fmt.Errorf("listing alarms: %w", err)
	}

	var alarms []domain.Alarm
	if err := json.Unmarshal(data, &alarms); err != nil {
		return nil, fmt.Errorf("parsing alarms: %w", err)
	}

	return alarms, nil
}

// ArchiveAlarm archives (dismisses) a specific alarm by ID.
func (s *EventService) ArchiveAlarm(ctx context.Context, id string) error {
	payload := map[string]string{
		"cmd": "archive-alarm",
		"_id": id,
	}

	_, err := s.client.Post(ctx, "cmd/evtmgr", payload)
	if err != nil {
		return fmt.Errorf("archiving alarm %s: %w", id, err)
	}

	return nil
}

// ArchiveAllAlarms archives (dismisses) all active alarms.
func (s *EventService) ArchiveAllAlarms(ctx context.Context) error {
	payload := map[string]string{
		"cmd": "archive-all-alarms",
	}

	_, err := s.client.Post(ctx, "cmd/evtmgr", payload)
	if err != nil {
		return fmt.Errorf("archiving all alarms: %w", err)
	}

	return nil
}
