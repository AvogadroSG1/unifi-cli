---
title: "Phase 2: HTTP Client & Auth Hardening"
aliases: ["Phase 2: HTTP Client & Auth Hardening"]
linter-yaml-title-alias: "Phase 2: HTTP Client & Auth Hardening"
date created: Saturday, February 14th 2026, 8:33:50 am
date modified: Saturday, February 21st 2026, 7:04:39 pm
---

# Phase 2: HTTP Client & Auth Hardening

## Status: COMPLETE

## Pre-Build Verification

- [x] Phase 1 complete
- [x] `go test -race ./…` passes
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

- [x] UniFi OS login flow (CSRF token) — `TestLogin_UniFiOS_ReturnsCSRF`
- [x] Standalone login flow — `TestLogin_Standalone_Success`
- [x] Failed auth (401) — `TestLogin_FailedAuth_Returns401`
- [x] Expired session re-auth — `TestClient_SessionExpiry_ReAuth`
- [x] CSRF token refresh — `TestClient_CSRFTokenRefresh`
- [x] Pre-login detection (200 = proxy, redirect = direct) — `TestDetectPreLogin_*`
- [x] Post-login detection (both succeed → direct wins) — `TestDetectPostLogin_BothSucceed_PreferDirect`
- [x] V1 path building (direct and proxy) — Phase 1 tests
- [x] V2 path building (direct and proxy) — `TestClient_V2Endpoint`
- [x] Retry on 500 — `TestClient_RetryOn500`
- [x] Retry on 429 — `TestClient_RetryOn429`
- [x] No retry on 400/404 — `TestClient_NoRetryOn400`, `TestClient_NoRetryOn404`
- [x] Detection retry with backoff — `TestDetectPreLoginWithRetry_*`
- [x] Configurable timeout — `TestConfig_TimeoutDefault`, `TestConfig_TimeoutFromEnv`

## Post-Build Verification

- [x] All test cases above pass
- [x] `--verbose` flag shows request/response logging
- [ ] Real controller: system info works with auto-detection (manual test)
- [x] `go test -race ./…` passes
