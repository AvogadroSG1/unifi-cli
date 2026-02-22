package api

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthError_Unwrap(t *testing.T) {
	t.Parallel()

	err := &AuthError{Message: "bad credentials"}

	require.ErrorIs(t, err, ErrAuth)
	assert.Contains(t, err.Error(), "bad credentials")
}

func TestAuthError_WithCause(t *testing.T) {
	t.Parallel()

	cause := errors.New("timeout")
	err := &AuthError{Message: "login failed", Cause: cause}

	assert.Contains(t, err.Error(), "timeout")
	assert.Contains(t, err.Error(), "login failed")
}

func TestAPIError_Unwrap(t *testing.T) {
	t.Parallel()

	tests := []struct {
		status   int
		sentinel error
	}{
		{401, ErrAuth},
		{403, ErrForbidden},
		{404, ErrNotFound},
		{409, ErrConflict},
		{500, nil},
	}

	for _, tt := range tests {
		err := &APIError{StatusCode: tt.status, Message: "test", Endpoint: "/api/test"}

		if tt.sentinel != nil {
			assert.ErrorIs(t, err, tt.sentinel, "status %d should match sentinel", tt.status)
		} else {
			assert.NoError(t, err.Unwrap(), "status %d should have nil unwrap", tt.status)
		}
	}
}

func TestConnectionError_Unwrap(t *testing.T) {
	t.Parallel()

	err := &ConnectionError{Host: "192.168.1.1", Cause: errors.New("refused")}

	require.ErrorIs(t, err, ErrConnection)
	assert.Contains(t, err.Error(), "192.168.1.1")
	assert.Contains(t, err.Error(), "refused")
}
