# Phase 5: Polish & Advanced Features

## Status: NOT STARTED

## Pre-Build Verification

- [ ] Phase 4 complete
- [ ] All 81 commands working
- [ ] `go test -race ./...` passes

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

- [ ] `unifi clients list --filter name=Living` filters output
- [ ] `unifi config use-profile lab` switches active profile
- [ ] `unifi completion bash` generates valid script
- [ ] All 81+ commands have proper help text
- [ ] `go test -race ./...` passes
