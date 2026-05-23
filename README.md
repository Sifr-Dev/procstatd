<div align="center">

<img src="assets/banner.svg" alt="procstatd — Linux /proc telemetry daemon" width="100%">

# procstatd

**A foreground Go service that reports real Linux `/proc` telemetry over HTTP — or an explicit error.**

<p>
  <img alt="Go 1.26.3" src="https://img.shields.io/badge/GO-1.26.3-00ADD8?style=for-the-badge&logo=go&logoColor=white&labelColor=05070a">
  <img alt="Build: go build" src="https://img.shields.io/badge/BUILD-GO_BUILD-c8cdd7?style=for-the-badge&labelColor=05070a">
  <img alt="Tests: 21 passing" src="https://img.shields.io/badge/TESTS-21_PASSING-39c5cf?style=for-the-badge&labelColor=05070a">
  <img alt="License MIT" src="https://img.shields.io/badge/LICENSE-MIT-2ea043?style=for-the-badge&labelColor=05070a">
  <img alt="CI" src="https://github.com/Sifr-Dev/procstatd/actions/workflows/ci.yml/badge.svg">
</p>

</div>

> procstatd never invents a CPU percentage. If a counter
> did not advance, it says so; if procfs is unreadable, it returns 503.

<p align="center"><a href="README.ar.md">العربية</a> · <strong>English</strong></p>

## What it is

It reads aggregate CPU counters, `/proc/meminfo`, the process directory
count and `/proc/uptime`, then serves that snapshot as JSON from a small Go HTTP
server. CPU usage is the busy-time delta between two successive samples, so the
first request reports `warming_up`, identical counters report `unchanged`, and
backwards counters report `counter_reset` — each with `usage_percent: null`
rather than a fabricated number.

The module and binary are both named `procstatd`.

## Current capabilities

- **CPU utilisation from real deltas** — user, nice, system, idle, iowait, IRQ,
  softirq and steal are parsed and differenced; guest time is validated but not
  double-counted (`internal/telemetry/collector.go`; tests
  `TestCollectReportsAdvancingCountersAsAvailable`,
  `TestCollectReportsIdenticalCountersAsUnchanged`).
- **Counter-reset detection** — a decrease in the total or any component yields
  `counter_reset`, never a negative or reused delta (`collector.go`; tests
  `TestCollectReportsPartialCounterResetAsReset`,
  `TestCollectReportsNegativeComponentDeltaAsReset`).
- **Memory semantics** — total, available, used (`MemTotal - MemAvailable`) and
  cache (`Buffers + Cached + SReclaimable`) in bytes (`collector.go`; test
  `TestCollectUsesCounterDeltaAndMemorySemantics`).
- **Process count** — numeric directories under the configured procfs root;
  disappearing or unreadable processes are skipped without failing the scan
  (`countProcessEntries`; tests
  `TestCountProcessEntriesSkipsDisappearanceAndPermissionErrors`,
  `TestCountProcessEntriesReturnsUnexpectedInspectionErrors`).
- **System uptime** from `/proc/uptime`, not process uptime, plus an RFC 3339
  UTC `collected_at` (`collector.go`).
- **Stable failure contract** — a collection failure returns 503 with
  `{"error":{"code":"telemetry_unavailable",...}}` (`internal/api/handler.go`;
  test `TestTelemetryEndpointReportsUnavailableCollector`).
- **Exact CORS allowlist** — `SYSMON_ALLOWED_ORIGINS` accepts exact `http(s)`
  origins only; no wildcards, credentials, paths or queries
  (`internal/api/origins.go`; tests `TestParseAllowedOrigins`,
  `TestParseAllowedOriginsRejectsUnsafeValues`,
  `TestTelemetryEndpointUsesExactOriginAllowlist`).
- **HTTP hygiene** — `GET` only (405 with `Allow: GET`), `Cache-Control:
  no-store`, header/read/write/idle timeouts, graceful shutdown on SIGINT/SIGTERM
  (`internal/api/handler.go`, `main.go`; test
  `TestEndpointsRejectUnsupportedMethods`).
- **Injectable procfs root** — `SYSMON_PROC_ROOT` lets the whole collector run
  against fixtures (`collector.go`, `main.go`).
- **21 Go tests** with the race detector; 88.8% statement coverage in
  `internal/api`, 80.0% in `internal/telemetry`, 73.4% overall
  (`go tool cover -func`).

## Quick start

```sh
git clone https://github.com/Sifr-Dev/procstatd.git
cd procstatd
go run .
```

```sh
curl -s localhost:8080/health
curl -s localhost:8080/api/sysmon
```

Configuration:

| Variable | Default | Purpose |
|---|---|---|
| `SYSMON_ADDR` | `:8080` | HTTP listen address |
| `SYSMON_PROC_ROOT` | `/proc` | procfs root, injectable for fixtures |
| `SYSMON_ALLOWED_ORIGINS` | empty | comma-separated exact browser origins |

The default empty allowlist grants no cross-origin browser access. Same-origin
requests without an `Origin` header still work.

## Verification

```sh
test -z "$(gofmt -l .)"
go mod tidy && git diff --exit-code -- go.mod go.sum
go vet ./...
go test -race -count=1 -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go build ./...
```

Observed on this machine (2025-10-16; Go 1.27.4, AMD Ryzen 7 7435HS, Linux
7.3.4):

```text
ok  github.com/Sifr-Dev/procstatd/internal/api        88.8% coverage
ok  github.com/Sifr-Dev/procstatd/internal/telemetry  80.0% coverage
total: 73.4% of statements
21 tests (9 api, 12 telemetry), -race, 0 failures
```

Live check against the real `/proc` on this host:

```text
GET /health        -> {"status":"ok"}
GET /api/sysmon    -> usage_percent null, status "warming_up" (first sample)
GET /api/sysmon    -> usage_percent 3.27, status "available" (second sample)
POST /api/sysmon   -> 405
```

The fixture tests cover valid deltas, first sample, unchanged counters, partial
and negative resets, malformed CPU/memory input, process disappearance and
permission errors, exact origins, method restrictions and collection failure.
CI runs the same gates on Ubuntu for every push to `main` and every pull
request.

## Architecture

```text
main.go
├── configures procfs root, listener and exact origin allowlist
├── wires one telemetry collector into one HTTP handler
└── runs a timeout-bounded server with graceful shutdown

internal/telemetry
├── parses aggregate CPU counters and computes successive deltas
├── parses memory semantics and system uptime
└── counts process directories, skipping per-process races

internal/api
├── restricts methods and emits stable JSON
├── enforces the exact CORS allowlist
└── returns an explicit unavailable response on collection failure
```

## Benchmarks

One `GET /api/sysmon` per request against the real `/proc`, 200 sequential
requests from Python `urllib`, server and client on the same host.

- **Hardware:** AMD Ryzen 7 7435HS (8C/16T), 15 GiB RAM, Linux 7.3.4-zen2 x86_64.
- **Workload:** 260-byte JSON snapshot, 671 visible processes at the time.
- **Methodology:** wall-clock around a full request/response; no warm-up
  discarded; server built with the default Go toolchain.

```text
n=200  p50 2.156 ms  p99 3.215 ms  max 18.878 ms
server RSS ≈ 16.5 MB
```

The per-request cost is dominated by the process-directory scan; this is a
single-host, single-client measurement, not a load test.

## Limitations

- Foreground process only: no daemonising, service unit, persistence, remote
  collector or TLS termination.
- Aggregate CPU only — no per-core, per-process, disk, network or container
  metrics.
- CPU utilisation needs two samples; the first response after start is
  `warming_up` by design.
- Memory cache uses the documented `Buffers + Cached + SReclaimable` definition;
  it is not a complete memory model.
- Procfs layout and permissions vary by kernel and sandbox; the service reports
  unavailable rather than changing its contract.
- Telemetry is sensitive: bind to a trusted interface and set an explicit origin
  allowlist before exposing it beyond localhost.
- No authentication, rate limiting or request logging beyond startup/shutdown
  and error logs.

## Roadmap (NOT IMPLEMENTED)

- Prometheus/OpenMetrics exposition endpoint.
- Per-core CPU and per-process metrics.
- Disk and network counters.
- Histogram/ring-buffer history instead of a single snapshot.
- A systemd unit and container image.
- TLS and token authentication.

## License

MIT. See [LICENSE](LICENSE).

---

<p align="center">
  <img src="assets/negative-mark.svg" alt="Negative mark" width="40" height="40"><br>
  Part of the <strong>Negative</strong> portfolio · <a href="README.ar.md">العربية</a>
</p>
