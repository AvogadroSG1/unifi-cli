---
title: "Phase 4: Mutation Operations"
aliases: ["Phase 4: Mutation Operations"]
linter-yaml-title-alias: "Phase 4: Mutation Operations"
date created: Saturday, February 14th 2026, 8:34:17 am
date modified: Saturday, February 21st 2026, 7:04:34 pm
---
# Phase 4: Mutation Operations

## Status: NOT STARTED

## Pre-Build Verification

- [ ] Phase 3 complete
- [ ] All read commands working
- [ ] `go test -race ./…` passes

## Goal

All create/update/delete/toggle commands with confirmation UX (~37 mutation commands).

## Confirmation UX (`internal/confirm/`)

```go
// Prompter handles mutation confirmation.
type Prompter struct {
    Yes    bool // --yes flag: skip prompt
    DryRun bool // --dry-run flag: preview only
}

func (p *Prompter) Confirm(preview string) (bool, error)
```

- Shows preview of what will change
- Prompts `Proceed? [y/N]` on stderr
- `--yes` skips prompt, returns true
- `--dry-run` shows preview, returns false

## Input Validation (`internal/validate/`)

- MAC address: `aa:bb:cc:dd:ee:ff` format
- CIDR: valid network notation
- Port range: `1-65535`, `start-end` format
- Required fields for create operations

## Commands

```bash
unifi clients block|unblock|rename|reconnect|authorize-guest|unauthorize-guest|set-ip  (7)
unifi devices reboot|rename|adopt|upgrade       (4)
unifi networks create|update                    (2)
unifi wlans create|update                       (2)
unifi firewall create|update|toggle             (3)
unifi port-forwards create|update|toggle        (3)
unifi traffic-routes update|toggle              (2)
unifi qos create|update|toggle                  (3)
unifi vpn client-state|server-state             (2)
unifi events archive-alarm|archive-all-alarms   (2)
unifi hotspot create-voucher|revoke-voucher     (2)
unifi usergroups create|update                  (2)
unifi routes create|update                      (2)
unifi system update-snmp                        (1)
```

## Implementation Pattern

For each mutation:

1. Add service mutation method (Post/Put/Delete)
2. Add Cobra command with `--yes` and `--dry-run` flags
3. Implement preview display
4. Add validation for required fields
5. Test: confirmed path, cancelled path, dry-run path

## Post-Build Verification

- [ ] Every mutation shows preview and prompts
- [ ] `--yes` skips prompt and executes
- [ ] `--dry-run` shows preview without executing
- [ ] Input validation catches invalid MAC/CIDR/ports
- [ ] Tests cover confirmed, cancelled, and dry-run paths
- [ ] `go test -race ./…` passes
