# ADR-001: Go CLI Architecture for UniFi Network Management

## Status

Accepted

## Context

We have an existing Python-based UniFi Network MCP server with 64+ tools, 14 managers, and 50+ API endpoints. We need a standalone CLI tool that provides the same functionality accessible from any terminal without requiring an MCP client.

### Decision Drivers

- Portability: Single binary, no runtime dependencies
- Performance: Fast startup, low memory
- Developer experience: Strong typing, compile-time checks
- Distribution: Easy to install on macOS (arm64 + amd64)
- Existing ecosystem: Go has mature CLI tooling

## Decision

Build a Go CLI using Cobra + Viper + net/http that mirrors the Python MCP's functionality as CLI commands.

### Architecture: Layered with Clear Boundaries

```
cmd/ (presentation) → service/ (business logic) → api/ (transport) → UniFi Controller
                              ↓
                         domain/ (models)
```

- **cmd/**: Cobra commands. Thin — parse flags, call service, format output.
- **service/**: Business logic. 1:1 mapping to Python managers. Accepts `*api.Client`, returns domain types.
- **api/**: HTTP client, auth, detection, path routing. Handles V1/V2 API differences.
- **domain/**: Pure data structs. No behavior. JSON + table tags.
- **config/**: Viper-based config with profile support and env var precedence.
- **output/**: Formatter interface with table/JSON/YAML implementations.

### Key Design Decisions

1. **No external UniFi library**: Full control over auth flow, API versions, and error handling.
2. **stdlib `net/http`**: Avoids dependency on HTTP client libraries.
3. **stdlib `text/tabwriter`**: Avoids external table rendering dependency.
4. **Profile-based config**: Supports multiple controllers via named profiles in `~/.unifi/config.yaml`.
5. **V1/V2 path routing**: `RequestBuilder` abstracts API version differences and UniFi OS proxy prefix.
6. **Confirmation UX for mutations**: Interactive prompt, `--yes` flag, `--dry-run` flag.

## Consequences

### Positive

- Single binary deployment — no Python, no pip, no venv
- Type-safe API surface — compile-time validation
- Fast: ~50ms startup vs ~2s for Python MCP
- Testable: `httptest` mocks for all API interactions

### Negative

- More verbose than Python for JSON handling (explicit struct definitions)
- Requires maintaining Go struct definitions alongside evolving UniFi API
- No async/await — sequential requests (acceptable for CLI tool)

### Risks

- UniFi API changes may break struct definitions (mitigated by `json.RawMessage` fallbacks)
- golangci-lint strict config may slow initial development (mitigated by phased approach)

## Alternatives Considered

| Alternative | Why Rejected |
|-------------|-------------|
| Rust (clap) | Higher learning curve, slower compile times, smaller CLI ecosystem |
| TypeScript (oclif) | Requires Node.js runtime, slower startup |
| Keep Python, add CLI mode | Doesn't solve distribution/portability goals |
| Use existing Go UniFi library | No maintained library covers V2 API or UniFi OS detection |
