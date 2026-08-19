# unifi-cli

[![CI](https://github.com/AvogadroSG1/unifi-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/AvogadroSG1/unifi-cli/actions/workflows/ci.yml)
[![Go 1.25+](https://img.shields.io/badge/Go-1.25%2B-00ADD8?logo=go)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

A command-line tool for managing UniFi Network controllers.

## Features

- **14 command domains** covering clients, devices, networks, WLANs, firewall, port forwards, traffic routes, QoS, VPN, routes, events, hotspot vouchers, user groups, and system
- **Table, JSON, and YAML output** on every command (`--output table|json|yaml`)
- **`--filter`** for narrowing list results by key=value substring match (repeatable, case-insensitive)
- **Named profiles** for managing multiple controllers from a single config file
- **Mutation safety** with preview + confirm prompt, `--yes` to skip, `--dry-run` to preview only
- **Shell completions** for bash, zsh, and fish
- **Single static binary** with zero runtime dependencies

## Requirements

- macOS (arm64 or amd64) or Windows (x64)
- A UniFi Network controller reachable over HTTPS
- Controller admin credentials

## Installation

### Binary download (recommended)

Download the latest release from [GitHub Releases](https://github.com/AvogadroSG1/unifi-cli/releases).

**macOS (Apple Silicon):**

```bash
curl -sL https://github.com/AvogadroSG1/unifi-cli/releases/latest/download/unifi-cli_$(curl -sL https://api.github.com/repos/AvogadroSG1/unifi-cli/releases/latest | grep tag_name | cut -d'"' -f4 | tr -d v)_darwin_arm64.tar.gz | tar xz
sudo mv unifi-cli /usr/local/bin/
```

**macOS (Intel):**

```bash
curl -sL https://github.com/AvogadroSG1/unifi-cli/releases/latest/download/unifi-cli_$(curl -sL https://api.github.com/repos/AvogadroSG1/unifi-cli/releases/latest | grep tag_name | cut -d'"' -f4 | tr -d v)_darwin_amd64.tar.gz | tar xz
sudo mv unifi-cli /usr/local/bin/
```

**Windows (x64):**

Download the `.zip` from the releases page, extract, and add the directory to your `PATH`.

**Verify checksums (optional):**

Each release includes `checksums.txt` signed with [cosign](https://github.com/sigstore/cosign). To verify:

```bash
cosign verify-blob --bundle checksums.txt.sigstore.json checksums.txt
sha256sum -c checksums.txt
```

### go install

Requires Go 1.25+:

```bash
go install github.com/AvogadroSG1/unifi-cli@latest
```

### Build from source

```bash
git clone https://github.com/AvogadroSG1/unifi-cli.git
cd unifi-cli
make build
./unifi-cli version
```

## Quick Start

There are three ways to provide controller credentials. Use whichever fits your workflow.

**CLI flags:**

```bash
unifi system info --host 192.168.1.1 --username admin --password secret
```

**Environment variables:**

```bash
export UNIFI_HOST=192.168.1.1
export UNIFI_USERNAME=admin
export UNIFI_PASSWORD=secret
unifi system info
```

**Config file** (`~/.unifi/config.yaml`):

```yaml
default-profile: home

profiles:
  home:
    host: 192.168.1.1
    username: admin
    password: secret
```

```bash
unifi system info
```

## Configuration

### Precedence

Configuration sources are applied in this order (highest wins):

1. CLI flags (`--host`, `--username`, etc.)
2. Environment variables (`UNIFI_HOST`, `UNIFI_USERNAME`, etc.)
3. Config file (`~/.unifi/config.yaml`, active profile)
4. Defaults

### Config file

The config file lives at `~/.unifi/config.yaml`. It uses a `default-profile` key and a `profiles` map:

```yaml
default-profile: home

profiles:
  home:
    host: 192.168.1.1
    username: admin
    password: secret
    port: 443
    site: default
    verify_ssl: false
    controller_type: auto

  office:
    host: 10.0.0.1
    username: admin
    password: office-secret
    site: corporate
    controller_type: proxy
```

### Environment variables

| Variable | Description | Default |
|----------|-------------|---------|
| `UNIFI_HOST` | Controller hostname or IP | *(required)* |
| `UNIFI_USERNAME` | Controller username | *(required)* |
| `UNIFI_PASSWORD` | Controller password | *(required)* |
| `UNIFI_PORT` | Controller HTTPS port | `443` |
| `UNIFI_SITE` | Site name | `default` |
| `UNIFI_VERIFY_SSL` | Verify TLS certificates | `false` |
| `UNIFI_OUTPUT` | Default output format | `table` |
| `UNIFI_TIMEOUT` | HTTP timeout in seconds | `30` |
| `UNIFI_PROFILE` | Active config profile | *(none)* |

### Profile management

```bash
# List all profiles
unifi config list-profiles

# Show which profile is active and its resolved settings
unifi config current

# Switch the default profile
unifi config use-profile office
```

Override the active profile for a single command with `--profile`:

```bash
unifi clients list --profile office
```

## Commands

### Domain reference

| Domain | Description | Example |
|--------|-------------|---------|
| `system` | Controller info, health, SNMP settings | `unifi system info` |
| `clients` | Connected/blocked clients with RF quality, block/unblock, rename | `unifi clients list` |
| `devices` | Adopted devices, radio config, neighbour scan, adopt, reboot, upgrade | `unifi devices radios` |
| `networks` | LAN/VLAN network configurations | `unifi networks list` |
| `wlans` | Wireless networks, full config, rate/multicast settings, toggle on/off | `unifi wlans get --name MySSID` |
| `firewall` | Policies, zones, IP groups | `unifi firewall policies` |
| `port-forwards` | Port forwarding rules | `unifi port-forwards list` |
| `traffic-routes` | Traffic route rules | `unifi traffic-routes list` |
| `qos` | Quality of Service rules | `unifi qos list` |
| `vpn` | VPN configurations, toggle on/off | `unifi vpn list` |
| `routes` | Static routes | `unifi routes list` |
| `events` | Events, alarms, archive alarms | `unifi events list` |
| `hotspot` | Voucher management | `unifi hotspot vouchers` |
| `usergroups` | User groups | `unifi usergroups list` |
| `config` | Profile management | `unifi config current` |
| `completion` | Shell completion scripts | `unifi completion bash` |
| `version` | Build version information | `unifi version` |

Use `unifi <domain> --help` to see all subcommands for a domain.

### Global flags

| Flag | Short | Description | Default |
|------|-------|-------------|---------|
| `--host` | | Controller hostname or IP | |
| `--username` | | Controller username | |
| `--password` | | Controller password | |
| `--port` | | Controller HTTPS port | `443` |
| `--site` | | Site name | `default` |
| `--verify-ssl` | | Verify TLS certificates | `false` |
| `--controller-type` | | Controller type: `auto`, `proxy`, `direct` | `auto` |
| `--output` | `-o` | Output format: `table`, `json`, `yaml` | `table` |
| `--verbose` | `-v` | Enable verbose output | `false` |
| `--timeout` | | HTTP timeout in seconds | `30` |
| `--profile` | | Config profile name | |

## Output Formats and Filtering

### Output formats

**Table** (default):

```
$ unifi clients list
NAME            MAC                IP             AP                 BAND  CHANNEL  PROTO  SIGNAL  SNR  RETRY%  TX_RATE  BLOCKED
Bulb - Porch    2c:aa:8e:27:ef:09  192.168.1.113  f4:e2:c6:64:f2:58  2.4g  11       ng     -64     32   97.1    65000    false
Peters-Mac      aa:bb:cc:dd:ee:ff  192.168.1.10   e4:38:83:45:8e:1d  5g    48       ax     -47     49   0.7     866000   false
Living-Room-TV  11:22:33:44:55:66  192.168.1.20   -                  wired -        -      -       -    -       -        false
```

Rows are sorted worst TX retry rate first. `SNR` and `RETRY%` are derived -- the controller
reports signal and noise separately and retry counters rather than a percentage. A dash means
the value does not apply, such as any RF figure on a wired client.

**JSON:**

```
$ unifi clients list --output json
[
  {
    "mac": "aa:bb:cc:dd:ee:ff",
    "ip": "192.168.1.10",
    "hostname": "Peters-Mac",
    "network": "LAN"
  }
]
```

**YAML:**

```
$ unifi clients list --output yaml
- mac: aa:bb:cc:dd:ee:ff
  ip: 192.168.1.10
  hostname: Peters-Mac
  network: LAN
```

### Filtering

Use `--filter key=value` to narrow list output. Filters are case-insensitive substring matches and can be repeated:

```bash
# Find clients on the IoT network
unifi clients list --filter network=iot

# Find clients matching a hostname pattern on a specific network
unifi clients list --filter hostname=tv --filter network=iot
```

## Wireless Troubleshooting

Diagnosing 2.4 GHz congestion and applying a channel plan:

```bash
# Per-radio channel, width, client count and airtime.
# OTHER% is the airtime lost to other transmitters -- a high value there means a
# congested channel rather than a busy access point.
unifi devices radios

# How crowded each 2.4 GHz channel is, counting neighbouring APs deduplicated by
# BSSID. Channels 1/6/11 always appear, so a genuinely clean channel is visible
# rather than merely absent.
unifi devices neighbors --band 2g --summary

# Clients ranked by TX retry rate.
unifi clients list --filter band=2.4g

# Move an access point's 2.4 GHz radio to a clean channel.
# The radio restarts, so its clients briefly disconnect.
unifi devices set-channel --mac e4:38:83:45:8e:1d --band 2g --channel 1 --dry-run
unifi devices set-channel --mac e4:38:83:45:8e:1d --band 2g --channel 1

# Inspect and adjust wireless settings. Raising the 2.4 GHz minimum data rate
# cuts the airtime spent on management and multicast frames; multicast
# enhancement converts multicast to unicast, which mDNS/HomeKit discovery
# depends on when a channel is busy.
unifi wlans get --name MySSID
unifi wlans set --name MySSID --min-rate-2g 6000
unifi wlans set --name MySSID --multicast-enhance=true
```

Mutations are verified: after each write the object is re-read and the command fails if the
controller did not persist the change. Setting a minimum data rate also sets the rate mode to
manual and enables the band's rate flag, because the controller discards a bare rate value.

Passphrases are masked in every output format.

## Shell Completions

**Bash:**

```bash
source <(unifi completion bash)

# Install permanently:
unifi completion bash > /etc/bash_completion.d/unifi
```

**Zsh:**

```bash
unifi completion zsh > "${fpath[1]}/_unifi"
# Restart shell or run: compinit
```

**Fish:**

```bash
unifi completion fish > ~/.config/fish/completions/unifi.fish
```

## Controller Compatibility

The CLI supports two controller deployment types:

| Type | Description | Detection |
|------|-------------|-----------|
| **UniFi OS** (proxy) | Dream Machine, Cloud Key Gen2+. API is behind `/proxy/network`. | Auto-detected via redirect |
| **Standalone** (direct) | Self-hosted controller. API is at the root path. | Auto-detected via redirect |

Auto-detection happens on first connection. To skip detection and specify the type explicitly:

```bash
unifi system info --controller-type proxy   # UniFi OS devices
unifi system info --controller-type direct  # Standalone controller
```

### Self-signed certificates

Most UniFi controllers use self-signed TLS certificates. By default, certificate verification is disabled. To enable it:

```bash
unifi system info --verify-ssl
```

## Mutation Safety

Commands that modify state (create, update, delete, toggle, block, reboot, etc.) show a preview and ask for confirmation before executing:

```
$ unifi system update-snmp --enabled --community private
Action: Update SNMP settings
  Community:  private
  Enabled:    true

Proceed? [y/N]
```

- **`--yes`** skips the confirmation prompt (useful for scripts)
- **`--dry-run`** shows the preview without making any changes

```bash
# Skip confirmation
unifi wlans toggle abc123 --yes

# Preview only
unifi networks delete net123 --dry-run
```

## Claude Code Skill

The repo includes a [Claude Code](https://claude.ai/claude-code) skill that gives Claude context about every command, flag, and filter key in the CLI. When active, Claude can generate correct `unifi` commands, help with scripting, and advise on CLI vs MCP usage.

### Install

```bash
# Symlink from repo
make install-skill

# Or manually
ln -sfn "$(pwd)/skill/unifi-cli" ~/.claude/skills/unifi-cli
```

The skill activates automatically when you mention UniFi in a Claude Code session.

### Validate config

The skill includes a config validator:

```bash
python3 skill/unifi-cli/scripts/validate_config.py
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup, architecture overview, and a step-by-step guide to adding new commands.

## License

[MIT](LICENSE)
