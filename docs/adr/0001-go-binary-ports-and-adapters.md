# 0001. One Go binary, ports and adapters, one dependency

Date: 2026-12-01. Status: accepted.

## Context

The tool must ship as a single static binary and as a GitHub Action, and stay small.

## Decision

- Go, built with `CGO_ENABLED=0`, so one file runs on any Linux, macOS or Windows host and in a distroless image.
- Layers: `internal/domain` (checks, robots and sitemap parsing, scoring; no I/O), `internal/application` (the audit use case, which reaches the network only through the `Fetcher` port), `internal/adapters/httpfetch` (the HTTP adapter), and `internal/cli` plus `internal/report` as the transport layer.
- The only runtime dependency is `golang.org/x/net/html`, the HTML5 parser maintained by the Go team. A regex or tokenizer would misparse real pages; writing a parser is out of scope.
- Patterns: **adapter** for the HTTP client behind the `Fetcher` port, so the use case is tested with an in-memory fake. Nothing else earns a named pattern in a project this size.
- Input validation uses the standard `flag` package plus explicit range checks; there is no Go equivalent of Zod or Pydantic in the standards, and a CLI with nine flags does not need one.

## Consequences

The use case and every check are unit-tested without a network. Adding a renderer (headless browser) later means adding a port and an adapter, not touching the checks.
