# Architecture

```text
main.go
├── configures the procfs root, the listener and the exact origin allowlist
├── wires one telemetry collector into one HTTP handler
└── runs a timeout-bounded server with graceful shutdown

internal/telemetry
├── parses aggregate CPU counters and computes successive deltas
├── parses memory and system uptime
└── counts process directories, skipping per-process races

internal/api
├── restricts methods and emits stable JSON
├── enforces the exact CORS allowlist
└── returns an explicit unavailable response when collection fails
```

## Listener

`run` builds the `http.Server` with a read-header timeout of 5 seconds, read and
write timeouts of 10 seconds, an idle timeout of 60 seconds and a 1 MiB header
cap. It then calls `net.Listen` itself instead of `ListenAndServe`, so a bind
failure is reported before the first request and the log line can carry the
bound address.

The address comes from `SYSMON_ADDR`, and the fallback is `127.0.0.1:8080`, so a
default start only listens on loopback. Point it at another interface on purpose
when you need remote access.

SIGINT and SIGTERM cancel a context, and `Server.Shutdown` gets 10 seconds to
drain before the process returns.

## Collector

`telemetry.Collector` holds the procfs root and the previous CPU sample. Each
`Collect` reads `/proc/stat`, `/proc/meminfo`, `/proc/uptime` and the process
directories under the root, then diffs the CPU counters against the previous
sample. The collector keeps no history beyond that one sample.

`SYSMON_PROC_ROOT` points the same code at a fixture tree, which is how the
tests drive resets, malformed input and permission errors without touching the
real `/proc`.

## Handler

`api.Handler` answers `GET /health` and `GET /api/sysmon`, rejects other methods
with 405 and `Allow: GET`, sets `Cache-Control: no-store`, and returns 503 with
`{"error":{"code":"telemetry_unavailable",...}}` when the collector fails.

`api.ParseAllowedOrigins` accepts exact `http` and `https` origins only. It
rejects wildcards, credentials, paths and queries, so the CORS decision is a
lookup in a fixed set and never a pattern match.
