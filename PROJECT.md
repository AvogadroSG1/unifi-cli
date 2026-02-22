---
title: UniFi CLI — Project Design
aliases: [UniFi CLI — Project Design]
linter-yaml-title-alias: UniFi CLI — Project Design
date created: Saturday, February 14th 2026, 8:33:23 am
date modified: Saturday, February 21st 2026, 7:04:26 pm
---
# UniFi CLI — Project Design

## Overview

A Go CLI tool for managing UniFi Network controllers, providing 81 commands across 14 domains. Ported from the Python-based UniFi Network MCP server.

**Module**: `github.com/AvogadroSG1/unifi-cli`
**Target**: macOS (arm64 + amd64)

## Architecture Diagram

```bash
┌──────────────────────────────────────────────────────────┐
│                        CLI User                          │
└──────────────────┬───────────────────────────────────────┘
                   │
┌──────────────────▼───────────────────────────────────────┐
│                     cmd/ (Cobra)                         │
│  root.go │ system/ │ clients/ │ firewall/ │ ...          │
│  ┌─────────────────────────────────────────────────┐     │
│  │ Global Flags: --host --output --verbose --site  │     │
│  └─────────────────────────────────────────────────┘     │
└──────────────────┬───────────────────────────────────────┘
                   │
┌──────────────────▼───────────────────────────────────────┐
│                  internal/service/                        │
│  system_service │ client_service │ firewall_service │ ... │
│                                                          │
│  Business logic layer. 1:1 mapping to Python managers.   │
│  Accepts *api.Client, returns domain types.              │
└──────────┬───────────────────────────┬───────────────────┘
           │                           │
┌──────────▼──────────┐   ┌────────────▼──────────────────┐
│  internal/domain/    │   │     internal/output/           │
│  system.go           │   │     formatter.go (interface)   │
│  client.go           │   │     table.go (default)         │
│  device.go           │   │     json.go                    │
│  firewall.go         │   │     yaml.go                    │
│  ...                 │   │     filter.go (Phase 5)        │
└──────────────────────┘   └───────────────────────────────┘
           │
┌──────────▼───────────────────────────────────────────────┐
│                    internal/api/                          │
│  ┌────────────┐  ┌──────────┐  ┌────────────────────┐    │
│  │ client.go  │  │ auth.go  │  │  request.go        │    │
│  │ HTTP + TLS │  │ Login    │  │  V1Path() V2Path() │    │
│  │ Cookie jar │  │ CSRF     │  │  LoginPath()       │    │
│  │ Retry      │  │ Re-auth  │  └────────────────────┘    │
│  └────────────┘  └──────────┘                            │
│  ┌────────────┐  ┌──────────────┐  ┌─────────────────┐   │
│  │ detect.go  │  │ response.go  │  │   errors.go     │   │
│  │ Pre-login  │  │ V1 envelope  │  │   AuthError     │   │
│  │ Post-login │  │ V2 passthru  │  │   APIError      │   │
│  └────────────┘  └──────────────┘  │   ConnectionErr │   │
│                                    └─────────────────┘   │
└──────────────────────────┬───────────────────────────────┘
                           │ HTTPS
┌──────────────────────────▼───────────────────────────────┐
│                  UniFi Controller                         │
│  ┌─────────────┐   ┌──────────────────────────────────┐  │
│  │ UniFi OS    │   │ Standalone Controller             │  │
│  │ (UDM, etc.) │   │ (Linux/Cloud Key)                │  │
│  │             │   │                                   │  │
│  │ /proxy/     │   │ /api/s/{site}/...                │  │
│  │  network/   │   │ /v2/api/site/{site}/...          │  │
│  │  /api/...   │   │                                   │  │
│  └─────────────┘   └──────────────────────────────────┘  │
└──────────────────────────────────────────────────────────┘
```

## Config Precedence

```bash
CLI flags (--host, --username, etc.)
    ↓ overrides
Environment variables (UNIFI_HOST, UNIFI_USERNAME, etc.)
    ↓ overrides
Config file (~/.unifi/config.yaml, active profile)
    ↓ overrides
Defaults (port=443, site=default, verify_ssl=false, output=table)
```

## API Path Routing

| API | Path Pattern | Used By |
|-----|-------------|---------|
| V1 | `/api/s/{site}/rest/{resource}` | clients, devices, networks, WLANs, port forwards, routes, events, vouchers, user groups |
| V1 | `/api/s/{site}/stat/{resource}` | stats, system info, online clients |
| V1 | `/api/s/{site}/cmd/{manager}` | device commands, hotspot commands |
| V2 | `/v2/api/site/{site}/{resource}` | firewall policies, traffic routes, QoS rules |

## Command Inventory

| Domain | Read Commands | Mutation Commands | Total |
|--------|:---:|:---:|:---:|
| clients | 4 | 7 | 11 |
| devices | 2 | 4 | 6 |
| networks | 2 | 2 | 4 |
| wlans | 2 | 2 | 4 |
| firewall | 4 | 3 | 7 |
| port-forwards | 2 | 3 | 5 |
| traffic-routes | 2 | 2 | 4 |
| qos | 2 | 3 | 5 |
| vpn | 4 | 2 | 6 |
| routes | 3 | 2 | 5 |
| events | 3 | 2 | 5 |
| hotspot | 2 | 2 | 4 |
| usergroups | 2 | 2 | 4 |
| stats | 6 | 0 | 6 |
| system | 4 | 1 | 5 |
| **Total** | **44** | **37** | **81** |

## Dependencies

| Library | Version | Purpose |
|---------|---------|---------|
| `github.com/spf13/cobra` | v1.10+ | CLI framework |
| `github.com/spf13/viper` | v1.21+ | Config management |
| `gopkg.in/yaml.v3` | v3.0+ | YAML output |
| `github.com/stretchr/testify` | v1.11+ | Testing |
| `net/http` | stdlib | HTTP client |
| `text/tabwriter` | stdlib | Table formatting |
| `crypto/tls` | stdlib | SSL/TLS config |

## Testing Strategy

- **Unit tests**: `httptest.NewServer` mocks for API client and services
- **Integration tests**: `//go:build integration` tag for real controller testing
- **Linter gate**: `golangci-lint run` must pass at every phase
- **Manual smoke test**: At least one command per domain against real controller
