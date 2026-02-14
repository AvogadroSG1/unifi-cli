# UniFi CLI — CLAUDE.md

A Go CLI tool for managing UniFi Network controllers. Ported from the Python-based UniFi Network MCP server.

**Repo**: https://github.com/AvogadroSG1/unifi-cli
**Status**: Phase 1 complete. Next: Phase 2 or 3 (see TODO.md)

## Python MCP Reference (source of truth for API details)

The original Python MCP is at `../unifi-network-mcp/`. Key files to consult when implementing new domains:

| File | What to extract |
|------|----------------|
| `src/managers/connection_manager.py` | Auth flow, CSRF, UniFi OS detection |
| `src/managers/client_manager.py` | Client endpoints, fallback logic |
| `src/managers/firewall_manager.py` | V2 firewall/traffic routes, batch updates |
| `src/managers/network_manager.py` | Networks + WLANs |
| `src/managers/device_manager.py` | Device stat/cmd endpoints |
| `src/managers/system_manager.py` | System, health, settings, backup |
| `src/managers/event_manager.py` | Events, alarms |
| `src/managers/stats_manager.py` | Stats endpoints |
| `src/managers/routing_manager.py` | Static routes |
| `src/managers/vpn_manager.py` | VPN clients/servers |
| `src/managers/qos_manager.py` | QoS rules (V2) |
| `src/managers/traffic_route_manager.py` | Traffic routes (V2) |
| `src/managers/hotspot_manager.py` | Vouchers |
| `src/managers/usergroup_manager.py` | User groups |
| `src/schemas.py` | JSON validation schemas for create/update |
| `src/config/config.yaml` | Config structure reference |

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

### Service Test Pattern

Use `api.NewClientForTest()` to create a test client with `httptest.NewTLSServer`:

```go
func setupTestClient(t *testing.T, mux *http.ServeMux) (*api.Client, context.Context) {
    t.Helper()
    mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, _ *http.Request) {
        w.WriteHeader(http.StatusOK)
        w.Write([]byte(`{}`))
    })
    mux.HandleFunc("POST /api/logout", func(w http.ResponseWriter, _ *http.Request) {
        w.WriteHeader(http.StatusOK)
    })
    server := httptest.NewTLSServer(mux)
    t.Cleanup(server.Close)
    client := api.NewClientForTest(server.Client(), server.URL, "admin", "admin")
    ctx := context.Background()
    require.NoError(t, client.ConnectWithSite(ctx, api.ControllerTypeDirect, "default"))
    t.Cleanup(func() { client.Close(ctx) })
    return client, ctx
}
```

### Command Registration Pattern

System commands are in `cmd/system.go` as a reference. Each domain should follow the same pattern:
- Parent command (`newXxxCmd()`) with `Use` and `Short`
- Child commands (`newXxxListCmd()`, etc.) with `RunE` calling `runWithClient()`
- `runWithClient()` in `cmd/system.go` handles config → auth → API lifecycle

## API Endpoint Quick Reference

| Domain | V1/V2 | Endpoints |
|--------|-------|-----------|
| clients | V1 | `stat/sta` (online), `rest/user` (all), `cmd/stamgr` (commands) |
| devices | V1 | `stat/device`, `cmd/devmgr` |
| networks | V1 | `rest/networkconf` |
| wlans | V1 | `rest/wlanconf` |
| firewall | V2 | `firewall-policies`, `firewall/zones`, `ip-groups` |
| port-forwards | V1 | `rest/portforward` |
| traffic-routes | V2 | `trafficroutes` |
| qos | V2 | Check `qos_manager.py` for exact path |
| vpn | V2 | Check `vpn_manager.py` for exact path |
| routes | V1 | `rest/routing` |
| events | V1 | `stat/event`, `stat/alarm` |
| hotspot | V1 | `stat/voucher`, `cmd/hotspot` |
| usergroups | V1 | `rest/usergroup` |
| stats | V1 | `stat/sta` (client stats), `stat/device`, `stat/dpi`, `stat/health` |
| system | V1 | `stat/sysinfo`, `stat/health`, `get/setting`, `get/setting/snmp` |

## Build Variables

Set via `-ldflags` in Makefile:
- `cmd.version` — git tag or "dev"
- `cmd.commit` — git short SHA
- `cmd.buildDate` — ISO 8601 build timestamp
