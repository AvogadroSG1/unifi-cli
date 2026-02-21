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
- [x] `go build ./...` succeeds
- [x] `go test -race ./...` passes
- [x] `go vet ./...` passes
- [x] CLAUDE.md, TODO.md, PROJECT.md, ADR-001

## Phase 2: HTTP Client Hardening [COMPLETE]

See [PHASE2.md](PHASE2.md) for details.

- [x] `internal/api/detect.go` — Enhanced two-phase detection with retries
- [x] CSRF token refresh on response headers
- [x] Session expiry re-auth with retry
- [x] `--verbose` request/response logging
- [x] Comprehensive mock server tests for edge cases
- [x] Configurable timeout (`--timeout` / `UNIFI_TIMEOUT`)

## Phase 3: Read Operations [NOT STARTED]

See [PHASE3.md](PHASE3.md) for details.

- [ ] Domain models for all 14 domains
- [ ] Service read methods for all domains
- [ ] ~44 Cobra list/get commands
- [ ] `--output json|yaml` verified on every command

## Phase 4: Mutation Operations [NOT STARTED]

See [PHASE4.md](PHASE4.md) for details.

- [ ] `internal/confirm/` — Interactive prompt, --yes, --dry-run
- [ ] `internal/validate/` — MAC, CIDR, port range validation
- [ ] ~37 mutation commands with confirmation UX
- [ ] Input validation tests

## Phase 5: Polish & Advanced Features [NOT STARTED]

See [PHASE5.md](PHASE5.md) for details.

- [ ] `--filter key=value` on list commands
- [ ] Profile management commands
- [ ] Shell completions (bash, zsh, fish)
- [ ] Man page generation

## Cleanup [NOT STARTED]

See [CLEANUP.md](CLEANUP.md) for details.

- [ ] golangci-lint zero issues
- [ ] Orphan removal
- [ ] `.goreleaser.yaml` for macOS builds
- [ ] Final coverage report
