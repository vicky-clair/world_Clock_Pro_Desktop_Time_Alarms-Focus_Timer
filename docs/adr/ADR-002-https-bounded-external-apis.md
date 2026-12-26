# ADR-002: Enforce HTTPS & Bounded Reads on All External Read-Only APIs

- **Status**: `Accepted` (Converged in Phase 5)
- **Date**: 2026-12-26
- **Related**: `REQ-FUNC-002`, `REQ-FUNC-004`, `REQ-NFR-006`, `RISK-001`, `RISK-002`, `GF-002`, `GF-005`, `GF-006`

## Context
Phase 2–4 audits identified four concrete network/reliability gaps:
1. `pkg/iploc/iploc.go:207,229` queries plaintext `http://ip-api.com/json/` (MITM risk + non-commercial ToS) with unbounded `io.ReadAll(resp.Body)`.
2. `pkg/iploc` and `pkg/weather` lack failure cooldown/backoff, causing per-frame offline retry storms.
3. `pkg/rss/rss.go` uses global `http.DefaultClient`, shares one 6s timeout across primary+fallback, and has a malformed `json:" normalizedtitle"` tag (`rss.go:257`).
4. None of the three HTTP clients block HTTPS→HTTP redirects via `CheckRedirect`.

## Decision
1. All optional outbound API clients (`pkg/iploc`, `pkg/weather`, `pkg/rss`) MUST own dedicated `*http.Client` instances with HTTPS-only `CheckRedirect` (blocking scheme downgrades), explicit timeouts (`4s` for `iploc`, `5s` for `weather`, `3.5s` per provider for `rss`), `io.LimitReader` caps (`64 KiB` / `1 MiB` / `2 MiB`), and exponential failure backoff (`5m → 15m → 60m`) so offline hosts never trigger retry storms.
2. Migrate `pkg/iploc` to a **single** verified HTTPS endpoint (`https://api.ip.sb/geoip` or `https://ipwho.is/`, locked before Phase 8 implementation) with `io.LimitReader(64 KiB)`, ISO `CountryCode` → localized country-name fallback (preserving `zh`/`ja` badges regardless of upstream language), existing `SetMockFetcher` for tests, and offline OS-region fallback on any non-200 / truncation / parse error.
3. Fix `pkg/rss/rss.go:257` JSON tag (`json:"normalizedtitle"`). Document external weather provider commercial licensing (`RISK-002`) as a pre-scale checklist item prior to large-scale commercial Pro distribution.

## Consequences
- **Positive**: Eliminates plaintext HTTP transport, mitigates memory amplification from oversized responses, and aligns with Microsoft Store HTTPS expectations.
- **Negative**: Requires adapting JSON response parsing and unit tests in `pkg/iploc` when switching endpoints (scoped cleanly to 1 package in Phase 8).
