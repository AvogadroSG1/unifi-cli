---
title: UniFi CLI — TODO
aliases: [UniFi CLI — TODO]
linter-yaml-title-alias: UniFi CLI — TODO
date created: Saturday, February 21st 2026, 4:12:43 pm
date modified: Saturday, February 21st 2026, 7:02:11 pm
---

# UniFi CLI — TODO

Implementation tracker for the Go CLI tool.

## Phase 1: Foundation & Scaffolding [COMPLETE]

- [x] Go module, Makefile, .golangci.yaml, .gitignore
- [x] `cmd/root.go` with global flags + viper init
- [x] `cmd/version.go`
- [x] `internal/config/` — Config struct, Load(), profiles, env vars, defaults
- [x] `internal/api/` — HTTP client, auth, detection, V1/V2 paths, errors, retry
- [x] `internal/output/` — Formatter interface + table/json/yaml
- [x] `internal/domain/system.go` — SystemInfo, NetworkHealth structs
- [x] `internal/service/system_service.go` — GetSystemInfo(), GetNetworkHealth()
- [x] `cmd/system.go` — info, health, site-settings, snmp commands
- [x] Tests: api (request, response, errors, client), config, output, service
- [x] `go build ./…` succeeds
- [x] `go test -race ./…` passes
- [x] `go vet ./…` passes
- [x] CLAUDE.md, TODO.md, PROJECT.md, ADR-001

## Phase 2: HTTP Client Hardening [COMPLETE]

See [PHASE2.md](docs/archive/PHASE2.md) for details.

- [x] `internal/api/detect.go` — Enhanced two-phase detection with retries
- [x] CSRF token refresh on response headers
- [x] Session expiry re-auth with retry
- [x] `--verbose` request/response logging
- [x] Comprehensive mock server tests for edge cases
- [x] Configurable timeout (`--timeout` / `UNIFI_TIMEOUT`)

## Phase 3: Read Operations [COMPLETE]

See [PHASE3.md](docs/archive/PHASE3.md) for details.

- [x] Domain models for 13 domains (11 new domain files)
- [x] Service read methods for all domains (11 new service files)
- [x] 11 new service test files (19 new tests, 22 total)
- [x] ~25 Cobra commands across 13 domains
- [x] V1 API: usergroups, hotspot, port-forwards, networks, wlans, routes, clients, devices, events, vpn
- [x] V2 API: qos, traffic-routes, firewall (policies, zones, ip-groups)
- [x] Events use POST with `_limit` and `within` payload
- [x] VPN filters networkconf by purpose containing "vpn"
- [x] Clients: list (online), all (offline+online), blocked (filtered), lookup --ip
- [x] Extracted `runWithClient()` to `cmd/helpers.go`

## Phase 4: Mutation Operations [COMPLETE]

See [PHASE4.md](docs/archive/PHASE4.md) for details.

- [x] `internal/confirm/` — Prompter (--yes, --dry-run), FormatAction, FormatDiff
- [x] `internal/validate/` — Required, MAC, CIDR, Port, PortOrRange, IP validators
- [x] Client mutations: block, unblock, reconnect, authorize-guest, unauthorize-guest, rename, set-ip
- [x] Device mutations: reboot, rename, adopt, upgrade
- [x] Event mutations: archive-alarm, archive-all-alarms
- [x] Hotspot mutations: create-voucher, revoke-voucher
- [x] System mutations: update-snmp
- [x] Toggle operations: port-forwards, wlans, firewall, traffic-routes, qos, vpn
- [x] Network CRUD: create, update (auto-merge), delete
- [x] WLAN CRUD: create, update (auto-merge), delete
- [x] Port forward CRUD: create, update (auto-merge), delete
- [x] Route CRUD: create, update (auto-merge)
- [x] Usergroup CRUD: create, update (auto-merge)
- [x] Firewall V2: create-policy, delete-policy
- [x] Traffic routes V2: delete
- [x] QoS V2: create, update (auto-merge), delete
- [x] VPN: set-state (explicit enable/disable)
- [x] ~44 mutation commands with confirmation UX
- [x] All service tests passing with race detector

## Phase 5: Polish & Advanced Features [COMPLETE]

See [PHASE5.md](docs/archive/PHASE5.md) for details.

- [x] `--filter key=value` on 18 list commands (case-insensitive substring matching)
- [x] Profile management commands (`config list-profiles`, `current`, `use-profile`)
- [x] Shell completions (bash, zsh, fish) via Cobra built-in generators
- [x] Man page generation via `docs man --dir`

## Cleanup [COMPLETE]

See [CLEANUP.md](CLEANUP.md) for full checklist.

- [x] golangci-lint zero issues
- [x] Orphan removal + archive phase docs
- [x] Help examples on all 73 leaf commands
- [x] `.goreleaser.yaml` for macOS builds (arm64 + amd64)
- [x] Final coverage report generated
