package api

import (
	"errors"
	"fmt"
)

// Sentinel errors for error type checking.
var (
	ErrAuth       = errors.New("authentication failed")
	ErrForbidden  = errors.New("forbidden")
	ErrNotFound   = errors.New("resource not found")
	ErrConflict   = errors.New("resource conflict")
	ErrConnection = errors.New("connection failed")
	ErrTimeout    = errors.New("request timed out")
)

// AuthError represents an authentication failure.
type AuthError struct {
	Message string
	Cause   error
}

func (e *AuthError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("auth error: %s: %v", e.Message, e.Cause)
	}

	return "auth error: " + e.Message
}

func (e *AuthError) Unwrap() error {
	return ErrAuth
}

// APIError represents an API-level error from the UniFi controller.
type APIError struct {
	StatusCode int
	Message    string
	Endpoint   string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error %d on %s: %s", e.StatusCode, e.Endpoint, e.Message)
}

func (e *APIError) Unwrap() error {
	switch e.StatusCode {
	case 401:
		return ErrAuth
	case 403:
		return ErrForbidden
	case 404:
		return ErrNotFound
	case 409:
		return ErrConflict
	default:
		return nil
	}
}

// ConnectionError represents a network connectivity failure.
type ConnectionError struct {
	Host  string
	Cause error
}

func (e *ConnectionError) Error() string {
	return fmt.Sprintf("connection to %s failed: %v", e.Host, e.Cause)
}

func (e *ConnectionError) Unwrap() error {
	return ErrConnection
}
