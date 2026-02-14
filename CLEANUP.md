# Cleanup: Production Release

## Status: NOT STARTED

## Pre-Build Verification

- [ ] Phase 5 complete
- [ ] All commands working and tested

## Checklist

- [ ] `golangci-lint run` — zero issues
- [ ] Remove orphaned code/stubs
- [ ] Archive phase docs to `docs/archive/`
- [ ] `go test -race -coverprofile=coverage.out ./...` — all pass
- [ ] Review all TODO/FIXME comments
- [ ] Verify all commands have examples in help text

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

- [ ] `goreleaser check` — config valid
- [ ] `goreleaser build --snapshot --clean` — produces macOS arm64 + amd64 binaries
- [ ] Binary runs on macOS arm64
- [ ] Binary tested against real UniFi controller for every domain
- [ ] Coverage report generated
