package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseV1Response_OK(t *testing.T) {
	t.Parallel()

	body := []byte(`{"meta":{"rc":"ok"},"data":[{"name":"test"}]}`)

	data, err := ParseV1Response(body)

	require.NoError(t, err)
	assert.JSONEq(t, `[{"name":"test"}]`, string(data))
}

func TestParseV1Response_Error(t *testing.T) {
	t.Parallel()

	body := []byte(`{"meta":{"rc":"error","msg":"api.err.LoginRequired"},"data":[]}`)

	_, err := ParseV1Response(body)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "api.err.LoginRequired")
}

func TestParseV1Response_InvalidJSON(t *testing.T) {
	t.Parallel()

	_, err := ParseV1Response([]byte(`not json`))

	require.Error(t, err)
}

func TestParseV2Response_ValidJSON(t *testing.T) {
	t.Parallel()

	body := []byte(`[{"_id":"abc","name":"policy1"}]`)

	data, err := ParseV2Response(body)

	require.NoError(t, err)
	assert.JSONEq(t, `[{"_id":"abc","name":"policy1"}]`, string(data))
}

func TestParseV2Response_InvalidJSON(t *testing.T) {
	t.Parallel()

	_, err := ParseV2Response([]byte(`{broken`))

	require.Error(t, err)
}
