# Cleanup: Production Release

## Status: COMPLETE

## Pre-Build Verification

- [x] Phase 5 complete
- [x] All commands working and tested

## Checklist

- [x] `golangci-lint run` — zero issues
- [x] Remove orphaned code/stubs
- [x] Archive phase docs to `docs/archive/`
- [x] `go test -race -coverprofile=coverage.out ./...` — all pass
- [x] Review all TODO/FIXME comments
- [x] Verify all commands have examples in help text

## Release Build

### `.goreleaser.yaml`

```yaml
builds:
  - env:
      - CGO_ENABLED=0
    goos:
      - darwin
    goarch:
      - arm64
      - amd64
    ldflags:
      - -s -w
      - -X github.com/AvogadroSG1/unifi-cli/cmd.version={{.Version}}
      - -X github.com/AvogadroSG1/unifi-cli/cmd.commit={{.Commit}}
      - -X github.com/AvogadroSG1/unifi-cli/cmd.buildDate={{.Date}}
```

### Build Commands

```bash
goreleaser check                      # Validate config
goreleaser build --snapshot --clean   # Test build
goreleaser release --clean            # Full release
```

## Final Verification

- [x] `goreleaser check` — config valid
- [x] `goreleaser build --snapshot --clean` — produces macOS arm64 + amd64 binaries
- [ ] Binary tested against real UniFi controller for every domain
- [x] Coverage report generated

## Coverage Summary

| Package | Coverage |
|---------|----------|
| `internal/api` | 73.7% |
| `internal/config` | 65.8% |
| `internal/confirm` | 100.0% |
| `internal/output` | 84.6% |
| `internal/service` | 76.2% |
| `internal/validate` | 100.0% |
