---
title: "Phase 5: Polish & Advanced Features"
aliases: ["Phase 5: Polish & Advanced Features"]
linter-yaml-title-alias: "Phase 5: Polish & Advanced Features"
date created: Saturday, February 14th 2026, 8:34:23 am
date modified: Saturday, February 21st 2026, 7:04:31 pm
---
# Phase 5: Polish & Advanced Features

## Status: COMPLETE

## Pre-Build Verification

- [x] Phase 4 complete
- [x] All 81 commands working
- [x] `go test -race ./…` passes

## Goal

Production-ready UX additions.

## Deliverables

### Filter (`internal/output/filter.go`)

```bash
unifi clients list --filter name=Living
unifi devices list --filter model=UAP
```

- Applies after data retrieval, before formatting
- Case-insensitive substring matching
- Multiple filters: `--filter name=foo --filter status=online`

### Profile Management (`cmd/config/`)

```bash
unifi config list-profiles    # Show all profiles
unifi config current          # Show active profile
unifi config use-profile lab  # Switch active profile
```

### Shell Completions

```bash
unifi completion bash > /etc/bash_completion.d/unifi
unifi completion zsh > "${fpath[1]}/_unifi"
unifi completion fish > ~/.config/fish/completions/unifi.fish
```

Cobra provides built-in completion generation.

## Post-Build Verification

- [x] `unifi clients list --filter name=Living` filters output
- [x] `unifi config use-profile lab` switches active profile
- [x] `unifi completion bash` generates valid script
- [x] All 88+ commands have proper help text
- [x] `go test -race ./…` passes
- [x] `go vet ./…` passes
- [x] `make build` succeeds
