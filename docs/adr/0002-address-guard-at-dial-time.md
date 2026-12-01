# 0002. Refuse private addresses at connect time

Date: 2026-12-01. Status: accepted.

## Context

`crawl-ready` fetches URLs a user (or a CI input) supplies, and follows redirects. Run inside a cloud VM or a CI runner, a request to `169.254.169.254`, `localhost` or an internal hostname would leak data or reach internal services. Checking the hostname before the request is not enough: DNS can answer differently on the second lookup, and a public URL can redirect to a private one.

## Decision

- The HTTP adapter installs a `net.Dialer.Control` hook. It runs after DNS resolution, immediately before `connect`, and refuses loopback, RFC 1918 and ULA private ranges, link-local (which includes cloud metadata), multicast, unspecified, carrier-grade NAT, documentation, benchmarking, reserved, NAT64 and 6to4 ranges. IPv4-mapped IPv6 addresses are unmapped first.
- Because the check sits on the socket, it covers every redirect hop and every DNS answer.
- When an HTTP proxy is configured (`HTTPS_PROXY`), the socket goes to the proxy, so the target host is resolved and checked before the proxy is used. This is weaker: the proxy resolves the name again. It is documented in the README.
- `--allow-private` turns the guard off for testing local sites; it is never the default.

## Consequences

Tests can't hit `httptest` servers without `--allow-private`; the guard has its own tests for both modes.
