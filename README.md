<div align="center">

<img src="assets/banner.svg" alt="procstatd — Linux /proc telemetry daemon" width="100%">

# procstatd

```text
████  ████   ███   ████  ████ █████  ███  █████ ████
█   █ █   █ █   █ █     █       █   █   █   █   █   █
████  ████  █   █ █      ███    █   █████   █   █   █
█     █  █  █   █ █         █   █   █   █   █   █   █
█     █   █  ███   ████ ████    █   █   █   █   ████
```

**A foreground Go service that reports real Linux `/proc` telemetry over HTTP — or an explicit error.**

<p>
  <img alt="Go 1.26.3" src="https://img.shields.io/badge/GO-1.26.3-00ADD8?style=for-the-badge&logo=go&logoColor=white&labelColor=05070a">
  <img alt="Build: go build" src="https://img.shields.io/badge/BUILD-GO_BUILD-c8cdd7?style=for-the-badge&labelColor=05070a">
  <img alt="Tests: 23 passing" src="https://img.shields.io/badge/TESTS-23_PASSING-39c5cf?style=for-the-badge&labelColor=05070a">
  <img alt="License MIT" src="https://img.shields.io/badge/LICENSE-MIT-2ea043?style=for-the-badge&labelColor=05070a">
  <img alt="CI" src="https://github.com/Sifr-Dev/procstatd/actions/workflows/ci.yml/badge.svg">
</p>

</div>

A small Linux service that reports real CPU, memory, process-count and uptime
numbers from `/proc` as JSON over HTTP. If a number cannot be measured, it says
so instead of guessing.

<p align="center"><a href="README.ar.md">العربية</a> · <strong>English</strong></p>

## Install

```sh
git clone https://github.com/Sifr-Dev/procstatd.git
cd procstatd
go build ./...
go run .
```

The module and the binary are both named `procstatd`. It needs a Go toolchain
and Linux; there is nothing else to install.

## Run it

Start the daemon with `./procstatd`, then ask it from another terminal:

```console
$ curl -s localhost:8080/health
{"status":"ok"}

$ curl -s localhost:8080/api/sysmon | jq .
{
  "cpu": {
    "usage_percent": 6.188451363592294,
    "status": "available"
  },
  "memory": {
    "total_bytes": 16564207616,
    "available_bytes": 8650502144,
    "used_bytes": 7913705472,
    "cache_bytes": 4279017472
  },
  "processes": 540,
  "system_uptime_seconds": 170135.31,
  "collected_at": "2025-10-30T01:01:39.9110423Z"
}
```

CPU usage needs two samples. The first response after start reports
`warming_up` with `usage_percent: null`, and the block above is a later
response. From then on you get a percentage, or one of these statuses, each with
`usage_percent: null`:

| Status | Meaning |
|---|---|
| `warming_up` | First sample, nothing to compare against yet |
| `unchanged` | The counters did not move since the previous request |
| `counter_reset` | A counter went backwards (reboot or reset) |

If `/proc` cannot be read, the response is HTTP 503 with
`{"error":{"code":"telemetry_unavailable",...}}`.

## What it reports

- CPU busy percentage between two samples, for all cores together.
- Memory in bytes: total, available, used (`MemTotal - MemAvailable`) and cache
  (`Buffers + Cached + SReclaimable`).
- The number of processes.
- System uptime and the collection time in UTC as RFC 3339.

## Configuration

| Variable | Default | What it does |
|---|---|---|
| `SYSMON_ADDR` | `127.0.0.1:8080` | Listen address |
| `SYSMON_PROC_ROOT` | `/proc` | Where to read procfs from, use a fixture folder for tests |
| `SYSMON_ALLOWED_ORIGINS` | empty | Comma-separated exact browser origins for CORS, no wildcards |

The default address is loopback only, so a fresh start does not expose telemetry
to the network. With the default empty allowlist, browsers on other origins are
blocked, while same-origin requests and non-browser clients work.

`GET` only; any other method gets 405 with `Allow: GET`. Responses carry
`Cache-Control: no-store`, and the service shuts down cleanly on SIGINT and
SIGTERM.

## Limits

- Runs in the foreground only. No service file, container image, TLS or remote
  collector.
- Aggregate CPU only. No per-core, per-process, disk, network or container
  metrics.
- The cache figure is `Buffers + Cached + SReclaimable`, not a complete memory
  model.
- Procfs differs by kernel and sandbox. When it cannot be read you get a 503,
  not different data.
- Telemetry is sensitive. Point `SYSMON_ADDR` at a specific interface and set an
  explicit origin allowlist before exposing it beyond localhost.
- No authentication, rate limiting or request logging beyond startup, shutdown
  and error logs.

## What it does not do

- No Prometheus or OpenMetrics endpoint.
- No per-core CPU, per-process, disk or network counters.
- No history, only the current snapshot.
- No systemd unit and no container image.
- No TLS and no token authentication.

## Performance

A request takes about 1.5 ms (median 1.441 ms over 200 requests from one client)
and the server uses about 18 MB of memory. Method and hardware are in
[docs/benchmarks.md](docs/benchmarks.md).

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
ok  	github.com/Sifr-Dev/procstatd	1.011s
ok  	github.com/Sifr-Dev/procstatd/internal/api	1.016s
ok  	github.com/Sifr-Dev/procstatd/internal/telemetry	1.016s
```

23 Go tests with the race detector, 88.8% statement coverage in `internal/api`,
80.0% in `internal/telemetry` and 74.4% overall. The fixture tests cover valid
deltas, the first sample, unchanged counters, partial and negative resets,
malformed CPU and memory input, process disappearance and permission errors,
exact origins, method restrictions and collection failure. The record is in
[docs/verification.md](docs/verification.md) and the layout in
[docs/architecture.md](docs/architecture.md).

## License

MIT, see [LICENSE](LICENSE).

---

<p align="center">
  <img src="assets/negative-mark.svg" alt="Negative mark" width="40" height="40"><br>
  <a href="README.ar.md">العربية</a>
</p>
