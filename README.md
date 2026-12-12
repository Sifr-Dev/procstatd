<div align="center">

# procstatd

<p align="center"><img src="assets/brand/product.svg" alt="procstatd" width="64" height="64"></p>

```text
████  ████   ███   ████  ████ █████  ███  █████ ████
█   █ █   █ █   █ █     █       █   █   █   █   █   █
████  ████  █   █ █      ███    █   █████   █   █   █
█     █  █  █   █ █         █   █   █   █   █   █   █
█     █   █  ███   ████ ████    █   █   █   █   ████
```

**A foreground Go service that reports real Linux `/proc` telemetry over HTTP, or an explicit error.**

<p>
  <img alt="Go 1.26.3" src="https://img.shields.io/badge/GO-1.26.3-00ADD8?style=for-the-badge&logo=go&logoColor=white&labelColor=05070a">
  <img alt="Linux only" src="https://img.shields.io/badge/RUNTIME-LINUX-e9b44c?style=for-the-badge&labelColor=05070a">
  <img alt="Tests: 24 passing" src="https://img.shields.io/badge/TESTS-24_PASSING-39c5cf?style=for-the-badge&labelColor=05070a">
  <img alt="License MIT" src="https://img.shields.io/badge/LICENSE-MIT-2ea043?style=for-the-badge&labelColor=05070a">
  <img alt="CI" src="https://github.com/Sifr-Dev/procstatd/actions/workflows/ci.yml/badge.svg">
</p>

</div>

procstatd reads the kernel's process filesystem on demand and returns one JSON
snapshot of aggregate CPU utilisation, memory, the process count and system
uptime. Every number is measured on the request that returns it. When an input
is missing or unreadable, the endpoint answers with an error instead of a
fabricated value.

<p align="center"><a href="README.ar.md">العربية</a> · <strong>English</strong></p>

## What it measures

| Field | Source | How it is computed |
|---|---|---|
| `cpu.usage_percent` | `/proc/stat`, aggregate `cpu` line | Busy time over total time between two consecutive requests |
| `memory.total_bytes` | `/proc/meminfo` `MemTotal` | The value converted from KiB to bytes |
| `memory.available_bytes` | `/proc/meminfo` `MemAvailable` | The value converted from KiB to bytes |
| `memory.used_bytes` | Both of the above | `MemTotal - MemAvailable` |
| `memory.cache_bytes` | `/proc/meminfo` | `Buffers + Cached + SReclaimable`, converted from KiB to bytes |
| `processes` | Directories under `/proc` | Numeric directory names other than `0` |
| `system_uptime_seconds` | `/proc/uptime` | The first field |
| `collected_at` | System clock | Start of the scrape, UTC, RFC 3339 with nanoseconds |

The CPU line is read as user, nice, system, idle, iowait, irq, softirq and
steal. Guest time is part of user time in Linux, so guest and guest_nice are
parsed but not counted twice. Busy time is total time minus idle and iowait.

CPU usage is a delta, so the first scrape of a process has no percentage:

| `cpu.status` | `usage_percent` | Meaning |
|---|---|---|
| `warming_up` | `null` | First sample, there is no earlier counter set |
| `available` | number from 0 to 100 | The two counter sets produced a usable delta |
| `unchanged` | `null` | Every counter is identical, no time passed between reads |
| `counter_reset` | `null` | A counter moved backwards, so the delta is discarded |

## Install

```sh
go install github.com/Sifr-Dev/procstatd@latest
```

The binary is installed as `procstatd` in `$(go env GOPATH)/bin`. It needs Go
1.26.3 or newer to build and Linux to run. There is no registry package and no
service manager unit.

## Quick start

The transcript was recorded on Linux 7.3.6 with Go 1.27.4. It uses port
18080 through `SYSMON_ADDR`; the default is `127.0.0.1:8080`.

```console
$ go install github.com/Sifr-Dev/procstatd@latest
$ SYSMON_ADDR=127.0.0.1:18080 "$(go env GOPATH)/bin/procstatd"
{"time":"2025-10-30T07:23:17.474664349+02:00","level":"INFO","msg":"system telemetry daemon listening","address":"127.0.0.1:18080"}
```

Ask it from another terminal:

```console
$ curl -s -i http://127.0.0.1:18080/health
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8
Date: Wed, 02 Dec 2026 05:23:18 GMT
Content-Length: 15

{"status":"ok"}

$ curl -s -i http://127.0.0.1:18080/api/sysmon
HTTP/1.1 200 OK
Cache-Control: no-store
Content-Type: application/json; charset=utf-8
Date: Wed, 02 Dec 2026 05:23:18 GMT
Content-Length: 266

{"cpu":{"usage_percent":null,"status":"warming_up"},"memory":{"total_bytes":16564207616,"available_bytes":9321992192,"used_bytes":7242215424,"cache_bytes":8070709248},"processes":1508,"system_uptime_seconds":185833.57,"collected_at":"2025-10-30T05:23:18.174723524Z"}

$ curl -s -i http://127.0.0.1:18080/api/sysmon
HTTP/1.1 200 OK
Cache-Control: no-store
Content-Type: application/json; charset=utf-8
Date: Wed, 02 Dec 2026 05:23:18 GMT
Content-Length: 279

{"cpu":{"usage_percent":10.301507537688442,"status":"available"},"memory":{"total_bytes":16564207616,"available_bytes":9321762816,"used_bytes":7242444800,"cache_bytes":8071663616},"processes":1508,"system_uptime_seconds":185834.09,"collected_at":"2025-10-30T05:23:18.687271914Z"}
```

The first request warms the CPU counters. Every later request returns a
percentage, `unchanged`, or `counter_reset`.

## HTTP surface

| Route | Method | Response |
|---|---|---|
| `/health` | `GET` | `200 {"status":"ok"}`, no procfs read |
| `/api/sysmon` | `GET` | `200` with the snapshot |
| `/api/sysmon` | `OPTIONS` | `204` for an allowed browser origin, `405` without an origin or a non-GET method, `403` for a blocked origin |
| Any route | Other methods | `405` with `Allow: GET` |

`/api/sysmon` sets `Cache-Control: no-store`. It serves no cross-origin browser
request unless the `Origin` header matches the exact allowlist. Requests without
an `Origin` header, including `curl`, are not subject to that check.

```console
$ curl -s -i -X POST http://127.0.0.1:18080/api/sysmon
HTTP/1.1 405 Method Not Allowed
Allow: GET
Cache-Control: no-store
Content-Type: application/json; charset=utf-8
Date: Wed, 02 Dec 2026 05:23:18 GMT
Content-Length: 70

{"error":{"code":"method_not_allowed","message":"method not allowed"}}
```

## Configuration

| Variable | Default | Effect |
|---|---|---|
| `SYSMON_ADDR` | `127.0.0.1:8080` | Listen address |
| `SYSMON_PROC_ROOT` | `/proc` | Procfs root, useful for fixtures and testing |
| `SYSMON_ALLOWED_ORIGINS` | empty | Comma-separated exact origins, for example `https://example.com` |

Origins must include a scheme and host, and must not contain wildcards,
credentials, paths, queries or fragments. With an empty list, no cross-origin
browser read is allowed.

## When a file is missing

Every input is required. If `/proc/stat`, `/proc/meminfo` or `/proc/uptime`
cannot be opened or parsed, `/api/sysmon` returns `503` with
`telemetry_unavailable`. The underlying error goes to the process log, not to
the client. `/health` still returns `200` because it does not read procfs.

```console
$ SYSMON_ADDR=127.0.0.1:18081 SYSMON_PROC_ROOT=/nonexistent/proc "$(go env GOPATH)/bin/procstatd"
{"time":"2025-10-30T07:02:07.387347276+02:00","level":"INFO","msg":"system telemetry daemon listening","address":"127.0.0.1:18081"}

$ curl -s http://127.0.0.1:18081/health
{"status":"ok"}

$ curl -s -i http://127.0.0.1:18081/api/sysmon
HTTP/1.1 503 Service Unavailable
Cache-Control: no-store
Content-Type: application/json; charset=utf-8
Date: Wed, 02 Dec 2026 05:02:07 GMT
Content-Length: 98

{"error":{"code":"telemetry_unavailable","message":"system telemetry is temporarily unavailable"}}
```

The log records `read CPU counters: open /nonexistent/proc/stat: no such file
or directory`. A missing `MemAvailable`, a malformed counter or an uptime that
is not a finite number fails the same way.

## Performance

One scrape of the live `/proc` took a median **1.447 ms** with 671 visible
processes, and the process-directory scan was **1.389 ms**, or 96 percent of it.
At 457 to 464 processes an earlier run took **0.997 ms**. A 200-request loop
measured a median **2.159 ms** (p99 8.654 ms) at 568 to 571 processes. The spread
follows process count and machine load; the method and every run are in
[docs/benchmarks.md](docs/benchmarks.md).

## Limits

- **Linux only at runtime.** The collector reads procfs. On another system the
  process starts and returns `503` for `/api/sysmon`.
- **No cgroup awareness.** It reads `/proc`, not `/sys/fs/cgroup`. cgroup v1 and
  v2 limits are not applied, so a container without an lxcfs-mounted procfs can
  report host CPU and memory.
- **No container detection.** The values follow the namespaces and procfs mount
  the process can see. Process count follows the PID namespace; CPU and memory
  often do not.
- **Aggregate CPU only.** No per-core, per-process, disk or network counters.
- **Cache is a sum, not a full memory model.**
- **Foreground process only.** No TLS, authentication, rate limiting, history,
  Prometheus endpoint, systemd unit or container image.

The detailed account is in [docs/limits.md](docs/limits.md), the collector and
HTTP design in [docs/architecture.md](docs/architecture.md), and the test record
in [docs/verification.md](docs/verification.md).

The same pages in Arabic live in [docs/ar/](docs/ar/), one page per English
page.

## Testing

```sh
test -z "$(gofmt -l .)"
go vet ./...
go test -race -count=1 -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go build ./...
```

```console
$ go test -race -count=1 ./...
ok  	github.com/Sifr-Dev/procstatd	1.009s
ok  	github.com/Sifr-Dev/procstatd/internal/api	1.013s
ok  	github.com/Sifr-Dev/procstatd/internal/telemetry	1.025s
$ go tool cover -func=coverage.out | tail -1
total:									(statements)		74.4%
```

24 test functions and 21 subtests, with the race detector. Statement coverage is
88.8 percent in `internal/api`, 80.0 percent in `internal/telemetry` and 74.4
percent overall. The live `/proc` test runs on Linux and skips when procfs is
unavailable. Fixture tests cover valid deltas, identical counters, partial and
negative resets, malformed input, process disappearance and permission errors,
exact origins, method restrictions and collection failure. What is not covered
against a real kernel is listed in [docs/verification.md](docs/verification.md).

<p align="center"><picture><source media="(prefers-color-scheme: light)" srcset="assets/brand/lockup-horizontal-light.svg"><img src="assets/brand/lockup-horizontal-dark.svg" alt="Sifr" width="240"></picture><br><sub><a href="https://sifr.is-a.dev/p/procstatd/">procstatd</a> · part of <a href="https://sifr.is-a.dev">Sifr</a> · <a href="assets/brand/README.md">Brand assets</a></sub></p>

## License

MIT, see [LICENSE](LICENSE).
