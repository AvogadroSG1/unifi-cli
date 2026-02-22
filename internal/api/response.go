package api

import (
	"encoding/json"
	"errors"
	"fmt"
)

// V1Response represents the standard V1 API response envelope.
// V1 endpoints return: {"meta": {"rc": "ok"}, "data": [...]}
type V1Response struct {
	Meta V1Meta          `json:"meta"`
	Data json.RawMessage `json:"data"`
}

// V1Meta contains the result code from V1 API responses.
type V1Meta struct {
	RC  string `json:"rc"`
	Msg string `json:"msg,omitempty"`
}

// ParseV1Response extracts the data array from a V1 response envelope.
func ParseV1Response(body []byte) (json.RawMessage, error) {
	var resp V1Response
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parsing V1 response: %w", err)
	}

	if resp.Meta.RC != "ok" {
		return nil, &APIError{
			Message: resp.Meta.Msg,
		}
	}

	return resp.Data, nil
}

// ParseV2Response handles V2 API responses.
// V2 endpoints return the data directly (object or array), not wrapped in an envelope.
func ParseV2Response(body []byte) (json.RawMessage, error) {
	// V2 responses are typically the raw JSON data without an envelope.
	// Validate it's valid JSON.
	if !json.Valid(body) {
		return nil, errors.New("invalid JSON in V2 response")
	}

	return json.RawMessage(body), nil
}
