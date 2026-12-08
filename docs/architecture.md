# Architecture

**English** | [العربية](ar/architecture.md)

procstatd is one Go process with three layers: a parser package over procfs, an
HTTP handler, and a small `main` that wires them to a listener. There is no
background sampling loop and no cache. Work happens inside the request that asks
for a snapshot.

```text
main.go
├── reads SYSMON_ADDR, SYSMON_PROC_ROOT and SYSMON_ALLOWED_ORIGINS
├── builds one telemetry.Collector and one api.Handler
└── owns the listener, timeouts and graceful shutdown

internal/telemetry
├── opens and parses /proc/stat, /proc/meminfo and /proc/uptime
├── counts numeric directories under the procfs root
└── keeps the previous aggregate CPU counters and classifies the delta

internal/api
├── routes GET /health and GET /api/sysmon
├── enforces GET plus an exact Origin allowlist
└── serialises snapshots and error bodies as JSON
```

## Collectors

`telemetry.Collector` holds a procfs root and the previous aggregate CPU
sample. `Collect` performs four reads in order and returns a
`telemetry.Snapshot`, or an error that names the failed input. The four readers
cover CPU, memory, processes and uptime.

### CPU

`readCPUTotal` scans `/proc/stat` for the aggregate line whose first field is
`cpu`. It requires at least nine fields and parses user, nice, system, idle,
iowait, irq, softirq and steal. Guest and guest_nice are parsed when present and
kept for completeness, but they are not added to the total because Linux already
accounts guest time inside user and nice.

```text
total = user + nice + system + idle + iowait + irq + softirq + steal
busy  = total - idle - iowait
usage = (busy_now - busy_prev) / (total_now - total_prev) * 100
```

The collector stores only the latest counter set. `cpuUtilization` compares the
new set with the previous one and returns one of four states:

- `warming_up`: there is no previous set.
- `available`: the total delta is positive and every component is non-decreasing.
- `unchanged`: the two counter sets are identical, so the total delta is zero.
- `counter_reset`: the total or any tracked component moved backwards. The delta
  is discarded and the current set becomes the new baseline.

`usage_percent` is a pointer so the three non-measuring states serialise as an
explicit JSON `null` instead of a misleading zero. The result is clamped to the
0 to 100 range after the arithmetic.

### Memory

`readMemory` requires `MemTotal`, `MemAvailable` and `Cached`. It uses
`Buffers` and `SReclaimable` when present and treats a missing one as zero.
Values must carry a unit of `kB` or `B`; `kB` is multiplied by 1024 with an
overflow check. `used_bytes` is `MemTotal - MemAvailable`, and `cache_bytes` is
`Buffers + Cached + SReclaimable` with checked addition. A missing required
field, an unsupported unit or `MemAvailable > MemTotal` fails the scrape.

### Processes

`countProcesses` reads the procfs root directory once and counts entries whose
name parses as a non-zero unsigned integer and whose type is a directory. Each
numeric entry is inspected with `DirEntry.Info`. An entry that disappeared
between `readdir` and `stat`, or that returns a permission error, is skipped. Any
other inspection error fails the scrape.

This counts process directory entries, not threads. Threads live below
`/proc/<pid>/task` and are not read.

### Uptime

`readSystemUptime` reads `/proc/uptime` and parses the first field as a
non-negative finite float. It rejects NaN, infinity and negative values.

## Sampling

A snapshot is collected on demand. `Collect` takes the collector mutex for the
whole scrape, so two concurrent HTTP requests cannot interleave their CPU
counter updates or share a partially updated baseline. Requests are therefore
serialised at the collector, while the rest of the HTTP stack remains
concurrent.

`collected_at` is captured at the start of the scrape with `time.Now().UTC()`.
The four reads happen after that timestamp and are not an atomic kernel
snapshot: a process can start or exit between the directory read and the uptime
read. The values are coherent enough for a monitoring snapshot, and each one is
real.

There is no history and no averaging window. The CPU percentage reflects the
interval between two requests, whatever that interval is. A client that polls
once a minute sees a one-minute average; a client that polls twice in a
millisecond gets either a tiny delta, `unchanged`, or a noise-heavy percentage.

## HTTP surface

```text
GET     /health      200 {"status":"ok"}
GET     /api/sysmon  200 snapshot
OPTIONS /api/sysmon  204 allowed origin, 405 missing origin or method, 403 blocked origin
*       any route    405 with Allow: GET
```

`/health` does not touch procfs, so it stays `200` while `/api/sysmon` reports
`503` because a required file is missing or malformed. `/api/sysmon` sets
`Cache-Control: no-store` before any decision. Errors use one body shape:

```json
{"error":{"code":"telemetry_unavailable","message":"system telemetry is temporarily unavailable"}}
```

The codes are `method_not_allowed`, `forbidden` and `telemetry_unavailable`.
Internal collection errors are logged with `slog` and are not included in the
response.

CORS is an exact set lookup. `Origin` values are added only when the complete
scheme and host match an entry from `SYSMON_ALLOWED_ORIGINS`; `Vary: Origin` is
set whenever an `Origin` header is present. Requests without `Origin` are served
normally. The check protects browser reads, not the network; a non-browser
client can still call the endpoint.

The server sets a 5 second read-header timeout, 10 second read and write
timeouts, a 60 second idle timeout and a 1 MiB header cap. It creates the
listener with `net.Listen` before serving, so a bind failure is returned from
`run` and logged before any request is accepted. SIGINT and SIGTERM trigger
`Server.Shutdown` with a 10 second deadline.

## Package boundaries

`internal/telemetry` owns all procfs knowledge and has no HTTP imports.
`internal/api` depends on the `Collector` interface, not on the concrete
collector, so tests can supply snapshots and failures directly. `main` owns
environment parsing, listener construction and process lifecycle. The procfs
root is a constructor argument, so the fixture tests pass a temporary tree
directly; the daemon fills the same argument from `SYSMON_PROC_ROOT`.
