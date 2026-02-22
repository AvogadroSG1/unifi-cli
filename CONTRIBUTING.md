# Contributing to unifi-cli

Thanks for your interest in contributing! This guide walks you through the project architecture, development workflow, and a complete example of adding a new command domain.

## Table of Contents

- [Prerequisites](#prerequisites)
- [Getting Started](#getting-started)
- [Project Architecture](#project-architecture)
- [How to Add a New Command](#how-to-add-a-new-command)
- [Testing](#testing)
- [Code Style](#code-style)
- [Commit Messages](#commit-messages)
- [Pull Requests](#pull-requests)
- [Resources](#resources)

## Prerequisites

**Required:**

- [Go 1.25+](https://go.dev/dl/)
- [golangci-lint](https://golangci-lint.run/) (`brew install golangci-lint` on macOS)
- git

**Optional:**

- [goreleaser](https://goreleaser.com/) for building release artifacts
- A UniFi controller for manual smoke testing

## Getting Started

```bash
git clone https://github.com/AvogadroSG1/unifi-cli.git
cd unifi-cli

# Build
make build
./unifi-cli version

# Run tests
make test

# Run linter
make lint

# Run the full CI check (lint + test + build)
make ci
```

All three must pass before submitting a PR.

## Project Architecture

### Layer diagram

```
┌──────────────────────────────────────────────────┐
│                    cmd/                           │  Cobra command definitions
│         (one file per domain, e.g. clients.go)   │  Parse flags, call services
├──────────────────────────────────────────────────┤
│               internal/service/                  │  Business logic
│     (one service per domain, e.g.                │  Calls API client, returns
│      client_service.go)                          │  domain structs
├──────────────────────────────────────────────────┤
│               internal/api/                      │  HTTP client, auth,
│         (client.go, auth.go, detect.go)          │  controller detection
├──────────────────────────────────────────────────┤
│           UniFi Network Controller               │  V1 + V2 REST APIs
└──────────────────────────────────────────────────┘

 internal/domain/    Pure data structs (no behavior), JSON + table tags
 internal/config/    Viper config loading, profile support, env binding
 internal/output/    Formatter interface: table, JSON, YAML
 internal/confirm/   Mutation confirmation UX (--yes, --dry-run)
 internal/validate/  Input validation helpers (MAC, IP, port, CIDR, required)
```

### Package reference

| Package | Location | Responsibility |
|---------|----------|----------------|
| `cmd` | `cmd/` | Cobra command tree. One file per domain. Parses flags and delegates to services. |
| `api` | `internal/api/` | HTTP client, cookie-based auth, controller type detection, V1/V2 path building. |
| `config` | `internal/config/` | Viper-based config loading. Merges CLI flags, env vars, config file profiles. |
| `domain` | `internal/domain/` | Plain data structs with `json` and `table` struct tags. No methods. |
| `service` | `internal/service/` | Business logic. One service per domain. Calls `api.Client`, returns domain structs. |
| `output` | `internal/output/` | `Formatter` interface with table, JSON, and YAML implementations. |
| `confirm` | `internal/confirm/` | `Prompter` for mutation confirmation. `FormatAction()` and `FormatDiff()` for previews. |
| `validate` | `internal/validate/` | Input validation: `Required()`, `MAC()`, `IP()`, `CIDR()`, `Port()`, `PortOrRange()`. |

### Config precedence

CLI flags > environment variables > config file (active profile) > defaults.

See `internal/config/config.go` for the full implementation.

### API versions

| API | Path Pattern | Used By |
|-----|-------------|---------|
| V1 | `/api/s/{site}/rest/{resource}` | clients, devices, networks, WLANs, port forwards, routes |
| V1 | `/api/s/{site}/stat/{resource}` | system info, online clients, health |
| V1 | `/api/s/{site}/cmd/{manager}` | device commands, hotspot commands |
| V2 | `/v2/api/site/{site}/{resource}` | firewall policies, traffic routes, QoS rules |

UniFi OS controllers add a `/proxy/network` prefix before all paths. The `api.Client` handles this transparently based on the detected controller type.

## How to Add a New Command

This walkthrough adds a fictional `dnsrecords` domain with `list` and `delete` commands.

### Step 1: Domain model

Create `internal/domain/dnsrecord.go`:

```go
package domain

// DNSRecord represents a DNS record configured on the controller.
type DNSRecord struct {
    ID       string `json:"_id"       table:"id"`
    Name     string `json:"name"      table:"name"`
    Type     string `json:"record_type" table:"type"`
    Value    string `json:"value"     table:"value"`
    TTL      int    `json:"ttl"       table:"ttl"`
    Enabled  bool   `json:"enabled"   table:"enabled"`
}
```

- Use `json` tags matching the UniFi API response fields.
- Use `table` tags for column headers in table output. Use `table:"-"` to hide a field from tables.

### Step 2: Service

Create `internal/service/dnsrecord_service.go`:

```go
package service

import (
    "context"
    "encoding/json"
    "fmt"

    "github.com/AvogadroSG1/unifi-cli/internal/api"
    "github.com/AvogadroSG1/unifi-cli/internal/domain"
)

// DNSRecordService provides operations for DNS records.
type DNSRecordService struct {
    client *api.Client
}

// NewDNSRecordService creates a DNSRecordService.
func NewDNSRecordService(client *api.Client) *DNSRecordService {
    return &DNSRecordService{client: client}
}

// List retrieves all DNS records.
func (s *DNSRecordService) List(ctx context.Context) ([]domain.DNSRecord, error) {
    data, err := s.client.Get(ctx, "rest/dnsrecord")
    if err != nil {
        return nil, fmt.Errorf("listing DNS records: %w", err)
    }

    var records []domain.DNSRecord
    if err := json.Unmarshal(data, &records); err != nil {
        return nil, fmt.Errorf("parsing DNS records: %w", err)
    }

    return records, nil
}

// Delete removes a DNS record by ID.
func (s *DNSRecordService) Delete(ctx context.Context, id string) error {
    _, err := s.client.Delete(ctx, "rest/dnsrecord/"+id)
    if err != nil {
        return fmt.Errorf("deleting DNS record %s: %w", id, err)
    }

    return nil
}
```

Pattern notes:
- Constructor takes `*api.Client` and returns a pointer to the service.
- Each method takes `context.Context` as the first parameter.
- Use `client.Get()`, `client.Post()`, `client.Put()`, `client.Delete()` for V1 endpoints.
- Use `client.GetV2()`, `client.PostV2()`, etc. for V2 endpoints.
- Wrap errors with `fmt.Errorf("doing X: %w", err)`.

### Step 3: Service test

Create `internal/service/dnsrecord_service_test.go`:

```go
package service

import (
    "encoding/json"
    "net/http"
    "testing"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestDNSRecordService_List(t *testing.T) {
    t.Parallel()

    mux := http.NewServeMux()
    mux.HandleFunc("GET /api/s/default/rest/dnsrecord", func(w http.ResponseWriter, _ *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        _ = json.NewEncoder(w).Encode(map[string]any{
            "meta": map[string]string{"rc": "ok"},
            "data": []map[string]any{
                {
                    "_id":         "dns001",
                    "name":        "homelab.local",
                    "record_type": "A",
                    "value":       "192.168.1.100",
                    "ttl":         3600,
                    "enabled":     true,
                },
            },
        })
    })

    client, ctx := setupTestClient(t, mux)
    svc := NewDNSRecordService(client)

    records, err := svc.List(ctx)
    require.NoError(t, err)

    require.Len(t, records, 1)
    assert.Equal(t, "dns001", records[0].ID)
    assert.Equal(t, "homelab.local", records[0].Name)
    assert.Equal(t, "A", records[0].Type)
}

func TestDNSRecordService_Delete(t *testing.T) {
    t.Parallel()

    mux := http.NewServeMux()
    mux.HandleFunc("DELETE /api/s/default/rest/dnsrecord/dns001", func(w http.ResponseWriter, _ *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        _ = json.NewEncoder(w).Encode(map[string]any{
            "meta": map[string]string{"rc": "ok"},
            "data": []any{},
        })
    })

    client, ctx := setupTestClient(t, mux)
    svc := NewDNSRecordService(client)

    err := svc.Delete(ctx, "dns001")
    require.NoError(t, err)
}
```

Key test patterns:
- `setupTestClient(t, mux)` is defined in `system_service_test.go` and shared across all service test files. It creates an `httptest.NewTLSServer`, wires up login/logout handlers, and returns a connected `*api.Client`.
- Handler paths must include the HTTP method prefix (e.g., `"GET /api/s/default/rest/dnsrecord"`).
- V1 responses use the envelope format: `{"meta": {"rc": "ok"}, "data": [...]}`.
- V2 test paths use `/v2/api/site/default/{resource}` and return data directly (no envelope).
- Use `t.Parallel()` on every test function.

### Step 4: Cobra commands

Create `cmd/dnsrecords.go`:

```go
package cmd

import (
    "context"
    "fmt"
    "os"

    "github.com/spf13/cobra"

    "github.com/AvogadroSG1/unifi-cli/internal/api"
    "github.com/AvogadroSG1/unifi-cli/internal/config"
    "github.com/AvogadroSG1/unifi-cli/internal/confirm"
    "github.com/AvogadroSG1/unifi-cli/internal/service"
    "github.com/AvogadroSG1/unifi-cli/internal/validate"
)

func newDNSRecordsCmd() *cobra.Command {
    cmd := &cobra.Command{
        Use:   "dnsrecords",
        Short: "DNS record commands",
    }

    cmd.AddCommand(newDNSRecordsListCmd())
    cmd.AddCommand(newDNSRecordsDeleteCmd())

    return cmd
}

func newDNSRecordsListCmd() *cobra.Command {
    cmd := &cobra.Command{
        Use:   "list",
        Short: "List all DNS records",
        Example: `  # List DNS records
  unifi dnsrecords list

  # Filter by type
  unifi dnsrecords list --filter type=A

  # Output as JSON
  unifi dnsrecords list --output json`,
        RunE: func(cmd *cobra.Command, _ []string) error {
            return runWithClient(func(ctx context.Context, client *api.Client, cfg *config.Config) error {
                svc := service.NewDNSRecordService(client)

                records, err := svc.List(ctx)
                if err != nil {
                    return err
                }

                return formatOutput(cmd, cfg, records)
            })
        },
    }

    addFilterFlag(cmd)

    return cmd
}

func newDNSRecordsDeleteCmd() *cobra.Command {
    cmd := &cobra.Command{
        Use:   "delete <id>",
        Short: "Delete a DNS record",
        Args:  cobra.ExactArgs(1),
        Example: `  # Delete a DNS record
  unifi dnsrecords delete dns001

  # Skip confirmation
  unifi dnsrecords delete dns001 --yes

  # Preview only
  unifi dnsrecords delete dns001 --dry-run`,
        RunE: func(cmd *cobra.Command, args []string) error {
            id := args[0]

            if err := validate.Required("id", id); err != nil {
                return err
            }

            yes, _ := cmd.Flags().GetBool("yes")
            dryRun, _ := cmd.Flags().GetBool("dry-run")

            return runWithClient(func(ctx context.Context, client *api.Client, _ *config.Config) error {
                preview := confirm.FormatAction("Delete", "DNS record", id, nil)
                p := confirm.New(yes, dryRun)

                proceed, err := p.Confirm(preview)
                if err != nil {
                    return err
                }

                if !proceed {
                    return nil
                }

                svc := service.NewDNSRecordService(client)

                if err := svc.Delete(ctx, id); err != nil {
                    return err
                }

                fmt.Fprintln(os.Stderr, "DNS record deleted successfully.")

                return nil
            })
        },
    }

    cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
    cmd.Flags().Bool("dry-run", false, "Preview changes without applying")

    return cmd
}
```

Pattern notes:
- The parent command (`newDNSRecordsCmd`) has no `RunE` -- it just groups subcommands.
- List commands call `addFilterFlag(cmd)` and use `formatOutput(cmd, cfg, data)` for output with filtering.
- Mutation commands use `confirm.New(yes, dryRun)` and `confirm.FormatAction()` for the preview/confirm flow.
- Validate user input at the command layer with `validate.Required()`, `validate.MAC()`, etc.
- Write success messages to stderr (`fmt.Fprintln(os.Stderr, ...)`), data goes to stdout.

### Step 5: Register in root.go

Add the new command to `registerSubcommands()` in `cmd/root.go`:

```go
func registerSubcommands(rootCmd *cobra.Command) {
    // ... existing commands ...
    rootCmd.AddCommand(newDNSRecordsCmd())
}
```

### Step 6: Verify

```bash
make test          # All tests pass
make lint          # No lint issues
make build         # Binary builds
./unifi-cli dnsrecords --help   # New command shows up
```

## Testing

### Running tests

```bash
make test       # Run all tests with race detector
make test-v     # Run all tests verbose
make cover      # Run tests with coverage report (opens coverage.html)
```

### Test patterns

All service tests use the shared `setupTestClient()` helper defined in `internal/service/system_service_test.go`:

```go
func setupTestClient(t *testing.T, mux *http.ServeMux) (*api.Client, context.Context) {
    t.Helper()

    // Adds POST /api/login and POST /api/logout handlers to the mux
    mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, _ *http.Request) {
        w.WriteHeader(http.StatusOK)
        _, _ = w.Write([]byte(`{}`))
    })
    mux.HandleFunc("POST /api/logout", func(w http.ResponseWriter, _ *http.Request) {
        w.WriteHeader(http.StatusOK)
    })

    server := httptest.NewTLSServer(mux)
    t.Cleanup(server.Close)

    client := api.NewClientForTest(server.Client(), server.URL, "admin", "admin")
    ctx := context.Background()
    err := client.ConnectWithSite(ctx, api.ControllerTypeDirect, "default")
    require.NoError(t, err)
    t.Cleanup(func() { client.Close(ctx) })

    return client, ctx
}
```

**What must have tests:**

- Every service method must have at least one test.
- Mutation methods (create, update, delete) should verify the request payload sent to the API.

**Test naming convention:**

```
TestServiceName_MethodName
TestServiceName_MethodName_ErrorCase
```

## Code Style

### Formatting and linting

```bash
make fmt    # gofmt + goimports
make lint   # golangci-lint
```

Both must pass before merging.

### Naming conventions

| Element | Convention | Example |
|---------|-----------|---------|
| Structs | PascalCase | `DNSRecord`, `SystemInfo` |
| Files | snake_case | `dnsrecord_service.go` |
| Test functions | `TestServiceName_MethodName` | `TestDNSRecordService_List` |
| Test files | `*_test.go` alongside source | `dnsrecord_service_test.go` |

### Error handling

- Wrap errors with context: `fmt.Errorf("listing DNS records: %w", err)`
- Return errors, don't log them. The `cmd` layer handles error display.
- Write errors to stderr, data to stdout (this keeps output pipeable).

### Mutation command pattern

Every mutation command follows this flow:

1. **Validate** inputs (`validate.Required()`, `validate.MAC()`, etc.)
2. **Preview** the action (`confirm.FormatAction()` or `confirm.FormatDiff()`)
3. **Confirm** with the user (`confirm.New(yes, dryRun).Confirm(preview)`)
4. **Execute** the API call via the service
5. **Report** success to stderr

## Commit Messages

Use [Conventional Commits](https://www.conventionalcommits.org/) format:

| Prefix | Use for |
|--------|---------|
| `feat:` | New feature or command |
| `fix:` | Bug fix |
| `docs:` | Documentation only |
| `chore:` | Build, CI, dependency updates |
| `test:` | Test additions or fixes |
| `ci:` | CI/CD pipeline changes |

All commits must include co-authorship trailers:

```
feat: add dnsrecords domain with list and delete commands

Implements DNS record management using the V1 rest/dnsrecord endpoint.

Co-Authored-By: Peter O'Connor <poconnor@stackoverflow.com>
Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>
```

## Pull Requests

- Keep PRs under 300 lines of code when possible.
- All checks must pass: `make ci` (lint + test + build).
- Explain the *why* in the PR description, not just the *what*.
- Include a test plan with steps to verify the change.

## Resources

- [CLAUDE.md](CLAUDE.md) -- Project conventions, API endpoint reference, architecture overview
- [Cobra documentation](https://cobra.dev/)
- [Viper documentation](https://github.com/spf13/viper)
- [golangci-lint](https://golangci-lint.run/)
