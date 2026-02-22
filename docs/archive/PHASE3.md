---
title: "Phase 3: Core Domain — Read Operations"
aliases: ["Phase 3: Core Domain — Read Operations"]
linter-yaml-title-alias: "Phase 3: Core Domain — Read Operations"
date created: Saturday, February 14th 2026, 8:34:04 am
date modified: Saturday, February 21st 2026, 7:04:41 pm
---

# Phase 3: Core Domain — Read Operations

## Status: NOT STARTED

## Pre-Build Verification

- [ ] Phase 2 complete
- [ ] HTTP client handles all auth scenarios
- [ ] `go test -race ./…` passes

## Goal

All list/get/stats commands working across all 14 domains (~44 read commands).

## Domain Models (`internal/domain/`)

| File | Structs |
|------|---------|
| `client.go` | Client, ClientDetail |
| `device.go` | Device, DeviceDetail |
| `network.go` | Network |
| `firewall.go` | FirewallPolicy, FirewallZone, IPGroup |
| `portforward.go` | PortForward |
| `trafficroute.go` | TrafficRoute |
| `qos.go` | QoSRule |
| `vpn.go` | VPNClient, VPNServer |
| `route.go` | Route |
| `event.go` | Event, Alarm, EventType |
| `hotspot.go` | Voucher |
| `usergroup.go` | UserGroup |
| `stats.go` | NetworkStats, ClientStats, DeviceStats, DPIStats |
| `system.go` | *(already exists)* |

## Service Methods (`internal/service/`)

Each service gets read methods that call `client.Get()` or `client.GetV2()` and unmarshal to domain types.

## Commands

```bash
unifi clients list|get|blocked|lookup          (4) — V1 stat/sta, rest/user
unifi devices list|get                          (2) — V1 stat/device
unifi networks list|get                         (2) — V1 rest/networkconf
unifi wlans list|get                            (2) — V1 rest/wlanconf
unifi firewall policies|policy|zones|ip-groups  (4) — V2 firewall-policies, firewall/zones, ip-groups
unifi port-forwards list|get                    (2) — V1 rest/portforward
unifi traffic-routes list|get                   (2) — V2 trafficroutes
unifi qos list|get                              (2) — V2 qos (TBD exact path)
unifi vpn clients|client|servers|server         (4) — V2 vpn
unifi routes list|active|get                    (3) — V1 rest/routing
unifi events list|alarms|types                  (3) — V1 stat/event, stat/alarm
unifi hotspot vouchers|voucher                  (2) — V1 stat/voucher
unifi usergroups list|get                       (2) — V1 rest/usergroup
unifi stats network|clients|devices|top|dpi|alerts (6) — V1 stat/*
unifi system info|health|site-settings|snmp     (4) — *(already exists)*
```

## Implementation Pattern

For each domain:

1. Define struct in `internal/domain/`
2. Add service method in `internal/service/`
3. Add unit test with mock HTTP response
4. Add Cobra command in `cmd/<domain>/`
5. Register in parent command

## Post-Build Verification

- [ ] Every list command returns formatted table output
- [ ] Every get command returns detail view
- [ ] `--output json|yaml` works on every command
- [ ] Each service has unit tests with mock HTTP responses
- [ ] `go test -race ./…` passes
