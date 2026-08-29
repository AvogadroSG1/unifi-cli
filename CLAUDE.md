# UniFi CLI — CLAUDE.md

A Go CLI tool for managing UniFi Network controllers. Ported from the Python-based UniFi Network MCP server.

**Repo**: https://github.com/AvogadroSG1/unifi-cli
**Status**: All phases complete. Release-ready.

## Python MCP Reference (source of truth for API details)

The Python MCP this CLI was ported from now lives in the `sirkirby/unifi-mcp` monorepo,
vendored locally at:

```
~/.claude/plugins/marketplaces/unifi-plugins/
```

Managers are under `packages/unifi-core/src/unifi_core/network/managers/`, pydantic models
(which replaced the old `src/schemas.py`) under `.../network/models/`, and the MCP tool
definitions under `apps/network/src/unifi_network_mcp/tools/`.

| File (relative to `packages/unifi-core/src/unifi_core/`) | What to extract |
|------|----------------|
| `network/managers/connection_manager.py` | Auth flow, CSRF, UniFi OS detection |
| `network/managers/client_manager.py` | Client endpoints, fallback logic |
| `network/managers/firewall_manager.py` | V2 firewall/traffic routes, batch updates |
| `network/managers/network_manager.py` | Networks + WLANs, write verification |
| `network/managers/device_manager.py` | Device stat/cmd endpoints, radio updates |
| `network/managers/switch_manager.py` | Port profiles, port overrides, device config PUT |
| `network/managers/system_manager.py` | System, health, settings, backup |
| `network/managers/event_manager.py` | Events, alarms |
| `network/managers/stats_manager.py` | Stats endpoints |
| `network/managers/routing_manager.py` | Static routes |
| `network/managers/vpn_manager.py` | VPN clients/servers |
| `network/managers/qos_manager.py` | QoS rules (V2) |
| `network/managers/traffic_route_manager.py` | Traffic routes (V2) |
| `network/managers/hotspot_manager.py` | Vouchers |
| `network/managers/usergroup_manager.py` | User groups |
| `network/models/*.py` | Mutable/read-only field sets, validation, controller aliases |
| `write_verification.py` | Persisted / unchanged / dropped / coerced classification |

### Controller behaviours worth knowing before adding a mutation

Both are load-bearing and were learned the hard way upstream:

- **A `rc:ok` response does not mean the write landed.** Some controller and UniFi OS
  versions accept a legacy `rest/` PUT and silently discard it. Mutations should re-read
  and verify. See `NetworkService.SetWLANConfig` and `DeviceService.UpdateRadio`.
- **Some fields have implicit dependencies.** A bare `minrate_*_data_rate_kbps` write is
  recomputed away unless `minrate_setting_preference` is `manual` and the band's enable
  flag is set. See `ApplyMinRateDependencies`.
- **`stat/rogueap` only sees channels your APs currently occupy.** An access point reports
  neighbours on the channel it is tuned to, so a channel no radio sits on returns zero
  records -- which reads as "clean" and actually means "unmeasured". This produced a real bad
  channel plan: a 2.4 GHz channel showing 0 neighbours turned out to be the most crowded of
  the three once an AP moved onto it. `SummariseChannels` takes the occupied-channel set from
  `OccupiedChannels` and marks each row `Scanned` for exactly this reason. Never read a zero
  count as clear without checking that flag.
- **`signal` on `stat/sta` is the uplink the AP hears from the client**, not what the client
  hears from the AP. Lowering an AP's `tx_power` therefore does not move this number even
  though it does shrink the cell. Clients also pick their own AP, so a power change alone will
  not re-home a sticky client -- `clients reconnect` forces the re-selection.
- **v2 `system-log` treats empty `severities`/`categories` arrays as "match nothing"**, not
  "no filter". A request with `[]` returns 200 with zero rows, which reads as a quiet log and
  actually means the query excluded everything. This bit for real: cobra's `GetStringSlice`
  returns a non-nil empty slice for an unset flag, so a `== nil` default check let `[]`
  through and every `events list` came back empty against a controller holding thousands of
  rows. `listEventsV2` guards with `len(...) == 0` for exactly this reason.

Secrets (`x_passphrase`, `x_iapp_key`) must be round-tripped on the full-object PUT but
never printed -- use `service.RedactWLAN` on every display path.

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
| devices | V1 | `stat/device`, `cmd/devmgr`, `rest/device/{id}` (rename, radio config), `stat/rogueap` (neighbours) |
| networks | V1 | `rest/networkconf` |
| wlans | V1 | `rest/wlanconf` |
| firewall | V2 | `firewall-policies`, `firewall/zones`, `ip-groups` |
| port-forwards | V1 | `rest/portforward` |
| traffic-routes | V2 | `trafficroutes` |
| qos | V2 | Check `qos_manager.py` for exact path |
| vpn | V2 | Check `vpn_manager.py` for exact path |
| routes | V1 | `rest/routing` |
| events | V2 (POST `system-log/all`, `system-log/critical`), legacy V1 fallback | `system-log/all`, `system-log/critical`; falls back to `stat/event`, `stat/alarm` when the v2 probe fails |
| hotspot | V1 | `stat/voucher`, `cmd/hotspot` |
| usergroups | V1 | `rest/usergroup` |
| stats | V1 | `stat/sta` (client stats), `stat/device`, `stat/dpi`, `stat/health` |
| system | V1 | `stat/sysinfo`, `stat/health`, `get/setting`, `get/setting/snmp` |

## Build Variables

Set via `-ldflags` in Makefile:
- `cmd.version` — git tag or "dev"
- `cmd.commit` — git short SHA
- `cmd.buildDate` — ISO 8601 build timestamp
