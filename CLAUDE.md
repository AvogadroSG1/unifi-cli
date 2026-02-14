# UniFi CLI — CLAUDE.md

A Go CLI tool for managing UniFi Network controllers. Ported from the Python-based UniFi Network MCP server.

## Quick Reference

```bash
# Build
make build

# Test
make test

# Lint (requires golangci-lint)
make lint

# Run
./unifi-cli system info --host 192.168.1.1 --username admin --password secret
```

## Architecture

```
cmd/           → Cobra command definitions (one file per command)
internal/
  api/         → HTTP client, auth, detection, request/response, errors
  config/      → Viper config loading, profile support, env var binding
  confirm/     → Mutation confirmation UX (--yes, --dry-run)
  domain/      → Pure data structs (no behavior)
  output/      → Formatter interface: table, JSON, YAML
  service/     → Business logic (1:1 with Python managers)
  validate/    → Input validation for mutations
```

## Config Precedence (highest wins)

1. CLI flags (`--host`, `--username`, etc.)
2. Environment variables (`UNIFI_HOST`, `UNIFI_USERNAME`, etc.)
3. Config file (`~/.unifi/config.yaml`, active profile)
4. Defaults (port=443, site=default, verify_ssl=false, output=table)

## API Versions

| API | Path Pattern | Used By |
|-----|-------------|---------|
| V1 | `/api/s/{site}/rest/{resource}` | clients, devices, networks, WLANs, port forwards, routes |
| V1 | `/api/s/{site}/stat/{resource}` | stats, system info, online clients |
| V1 | `/api/s/{site}/cmd/{manager}` | device commands, hotspot commands |
| V2 | `/v2/api/site/{site}/{resource}` | firewall policies, traffic routes, QoS rules |

UniFi OS adds `/proxy/network` prefix before all paths.

## Key Conventions

- **Commands**: `unifi <domain> <action> [args] [flags]`
- **Output**: Table by default, `--output json|yaml` on every command
- **Mutations**: Preview + `Proceed? [y/N]` prompt; `--yes` skips; `--dry-run` previews only
- **Errors**: stderr for errors/prompts, stdout for data (pipeable)
- **Tests**: Unit tests with `httptest.NewServer` mocks; integration tests tagged `//go:build integration`

## Dependencies

| Library | Purpose |
|---------|---------|
| `github.com/spf13/cobra` | CLI framework |
| `github.com/spf13/viper` | Config management |
| `gopkg.in/yaml.v3` | YAML output |
| `github.com/stretchr/testify` | Testing |
| `net/http` (stdlib) | HTTP client |
| `text/tabwriter` (stdlib) | Table output |

## Adding a New Command

1. Add domain model in `internal/domain/<domain>.go`
2. Add service in `internal/service/<domain>_service.go` with unit test
3. Add Cobra command in `cmd/<domain>/<action>.go`
4. Register in parent command and `cmd/root.go`

## Build Variables

Set via `-ldflags` in Makefile:
- `cmd.version` — git tag or "dev"
- `cmd.commit` — git short SHA
- `cmd.buildDate` — ISO 8601 build timestamp
