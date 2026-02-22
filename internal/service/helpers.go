package service

import (
	"encoding/json"
	"errors"
	"fmt"
)

// ErrResourceNotFound is returned when a V1 response contains no items.
var ErrResourceNotFound = errors.New("resource not found")

// parseFirstV1Object unmarshals V1 response data (an array) and returns the first element as a map.
func parseFirstV1Object(data json.RawMessage, resource string) (map[string]any, error) {
	var items []map[string]any
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", resource, err)
	}

	if len(items) == 0 {
		return nil, fmt.Errorf("%s: %w", resource, ErrResourceNotFound)
	}

	return items[0], nil
}

// parseV2Object unmarshals a V2 response (a single object) as a map.
func parseV2Object(data json.RawMessage, resource string) (map[string]any, error) {
	var item map[string]any
	if err := json.Unmarshal(data, &item); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", resource, err)
	}

	return item, nil
}
