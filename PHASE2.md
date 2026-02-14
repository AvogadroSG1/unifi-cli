# Phase 2: HTTP Client & Auth Hardening

## Status: NOT STARTED

## Pre-Build Verification

- [x] Phase 1 complete
- [x] `go test -race ./...` passes
- [x] System info command works against test server

## Goal

Battle-tested HTTP client covering all auth scenarios, retry logic, error types, and both API versions.

## Deliverables

### Enhanced Detection (`internal/api/detect.go`)
- Pre-login detection with exponential backoff retry (1s, 2s, 4s)
- Post-login verification with concurrent endpoint probing
- FR-012 rule: if both proxy and direct succeed, prefer direct
- `UNIFI_CONTROLLER_TYPE` env var override (auto/proxy/direct)

### Enhanced Auth (`internal/api/auth.go`)
- CSRF token extraction from `X-Csrf-Token` response header
- CSRF token injection on all subsequent requests
- Session expiry detection and automatic re-authentication
- Graceful logout on client close

### Enhanced Client (`internal/api/client.go`)
- Retry with exponential backoff for transient errors (5xx, 429)
- Request logging with `--verbose` flag
- Configurable timeout
- Connection error wrapping with host info

### Response Parsing (`internal/api/response.go`)
- V1 envelope: validate `meta.rc == "ok"`, extract `data`
- V2 passthrough: validate JSON, return raw
- Error extraction from response body

### Error Types (`internal/api/errors.go`)
- `AuthError` with `ErrAuth` sentinel
- `APIError` with status-code-based sentinel unwrapping
- `ConnectionError` with `ErrConnection` sentinel
- `ErrTimeout` for context deadline exceeded

## Test Cases

- [ ] UniFi OS login flow (CSRF token)
- [ ] Standalone login flow
- [ ] Failed auth (401)
- [ ] Expired session re-auth
- [ ] CSRF token refresh
- [ ] Pre-login detection (200 = proxy, redirect = direct)
- [ ] Post-login detection (both succeed → direct wins)
- [ ] V1 path building (direct and proxy)
- [ ] V2 path building (direct and proxy)
- [ ] Retry on 500
- [ ] Retry on 429
- [ ] No retry on 400/404
- [ ] SSL skip verify

## Post-Build Verification

- [ ] All test cases above pass
- [ ] `--verbose` flag shows request/response logging
- [ ] Real controller: system info works with auto-detection
- [ ] `go test -race ./...` passes
