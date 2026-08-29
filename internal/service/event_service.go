package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/AvogadroSG1/unifi-cli/internal/api"
	"github.com/AvogadroSG1/unifi-cli/internal/domain"
)

// AllowedSeverities lists the severity values the v2 system-log API accepts.
var AllowedSeverities = []string{"LOW", "MEDIUM", "HIGH", "VERY_HIGH"}

// AllowedCategories lists the category values the v2 system-log API accepts,
// in the order the controller returns them.
var AllowedCategories = []string{
	"CLIENT_DEVICES",
	"INTERNET_AND_WAN",
	"POWER",
	"SECURITY",
	"UNIFI_DEVICES",
	"SOFTWARE_UPDATES",
	"UNIFI_ETHERNET_PORTS",
	"VPN",
}

// defaultAlarmSeverities restricts ListAlarms to the two severities that
// warrant surfacing as an alarm rather than a routine event.
var defaultAlarmSeverities = []string{"HIGH", "VERY_HIGH"}

// systemLogTypeGeneral is the only "type" value the v2 system-log endpoints
// currently accept.
const systemLogTypeGeneral = "GENERAL"

const alarmLookbackDays = 30

// placeholderRe matches a {ROLE} substitution token in a v2 message template.
var placeholderRe = regexp.MustCompile(`\{([A-Z0-9_]+)\}`)

// EventService provides operations for events and alarms.
type EventService struct {
	client *api.Client

	// useV2 caches whether the controller supports the v2 system-log API.
	// nil means unprobed. The CLI is single-threaded per invocation, so no
	// mutex guards this -- one EventService is used from one goroutine.
	useV2    *bool
	probeErr error

	now func() time.Time // injected clock; tests override it
}

// NewEventService creates an EventService.
func NewEventService(client *api.Client) *EventService {
	return &EventService{client: client, now: time.Now}
}

// EventFilter narrows an event listing. The zero value applies no filter and
// leaves the server defaults (all severities, all categories, no search) in
// place.
type EventFilter struct {
	Search     string
	Severities []string
	Categories []string
}

// isZero reports whether f applies no filtering at all.
func (f EventFilter) isZero() bool {
	return f.Search == "" && len(f.Severities) == 0 && len(f.Categories) == 0
}

// systemLogRequest is the shared request body for the v2 system-log
// endpoints (count, all, critical).
type systemLogRequest struct {
	TimestampFrom int64    `json:"timestampFrom"`
	TimestampTo   int64    `json:"timestampTo"`
	Severities    []string `json:"severities"`
	Categories    []string `json:"categories"`
	Type          string   `json:"type"`
	PageNumber    int      `json:"pageNumber"`
	PageSize      int      `json:"pageSize"`
	SearchText    string   `json:"searchText"`
}

// isV2 reports whether the controller supports the v2 system-log API,
// probing it on first use and caching the result for the life of the
// service.
func (s *EventService) isV2(ctx context.Context) bool {
	if s.useV2 != nil {
		return *s.useV2
	}

	nowMS := s.now().UnixMilli()
	payload := systemLogRequest{
		TimestampFrom: nowMS - int64(time.Hour/time.Millisecond),
		TimestampTo:   nowMS,
		Severities:    AllowedSeverities,
		Categories:    AllowedCategories,
		Type:          systemLogTypeGeneral,
	}

	_, err := s.client.PostV2(ctx, "system-log/count", payload)

	ok := err == nil
	s.useV2 = &ok

	if err != nil {
		s.probeErr = err
	}

	return ok
}

// explainLegacyFailure attaches the v2 probe failure to a legacy-endpoint
// error, when the probe is what put the service on the legacy path in the
// first place. A controller that legitimately has no v2 API gets its error
// back untouched -- there is nothing extra to say about that case.
func (s *EventService) explainLegacyFailure(endpoint string, err error) error {
	if s.probeErr == nil {
		return fmt.Errorf("%s: %w", endpoint, err)
	}

	return fmt.Errorf(
		"%s failed (%w): this controller was put on the legacy events API because the v2 system-log "+
			"probe failed: %v; on current UniFi Network versions the legacy endpoint no longer exists, "+
			"so the underlying problem is the failed v2 probe, not the missing legacy path",
		endpoint, err, s.probeErr,
	)
}

// ListEvents retrieves events, preferring the v2 system-log API and falling
// back to the legacy stat/event endpoint when the controller does not
// support it. filter is only honored on the v2 path; a non-zero filter on a
// legacy controller is an error rather than a silently ignored request.
func (s *EventService) ListEvents(ctx context.Context, limit, withinHours int, filter EventFilter) ([]domain.Event, error) {
	if s.isV2(ctx) {
		return s.listEventsV2(ctx, limit, withinHours, filter)
	}

	if !filter.isZero() {
		return nil, s.explainLegacyFailure(
			"stat/event",
			errors.New("--search/--severity/--category require the v2 system-log API, which this "+
				"controller does not support"),
		)
	}

	payload := map[string]int{
		"_limit": limit,
		"within": withinHours,
	}

	data, err := s.client.Post(ctx, "stat/event", payload)
	if err != nil {
		return nil, s.explainLegacyFailure("stat/event", err)
	}

	var events []domain.Event
	if err := json.Unmarshal(data, &events); err != nil {
		return nil, fmt.Errorf("parsing events: %w", err)
	}

	return events, nil
}

func (s *EventService) listEventsV2(ctx context.Context, limit, withinHours int, filter EventFilter) ([]domain.Event, error) {
	severities := filter.Severities
	if len(severities) == 0 {
		severities = AllowedSeverities
	}

	categories := filter.Categories
	if len(categories) == 0 {
		categories = AllowedCategories
	}

	nowMS := s.now().UnixMilli()
	payload := systemLogRequest{
		TimestampFrom: nowMS - int64(withinHours)*int64(time.Hour/time.Millisecond),
		TimestampTo:   nowMS,
		Severities:    severities,
		Categories:    categories,
		Type:          systemLogTypeGeneral,
		PageNumber:    0,
		PageSize:      min(limit, 100),
		SearchText:    filter.Search,
	}

	data, err := s.client.PostV2(ctx, "system-log/all", payload)
	if err != nil {
		return nil, fmt.Errorf("listing events: %w", err)
	}

	rows, err := unwrapSystemLog(data)
	if err != nil {
		return nil, fmt.Errorf("parsing events: %w", err)
	}

	var entries []v2LogEntry
	if err := json.Unmarshal(rows, &entries); err != nil {
		return nil, fmt.Errorf("parsing events: %w", err)
	}

	events := make([]domain.Event, 0, len(entries))
	for _, e := range entries {
		events = append(events, domain.Event{
			ID:        e.ID,
			Timestamp: e.Timestamp,
			Message:   e.renderMessage(),
			Type:      e.Key,
			Severity:  e.Severity,
			Category:  e.Category,
		})
	}

	return events, nil
}

// ListAlarms retrieves alarms, preferring the v2 system-log/critical API and
// falling back to the legacy stat/alarm endpoint when the controller does
// not support it.
func (s *EventService) ListAlarms(ctx context.Context) ([]domain.Alarm, error) {
	if s.isV2(ctx) {
		return s.listAlarmsV2(ctx)
	}

	data, err := s.client.Get(ctx, "stat/alarm")
	if err != nil {
		return nil, s.explainLegacyFailure("stat/alarm", err)
	}

	var alarms []domain.Alarm
	if err := json.Unmarshal(data, &alarms); err != nil {
		return nil, fmt.Errorf("parsing alarms: %w", err)
	}

	return alarms, nil
}

func (s *EventService) listAlarmsV2(ctx context.Context) ([]domain.Alarm, error) {
	nowMS := s.now().UnixMilli()
	payload := systemLogRequest{
		TimestampFrom: nowMS - alarmLookbackDays*int64(24*time.Hour/time.Millisecond),
		TimestampTo:   nowMS,
		Severities:    defaultAlarmSeverities,
		Categories:    AllowedCategories,
		Type:          systemLogTypeGeneral,
		PageNumber:    0,
		PageSize:      100,
		SearchText:    "",
	}

	data, err := s.client.PostV2(ctx, "system-log/critical", payload)
	if err != nil {
		return nil, fmt.Errorf("listing alarms: %w", err)
	}

	rows, err := unwrapSystemLog(data)
	if err != nil {
		return nil, fmt.Errorf("parsing alarms: %w", err)
	}

	var entries []v2LogEntry
	if err := json.Unmarshal(rows, &entries); err != nil {
		return nil, fmt.Errorf("parsing alarms: %w", err)
	}

	alarms := make([]domain.Alarm, 0, len(entries))
	for _, e := range entries {
		alarms = append(alarms, domain.Alarm{
			ID:       e.ID,
			Severity: e.Severity,
			Message:  e.renderMessage(),
			Archived: false,
		})
	}

	return alarms, nil
}

// ArchiveAlarm archives (dismisses) a specific alarm by ID.
func (s *EventService) ArchiveAlarm(ctx context.Context, id string) error {
	payload := map[string]string{
		fieldCmd: "archive-alarm",
		"_id":    id,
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
		fieldCmd: "archive-all-alarms",
	}

	_, err := s.client.Post(ctx, "cmd/evtmgr", payload)
	if err != nil {
		return fmt.Errorf("archiving all alarms: %w", err)
	}

	return nil
}

// unwrapSystemLog extracts the log-row array from a v2 system-log response,
// which the controller shapes differently depending on version:
//
//   - {"data": [...]}
//   - {"logs": [...]}
//   - [{"data": [...], "total_element_count": N}]  (wrapped array)
//   - [...]                                        (bare row array)
func unwrapSystemLog(data json.RawMessage) (json.RawMessage, error) {
	trimmed := bytes.TrimLeft(data, " \t\r\n")
	if len(trimmed) == 0 {
		return nil, errors.New("empty system-log response")
	}

	switch trimmed[0] {
	case '{':
		return unwrapSystemLogObject(trimmed)
	case '[':
		return unwrapSystemLogArray(trimmed), nil
	default:
		return nil, errors.New("unrecognised system-log response shape")
	}
}

// unwrapSystemLogObject handles the {"data": [...]} and {"logs": [...]}
// response shapes.
func unwrapSystemLogObject(trimmed json.RawMessage) (json.RawMessage, error) {
	var obj struct {
		Data json.RawMessage `json:"data"`
		Logs json.RawMessage `json:"logs"`
	}
	if err := json.Unmarshal(trimmed, &obj); err != nil {
		return nil, fmt.Errorf("unmarshalling system-log object response: %w", err)
	}

	if obj.Data != nil {
		return obj.Data, nil
	}

	if obj.Logs != nil {
		return obj.Logs, nil
	}

	return nil, errors.New(`system-log response object has neither "data" nor "logs"`)
}

// unwrapSystemLogArray handles the [{"data": [...], "total_element_count": N}]
// wrapped-array response shape. Log rows never carry a top-level "data" key,
// so anything else -- a bare row array or an empty array -- is returned
// unchanged.
func unwrapSystemLogArray(trimmed json.RawMessage) json.RawMessage {
	var wrapped []struct {
		Data json.RawMessage `json:"data"`
	}

	if err := json.Unmarshal(trimmed, &wrapped); err != nil || len(wrapped) == 0 || wrapped[0].Data == nil {
		return trimmed
	}

	return wrapped[0].Data
}

// v2Actor is a single entry in a v2 log entry's parameters map, describing
// the client, device, or address that filled a role in the message template.
type v2Actor struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Hostname string `json:"hostname"`
	IP       string `json:"ip"`
}

// v2LogEntry is a single row from the v2 system-log API. Field names vary
// between snake_case and camelCase across controller versions, so both are
// captured.
type v2LogEntry struct {
	ID              string             `json:"id"`
	Key             string             `json:"key"`
	Timestamp       int64              `json:"timestamp"`
	Severity        string             `json:"severity"`
	Category        string             `json:"category"`
	MessageRaw      string             `json:"message_raw"`
	MessageRawCamel string             `json:"messageRaw"`
	TitleRaw        string             `json:"title_raw"`
	TitleRawCamel   string             `json:"titleRaw"`
	Parameters      map[string]v2Actor `json:"parameters"`
}

// renderMessage interpolates the entry's message template against its
// parameters map. Unknown placeholders are left intact rather than blanked,
// so an unrecognised role degrades to the raw template instead of a sentence
// with holes in it. Falls back to the title when no template exists.
func (e v2LogEntry) renderMessage() string {
	template := e.MessageRaw
	if template == "" {
		template = e.MessageRawCamel
	}

	if template == "" {
		if e.TitleRaw != "" {
			return e.TitleRaw
		}

		return e.TitleRawCamel
	}

	return placeholderRe.ReplaceAllStringFunc(template, func(match string) string {
		role := match[1 : len(match)-1]

		actor, ok := e.Parameters[role]
		if !ok {
			return match
		}

		if label := actorLabel(actor); label != "" {
			return label
		}

		return match
	})
}

// actorLabel returns the best human-readable label for an actor: its name,
// else hostname, else raw ID.
func actorLabel(actor v2Actor) string {
	switch {
	case actor.Name != "":
		return actor.Name
	case actor.Hostname != "":
		return actor.Hostname
	default:
		return actor.ID
	}
}
