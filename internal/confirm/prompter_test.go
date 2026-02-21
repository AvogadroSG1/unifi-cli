package confirm

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrompter_DryRun(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	p := New(false, true, WithWriter(&out))

	proceed, err := p.Confirm("Action: Block client")
	require.NoError(t, err)
	assert.False(t, proceed)
	assert.Contains(t, out.String(), "Action: Block client")
	assert.Contains(t, out.String(), "[dry-run] No changes made.")
}

func TestPrompter_DryRunOverridesYes(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	p := New(true, true, WithWriter(&out))

	proceed, err := p.Confirm("Action: Block client")
	require.NoError(t, err)
	assert.False(t, proceed, "--dry-run should win over --yes")
	assert.Contains(t, out.String(), "[dry-run] No changes made.")
}

func TestPrompter_Yes(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	p := New(true, false, WithWriter(&out))

	proceed, err := p.Confirm("Action: Block client")
	require.NoError(t, err)
	assert.True(t, proceed)
	assert.Contains(t, out.String(), "Action: Block client")
	assert.NotContains(t, out.String(), "Proceed?")
}

func TestPrompter_InteractiveYes(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	in := strings.NewReader("y\n")
	p := New(false, false, WithReader(in), WithWriter(&out))

	proceed, err := p.Confirm("Action: Block client")
	require.NoError(t, err)
	assert.True(t, proceed)
	assert.Contains(t, out.String(), "Proceed? [y/N]")
}

func TestPrompter_InteractiveYesFull(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	in := strings.NewReader("yes\n")
	p := New(false, false, WithReader(in), WithWriter(&out))

	proceed, err := p.Confirm("Action: Block client")
	require.NoError(t, err)
	assert.True(t, proceed)
}

func TestPrompter_InteractiveNo(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	in := strings.NewReader("n\n")
	p := New(false, false, WithReader(in), WithWriter(&out))

	proceed, err := p.Confirm("Action: Block client")
	require.NoError(t, err)
	assert.False(t, proceed)
}

func TestPrompter_InteractiveEmpty(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	in := strings.NewReader("\n")
	p := New(false, false, WithReader(in), WithWriter(&out))

	proceed, err := p.Confirm("Action: Block client")
	require.NoError(t, err)
	assert.False(t, proceed, "empty input should default to no")
}

func TestPrompter_InteractiveEOF(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	in := strings.NewReader("")
	p := New(false, false, WithReader(in), WithWriter(&out))

	proceed, err := p.Confirm("Action: Block client")
	require.NoError(t, err)
	assert.False(t, proceed, "EOF should default to no")
}
