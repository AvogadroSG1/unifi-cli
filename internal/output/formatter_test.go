package output

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testRecord struct {
	Name    string `json:"name"    table:"name"`
	Version string `json:"version" table:"version"`
	Count   int    `json:"count"   table:"count"`
}

type testRecordWithHidden struct {
	Name   string `json:"name"   table:"name"`
	Secret string `json:"secret" table:"-"`
}

func TestTableFormatter_Slice(t *testing.T) {
	t.Parallel()

	data := []testRecord{
		{Name: "alpha", Version: "1.0", Count: 10},
		{Name: "beta", Version: "2.0", Count: 20},
	}

	var buf bytes.Buffer
	f := &TableFormatter{}
	require.NoError(t, f.Format(&buf, data))

	out := buf.String()
	assert.Contains(t, out, "NAME")
	assert.Contains(t, out, "VERSION")
	assert.Contains(t, out, "alpha")
	assert.Contains(t, out, "beta")
}

func TestTableFormatter_SingleStruct(t *testing.T) {
	t.Parallel()

	data := testRecord{Name: "single", Version: "3.0", Count: 1}

	var buf bytes.Buffer
	f := &TableFormatter{}
	require.NoError(t, f.Format(&buf, &data))

	out := buf.String()
	assert.Contains(t, out, "single")
	assert.Contains(t, out, "3.0")
}

func TestTableFormatter_EmptySlice(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	f := &TableFormatter{}
	require.NoError(t, f.Format(&buf, []testRecord{}))

	assert.Contains(t, buf.String(), "No results found.")
}

func TestTableFormatter_HiddenFields(t *testing.T) {
	t.Parallel()

	data := []testRecordWithHidden{
		{Name: "visible", Secret: "hidden-value"},
	}

	var buf bytes.Buffer
	f := &TableFormatter{}
	require.NoError(t, f.Format(&buf, data))

	out := buf.String()
	assert.Contains(t, out, "visible")
	assert.NotContains(t, out, "hidden-value")
	assert.NotContains(t, out, "SECRET")
}

func TestJSONFormatter(t *testing.T) {
	t.Parallel()

	data := testRecord{Name: "test", Version: "1.0", Count: 5}

	var buf bytes.Buffer
	f := &JSONFormatter{}
	require.NoError(t, f.Format(&buf, data))

	assert.Contains(t, buf.String(), `"name": "test"`)
	assert.Contains(t, buf.String(), `"version": "1.0"`)
}

func TestYAMLFormatter(t *testing.T) {
	t.Parallel()

	data := testRecord{Name: "test", Version: "1.0", Count: 5}

	var buf bytes.Buffer
	f := &YAMLFormatter{}
	require.NoError(t, f.Format(&buf, data))

	assert.Contains(t, buf.String(), "name: test")
	assert.Contains(t, buf.String(), "version: \"1.0\"")
}

func TestNewFormatter(t *testing.T) {
	t.Parallel()

	assert.IsType(t, &TableFormatter{}, NewFormatter("table"))
	assert.IsType(t, &JSONFormatter{}, NewFormatter("json"))
	assert.IsType(t, &YAMLFormatter{}, NewFormatter("yaml"))
	assert.IsType(t, &TableFormatter{}, NewFormatter(""))
	assert.IsType(t, &TableFormatter{}, NewFormatter("unknown"))
}
