package output

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testDevice struct {
	Name    string `json:"name"    table:"name"`
	Model   string `json:"model"   table:"model"`
	IP      string `json:"ip"      table:"ip"`
	Enabled bool   `json:"enabled" table:"enabled"`
}

func TestApplyFilters_SingleField(t *testing.T) {
	t.Parallel()

	data := []testDevice{
		{Name: "Living Room AP", Model: "UAP-AC-Pro", IP: "10.0.0.1", Enabled: true},
		{Name: "Office AP", Model: "UAP-AC-Lite", IP: "10.0.0.2", Enabled: true},
		{Name: "Garage AP", Model: "UAP-AC-Pro", IP: "10.0.0.3", Enabled: false},
	}

	result, err := ApplyFilters(data, []string{"name=Living"})
	require.NoError(t, err)

	filtered := result.([]testDevice)
	assert.Len(t, filtered, 1)
	assert.Equal(t, "Living Room AP", filtered[0].Name)
}

func TestApplyFilters_MultipleFilters(t *testing.T) {
	t.Parallel()

	data := []testDevice{
		{Name: "Living Room AP", Model: "UAP-AC-Pro", IP: "10.0.0.1", Enabled: true},
		{Name: "Office AP", Model: "UAP-AC-Lite", IP: "10.0.0.2", Enabled: true},
		{Name: "Garage AP", Model: "UAP-AC-Pro", IP: "10.0.0.3", Enabled: false},
	}

	result, err := ApplyFilters(data, []string{"model=Pro", "enabled=true"})
	require.NoError(t, err)

	filtered := result.([]testDevice)
	assert.Len(t, filtered, 1)
	assert.Equal(t, "Living Room AP", filtered[0].Name)
}

func TestApplyFilters_CaseInsensitive(t *testing.T) {
	t.Parallel()

	data := []testDevice{
		{Name: "Living Room AP", Model: "UAP-AC-Pro", IP: "10.0.0.1"},
	}

	result, err := ApplyFilters(data, []string{"NAME=living"})
	require.NoError(t, err)

	filtered := result.([]testDevice)
	assert.Len(t, filtered, 1)
}

func TestApplyFilters_EmptyFilters(t *testing.T) {
	t.Parallel()

	data := []testDevice{
		{Name: "AP1"},
		{Name: "AP2"},
	}

	result, err := ApplyFilters(data, nil)
	require.NoError(t, err)

	filtered := result.([]testDevice)
	assert.Len(t, filtered, 2)
}

func TestApplyFilters_UnknownKey(t *testing.T) {
	t.Parallel()

	data := []testDevice{{Name: "AP1"}}

	_, err := ApplyFilters(data, []string{"nonexistent=foo"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown filter key")
}

func TestApplyFilters_InvalidFormat(t *testing.T) {
	t.Parallel()

	data := []testDevice{{Name: "AP1"}}

	_, err := ApplyFilters(data, []string{"bad-filter"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expected key=value")
}

func TestApplyFilters_NonSlice(t *testing.T) {
	t.Parallel()

	data := "not a slice"

	result, err := ApplyFilters(data, []string{"foo=bar"})
	require.NoError(t, err)
	assert.Equal(t, data, result)
}

func TestApplyFilters_BoolField(t *testing.T) {
	t.Parallel()

	data := []testDevice{
		{Name: "AP1", Enabled: true},
		{Name: "AP2", Enabled: false},
	}

	result, err := ApplyFilters(data, []string{"enabled=true"})
	require.NoError(t, err)

	filtered := result.([]testDevice)
	assert.Len(t, filtered, 1)
	assert.Equal(t, "AP1", filtered[0].Name)
}

func TestApplyFilters_EmptySlice(t *testing.T) {
	t.Parallel()

	data := []testDevice{}

	result, err := ApplyFilters(data, []string{"name=foo"})
	require.NoError(t, err)

	filtered := result.([]testDevice)
	assert.Empty(t, filtered)
}

func TestApplyFilters_NoMatches(t *testing.T) {
	t.Parallel()

	data := []testDevice{
		{Name: "AP1"},
		{Name: "AP2"},
	}

	result, err := ApplyFilters(data, []string{"name=nonexistent"})
	require.NoError(t, err)

	filtered := result.([]testDevice)
	assert.Empty(t, filtered)
}
